package configuration

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/cmd/internal/hook/tmpl"
	"github.com/go-acme/lego/v5/log"
)

const (
	LogFormatText    = "text"
	LogFormatJSON    = "json"
	LogFormatColored = "colored"
)

func Validate(cfg *Configuration) error {
	validators := []func(*Configuration) error{
		validateLog,
		validateChallenges,
		validateHookScripts,
		validateCertificates,
		validateServers,
		validateAccounts,
		validateHooks,
	}

	for _, validator := range validators {
		err := validator(cfg)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateCertificates(cfg *Configuration) error {
	if len(cfg.Certificates) == 0 {
		return errors.New("no certificate configurations found")
	}

	for name, cert := range cfg.Certificates {
		if strings.TrimSpace(name) == "" {
			return errors.New("the certificate name cannot be empty")
		}

		err := validateCertificate(cert)
		if err != nil {
			return fmt.Errorf("certificate '%s': %w", name, err)
		}

		err = existInMap(cfg.Accounts, cert.Account)
		if err != nil {
			return fmt.Errorf("certificate '%s': account: %w", name, err)
		}

		err = existInMap(cfg.Challenges, cert.Challenge)
		if err != nil {
			return fmt.Errorf("certificate '%s': challenge: %w", name, err)
		}

		err = validateCertificateHooks(cfg.HookVars, cfg.HookScripts, cert.Hooks)
		if err != nil {
			return fmt.Errorf("certificate '%s': hooks: %w", name, err)
		}

		if cert.PFX != nil && !certcrypto.IsPKCS12Supported(cert.PFX.Format) {
			return fmt.Errorf("certificate '%s': invalid PFX format: %s", name, cert.PFX.Format)
		}
	}

	return nil
}

func validateCertificate(cert *Certificate) error {
	if len(cert.Domains) == 0 && cert.CSR == "" {
		return errors.New("at least one domain or CSR must be provided")
	}

	if cert.CSR != "" && len(cert.Domains) > 0 {
		return errors.New("domains and CSR are mutually exclusive")
	}

	if cert.Account == "" {
		return errors.New("an account is required")
	}

	if cert.Challenge == "" {
		return errors.New("a challenge is required")
	}

	if !certcrypto.IsSupported(cert.KeyType) {
		return fmt.Errorf("unsupported key type: %s", cert.KeyType)
	}

	return nil
}

func validateCertificateHooks(globalVars map[string]string, scripts map[string]*HookScript, hooks *CertificateHooks) error {
	if hooks == nil {
		return nil
	}

	err := validateHookVars(hooks.Vars)
	if err != nil {
		return err
	}

	stages := []struct {
		name       string
		refs       []*HookScriptRef
		deferrable bool
	}{
		{name: "pre", refs: hooks.Pre},
		{name: "deploy", refs: hooks.Deploy, deferrable: true},
		{name: "post", refs: hooks.Post},
	}

	for _, stage := range stages {
		for _, ref := range stage.refs {
			err := validateHookScriptRef(globalVars, scripts, hooks.Vars, ref)
			if err != nil {
				return fmt.Errorf("%s: %w", stage.name, err)
			}

			if !stage.deferrable && scripts[ref.Name].Deferred {
				return fmt.Errorf("%s: hook script '%s' is deferred, which is only allowed in 'deploy'", stage.name, ref.Name)
			}
		}
	}

	return nil
}

func validateHookScriptRef(globalVars map[string]string, scripts map[string]*HookScript, certVars map[string]string, ref *HookScriptRef) error {
	if ref == nil || ref.Name == "" {
		return errors.New("a hook script name is required")
	}

	err := existInMap(scripts, ref.Name)
	if err != nil {
		return fmt.Errorf("hook script %w", err)
	}

	vars := make(map[string]string)
	maps.Copy(vars, globalVars)
	maps.Copy(vars, scripts[ref.Name].Vars)
	maps.Copy(vars, certVars)
	maps.Copy(vars, ref.Vars)

	err = validateHookVars(vars)
	if err != nil {
		return fmt.Errorf("hook script '%s': %w", ref.Name, err)
	}

	return nil
}

// validateHookVars checks that the variables can be passed as environment variables.
func validateHookVars(vars map[string]string) error {
	envNames := make(map[string]string)

	for _, key := range slices.Sorted(maps.Keys(vars)) {
		if !isValidVarName(key) {
			return fmt.Errorf("invalid variable name '%s'", key)
		}

		envName := strings.ToUpper(key)

		if other, ok := envNames[envName]; ok {
			return fmt.Errorf("the variables '%s' and '%s' have the same environment variable name", other, key)
		}

		envNames[envName] = key
	}

	return nil
}

func isValidVarName(name string) bool {
	if name == "" {
		return false
	}

	for i, r := range name {
		switch {
		case r == '_', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}

	return true
}

func validateHookScripts(cfg *Configuration) error {
	err := validateHookVars(cfg.HookVars)
	if err != nil {
		return fmt.Errorf("hook variables: %w", err)
	}

	for name, script := range cfg.HookScripts {
		if strings.TrimSpace(name) == "" {
			return errors.New("the hook script name cannot be empty")
		}

		err := validateHookScript(cfg.HookVars, name, script)
		if err != nil {
			return fmt.Errorf("hook script '%s': %w", name, err)
		}

		if !isHookScriptUsed(cfg, name) {
			log.Warn("Hook script unused.", slog.String("hookScript", name))
		}
	}

	return nil
}

func validateHookScript(globalVars map[string]string, name string, script *HookScript) error {
	if (len(script.Argv) > 0) == (script.Script != "") {
		return errors.New("exactly one of 'argv' or 'script' must be defined")
	}

	for i, arg := range script.Argv {
		_, err := tmpl.Parse(name, arg)
		if err != nil {
			return fmt.Errorf("argv[%d]: %w", i, err)
		}
	}

	if script.Script != "" {
		_, err := tmpl.Parse(name, script.Script)
		if err != nil {
			return fmt.Errorf("script: %w", err)
		}
	}

	vars := make(map[string]string)
	maps.Copy(vars, globalVars)
	maps.Copy(vars, script.Vars)

	return validateHookVars(vars)
}

func isHookScriptUsed(cfg *Configuration, name string) bool {
	for _, cert := range cfg.Certificates {
		if cert.Hooks == nil {
			continue
		}

		refs := slices.Concat(cert.Hooks.Pre, cert.Hooks.Deploy, cert.Hooks.Post)

		if slices.ContainsFunc(refs, func(ref *HookScriptRef) bool { return ref != nil && ref.Name == name }) {
			return true
		}
	}

	return false
}

func validateChallenges(cfg *Configuration) error {
	if len(cfg.Challenges) == 0 {
		return errors.New("no challenge configurations found")
	}

	for name, challenge := range cfg.Challenges {
		if strings.TrimSpace(name) == "" {
			return errors.New("the challenge name cannot be empty")
		}

		err := validateChallenge(challenge)
		if err != nil {
			return fmt.Errorf("challenge '%s': %w", name, err)
		}
	}

	return nil
}

func validateChallenge(chlg *Challenge) error {
	hasTLSChallenge := chlg.TLS != nil
	hasHTTPChallenge := chlg.HTTP != nil
	hasDNSChallenge := chlg.DNS != nil
	hasDNSPersistChallenge := chlg.DNSPersist != nil

	if !hasTLSChallenge && !hasHTTPChallenge && !hasDNSChallenge && !hasDNSPersistChallenge {
		return errors.New("at least one challenge type must be defined")
	}

	if hasDNSChallenge {
		if chlg.DNS.Provider == "" {
			return errors.New("a provider is required")
		}

		err := validatePropagationExclusiveOptions(chlg.DNS.Propagation)
		if err != nil {
			return err
		}
	}

	if hasDNSPersistChallenge {
		err := validatePropagationExclusiveOptions(chlg.DNSPersist.Propagation)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateAccounts(cfg *Configuration) error {
	if len(cfg.Accounts) == 0 {
		return errors.New("no account configurations found")
	}

	for name, account := range cfg.Accounts {
		err := validateAccount(name, account)
		if err != nil {
			return fmt.Errorf("account '%s': %w", name, err)
		}
	}

	return nil
}

func validateAccount(name string, account *Account) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("the account name cannot be empty")
	}

	if !certcrypto.IsSupported(account.KeyType) {
		return fmt.Errorf("unsupported key type: %s", account.KeyType)
	}

	if account.ExternalAccountBinding != nil {
		if account.ExternalAccountBinding.KID == "" || account.ExternalAccountBinding.HmacKey == "" {
			return errors.New("KID and HMAC key must be provided for External Account Binding")
		}
	}

	return nil
}

func validateServers(cfg *Configuration) error {
	serverUsageCount := make(map[string]int)

	for name := range cfg.Servers {
		if strings.TrimSpace(name) == "" {
			return errors.New("the server name cannot be empty")
		}

		serverUsageCount[name] = 0
	}

	for _, account := range cfg.Accounts {
		if _, ok := serverUsageCount[account.Server]; ok {
			serverUsageCount[account.Server]++
		}
	}

	for name, count := range serverUsageCount {
		if count == 0 {
			log.Warn("Server configuration unused.", slog.String("server", name))
		}
	}

	return nil
}

func validateLog(cfg *Configuration) error {
	if cfg.Log == nil {
		return nil
	}

	formats := []string{LogFormatText, LogFormatJSON, LogFormatColored, ""}

	if !slices.Contains(formats, cfg.Log.Format) {
		return fmt.Errorf("invalid log format '%s'", cfg.Log.Format)
	}

	return nil
}

func validateHooks(cfg *Configuration) error {
	if cfg.Hooks == nil {
		return nil
	}

	hooks := map[string]*Hook{"pre": cfg.Hooks.Pre, "deploy": cfg.Hooks.Deploy, "post": cfg.Hooks.Post}

	for name, h := range hooks {
		if h == nil || h.Cmd == nil {
			continue
		}

		if h.Cmd.legacy {
			log.Warn("Defining the hook command as a string is deprecated, use an object with 'run' and 'arguments'.",
				slog.String("hook", name))
		}

		if h.Cmd.Run == "" && len(h.Cmd.Arguments) > 0 {
			return fmt.Errorf("hook %s: 'run' is required when arguments are defined", name)
		}
	}

	return nil
}

func validatePropagationExclusiveOptions(cfg *Propagation) error {
	if cfg == nil || cfg.Wait == 0 {
		return nil
	}

	if cfg.Wait < 0 {
		return errors.New("'wait' must be a positive integer")
	}

	if cfg.DisableAuthoritativeNameservers {
		return errors.New("'wait' and 'disableAuthoritativeNameservers' are mutually exclusive")
	}

	if cfg.DisableRecursiveNameservers {
		return errors.New("'wait' and 'disableRecursiveNameservers' are mutually exclusive")
	}

	return nil
}

func existInMap[T map[string]V, V any](m T, key string) error {
	if key == "" {
		return nil
	}

	if _, ok := m[key]; !ok {
		return fmt.Errorf("'%s' not found", key)
	}

	return nil
}
