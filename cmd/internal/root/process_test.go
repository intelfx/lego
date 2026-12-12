package root

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook"
	"github.com/go-acme/lego/v5/cmd/internal/hook/tmpl"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcess_unknownCertificate(t *testing.T) {
	cfg := &configuration.Configuration{
		Storage: t.TempDir(),
		Certificates: map[string]*configuration.Certificate{
			"a": {ID: "a"},
		},
	}

	err := Process(t.Context(), cfg, Options{CertificateIDs: []string{"a", "b"}})
	require.EqualError(t, err, `certificate "b" not found in the configuration`)
}

func Test_withCertificateHooks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	dir := t.TempDir()

	output := filepath.Join(dir, "output")

	globalHook := filepath.Join(dir, "global.sh")

	err := os.WriteFile(globalHook, []byte("#!/bin/sh\necho \"global $LEGO_HOOK_VAR_UNIT ${LEGO_HOOK_VAR_USER-unset}\" >> \"$1\"\n"), 0o700)
	require.NoError(t, err)

	scripts := map[string]*configuration.HookScript{
		"argv": {
			ID:      "argv",
			Argv:    []string{"/bin/sh", "-c", `echo "argv $1" >> "$0"`, output, "{{ .Vars.host }}"},
			Timeout: time.Second,
		},
		"script": {
			ID:      "script",
			Script:  `echo "script {{ .Vars.host }} $LEGO_HOOK_VAR_UNIT {{ .Cert.Name }} {{ .Vars.port }} {{ .Vars.user }}" >> ` + tmpl.ShellQuote(output),
			Vars:    map[string]string{"unit": "httpd", "port": "22"},
			Timeout: time.Second,
		},
	}

	// The global variables are only passed to the hook scripts.
	cfg := &configuration.Configuration{
		HookScripts: scripts,
		HookVars:    map[string]string{"port": "21", "user": "deploy"},
	}

	hooks := &configuration.CertificateHooks{
		Deploy: []*configuration.HookScriptRef{
			{Name: "argv"},
			{Name: "script", Vars: map[string]string{"host": "b"}},
		},
		Vars: map[string]string{"host": "a", "unit": "nginx"},
	}

	hm := hook.NewManager(storage.NewCertificatesStorage(dir),
		withHooks(&configuration.Hooks{
			Deploy: &configuration.Hook{Cmd: &configuration.Command{Run: globalHook, Arguments: []string{output}}, Timeout: time.Second},
		}),
	)

	err = hm.Clone(withCertificateHooks(cfg, &configuration.Certificate{ID: "foo", Hooks: hooks}, storage.NewDeferredHooksStorage(dir))).Deploy(t.Context(), &certificate.Resource{ID: "foo"}, &storage.SaveOptions{})
	require.NoError(t, err)

	// The certificate hooks are not added to the original manager.
	err = hm.Deploy(t.Context(), &certificate.Resource{ID: "bar"}, &storage.SaveOptions{})
	require.NoError(t, err)

	data, err := os.ReadFile(output)
	require.NoError(t, err)

	expected := []string{
		"global nginx unset",
		"argv a",
		"script b nginx foo 22 deploy",
		"global  unset",
	}

	assert.Equal(t, expected, strings.Split(strings.TrimSuffix(string(data), "\n"), "\n"))
}

func Test_withCertificateHooks_deferred(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	dir := t.TempDir()

	output := filepath.Join(dir, "output")

	scripts := map[string]*configuration.HookScript{
		"inline": {
			ID:      "inline",
			Script:  `echo "inline {{ .Vars.label }}" >> ` + tmpl.ShellQuote(output),
			Timeout: time.Second,
		},
		"deferred": {
			ID:       "deferred",
			Script:   `echo "deferred" >> ` + tmpl.ShellQuote(output),
			Timeout:  time.Second,
			Deferred: true,
		},
	}

	cert := &configuration.Certificate{
		ID: "foo",
		Hooks: &configuration.CertificateHooks{
			Deploy: []*configuration.HookScriptRef{
				{Name: "deferred"},
				{Name: "inline", Vars: map[string]string{"label": "a"}},
				{Name: "deferred", Vars: map[string]string{"label": "b"}},
				{Name: "inline", Vars: map[string]string{"label": "c"}},
			},
		},
	}

	deferredHooks := storage.NewDeferredHooksStorage(dir)

	hm := hook.NewManager(storage.NewCertificatesStorage(dir))

	err := hm.Clone(withCertificateHooks(&configuration.Configuration{HookScripts: scripts}, cert, deferredHooks)).Deploy(t.Context(), &certificate.Resource{ID: "foo"}, &storage.SaveOptions{})
	require.NoError(t, err)

	data, err := os.ReadFile(output)
	require.NoError(t, err)

	assert.Equal(t, "inline a\ninline c\n", string(data))

	hooks, err := deferredHooks.Take()
	require.NoError(t, err)

	expected := []*storage.DeferredHook{
		{Certificate: "foo", Stage: "deploy", Index: 0, HookScript: "deferred"},
		{Certificate: "foo", Stage: "deploy", Index: 2, HookScript: "deferred"},
	}

	assert.Equal(t, expected, hooks)
}
