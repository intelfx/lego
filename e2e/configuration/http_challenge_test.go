package configuration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-acme/lego/v5/e2e/loader"
	"github.com/stretchr/testify/require"
)

func TestChallengeHTTP_Run_simple(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_update(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// Add a new SAN, a new certificate should be issued without the renewal constraints.
	err = load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-update.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_profile_changed(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// Changing the profile, a new certificate should be issued without the renewal constraints.
	err = load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-renew_profile.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_file_server(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-server.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_hooks(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-hooks.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	expected := `record pre example.localhost foo
record deploy example.localhost foo
record post example.localhost foo
`

	require.Equal(t, expected, string(data))
}

func TestChallengeHTTP_Run_certNames(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	cfgPath := filepath.Join("fixtures", "lego_http-cert-names.yml")

	err := load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
		"--cert-name", "lego.localhost",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	require.Equal(t, "record lego.localhost\n", string(data))

	err = load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
		"--cert-name", "unknown.localhost",
	)
	require.Error(t, err)
}

func TestChallengeHTTP_Run_renewForce(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	cfgPath := filepath.Join("fixtures", "lego_http-hooks.yml")

	err := load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	err = load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
		"--renew-force",
		"--no-random-sleep",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	expected := `record pre example.localhost foo
record deploy example.localhost foo
record post example.localhost foo
record pre example.localhost foo
record deploy example.localhost foo
record post example.localhost foo
`

	require.Equal(t, expected, string(data))

	// The command-line options are not saved in the configuration backup.
	data, err = os.ReadFile(filepath.Join(".lego", ".lego.bck.yaml"))
	require.NoError(t, err)

	require.NotContains(t, string(data), "disableRandomSleep")
}

func TestChallengeHTTP_Run_deployForce(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	cfgPath := filepath.Join("fixtures", "lego_http-hooks.yml")

	err := load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// The certificate is not due for renewal, so no hook is run.
	err = load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	err = load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
		"--deploy-force",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	expected := `record pre example.localhost foo
record deploy example.localhost foo
record post example.localhost foo
record deploy example.localhost foo
`

	require.Equal(t, expected, string(data))
}

func TestChallengeHTTP_Run_keepGoingHooks(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-keep-going-hooks.yml"),
		"--log.level", "debug",
		"--keep-going-hooks",
	)
	require.Error(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	// The deploy hooks of the other certificate are run, but not the ones after the failure.
	require.Equal(t, "record lego.localhost\n", string(data))
}

func TestChallengeHTTP_Run_keepGoingObtain(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-keep-going-obtain.yml"),
		"--log.level", "debug",
		"--keep-going-obtain",
	)
	require.Error(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	// The other certificate is obtained.
	require.Equal(t, "record lego.localhost\n", string(data))
}

func TestChallengeHTTP_Run_deferredHooks(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	cfgPath := filepath.Join("fixtures", "lego_http-deferred-hooks.yml")

	err := load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	require.Equal(t, "record example.localhost foo\n", string(data))

	require.FileExists(t, filepath.Join(".lego", "deferred-hooks.jsonl"))

	err = load.RunLego(t.Context(),
		"hooks", "run",
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	data, err = os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	expected := `record example.localhost foo
record-deferred example.localhost foo
`

	require.Equal(t, expected, string(data))

	require.NoFileExists(t, filepath.Join(".lego", "deferred-hooks.jsonl"))
}

func TestChallengeHTTP_Run_deferredHooks_keep(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	cfgPath := filepath.Join("fixtures", "lego_http-deferred-hooks.yml")

	err := load.RunLego(t.Context(),
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	err = load.RunLego(t.Context(),
		"hooks", "run",
		"--config", cfgPath,
		"--log.level", "debug",
		"--keep",
	)
	require.NoError(t, err)

	require.FileExists(t, filepath.Join(".lego", "deferred-hooks.jsonl"))

	err = load.RunLego(t.Context(),
		"hooks", "run",
		"--config", cfgPath,
		"--log.level", "debug",
	)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(".lego", "hooks.log"))
	require.NoError(t, err)

	expected := `record example.localhost foo
record-deferred example.localhost foo
record-deferred example.localhost foo
`

	require.Equal(t, expected, string(data))

	require.NoFileExists(t, filepath.Join(".lego", "deferred-hooks.jsonl"))
}
