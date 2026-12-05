package hook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMetadata_env(t *testing.T) {
	testCases := []struct {
		desc     string
		metadata Metadata
		expected []string
	}{
		{
			desc: "empty",
		},
		{
			desc: "account only",
			metadata: Metadata{
				Account: &AccountMetadata{ID: "foo", Email: "foo@example.com"},
			},
			expected: []string{
				"LEGO_HOOK_ACCOUNT_ID=foo",
				"LEGO_HOOK_ACCOUNT_EMAIL=foo@example.com",
				"LEGO_HOOK_ACCOUNT_SERVER=",
			},
		},
		{
			desc: "certificate without name and paths",
			metadata: Metadata{
				Cert: &CertificateMetadata{
					KeyType: "EC256",
					Domains: []string{"example.com", "example.org"},
				},
			},
			expected: []string{
				"LEGO_HOOK_CERT_KEY_TYPE=EC256",
				"LEGO_HOOK_CERT_DOMAINS=example.com,example.org",
			},
		},
		{
			desc: "all",
			metadata: Metadata{
				Account: &AccountMetadata{ID: "foo", Email: "foo@example.com", Server: "https://example.net/dir"},
				Cert: &CertificateMetadata{
					Name:          "*.example.com",
					NameSanitized: "_.example.com",
					KeyType:       "EC256",
					Domains:       []string{"*.example.com"},
					Path:          "a.crt",
					KeyPath:       "a.key",
					IssuerPath:    "a.issuer.crt",
					PEMPath:       "a.pem",
					PFXPath:       "a.pfx",
				},
			},
			expected: []string{
				"LEGO_HOOK_ACCOUNT_ID=foo",
				"LEGO_HOOK_ACCOUNT_EMAIL=foo@example.com",
				"LEGO_HOOK_ACCOUNT_SERVER=https://example.net/dir",
				"LEGO_HOOK_CERT_NAME=*.example.com",
				"LEGO_HOOK_CERT_NAME_SANITIZED=_.example.com",
				"LEGO_HOOK_CERT_KEY_TYPE=EC256",
				"LEGO_HOOK_CERT_DOMAINS=*.example.com",
				"LEGO_HOOK_CERT_PATH=a.crt",
				"LEGO_HOOK_CERT_KEY_PATH=a.key",
				"LEGO_HOOK_ISSUER_CERT_PATH=a.issuer.crt",
				"LEGO_HOOK_CERT_PEM_PATH=a.pem",
				"LEGO_HOOK_CERT_PFX_PATH=a.pfx",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, test.metadata.env())
		})
	}
}

func TestMetadata_clone(t *testing.T) {
	metadata := Metadata{
		Account: &AccountMetadata{ID: "foo"},
		Cert:    &CertificateMetadata{Name: "a"},
	}

	clone := metadata.clone()

	clone.Account.ID = "bar"
	clone.Cert.Name = "b"

	assert.Equal(t, "foo", metadata.Account.ID)
	assert.Equal(t, "a", metadata.Cert.Name)
}
