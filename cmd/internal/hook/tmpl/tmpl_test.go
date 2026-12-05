package tmpl

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShellQuote(t *testing.T) {
	testCases := []struct {
		desc     string
		value    any
		expected string
	}{
		{
			desc:     "empty string",
			value:    "",
			expected: `''`,
		},
		{
			desc:     "simple string",
			value:    "foo",
			expected: `'foo'`,
		},
		{
			desc:     "single quotes",
			value:    "it's",
			expected: `'it'\''s'`,
		},
		{
			desc:     "number",
			value:    42,
			expected: `'42'`,
		},
		{
			desc:     "string list",
			value:    []string{"a b", "c"},
			expected: `'a b' 'c'`,
		},
		{
			desc:     "empty list",
			value:    []string{},
			expected: ``,
		},
		{
			desc:     "sprig list",
			value:    []any{"a", 1},
			expected: `'a' '1'`,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, ShellQuote(test.value))
		})
	}
}

func TestShellQuote_shell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	values := []string{
		"",
		"plain",
		"with space",
		"it's",
		"''",
		`"double"`,
		"$HOME",
		"`id`",
		"$(id)",
		`back\slash`,
		"new\nline",
		"glob*?[a]",
		"semi;colon && pipe | amp &",
	}

	out, err := exec.CommandContext(t.Context(), "/bin/sh", "-c", `printf '%s\0' `+ShellQuote(values)).Output()
	require.NoError(t, err)

	assert.Equal(t, values, strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"))
}

func TestParse(t *testing.T) {
	testCases := []struct {
		desc     string
		text     string
		data     any
		expected string
		errMsg   string
	}{
		{
			desc:     "variable",
			text:     "{{ .Vars.foo }}",
			data:     map[string]any{"Vars": map[string]string{"foo": "bar"}},
			expected: "bar",
		},
		{
			desc:   "missing variable",
			text:   "{{ .Vars.bar }}",
			data:   map[string]any{"Vars": map[string]string{"foo": "bar"}},
			errMsg: `template: test:1:8: executing "test" at <.Vars.bar>: map has no entry for key "bar"`,
		},
		{
			desc:     "sprig function",
			text:     `{{ .Vars.foo | default "baz" }}`,
			data:     map[string]any{"Vars": map[string]string{"foo": ""}},
			expected: "baz",
		},
		{
			desc:     "shq",
			text:     `echo {{ .Domains | shq }}`,
			data:     map[string]any{"Domains": []string{"example.com", "*.example.com"}},
			expected: `echo 'example.com' '*.example.com'`,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			tmpl, err := Parse("test", test.text)
			require.NoError(t, err)

			var b strings.Builder

			err = tmpl.Execute(&b, test.data)
			if test.errMsg != "" {
				require.EqualError(t, err, test.errMsg)

				return
			}

			require.NoError(t, err)

			assert.Equal(t, test.expected, b.String())
		})
	}
}

func TestParse_error(t *testing.T) {
	_, err := Parse("test", "{{ .Vars.foo ")
	require.Error(t, err)

	_, err = Parse("test", "{{ unknownFunction }}")
	require.Error(t, err)
}
