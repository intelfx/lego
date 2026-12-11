package hook

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/cmd/internal/hook/tmpl"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAction_command(t *testing.T) {
	data := &templateData{
		Account: AccountMetadata{Email: "foo@example.com"},
		Cert: CertificateMetadata{
			Name:    "a",
			Domains: []string{"example.com", "*.example.com"},
			Path:    "/certs/a b.crt",
		},
		Vars: map[string]string{"host": "server's"},
	}

	testCases := []struct {
		desc     string
		action   *Action
		expected []string
		errMsg   string
	}{
		{
			desc: "argv not templated",
			action: &Action{
				Argv: []string{"echo", "{{ .Vars.host }}"},
			},
			expected: []string{"echo", "{{ .Vars.host }}"},
		},
		{
			desc: "argv templated",
			action: &Action{
				Argv:      []string{"deploy", "--cert={{ .Cert.Path }}", "--host={{ .Vars.host }}", `{{ join "," .Cert.Domains }}`},
				Templated: true,
			},
			expected: []string{"deploy", "--cert=/certs/a b.crt", "--host=server's", "example.com,*.example.com"},
		},
		{
			desc: "script templated",
			action: &Action{
				Name:      "push",
				Script:    "scp {{ .Cert.Path | shq }} {{ .Vars.host | shq }}:",
				Templated: true,
			},
			expected: []string{"/bin/sh", "-c", `scp '/certs/a b.crt' 'server'\''s':`, "push"},
		},
		{
			desc: "script not templated",
			action: &Action{
				Name:   "push",
				Script: "echo {{ .Vars.host }}",
			},
			expected: []string{"/bin/sh", "-c", "echo {{ .Vars.host }}", "push"},
		},
		{
			desc: "missing variable",
			action: &Action{
				Name:      "push",
				Argv:      []string{"echo", "{{ .Vars.port }}"},
				Templated: true,
			},
			errMsg: `render template: template: push:1:8: executing "push" at <.Vars.port>: map has no entry for key "port"`,
		},
		{
			desc: "invalid template",
			action: &Action{
				Name:      "push",
				Script:    "echo {{ .Vars.host",
				Templated: true,
			},
			errMsg: `parse template: template: push:1: unclosed action`,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			argv, err := test.action.command(data)
			if test.errMsg != "" {
				require.EqualError(t, err, test.errMsg)

				return
			}

			require.NoError(t, err)

			assert.Equal(t, test.expected, argv)
		})
	}
}

func Test_Manager_vars(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	outputPath := filepath.Join(t.TempDir(), "output")
	output := tmpl.ShellQuote(outputPath)

	manager := NewManager(storage.NewCertificatesStorage(t.TempDir()),
		WithVars(map[string]string{"host": "a", "unit": "nginx"}),
		WithDeployActions(
			// Not templated: the variables are only available as environment variables.
			&Action{
				Argv:    []string{"/bin/sh", "-c", `printf '%s\n' "$1" "$LEGO_HOOK_VAR_UNIT" "$0" >> ` + output, "untemplated", "{{ .Vars.host }}"},
				Timeout: time.Second,
			},
			&Action{
				Name:      "first",
				Script:    `printf '%s\n' "$LEGO_HOOK_VAR_HOST" {{ .Vars.host | shq }} {{ .Cert.Name | shq }} "$0" >> ` + output,
				Templated: true,
				Timeout:   time.Second,
			},
			&Action{
				Name:      "second",
				Script:    `printf '%s\n' "$LEGO_HOOK_VAR_HOST" {{ .Vars.host | shq }} "$LEGO_HOOK_VAR_UNIT" "$0" >> ` + output,
				Templated: true,
				Vars:      map[string]string{"host": "b"},
				Timeout:   time.Second,
			},
			&Action{
				Name:        "third",
				Script:      `printf '%s\n' "$LEGO_HOOK_VAR_HOST" {{ .Vars.port | shq }} "$LEGO_HOOK_VAR_PORT" "$LEGO_HOOK_VAR_UNIT" "$0" >> ` + output,
				Templated:   true,
				DefaultVars: map[string]string{"host": "c", "port": "22", "unit": "sshd"},
				Vars:        map[string]string{"unit": "apache"},
				Timeout:     time.Second,
			},
			// The default variables are only passed to their action.
			&Action{
				Name:    "fourth",
				Script:  `printf '%s\n' "${LEGO_HOOK_VAR_PORT-unset}" "$0" >> ` + output,
				Timeout: time.Second,
			},
		),
	)

	resource := &certificate.Resource{
		ID:      "example.com",
		Domains: []string{"example.com"},
		KeyType: certcrypto.EC256,
	}

	err := manager.Deploy(t.Context(), resource, &storage.SaveOptions{})
	require.NoError(t, err)

	data, err := os.ReadFile(outputPath)
	require.NoError(t, err)

	expected := []string{
		"{{ .Vars.host }}",
		"nginx",
		"untemplated",
		"a",
		"a",
		"example.com",
		"first",
		"b",
		"b",
		"nginx",
		"second",
		"a",
		"22",
		"22",
		"apache",
		"third",
		"unset",
		"fourth",
	}

	assert.Equal(t, expected, strings.Split(strings.TrimSpace(string(data)), "\n"))
}

func Test_Manager_actionError(t *testing.T) {
	manager := NewManager(storage.NewCertificatesStorage(t.TempDir()),
		WithPostActions(&Action{
			Name:      "broken",
			Argv:      []string{"echo", "{{ .Vars.missing }}"},
			Templated: true,
			Timeout:   time.Second,
		}),
	)

	err := manager.Post(t.Context())
	require.ErrorContains(t, err, "post hook: broken: render template: ")
}
