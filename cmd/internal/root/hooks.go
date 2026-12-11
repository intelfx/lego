package root

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/internal"
	"github.com/go-acme/lego/v5/log"
)

// deferredStageDeploy is the only stage where hook scripts can be deferred.
const deferredStageDeploy = "deploy"

// RunDeferredHooks runs the hook scripts deferred by the previous runs.
// The deferred hooks file may be written by a less privileged process,
// so only the references to the hook scripts are read from it:
// the commands, the variables and the metadata are taken from the configuration.
// If keep is true, the deferred hooks file is not removed.
func RunDeferredHooks(ctx context.Context, cfg *configuration.Configuration, keep bool) error {
	store := storage.New(cfg.Storage)

	var errs []error

	readDeferredHooks := store.DeferredHooks.Take
	if keep {
		readDeferredHooks = store.DeferredHooks.Peek
	}

	// The invalid lines are reported, and the valid lines are still run.
	deferredHooks, err := readDeferredHooks()
	if err != nil {
		errs = append(errs, err)
	}

	// The certificate IDs, in order of first appearance, and the indexes of their deferred hook script references.
	var certIDs []string

	indexes := make(map[string][]int)

	for _, deferred := range deferredHooks {
		err := checkDeferredHook(cfg, deferred)
		if err != nil {
			errs = append(errs, fmt.Errorf("deferred hook (certificate %q, stage %q, index %d, hook script %q): %w",
				deferred.Certificate, deferred.Stage, deferred.Index, deferred.HookScript, err))

			continue
		}

		if _, ok := indexes[deferred.Certificate]; !ok {
			certIDs = append(certIDs, deferred.Certificate)
		}

		indexes[deferred.Certificate] = append(indexes[deferred.Certificate], deferred.Index)
	}

	if len(deferredHooks) == 0 && len(errs) == 0 {
		log.Info("No deferred hooks.")
	}

	for _, certID := range certIDs {
		certIndexes := indexes[certID]

		slices.Sort(certIndexes)

		err := runCertificateDeferredHooks(ctx, cfg, store.Certificate, cfg.Certificates[certID], slices.Compact(certIndexes))
		if err != nil {
			errs = append(errs, fmt.Errorf("certificate '%s': %w", certID, err))
		}
	}

	return errors.Join(errs...)
}

// checkDeferredHook checks that the deferred hook references a deferred hook script of the configuration.
func checkDeferredHook(cfg *configuration.Configuration, deferred *storage.DeferredHook) error {
	cert, ok := cfg.Certificates[deferred.Certificate]
	if !ok {
		return errors.New("certificate not found")
	}

	if deferred.Stage != deferredStageDeploy {
		return errors.New("hook scripts cannot be deferred in this stage")
	}

	if cert.Hooks == nil || deferred.Index < 0 || deferred.Index >= len(cert.Hooks.Deploy) {
		return errors.New("hook script reference not found")
	}

	ref := cert.Hooks.Deploy[deferred.Index]

	if ref.Name != deferred.HookScript {
		return fmt.Errorf("the hook script reference is '%s'", ref.Name)
	}

	if !cfg.HookScripts[ref.Name].Deferred {
		return errors.New("the hook script is not deferred")
	}

	return nil
}

// runCertificateDeferredHooks runs the deferred hook script references of a certificate in order,
// and stops at the first failure.
func runCertificateDeferredHooks(ctx context.Context, cfg *configuration.Configuration, certsStorage *storage.CertificatesStorage, cert *configuration.Certificate, indexes []int) error {
	log.Info("Running deferred hooks.", log.CertNameAttr(cert.ID))

	account, err := deferredHooksAccount(cfg, cert.Account)
	if err != nil {
		return err
	}

	domains, keyType, err := deferredHooksIdentity(cert)
	if err != nil {
		return err
	}

	actions := make([]*hook.Action, 0, len(indexes))

	for _, i := range indexes {
		ref := cert.Hooks.Deploy[i]

		actions = append(actions, newHookAction(cfg, ref))
	}

	hookManager := hook.NewManager(certsStorage,
		hook.WithAccountMetadata(account),
		hook.WithVars(cert.Hooks.Vars),
		hook.WithDeployActions(actions...),
	)

	options := newSaveOptions(cert)

	if cert.CSR != "" {
		// Same as obtainForCSR: there is no private key.
		options.PEM = false
	}

	return hookManager.DeploySaved(ctx, cert.ID, domains, keyType, options)
}

// deferredHooksAccount returns the account information of the hook metadata, without reading the account storage.
func deferredHooksAccount(cfg *configuration.Configuration, accountID string) (*storage.Account, error) {
	account := cfg.Accounts[accountID]

	serverURL := configuration.GetServerConfig(cfg, accountID).URL

	server, err := url.Parse(serverURL)
	if err != nil {
		return nil, fmt.Errorf("invalid server URL %q: %w", serverURL, err)
	}

	return &storage.Account{
		ID:     storage.GetEffectiveAccountID(account.Email, account.ID),
		Email:  account.Email,
		Server: server.String(),
	}, nil
}

// deferredHooksIdentity returns the domains and the key type of the certificate,
// with the same values as the resource returned by the obtain and renew processes.
func deferredHooksIdentity(cert *configuration.Certificate) ([]string, certcrypto.KeyType, error) {
	if cert.CSR == "" {
		return internal.PunycodeDomains(cert.Domains), cert.KeyType, nil
	}

	csr, err := storage.ReadCSRFile(cert.CSR)
	if err != nil {
		return nil, "", err
	}

	keyType, err := certcrypto.GetCSRKeyType(csr)
	if err != nil {
		return nil, "", err
	}

	return certcrypto.ExtractDomainsCSR(csr), keyType, nil
}
