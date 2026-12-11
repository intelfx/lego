package configuration

import (
	"path/filepath"
	"testing"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	cfg, err := ReadConfiguration(filepath.FromSlash("./testdata/simple.yml"))
	require.NoError(t, err)

	ApplyDefaults(cfg)

	err = Validate(cfg)
	require.NoError(t, err)
}

func Test_validateLog(t *testing.T) {
	cfg := &Configuration{
		Log: &Log{Format: "foo"},
	}

	err := validateLog(cfg)

	require.EqualError(t, err, "invalid log format 'foo'")
}

func Test_validateChallenges(t *testing.T) {
	testCases := []struct {
		desc     string
		cfg      *Configuration
		expected string
	}{
		{
			desc:     "no challenge configurations",
			cfg:      &Configuration{},
			expected: "no challenge configurations found",
		},
		{
			desc: "empty challenge name",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"": {TLS: &TLSChallenge{}},
				},
			},
			expected: "the challenge name cannot be empty",
		},
		{
			desc: "no challenges",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {},
				},
			},
			expected: "challenge 'a': at least one challenge type must be defined",
		},
		{
			desc: "DNS challenge without a provider",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {
						DNS: &DNSChallenge{},
					},
				},
			},
			expected: "challenge 'a': a provider is required",
		},
		{
			desc: "DNS challenge propagation: wait and DisableAuthoritativeNameservers",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {
						DNS: &DNSChallenge{
							Provider: "foo",
							Propagation: &Propagation{
								DisableAuthoritativeNameservers: true,
								Wait:                            1,
							},
						},
					},
				},
			},
			expected: "challenge 'a': 'wait' and 'disableAuthoritativeNameservers' are mutually exclusive",
		},
		{
			desc: "DNS challenge propagation: wait and DisableRecursiveNameservers",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {
						DNS: &DNSChallenge{
							Provider: "foo",
							Propagation: &Propagation{
								DisableRecursiveNameservers: true,
								Wait:                        1,
							},
						},
					},
				},
			},
			expected: "challenge 'a': 'wait' and 'disableRecursiveNameservers' are mutually exclusive",
		},
		{
			desc: "DNS persist challenge propagation: wait and DisableAuthoritativeNameservers",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {
						DNSPersist: &DNSPersistChallenge{
							Propagation: &Propagation{
								DisableAuthoritativeNameservers: true,
								Wait:                            1,
							},
						},
					},
				},
			},
			expected: "challenge 'a': 'wait' and 'disableAuthoritativeNameservers' are mutually exclusive",
		},
		{
			desc: "DNS persist challenge propagation: wait and DisableRecursiveNameservers",
			cfg: &Configuration{
				Challenges: map[string]*Challenge{
					"a": {
						DNSPersist: &DNSPersistChallenge{
							Propagation: &Propagation{
								DisableRecursiveNameservers: true,
								Wait:                        1,
							},
						},
					},
				},
			},
			expected: "challenge 'a': 'wait' and 'disableRecursiveNameservers' are mutually exclusive",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := validateChallenges(test.cfg)

			require.EqualError(t, err, test.expected)
		})
	}
}

func Test_validateCertificates(t *testing.T) {
	testCases := []struct {
		desc     string
		cfg      *Configuration
		expected string
	}{
		{
			desc:     "no certificates",
			cfg:      &Configuration{},
			expected: "no certificate configurations found",
		},
		{
			desc: "empty name",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"": {},
				},
			},
			expected: "the certificate name cannot be empty",
		},
		{
			desc: "domain or CSR missing",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"a": {},
				},
			},
			expected: "certificate 'a': at least one domain or CSR must be provided",
		},
		{
			desc: "domain and CSR",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"a": {
						Domains: []string{"example.com"},
						CSR:     "foo",
					},
				},
			},
			expected: "certificate 'a': domains and CSR are mutually exclusive",
		},
		{
			desc: "missing account",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"a": {Domains: []string{"example.com"}},
				},
			},
			expected: "certificate 'a': an account is required",
		},
		{
			desc: "missing challenge",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"a": {
						Account: "acc",
						Domains: []string{"example.com"},
					},
				},
			},
			expected: "certificate 'a': a challenge is required",
		},
		{
			desc: "not existing account",
			cfg: &Configuration{
				Certificates: map[string]*Certificate{
					"a": {
						Account:   "acc",
						KeyType:   certcrypto.RSA2048,
						Challenge: "chlg",
						Domains:   []string{"example.com"},
					},
				},
			},
			expected: "certificate 'a': account: 'acc' not found",
		},
		{
			desc: "not existing challenge",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"acc": {},
				},
				Certificates: map[string]*Certificate{
					"a": {
						Account:   "acc",
						Challenge: "chlg",
						KeyType:   certcrypto.RSA2048,
						Domains:   []string{"example.com"},
					},
				},
			},
			expected: "certificate 'a': challenge: 'chlg' not found",
		},
		{
			desc: "unsupported key type",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"acc": {},
				},
				Challenges: map[string]*Challenge{
					"yo": {},
				},
				Certificates: map[string]*Certificate{
					"a": {
						Account:   "acc",
						Challenge: "yo",
						Domains:   []string{"example.com"},
						KeyType:   certcrypto.KeyType("foo"),
					},
				},
			},
			expected: "certificate 'a': unsupported key type: foo",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := validateCertificates(test.cfg)

			require.EqualError(t, err, test.expected)
		})
	}
}

func Test_validateServers(t *testing.T) {
	cfg := &Configuration{Servers: map[string]*Server{"": {}}}

	err := validateServers(cfg)

	require.EqualError(t, err, "the server name cannot be empty")
}

func Test_validateAccounts(t *testing.T) {
	testCases := []struct {
		desc     string
		cfg      *Configuration
		expected string
	}{
		{
			desc:     "no accounts",
			cfg:      &Configuration{},
			expected: "no account configurations found",
		},
		{
			desc: "empty name",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"": {},
				},
			},
			expected: "account '': the account name cannot be empty",
		},
		{
			desc: "unsupported key type",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"a": {
						KeyType: certcrypto.KeyType("foo"),
					},
				},
			},
			expected: "account 'a': unsupported key type: foo",
		},
		{
			desc: "missing KID and HMAC key",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"a": {
						KeyType:                certcrypto.EC256,
						ExternalAccountBinding: &ExternalAccountBinding{},
					},
				},
			},
			expected: "account 'a': KID and HMAC key must be provided for External Account Binding",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := validateAccounts(test.cfg)

			require.EqualError(t, err, test.expected)
		})
	}
}

func Test_validateHooks(t *testing.T) {
	cfg := &Configuration{
		Hooks: &Hooks{
			Deploy: &Hook{Cmd: &Command{Arguments: []string{"foo"}}},
			Pre:    &Hook{Cmd: &Command{Run: "echo", legacy: true}},
		},
	}

	err := validateHooks(cfg)

	require.EqualError(t, err, "hook deploy: 'run' is required when arguments are defined")
}

func Test_validateHookScripts(t *testing.T) {
	testCases := []struct {
		desc       string
		globalVars map[string]string
		scripts    map[string]*HookScript
		expected   string
	}{
		{
			desc: "valid",
			scripts: map[string]*HookScript{
				"a": {Argv: []string{"echo", "{{ .Cert.Name }}"}},
				"b": {Script: "echo {{ .Vars.foo | shq }}"},
			},
		},
		{
			desc: "empty name",
			scripts: map[string]*HookScript{
				" ": {Script: "echo"},
			},
			expected: "the hook script name cannot be empty",
		},
		{
			desc: "neither argv nor script",
			scripts: map[string]*HookScript{
				"a": {},
			},
			expected: "hook script 'a': exactly one of 'argv' or 'script' must be defined",
		},
		{
			desc: "argv and script",
			scripts: map[string]*HookScript{
				"a": {Argv: []string{"echo"}, Script: "echo"},
			},
			expected: "hook script 'a': exactly one of 'argv' or 'script' must be defined",
		},
		{
			desc: "invalid argv template",
			scripts: map[string]*HookScript{
				"a": {Argv: []string{"echo", "{{ .Cert.Name"}},
			},
			expected: "hook script 'a': argv[1]: template: a:1: unclosed action",
		},
		{
			desc: "invalid script template",
			scripts: map[string]*HookScript{
				"a": {Script: "echo {{ unknown }}"},
			},
			expected: `hook script 'a': script: template: a:1: function "unknown" not defined`,
		},
		{
			desc: "valid variables",
			scripts: map[string]*HookScript{
				"a": {Script: "echo", Vars: map[string]string{"foo": "a", "_Bar_2": "b"}},
			},
		},
		{
			desc: "invalid variable name",
			scripts: map[string]*HookScript{
				"a": {Script: "echo", Vars: map[string]string{"foo-bar": "a"}},
			},
			expected: "hook script 'a': invalid variable name 'foo-bar'",
		},
		{
			desc: "variable names with the same environment variable name",
			scripts: map[string]*HookScript{
				"a": {Script: "echo", Vars: map[string]string{"foo": "a", "FOO": "b"}},
			},
			expected: "hook script 'a': the variables 'FOO' and 'foo' have the same environment variable name",
		},
		{
			desc:       "hook script variables override the global variables",
			globalVars: map[string]string{"foo": "a"},
			scripts: map[string]*HookScript{
				"a": {Script: "echo", Vars: map[string]string{"foo": "b"}},
			},
		},
		{
			desc:       "invalid global variable name",
			globalVars: map[string]string{"foo-bar": "a"},
			scripts: map[string]*HookScript{
				"a": {Script: "echo"},
			},
			expected: "hook variables: invalid variable name 'foo-bar'",
		},
		{
			desc:       "global and hook script variable names with the same environment variable name",
			globalVars: map[string]string{"Foo": "a"},
			scripts: map[string]*HookScript{
				"a": {Script: "echo", Vars: map[string]string{"foo": "b"}},
			},
			expected: "hook script 'a': the variables 'Foo' and 'foo' have the same environment variable name",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := validateHookScripts(&Configuration{HookScripts: test.scripts, HookVars: test.globalVars})
			if test.expected == "" {
				require.NoError(t, err)

				return
			}

			require.EqualError(t, err, test.expected)
		})
	}
}

func Test_validateCertificateHooks(t *testing.T) {
	scripts := map[string]*HookScript{
		"a": {Script: "echo"},
		"d": {Script: "echo", Deferred: true},
		"v": {Script: "echo", Vars: map[string]string{"foo": "a", "bar": "b"}},
	}

	globalVars := map[string]string{"baz": "g"}

	testCases := []struct {
		desc     string
		hooks    *CertificateHooks
		expected string
	}{
		{
			desc: "no hooks",
		},
		{
			desc: "deferred hook script in deploy",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "a"}, {Name: "d"}},
			},
		},
		{
			desc: "deferred hook script in pre",
			hooks: &CertificateHooks{
				Pre: []*HookScriptRef{{Name: "d"}},
			},
			expected: "pre: hook script 'd' is deferred, which is only allowed in 'deploy'",
		},
		{
			desc: "deferred hook script in post",
			hooks: &CertificateHooks{
				Post: []*HookScriptRef{{Name: "a"}, {Name: "d"}},
			},
			expected: "post: hook script 'd' is deferred, which is only allowed in 'deploy'",
		},
		{
			desc: "valid",
			hooks: &CertificateHooks{
				Pre:    []*HookScriptRef{{Name: "a"}},
				Deploy: []*HookScriptRef{{Name: "a", Vars: map[string]string{"foo": "a"}}, {Name: "a", Vars: map[string]string{"foo": "b"}}},
				Post:   []*HookScriptRef{{Name: "a"}},
				Vars:   map[string]string{"foo": "c", "_Bar_2": "d"},
			},
		},
		{
			desc: "unknown hook script",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "b"}},
			},
			expected: "deploy: hook script 'b' not found",
		},
		{
			desc: "empty reference",
			hooks: &CertificateHooks{
				Post: []*HookScriptRef{nil},
			},
			expected: "post: a hook script name is required",
		},
		{
			desc: "invalid variable name",
			hooks: &CertificateHooks{
				Vars: map[string]string{"foo-bar": "a"},
			},
			expected: "invalid variable name 'foo-bar'",
		},
		{
			desc: "variable name starting with a digit",
			hooks: &CertificateHooks{
				Pre: []*HookScriptRef{{Name: "a", Vars: map[string]string{"1foo": "a"}}},
			},
			expected: "pre: hook script 'a': invalid variable name '1foo'",
		},
		{
			desc: "variable names with the same environment variable name",
			hooks: &CertificateHooks{
				Vars: map[string]string{"foo": "a", "FOO": "b"},
			},
			expected: "the variables 'FOO' and 'foo' have the same environment variable name",
		},
		{
			desc: "certificate and reference variable names with the same environment variable name",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "a", Vars: map[string]string{"Foo": "b"}}},
				Vars:   map[string]string{"foo": "a"},
			},
			expected: "deploy: hook script 'a': the variables 'Foo' and 'foo' have the same environment variable name",
		},
		{
			desc: "certificate and reference variables override the hook script variables",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "v", Vars: map[string]string{"bar": "d"}}},
				Vars:   map[string]string{"foo": "c"},
			},
		},
		{
			desc: "hook script and certificate variable names with the same environment variable name",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "v"}},
				Vars:   map[string]string{"Foo": "c"},
			},
			expected: "deploy: hook script 'v': the variables 'Foo' and 'foo' have the same environment variable name",
		},
		{
			desc: "certificate variables override the global variables",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "a"}},
				Vars:   map[string]string{"baz": "c"},
			},
		},
		{
			desc: "global and certificate variable names with the same environment variable name",
			hooks: &CertificateHooks{
				Deploy: []*HookScriptRef{{Name: "a"}},
				Vars:   map[string]string{"BAZ": "c"},
			},
			expected: "deploy: hook script 'a': the variables 'BAZ' and 'baz' have the same environment variable name",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := validateCertificateHooks(globalVars, scripts, test.hooks)
			if test.expected == "" {
				require.NoError(t, err)

				return
			}

			require.EqualError(t, err, test.expected)
		})
	}
}
