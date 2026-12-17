package hook

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Manager(t *testing.T) {
	certificatesStorage := storage.NewCertificatesStorage(t.TempDir())

	testCases := []struct {
		desc           string
		options        []Option
		metadataPre    map[string]*regexp.Regexp
		metadataDeploy map[string]*regexp.Regexp
	}{
		{
			desc: "all hooks",
			options: []Option{
				WithPre("echo", []string{"Pre", "Hook"}, 1*time.Second),
				WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second),
				WithPost("echo", []string{"Post", "Hook"}, 1*time.Second),
			},
			metadataPre: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.com,example\.org`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC256"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("a"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("a"),
			},
			metadataDeploy: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.net`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC384"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_PATH":           regexp.MustCompile(`.+[/\\]certificates[/\\]b\.crt`),
				"LEGO_HOOK_CERT_KEY_PATH":       regexp.MustCompile(`.+[/\\]certificates[/\\]b\.key`),
			},
		},
		{
			desc: "pre-hook only",
			options: []Option{
				WithPre("echo", []string{"Pre", "Hook"}, 1*time.Second),
			},
			metadataPre: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.com,example\.org`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC256"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("a"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("a"),
			},
		},
		{
			desc: "deploy-hook only",
			options: []Option{
				WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second),
			},
			metadataDeploy: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.net`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC384"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_PATH":           regexp.MustCompile(`.+[/\\]certificates[/\\]b\.crt`),
				"LEGO_HOOK_CERT_KEY_PATH":       regexp.MustCompile(`.+[/\\]certificates[/\\]b\.key`),
			},
		},
		{
			desc: "post-hook only",
			options: []Option{
				WithPost("echo", []string{"Post", "Hook"}, 1*time.Second),
			},
		},
		{
			desc: "no hook",
		},
		{
			desc: "all hooks (metadata)",
			options: []Option{
				WithPre("echo", []string{"Pre", "Hook"}, 1*time.Second),
				WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second),
				WithPost("echo", []string{"Post", "Hook"}, 1*time.Second),
				WithAccountMetadata(&storage.Account{ID: "foo@example.com", Email: "bar@example.com"}),
			},
			metadataPre: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.com,example\.org`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC256"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("a"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("a"),
				"LEGO_HOOK_ACCOUNT_EMAIL":       regexp.MustCompile(`bar@example\.com`),
				"LEGO_HOOK_ACCOUNT_ID":          regexp.MustCompile(`foo@example\.co`),
				"LEGO_HOOK_ACCOUNT_SERVER":      regexp.MustCompile(`^$`),
			},
			metadataDeploy: map[string]*regexp.Regexp{
				"LEGO_HOOK_CERT_DOMAINS":        regexp.MustCompile(`example\.net`),
				"LEGO_HOOK_CERT_KEY_TYPE":       regexp.MustCompile("EC384"),
				"LEGO_HOOK_CERT_NAME":           regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_NAME_SANITIZED": regexp.MustCompile("b"),
				"LEGO_HOOK_CERT_PATH":           regexp.MustCompile(`.+[/\\]certificates[/\\]b\.crt`),
				"LEGO_HOOK_CERT_KEY_PATH":       regexp.MustCompile(`.+[/\\]certificates[/\\]b\.key`),
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			expectedMetadata := map[string]*regexp.Regexp{}

			manager := NewManager(certificatesStorage, test.options...)

			request := certificate.ObtainRequest{
				Domains: []string{"example.com", "example.org"},
				KeyType: certcrypto.EC256,
			}

			err := manager.PreForDomains(t.Context(), "a", request)
			require.NoError(t, err)

			t.Log("pre", manager.metadata.env())

			maps.Copy(expectedMetadata, test.metadataPre)

			assertMetadata(t, envMap(manager.metadata.env()), expectedMetadata)

			resource := &certificate.Resource{
				ID:      "b",
				Domains: []string{"example.net"},
				KeyType: certcrypto.EC384,
			}

			err = manager.Deploy(t.Context(), resource, &storage.SaveOptions{})
			require.NoError(t, err)

			t.Log("deploy", manager.metadata.env())

			maps.Copy(expectedMetadata, test.metadataDeploy)

			assertMetadata(t, envMap(manager.metadata.env()), expectedMetadata)

			err = manager.Post(t.Context())
			require.NoError(t, err)

			t.Log("post", manager.metadata.env())

			assertMetadata(t, envMap(manager.metadata.env()), expectedMetadata)
		})
	}
}

func assertMetadata(t *testing.T, metadata map[string]string, expected map[string]*regexp.Regexp) {
	t.Helper()

	require.NotNil(t, metadata)

	for k, exp := range expected {
		v, ok := metadata[k]
		require.True(t, ok, k)
		assert.Regexp(t, exp, v, k)
	}

	assert.Len(t, metadata, len(expected))
}

func envMap(env []string) map[string]string {
	m := make(map[string]string)

	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		m[k] = v
	}

	return m
}

func Test_Manager_errors(t *testing.T) {
	certificatesStorage := storage.NewCertificatesStorage(t.TempDir())

	testCases := []struct {
		desc          string
		options       []Option
		requirePre    require.ErrorAssertionFunc
		requireDeploy require.ErrorAssertionFunc
		requirePost   require.ErrorAssertionFunc
	}{
		{
			desc: "pre-hook error",
			options: []Option{
				WithPre("thisappdoesnotexistpre", nil, 1*time.Second),
				WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second),
				WithPost("echo", []string{"Post", "Hook"}, 1*time.Second),
			},
			requirePre:    requireHookError,
			requireDeploy: require.NoError,
			requirePost:   require.NoError,
		},
		{
			desc: "deploy-hook error",
			options: []Option{
				WithPre("echo", []string{"Pre", "Hook"}, 1*time.Second),
				WithDeploy("thiscommanddoesnotexistdeploy", nil, 1*time.Second),
				WithPost("echo", []string{"Post", "Hook"}, 1*time.Second),
			},
			requirePre:    require.NoError,
			requireDeploy: requireHookError,
			requirePost:   require.NoError,
		},
		{
			desc: "post-hook error",
			options: []Option{
				WithPre("echo", []string{"Pre", "Hook"}, 1*time.Second),
				WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second),
				WithPost("thiscommanddoesnotexistpost", nil, 1*time.Second),
			},
			requirePre:    require.NoError,
			requireDeploy: require.NoError,
			requirePost:   requireHookError,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			manager := NewManager(certificatesStorage, test.options...)

			request := certificate.ObtainRequest{
				Domains: []string{"example.com", "example.org"},
				KeyType: certcrypto.EC256,
			}

			err := manager.PreForDomains(t.Context(), "a", request)
			test.requirePre(t, err)

			err = manager.Deploy(t.Context(), &certificate.Resource{ID: "example.org"}, &storage.SaveOptions{})
			test.requireDeploy(t, err)

			err = manager.Post(t.Context())
			test.requirePost(t, err)
		})
	}
}

func Test_Manager_multipleActions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	certificatesStorage := storage.NewCertificatesStorage(t.TempDir())

	// A label of "!" is a failing action, any other label is recorded into the output file.
	testCases := []struct {
		desc          string
		pre           []string
		deploy        []string
		post          []string
		requirePre    require.ErrorAssertionFunc
		requireDeploy require.ErrorAssertionFunc
		requirePost   require.ErrorAssertionFunc
		expected      []string
	}{
		{
			desc:          "all succeed",
			pre:           []string{"pre1", "pre2"},
			deploy:        []string{"deploy1", "deploy2"},
			post:          []string{"post1", "post2"},
			requirePre:    require.NoError,
			requireDeploy: require.NoError,
			requirePost:   require.NoError,
			expected:      []string{"pre1", "pre2", "deploy1", "deploy2", "post1", "post2"},
		},
		{
			desc:          "pre-hooks stop at the first failure",
			pre:           []string{"pre1", "!", "pre2"},
			requirePre:    require.Error,
			requireDeploy: require.NoError,
			requirePost:   require.NoError,
			expected:      []string{"pre1"},
		},
		{
			desc:          "deploy-hooks stop at the first failure",
			deploy:        []string{"deploy1", "!", "deploy2"},
			requirePre:    require.NoError,
			requireDeploy: require.Error,
			requirePost:   require.NoError,
			expected:      []string{"deploy1"},
		},
		{
			desc:          "post-hooks are all run",
			post:          []string{"!", "post1", "!", "post2"},
			requirePre:    require.NoError,
			requireDeploy: require.NoError,
			requirePost:   require.Error,
			expected:      []string{"post1", "post2"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			output := filepath.Join(t.TempDir(), "output")

			manager := NewManager(certificatesStorage)
			manager.pre = recordingActions(output, test.pre)
			manager.deploy = recordingActions(output, test.deploy)
			manager.post = recordingActions(output, test.post)

			request := certificate.ObtainRequest{
				Domains: []string{"example.com"},
				KeyType: certcrypto.EC256,
			}

			err := manager.PreForDomains(t.Context(), "a", request)
			test.requirePre(t, err)

			err = manager.Deploy(t.Context(), &certificate.Resource{ID: "a"}, &storage.SaveOptions{})
			test.requireDeploy(t, err)

			err = manager.Post(t.Context())
			test.requirePost(t, err)

			data, err := os.ReadFile(output)
			require.NoError(t, err)

			assert.Equal(t, test.expected, strings.Fields(string(data)))
		})
	}
}

func recordingActions(output string, labels []string) []*Action {
	var actions []*Action

	for _, label := range labels {
		argv := []string{"sh", "-c", `echo "$1" >> "$0"`, output, label}
		if label == "!" {
			argv = []string{"false"}
		}

		actions = append(actions, &Action{Argv: argv, Timeout: 1 * time.Second})
	}

	return actions
}

func Test_Manager_deferredActions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	certificatesStorage := storage.NewCertificatesStorage(t.TempDir())

	// A label starting with "~" is a deferred action, a label of "~!" is a deferred action that fails.
	testCases := []struct {
		desc             string
		deploy           []string
		requireDeploy    require.ErrorAssertionFunc
		expected         []string
		expectedDeferred []string
	}{
		{
			desc:             "deferred actions are not run",
			deploy:           []string{"deploy1", "~a", "deploy2", "~b"},
			requireDeploy:    require.NoError,
			expected:         []string{"deploy1", "deploy2"},
			expectedDeferred: []string{"~a", "~b"},
		},
		{
			desc:          "deferred actions are not reached after a failure",
			deploy:        []string{"deploy1", "!", "~a"},
			requireDeploy: require.Error,
			expected:      []string{"deploy1"},
		},
		{
			desc:             "a deferral failure stops the actions",
			deploy:           []string{"~a", "~!", "deploy1"},
			requireDeploy:    require.Error,
			expected:         []string{},
			expectedDeferred: []string{"~a"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			output := filepath.Join(t.TempDir(), "output")

			var deferred []string

			var actions []*Action

			for _, label := range test.deploy {
				if !strings.HasPrefix(label, "~") {
					actions = append(actions, recordingActions(output, []string{label})...)

					continue
				}

				actions = append(actions, &Action{
					Name: label,
					// The command fails if run.
					Argv:    []string{"false"},
					Timeout: 1 * time.Second,
					Defer: func() error {
						if label == "~!" {
							return errors.New("deferral failure")
						}

						deferred = append(deferred, label)

						return nil
					},
				})
			}

			manager := NewManager(certificatesStorage, WithDeployActions(actions...))

			err := manager.Deploy(t.Context(), &certificate.Resource{ID: "a"}, &storage.SaveOptions{})
			test.requireDeploy(t, err)

			data, err := os.ReadFile(output)
			if !errors.Is(err, os.ErrNotExist) {
				require.NoError(t, err)
			}

			assert.Equal(t, test.expected, strings.Fields(string(data)))
			assert.Equal(t, test.expectedDeferred, deferred)
		})
	}
}

func Test_Manager_DeploySaved(t *testing.T) {
	testCases := []struct {
		desc    string
		issuer  bool
		options *storage.SaveOptions
	}{
		{
			desc:    "without issuer",
			options: &storage.SaveOptions{},
		},
		{
			desc:    "with issuer",
			issuer:  true,
			options: &storage.SaveOptions{},
		},
		{
			desc:    "PEM and PFX",
			options: &storage.SaveOptions{PEM: true, PFX: true},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			certificatesStorage := storage.NewCertificatesStorage(t.TempDir())

			// The resource passed to Deploy right after the certificate is saved.
			resource := &certificate.Resource{
				ID:      "a",
				Domains: []string{"example.com"},
				KeyType: certcrypto.EC256,
			}

			if test.issuer {
				resource.IssuerCertificate = []byte("issuer")

				err := os.MkdirAll(certificatesStorage.GetRootPath(), 0o700)
				require.NoError(t, err)

				err = os.WriteFile(certificatesStorage.GetFileName("a", storage.ExtIssuer), resource.IssuerCertificate, 0o600)
				require.NoError(t, err)
			}

			expected := NewManager(certificatesStorage, WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second))

			err := expected.Deploy(t.Context(), resource, test.options)
			require.NoError(t, err)

			manager := NewManager(certificatesStorage, WithDeploy("echo", []string{"Deploy", "Hook"}, 1*time.Second))

			err = manager.DeploySaved(t.Context(), "a", []string{"example.com"}, certcrypto.EC256, test.options)
			require.NoError(t, err)

			t.Log("deploy", manager.metadata.env())

			assert.Equal(t, expected.metadata.env(), manager.metadata.env())

			_, ok := envMap(manager.metadata.env())[EnvIssuerCertKeyPath]
			assert.Equal(t, test.issuer, ok)
		})
	}
}

func requireHookError(t require.TestingT, err error, msgAndArgs ...any) {
	require.ErrorAs(t, err, new(*Error), msgAndArgs...)
}
