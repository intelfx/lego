package configuration

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/lego"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestGetServerConfig(t *testing.T) {
	testCases := []struct {
		desc     string
		cfg      *Configuration
		expected *Server
	}{
		{
			desc: "No server on account",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"acc01": {},
				},
			},
			expected: &Server{
				URL:                 lego.DirectoryURLLetsEncrypt,
				OverallRequestLimit: 18,
			},
		},
		{
			desc: "server shortcode on account",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"acc01": {
						Server: lego.CodeLetsEncryptStaging,
					},
				},
			},
			expected: &Server{
				URL:                 lego.DirectoryURLLetsEncryptStaging,
				OverallRequestLimit: 18,
			},
		},
		{
			desc: "server URL on account",
			cfg: &Configuration{
				Accounts: map[string]*Account{
					"acc01": {
						Server: "https://example.com/acme/directory",
					},
				},
			},
			expected: &Server{
				URL:                 "https://example.com/acme/directory",
				OverallRequestLimit: 18,
			},
		},
		{
			desc: "server configuration reference",
			cfg: &Configuration{
				Servers: map[string]*Server{
					"foo": {
						URL:                 "https://example.com/acme/directory",
						OverallRequestLimit: 6,
					},
				},
				Accounts: map[string]*Account{
					"acc01": {
						Server: "foo",
					},
				},
			},
			expected: &Server{
				URL:                 "https://example.com/acme/directory",
				OverallRequestLimit: 6,
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			srv := GetServerConfig(test.cfg, "acc01")

			assert.Equal(t, test.expected, srv)
		})
	}
}

func TestReadConfiguration_hooks(t *testing.T) {
	cfg, err := ReadConfiguration(filepath.FromSlash("./testdata/hooks.yml"))
	require.NoError(t, err)

	expectedScripts := map[string]*HookScript{
		"reload": {
			Argv:     []string{"systemctl", "reload", "{{ .Vars.unit }}"},
			Timeout:  30 * time.Second,
			Deferred: true,
			Vars:     map[string]string{"unit": "httpd"},
		},
		"push": {
			Script: "scp {{ .Cert.Path | shq }} {{ .Vars.host | shq }}:/etc/ssl/\n",
		},
	}

	assert.Equal(t, expectedScripts, cfg.HookScripts)

	assert.Equal(t, map[string]string{"user": "deploy"}, cfg.HookVars)

	expectedHooks := &CertificateHooks{
		Deploy: []*HookScriptRef{
			{Name: "reload"},
			{Name: "push", Vars: map[string]string{"host": "edge1.example.com"}},
			{Name: "push", Vars: map[string]string{"host": "edge2.example.com"}},
		},
		Vars: map[string]string{"unit": "nginx"},
	}

	assert.Equal(t, expectedHooks, cfg.Certificates["foo"].Hooks)

	ApplyDefaults(cfg)

	err = Validate(cfg)
	require.NoError(t, err)
}

func TestHookScriptRef_UnmarshalYAML_errors(t *testing.T) {
	testCases := []struct {
		desc     string
		data     string
		expected string
	}{
		{
			desc:     "unknown field",
			data:     "- name: foo\n  var: {}\n",
			expected: "line 2: field var not found in type configuration.HookScriptRef",
		},
		{
			desc:     "list",
			data:     "- [foo]\n",
			expected: "line 1: a hook script reference must be a name or an object",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			var refs []*HookScriptRef

			err := yaml.Unmarshal([]byte(test.data), &refs)
			require.EqualError(t, err, test.expected)
		})
	}
}

func TestHookScriptRef_MarshalYAML(t *testing.T) {
	refs := []*HookScriptRef{
		{Name: "foo"},
		{Name: "bar", Vars: map[string]string{"host": "example.com"}},
	}

	data, err := yaml.Marshal(refs)
	require.NoError(t, err)

	expected := `- foo
- name: bar
  vars:
    host: example.com
`

	assert.Equal(t, expected, string(data))

	var actual []*HookScriptRef

	err = yaml.Unmarshal(data, &actual)
	require.NoError(t, err)

	assert.Equal(t, refs, actual)
}
