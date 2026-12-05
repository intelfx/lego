package hook

import (
	"maps"
	"slices"
	"strings"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
)

const envPrefix = "LEGO_HOOK_"

// Metadata related to account.
const (
	EnvAccountID     = envPrefix + "ACCOUNT_ID"
	EnvAccountEmail  = envPrefix + "ACCOUNT_EMAIL"
	EnvAccountServer = envPrefix + "ACCOUNT_SERVER"
)

// Metadata related to certificate.
const (
	EnvCertName          = envPrefix + "CERT_NAME"
	EnvCertNameSanitized = envPrefix + "CERT_NAME_SANITIZED"
	EnvCertKeyType       = envPrefix + "CERT_KEY_TYPE"
	EnvCertDomains       = envPrefix + "CERT_DOMAINS"
	EnvCertPath          = envPrefix + "CERT_PATH"
	EnvCertKeyPath       = envPrefix + "CERT_KEY_PATH"
	EnvIssuerCertKeyPath = envPrefix + "ISSUER_CERT_PATH"
	EnvCertPEMPath       = envPrefix + "CERT_PEM_PATH"
	EnvCertPFXPath       = envPrefix + "CERT_PFX_PATH"
)

// EnvVarPrefix is the prefix of the environment variables containing the hook variables.
// The variable keys are converted to uppercase.
const EnvVarPrefix = envPrefix + "VAR_"

// Metadata contains the information passed to the hooks.
type Metadata struct {
	Account *AccountMetadata
	Cert    *CertificateMetadata
}

// AccountMetadata contains the information related to the account.
type AccountMetadata struct {
	ID     string
	Email  string
	Server string
}

// CertificateMetadata contains the information related to the certificate.
type CertificateMetadata struct {
	Name          string
	NameSanitized string
	KeyType       string
	Domains       []string

	// The paths are only known after the certificate is saved.
	Path       string
	KeyPath    string
	IssuerPath string
	PEMPath    string
	PFXPath    string
}

func (m *Metadata) clone() Metadata {
	var c Metadata

	if m.Account != nil {
		account := *m.Account
		c.Account = &account
	}

	if m.Cert != nil {
		cert := *m.Cert
		c.Cert = &cert
	}

	return c
}

func (m *Metadata) env() []string {
	var envs []string

	if m.Account != nil {
		envs = append(envs,
			EnvAccountID+"="+m.Account.ID,
			EnvAccountEmail+"="+m.Account.Email,
			EnvAccountServer+"="+m.Account.Server,
		)
	}

	if m.Cert == nil {
		return envs
	}

	if m.Cert.Name != "" {
		envs = append(envs,
			EnvCertName+"="+m.Cert.Name,
			EnvCertNameSanitized+"="+m.Cert.NameSanitized,
		)
	}

	envs = append(envs,
		EnvCertKeyType+"="+m.Cert.KeyType,
		EnvCertDomains+"="+strings.Join(m.Cert.Domains, ","),
	)

	paths := [][2]string{
		{EnvCertPath, m.Cert.Path},
		{EnvCertKeyPath, m.Cert.KeyPath},
		{EnvIssuerCertKeyPath, m.Cert.IssuerPath},
		{EnvCertPEMPath, m.Cert.PEMPath},
		{EnvCertPFXPath, m.Cert.PFXPath},
	}

	for _, kv := range paths {
		if kv[1] != "" {
			envs = append(envs, kv[0]+"="+kv[1])
		}
	}

	return envs
}

func varsToEnv(vars map[string]string) []string {
	var envs []string

	for _, k := range slices.Sorted(maps.Keys(vars)) {
		envs = append(envs, EnvVarPrefix+strings.ToUpper(k)+"="+vars[k])
	}

	return envs
}

func addAccountMetadata(meta *Metadata, account *storage.Account) {
	meta.Account = &AccountMetadata{
		ID:     account.GetID(),
		Email:  account.GetEmail(),
		Server: account.Server,
	}
}

func addCertificatePathsMetadata(meta *Metadata, certRes *certificate.Resource, certsStorage *storage.CertificatesStorage, options *storage.SaveOptions) {
	cert := meta.cert()

	cert.Path = certsStorage.GetFileName(certRes.ID, storage.ExtCert)
	cert.KeyPath = certsStorage.GetFileName(certRes.ID, storage.ExtKey)

	if certRes.IssuerCertificate != nil {
		cert.IssuerPath = certsStorage.GetFileName(certRes.ID, storage.ExtIssuer)
	}

	if options.PEM {
		cert.PEMPath = certsStorage.GetFileName(certRes.ID, storage.ExtPEM)
	}

	if options.PFX {
		cert.PFXPath = certsStorage.GetFileName(certRes.ID, storage.ExtPFX)
	}
}

func addCertificateMetadata(meta *Metadata, certID string, domains []string, keyType certcrypto.KeyType) {
	cert := meta.cert()

	if certID != "" {
		cert.Name = certID
		cert.NameSanitized = storage.SanitizedName(certID)
	}

	cert.KeyType = string(keyType)

	cert.Domains = domains
}

func (m *Metadata) cert() *CertificateMetadata {
	if m.Cert == nil {
		m.Cert = &CertificateMetadata{}
	}

	return m.Cert
}
