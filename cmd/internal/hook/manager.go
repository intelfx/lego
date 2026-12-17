package hook

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/log"
)

// Error is the error of a failed hook.
type Error struct {
	stage string
	err   error
}

func (e *Error) Error() string {
	return e.stage + " hook: " + e.err.Error()
}

func (e *Error) Unwrap() error {
	return e.err
}

// Manager manages hooks.
type Manager struct {
	certsStorage *storage.CertificatesStorage

	metadata Metadata

	// vars are the variables passed to all the actions.
	vars map[string]string

	pre    []*Action
	deploy []*Action
	post   []*Action
}

// NewManager creates a new hook Manager.
func NewManager(certsStorage *storage.CertificatesStorage, options ...Option) *Manager {
	m := &Manager{
		certsStorage: certsStorage,
	}

	for _, option := range options {
		option(m)
	}

	return m
}

// Clone creates a new hook Manager, and applies the options to it.
// The metadata is cloned too.
func (h *Manager) Clone(options ...Option) *Manager {
	m := &Manager{
		certsStorage: h.certsStorage,
		metadata:     h.metadata.clone(),
		vars:         maps.Clone(h.vars),
		pre:          slices.Clone(h.pre),
		deploy:       slices.Clone(h.deploy),
		post:         slices.Clone(h.post),
	}

	for _, option := range options {
		option(m)
	}

	return m
}

// PreForDomains runs the pre-hooks if defined.
// The hooks are run in order, and the first failure stops the remaining hooks.
func (h *Manager) PreForDomains(ctx context.Context, certID string, request certificate.ObtainRequest) error {
	if len(h.pre) == 0 {
		return nil
	}

	keyType, err := request.EffectiveKeyType()
	if err != nil {
		return err
	}

	return h.preLaunch(ctx, certID, request.Domains, keyType)
}

// PreForCSR runs the pre-hooks if defined.
// The hooks are run in order, and the first failure stops the remaining hooks.
func (h *Manager) PreForCSR(ctx context.Context, certID string, request certificate.ObtainForCSRRequest) error {
	if len(h.pre) == 0 {
		return nil
	}

	keyType, err := request.EffectiveKeyType()
	if err != nil {
		return err
	}

	return h.preLaunch(ctx, certID, certcrypto.ExtractDomainsCSR(request.CSR), keyType)
}

// Deploy runs the deploy-hooks if defined.
// The hooks are run in order, and the first failure stops the remaining hooks.
func (h *Manager) Deploy(ctx context.Context, certRes *certificate.Resource, options *storage.SaveOptions) error {
	if len(h.deploy) == 0 {
		return nil
	}

	addCertificateMetadata(&h.metadata, certRes.ID, certRes.Domains, certRes.KeyType)
	addCertificatePathsMetadata(&h.metadata, certRes.ID, certRes.IssuerCertificate != nil, h.certsStorage, options)

	return h.deployLaunch(ctx)
}

// DeploySaved runs the deploy-hooks if defined, for a certificate that was saved by a previous run.
// The issuer certificate path is set if the issuer certificate file exists.
// The hooks are run in order, and the first failure stops the remaining hooks.
func (h *Manager) DeploySaved(ctx context.Context, certID string, domains []string, keyType certcrypto.KeyType, options *storage.SaveOptions) error {
	if len(h.deploy) == 0 {
		return nil
	}

	addCertificateMetadata(&h.metadata, certID, domains, keyType)
	addCertificatePathsMetadata(&h.metadata, certID, h.certsStorage.ExistsFile(certID, storage.ExtIssuer), h.certsStorage, options)

	return h.deployLaunch(ctx)
}

// Post runs the post-hooks if defined.
// All the hooks are run, even if some of them fail.
// This must be called inside a defer statement to ensure the hooks are always run.
func (h *Manager) Post(ctx context.Context) error {
	var errs []error

	for _, action := range h.post {
		err := h.launch(ctx, action)
		if err != nil {
			log.Error("Post hook.", log.ErrorAttr(err))

			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return &Error{stage: "post", err: errors.Join(errs...)}
	}

	return nil
}

func (h *Manager) preLaunch(ctx context.Context, certID string, domains []string, keyType certcrypto.KeyType) error {
	addCertificateMetadata(&h.metadata, certID, domains, keyType)

	err := h.launchAll(ctx, h.pre)
	if err != nil {
		log.Error("Pre hook.", log.ErrorAttr(err))

		return &Error{stage: "pre", err: err}
	}

	return nil
}

func (h *Manager) deployLaunch(ctx context.Context) error {
	err := h.launchAll(ctx, h.deploy)
	if err != nil {
		log.Error("Deploy hook.", log.ErrorAttr(err))

		return &Error{stage: "deploy", err: err}
	}

	return nil
}

// launchAll runs the actions in order, and stops at the first failure.
func (h *Manager) launchAll(ctx context.Context, actions []*Action) error {
	for _, action := range actions {
		err := h.launch(ctx, action)
		if err != nil {
			return err
		}
	}

	return nil
}

func (h *Manager) launch(ctx context.Context, action *Action) error {
	err := h.launchAction(ctx, action)
	if err != nil && action.Name != "" {
		return fmt.Errorf("%s: %w", action.Name, err)
	}

	return err
}

func (h *Manager) launchAction(ctx context.Context, action *Action) error {
	if action.Defer != nil {
		var certName string
		if h.metadata.Cert != nil {
			certName = h.metadata.Cert.Name
		}

		log.Info("Hook deferred.", slog.String("hook", action.Name), log.CertNameAttr(certName))

		return action.Defer()
	}

	vars := make(map[string]string)
	maps.Copy(vars, action.DefaultVars)
	maps.Copy(vars, h.vars)
	maps.Copy(vars, action.Vars)

	argv, err := action.command(newTemplateData(&h.metadata, vars))
	if err != nil {
		return err
	}

	return Launch(ctx, argv, action.Timeout, append(h.metadata.env(), varsToEnv(vars)...))
}
