package root

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook/tmpl"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const deferredHooksConfiguration = `
storage: %[1]s

challenges:
  one:
    http: {}

accounts:
  acc:
    email: foo@example.com
    server: https://acme.example.com/dir

hooks:
  deploy:
    command: %[2]s %[3]s

hookVars:
  site: g

hookScripts:
  inline:
    script: echo inline >> %[4]s
  record:
    script: |
      echo "$0 {{ .Cert.Name }} {{ .Vars.label }} $LEGO_HOOK_CERT_DOMAINS $LEGO_HOOK_ACCOUNT_ID $LEGO_HOOK_ACCOUNT_SERVER {{ .Vars.site }}" >> %[4]s
    deferred: true
  fail:
    script: exit 1
    deferred: true

certificates:
  a:
    challenge: one
    domains:
      - a.example.com
    hooks:
      vars:
        label: x
      deploy:
        - inline
        - record
        - name: record
          vars:
            label: "y"
  b:
    challenge: one
    domains:
      - b.example.com
    hooks:
      deploy:
        - fail
        - name: record
          vars:
            label: z
  c:
    challenge: one
    domains:
      - c.example.com
    hooks:
      deploy:
        - name: record
          vars:
            label: w
`

const deferredHooksContent = `{"certificate":"a","stage":"deploy","index":2,"hookScript":"record"}
{"certificate":"a","stage":"deploy","index":1,"hookScript":"record"}
{"certificate":"a","stage":"deploy","index":1,"hookScript":"record"}
{"certificate":"a","stage":"deploy","index":0,"hookScript":"inline"}
{"certificate":"a","stage":"deploy","index":5,"hookScript":"record"}
{"certificate":"a","stage":"deploy","index":1,"hookScript":"inline"}
{"certificate":"a","stage":"post","index":1,"hookScript":"record"}
{"certificate":"x","stage":"deploy","index":0,"hookScript":"record"}
{"certificate":"b","stage":"deploy","index":0,"hookScript":"fail"}
{"certificate":"b","stage":"deploy","index":1,"hookScript":"record"}
{"certificate":"c","stage":"deploy","index":0,"hookScript":"record"}
`

func TestRunDeferredHooks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	dir := t.TempDir()

	storagePath := filepath.Join(dir, "storage")

	output := filepath.Join(dir, "output")

	globalHook := filepath.Join(dir, "global.sh")

	err := os.WriteFile(globalHook, []byte("#!/bin/sh\necho global >> \"$1\"\n"), 0o700)
	require.NoError(t, err)

	cfgPath := filepath.Join(dir, "lego.yml")

	err = os.WriteFile(cfgPath, fmt.Appendf(nil, deferredHooksConfiguration, storagePath, globalHook, output, tmpl.ShellQuote(output)), 0o600)
	require.NoError(t, err)

	cfg, err := configuration.ReadConfiguration(cfgPath)
	require.NoError(t, err)

	configuration.ApplyDefaults(cfg)

	err = configuration.Validate(cfg)
	require.NoError(t, err)

	// The stored resource is not used for the metadata.
	certsStorage := storage.NewCertificatesStorage(storagePath)

	err = os.MkdirAll(certsStorage.GetRootPath(), 0o700)
	require.NoError(t, err)

	err = os.WriteFile(certsStorage.GetFileName("a", storage.ExtResource), []byte(`{"id":"a","domains":["evil.example.com"]}`), 0o600)
	require.NoError(t, err)

	deferredHooksPath := filepath.Join(storagePath, "deferred-hooks.jsonl")

	err = os.WriteFile(deferredHooksPath, []byte(deferredHooksContent), 0o600)
	require.NoError(t, err)

	err = RunDeferredHooks(t.Context(), cfg, false)
	require.Error(t, err)

	expectedErrors := []string{
		`deferred hook (certificate "a", stage "deploy", index 0, hook script "inline"): the hook script is not deferred`,
		`deferred hook (certificate "a", stage "deploy", index 5, hook script "record"): hook script reference not found`,
		`deferred hook (certificate "a", stage "deploy", index 1, hook script "inline"): the hook script reference is 'record'`,
		`deferred hook (certificate "a", stage "post", index 1, hook script "record"): hook scripts cannot be deferred in this stage`,
		`deferred hook (certificate "x", stage "deploy", index 0, hook script "record"): certificate not found`,
		`certificate 'b': deploy hook: fail: `,
	}

	for _, expected := range expectedErrors {
		assert.ErrorContains(t, err, expected)
	}

	assert.Len(t, strings.Split(err.Error(), "\n"), len(expectedErrors))

	data, err := os.ReadFile(output)
	require.NoError(t, err)

	// The global hooks and the hook scripts that are not deferred are not run.
	expected := []string{
		"record a x a.example.com acc https://acme.example.com/dir g",
		"record a y a.example.com acc https://acme.example.com/dir g",
		"record c w c.example.com acc https://acme.example.com/dir g",
	}

	assert.Equal(t, expected, strings.Split(strings.TrimSuffix(string(data), "\n"), "\n"))

	assert.NoFileExists(t, deferredHooksPath)

	// The deferred hooks are only run once.
	err = RunDeferredHooks(t.Context(), cfg, false)
	require.NoError(t, err)
}
