package root

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/cmd/internal"
	"github.com/go-acme/lego/v5/cmd/internal/clock"
	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/internal/dotenv"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/log"
	"github.com/go-acme/lego/v5/registration"
)

// Process obtains or renews the certificates of the configuration.
func Process(ctx context.Context, cfg *configuration.Configuration, opts Options) error {
	for _, certID := range opts.CertificateIDs {
		if _, ok := cfg.Certificates[certID]; !ok {
			return fmt.Errorf("certificate %q not found in the configuration", certID)
		}
	}

	archiver := storage.NewArchiver(cfg.Storage)

	err := archiver.Accounts(cfg)
	if err != nil {
		return err
	}

	err = archiver.Certificates(cfg.Certificates)
	if err != nil {
		return err
	}

	failures := &failures{opts: opts}

	err = process(ctx, cfg, opts, failures)

	return errors.Join(append(failures.errs, err)...)
}

func process(ctx context.Context, cfg *configuration.Configuration, opts Options, failures *failures) error {
	networkStack := getNetworkStack(cfg)

	store := storage.New(cfg.Storage)

	filter := &configuration.Filter{CertificateIDs: opts.CertificateIDs}

	for _, accountNode := range configuration.LookupChallenges(cfg, filter) {
		account, err := store.Account.Get(accountNode.ServerConfig.URL, accountNode.KeyType, accountNode.Email, accountNode.ID)
		if err != nil {
			if failures.keepGoing(fmt.Errorf("account '%s': %w", accountNode.ID, err)) {
				continue
			}

			return err
		}

		lazyClient := sync.OnceValues(func() (*lego.Client, error) {
			return lego.NewClient(newClientConfig(accountNode.ServerConfig, account, cfg.UserAgent))
		})

		err = handleRegistration(ctx, lazyClient, accountNode.Account, store.Account, account, true)
		if err != nil {
			err = fmt.Errorf("registration: %w", err)

			if failures.keepGoing(fmt.Errorf("account '%s': %w", accountNode.ID, err)) {
				continue
			}

			return err
		}

		hm := hook.NewManager(
			store.Certificate,
			withHooks(cfg.Hooks),
			hook.WithAccountMetadata(account),
		)

		for _, chlgNode := range accountNode.Children {
			err := processChallenges(ctx, lazyClient, chlgNode, store, hm, cfg, networkStack, opts, failures)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func processChallenges(ctx context.Context, lazyClient lzSetUp, chlgNode *configuration.ChallengeNode, store *storage.Storage, hm *hook.Manager, cfg *configuration.Configuration, networkStack challenge.NetworkStack, opts Options, failures *failures) error {
	if chlgNode.DNS != nil {
		cleanUp, err := dotenv.Load(chlgNode.DNS.EnvFile)

		defer cleanUp()

		if err != nil {
			err = fmt.Errorf("load environment variables: %w", err)

			if failures.keepGoing(fmt.Errorf("challenge '%s': %w", chlgNode.ID, err)) {
				return nil
			}

			return err
		}
	}

	lazySetup := sync.OnceValues(func() (*lego.Client, error) {
		client, errC := lazyClient()
		if errC != nil {
			return nil, fmt.Errorf("set up client: %w", errC)
		}

		client.Challenge.ResetSolvers()

		errC = setupChallenges(client, chlgNode.Challenge, networkStack)
		if errC != nil {
			return nil, fmt.Errorf("setup challenges: %w", errC)
		}

		return client, nil
	})

	for _, cert := range chlgNode.Certificates {
		// Clone the hook manager for each certificate because:
		// each certificate is different, so the metadata and the hooks are different, except for the account information and the global hooks.
		hookManager := hm.Clone(withCertificateHooks(cfg, cert, store.DeferredHooks))

		resource, err := store.Certificate.ReadResource(cert.ID)
		if err != nil {
			_, ok := errors.AsType[*fs.PathError](err)
			if !ok {
				err = fmt.Errorf("reading certificate resource file for %q: %w", cert.ID, err)

				if failures.keepGoing(err) {
					continue
				}

				return err
			}
		}

		if resource == nil {
			// Run
			err = obtain(ctx, lazySetup, cert.ID, cert, store.Certificate, hookManager)
			if err != nil && !failures.keepGoing(fmt.Errorf("certificate '%s': %w", cert.ID, err)) {
				return err
			}

			continue
		}

		// The configuration is not modified, because it is saved in the configuration backup.
		certConfig := *cert
		certConfig.Renew = opts.Renew.apply(cert.Renew)

		// Renew
		rp := &renewProcessor{
			certConfig:   &certConfig,
			lazyClient:   lazySetup,
			certsStorage: store.Certificate,
			hookManager:  hookManager,
			renewClock:   clock.NewRenewClock(0),
			renewForce:   opts.RenewForce,
			deployForce:  opts.DeployForce,
		}

		err = rp.renew(ctx, cert.ID, resource)
		if err != nil && !failures.keepGoing(fmt.Errorf("certificate '%s': %w", cert.ID, err)) {
			return err
		}
	}

	return nil
}

// failures records the failures after which the other certificates are processed.
type failures struct {
	opts Options
	errs []error
}

// keepGoing reports whether the other certificates are processed after the failure.
// If so, the failure is recorded.
func (f *failures) keepGoing(err error) bool {
	keepGoing := f.opts.KeepGoingObtain
	if _, ok := errors.AsType[*hook.Error](err); ok {
		keepGoing = f.opts.KeepGoingHooks
	}

	if !keepGoing {
		return false
	}

	log.Error("Continuing with the other certificates.", log.ErrorAttr(err))

	f.errs = append(f.errs, err)

	return true
}

func getNetworkStack(cfg *configuration.Configuration) challenge.NetworkStack {
	switch cfg.NetworkStack {
	case "ipv4only", "ipv4":
		return challenge.IPv4Only

	case "ipv6only", "ipv6":
		return challenge.IPv6Only

	default:
		return challenge.DualStack
	}
}

func newClientConfig(serverConfig *configuration.Server, account registration.User, ua string) *lego.Config {
	config := lego.NewConfig(account)
	config.CADirURL = serverConfig.URL
	config.UserAgent = ua
	config.Certificate = lego.CertificateConfig{}

	if serverConfig.OverallRequestLimit > 0 {
		config.Certificate.OverallRequestLimit = serverConfig.OverallRequestLimit
	}

	if serverConfig.CertTimeout > 0 {
		config.Certificate.Timeout = time.Duration(serverConfig.CertTimeout) * time.Second
	}

	if serverConfig.HTTPTimeout > 0 {
		config.HTTPClient.Timeout = time.Duration(serverConfig.HTTPTimeout) * time.Second
	}

	if serverConfig.TLSSkipVerify {
		defaultTransport, ok := config.HTTPClient.Transport.(*http.Transport)
		if ok { // This is always true because the default client used by the CLI defined the transport.
			tr := defaultTransport.Clone()
			tr.TLSClientConfig.InsecureSkipVerify = true
			config.HTTPClient.Transport = tr
		}
	}

	config.HTTPClient = internal.NewRetryableClient(config.HTTPClient)

	return config
}

// NOTE(ldez): this is partially a duplication with flags parsing, but the errors are slightly different.
func parseAddress(address string) (string, string, error) {
	if !strings.Contains(address, ":") {
		return "", "", fmt.Errorf("the address only accepts 'interface:port' or ':port' for its argument: '%s'",
			address)
	}

	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", "", fmt.Errorf("could not split address '%s': %w", address, err)
	}

	return host, port, nil
}

func withHooks(hooks *configuration.Hooks) hook.Option {
	if hooks == nil {
		return hook.Noop
	}

	return func(m *hook.Manager) {
		addHook(hooks.Pre, hook.WithPre)(m)
		addHook(hooks.Deploy, hook.WithDeploy)(m)
		addHook(hooks.Post, hook.WithPost)(m)
	}
}

func addHook(h *configuration.Hook, optFn func(cmd string, args []string, timeout time.Duration) hook.Option) hook.Option {
	if h == nil || h.Cmd.IsEmpty() {
		return hook.Noop
	}

	return optFn(h.Cmd.Run, h.Cmd.Arguments, h.Timeout)
}

func withCertificateHooks(cfg *configuration.Configuration, cert *configuration.Certificate, deferredHooks *storage.DeferredHooksStorage) hook.Option {
	hooks := cert.Hooks
	if hooks == nil {
		return hook.Noop
	}

	return func(m *hook.Manager) {
		hook.WithVars(hooks.Vars)(m)
		hook.WithPreActions(toHookActions(cfg, hooks.Pre)...)(m)
		hook.WithDeployActions(toDeployActions(cfg, cert.ID, hooks.Deploy, deferredHooks)...)(m)
		hook.WithPostActions(toHookActions(cfg, hooks.Post)...)(m)
	}
}

func toHookActions(cfg *configuration.Configuration, refs []*configuration.HookScriptRef) []*hook.Action {
	actions := make([]*hook.Action, 0, len(refs))

	for _, ref := range refs {
		actions = append(actions, newHookAction(cfg, ref))
	}

	return actions
}

// toDeployActions returns the deploy actions, where the deferred hook scripts are recorded instead of being run.
func toDeployActions(cfg *configuration.Configuration, certID string, refs []*configuration.HookScriptRef, deferredHooks *storage.DeferredHooksStorage) []*hook.Action {
	actions := toHookActions(cfg, refs)

	for i, ref := range refs {
		if !cfg.HookScripts[ref.Name].Deferred {
			continue
		}

		deferred := &storage.DeferredHook{
			Certificate: certID,
			Stage:       deferredStageDeploy,
			Index:       i,
			HookScript:  ref.Name,
		}

		actions[i].Defer = func() error {
			return deferredHooks.Append(deferred)
		}
	}

	return actions
}

func newHookAction(cfg *configuration.Configuration, ref *configuration.HookScriptRef) *hook.Action {
	script := cfg.HookScripts[ref.Name]

	defaultVars := make(map[string]string)
	maps.Copy(defaultVars, cfg.HookVars)
	maps.Copy(defaultVars, script.Vars)

	return &hook.Action{
		Name:        script.ID,
		Argv:        script.Argv,
		Script:      script.Script,
		Templated:   true,
		DefaultVars: defaultVars,
		Vars:        ref.Vars,
		Timeout:     script.Timeout,
	}
}
