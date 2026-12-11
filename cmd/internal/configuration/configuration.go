package configuration

import (
	"fmt"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
	"go.yaml.in/yaml/v3"
)

type Configuration struct {
	Storage      string                  `yaml:"storage,omitempty"`
	NetworkStack string                  `yaml:"networkStack,omitempty"`
	UserAgent    string                  `yaml:"userAgent,omitempty"`
	Servers      map[string]*Server      `yaml:"servers,omitempty"`
	Accounts     map[string]*Account     `yaml:"accounts,omitempty"`
	Challenges   map[string]*Challenge   `yaml:"challenges,omitempty"`
	Certificates map[string]*Certificate `yaml:"certificates,omitempty"`
	Hooks        *Hooks                  `yaml:"hooks,omitempty"`
	HookScripts  map[string]*HookScript  `yaml:"hookScripts,omitempty"`
	HookVars     map[string]string       `yaml:"hookVars,omitempty"`
	Log          *Log                    `yaml:"log,omitempty"`
}

type Server struct {
	URL                 string `yaml:"url,omitempty"`
	TLSSkipVerify       bool   `yaml:"tlsSkipVerify,omitempty"`
	OverallRequestLimit int    `yaml:"overallRequestLimit,omitempty"`
	HTTPTimeout         int    `yaml:"httpTimeout,omitempty"`
	CertTimeout         int    `yaml:"certTimeout,omitempty"`
}

type Account struct {
	ID string `yaml:"-"`

	Server                 string                  `yaml:"server,omitempty"`
	Email                  string                  `yaml:"email,omitempty"`
	KeyType                certcrypto.KeyType      `yaml:"keyType,omitempty"`
	AcceptsTermsOfService  bool                    `yaml:"acceptsTermsOfService,omitempty"`
	ExternalAccountBinding *ExternalAccountBinding `yaml:"eab,omitempty"`
}

type ExternalAccountBinding struct {
	KID     string `yaml:"kid,omitempty"`
	HmacKey string `yaml:"hmacKey,omitempty"`
}

type Challenge struct {
	ID string `yaml:"-"`

	HTTP       *HTTPChallenge       `yaml:"http,omitempty"`
	TLS        *TLSChallenge        `yaml:"tls,omitempty"`
	DNS        *DNSChallenge        `yaml:"dns,omitempty"`
	DNSPersist *DNSPersistChallenge `yaml:"dnsPersist,omitempty"`
}

type HTTPChallenge struct {
	Address        string        `yaml:"address,omitempty"`
	Delay          time.Duration `yaml:"delay,omitempty"`
	ProxyHeader    string        `yaml:"proxyHeader,omitempty"`
	Webroot        string        `yaml:"webroot,omitempty"`
	MemcachedHosts []string      `yaml:"memcachedHosts,omitempty"`
	S3Bucket       string        `yaml:"s3Bucket,omitempty"`
	Stateless      bool          `yaml:"stateless,omitempty"`
}

type TLSChallenge struct {
	Address string        `yaml:"address,omitempty"`
	Delay   time.Duration `yaml:"delay,omitempty"`
}

type DNSChallenge struct {
	Provider    string       `yaml:"provider,omitempty"`
	Propagation *Propagation `yaml:"propagation,omitempty"`
	DNSTimeout  int          `yaml:"dnsTimeout,omitempty"`
	Resolvers   []string     `yaml:"resolvers,omitempty"`
	EnvFile     string       `yaml:"envFile,omitempty"`
}

type DNSPersistChallenge struct {
	IssuerDomainName string       `yaml:"issuerDomainName,omitempty"`
	PersistUntil     time.Time    `yaml:"persistUntil,omitempty"`
	Propagation      *Propagation `yaml:"propagation,omitempty"`
	DNSTimeout       int          `yaml:"dnsTimeout,omitempty"`
	Resolvers        []string     `yaml:"resolvers,omitempty"`
}

type Propagation struct {
	DisableAuthoritativeNameservers bool          `yaml:"disableAuthoritativeNameservers,omitempty"`
	DisableRecursiveNameservers     bool          `yaml:"disableRecursiveNameservers,omitempty"`
	Wait                            time.Duration `yaml:"wait,omitempty"`
}

type Certificate struct {
	ID string `yaml:"-"`

	Domains []string `yaml:"domains,omitempty"`
	CSR     string   `yaml:"csr,omitempty"`

	KeyType certcrypto.KeyType `yaml:"keyType,omitempty"`

	PrivateKey string `yaml:"privateKey,omitempty"`

	Challenge string `yaml:"challenge,omitempty"`
	Account   string `yaml:"account,omitempty"`

	EnableCommonName bool `yaml:"enableCommonName,omitempty"`

	PreferredChain string `yaml:"preferredChain,omitempty"`
	Profile        string `yaml:"profile,omitempty"`

	NotBefore  time.Time `yaml:"notBefore,omitempty"`
	NotAfter   time.Time `yaml:"notAfter,omitempty"`
	NoBundle   bool      `yaml:"noBundle,omitempty"`
	MustStaple bool      `yaml:"mustStaple,omitempty"`

	AlwaysDeactivateAuthorizations bool `yaml:"alwaysDeactivateAuthorizations,omitempty"`

	Renew *RenewConfiguration `yaml:"renew,omitempty"`

	PFX *PFX `yaml:"pfx,omitempty"`

	Hooks *CertificateHooks `yaml:"hooks,omitempty"`
}

type RenewConfiguration struct {
	ARI *ARIConfiguration `yaml:"ari,omitempty"`

	Days int `yaml:"days,omitempty"`

	ReuseKey bool `yaml:"reuseKey,omitempty"`

	DisableRandomSleep bool `yaml:"disableRandomSleep,omitempty"`
}

// ARIConfiguration is the configuration for the Automatic Renewal Integration.
// NOTE(ldez): in the future, it may be also defined by server.
type ARIConfiguration struct {
	Disable             bool          `yaml:"disable,omitempty"`
	WaitToRenewDuration time.Duration `yaml:"waitToRenewDuration,omitempty"`
}

type PFX struct {
	Password string `yaml:"password,omitempty"`
	Format   string `yaml:"format,omitempty"`
}

type Hooks struct {
	Pre    *Hook `yaml:"pre,omitempty"`
	Deploy *Hook `yaml:"deploy,omitempty"`
	Post   *Hook `yaml:"post,omitempty"`
}

type Hook struct {
	Cmd     string        `yaml:"command,omitempty"`
	Timeout time.Duration `yaml:"timeout,omitempty"`
}

// HookScript is a hook action referenced by the certificates.
// Argv and Script are mutually exclusive, and both are templates.
type HookScript struct {
	ID string `yaml:"-"`

	Argv    []string      `yaml:"argv,omitempty"`
	Script  string        `yaml:"script,omitempty"`
	Timeout time.Duration `yaml:"timeout,omitempty"`

	// Deferred hook scripts are recorded instead of being run, and are run by the "hooks run" command.
	Deferred bool `yaml:"deferred,omitempty"`

	// Vars are the default variables of the hook script, overriding the global hook variables,
	// and overridden by the variables of the certificate.
	Vars map[string]string `yaml:"vars,omitempty"`
}

// CertificateHooks are the hook scripts run for a certificate, in addition to the global hooks.
type CertificateHooks struct {
	Pre    []*HookScriptRef `yaml:"pre,omitempty"`
	Deploy []*HookScriptRef `yaml:"deploy,omitempty"`
	Post   []*HookScriptRef `yaml:"post,omitempty"`

	// Vars are passed to all the hooks of the certificate.
	Vars map[string]string `yaml:"vars,omitempty"`
}

// HookScriptRef is a reference to a hook script.
// In YAML, it is either the name of the hook script, or an object.
type HookScriptRef struct {
	Name string `yaml:"name"`

	// Vars override the variables of the certificate.
	Vars map[string]string `yaml:"vars,omitempty"`
}

// hookScriptRef is used to decode and encode HookScriptRef as an object.
type hookScriptRef HookScriptRef

func (r *HookScriptRef) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		r.Name = value.Value

		return nil

	case yaml.MappingNode:
		// The unknown fields are checked manually because Node.Decode does not inherit the decoder options.
		for i := 0; i < len(value.Content); i += 2 {
			key := value.Content[i]
			if key.Value != "name" && key.Value != "vars" {
				return fmt.Errorf("line %d: field %s not found in type %T", key.Line, key.Value, *r)
			}
		}

		return value.Decode((*hookScriptRef)(r))

	default:
		return fmt.Errorf("line %d: a hook script reference must be a name or an object", value.Line)
	}
}

func (r *HookScriptRef) MarshalYAML() (any, error) {
	if len(r.Vars) == 0 {
		return r.Name, nil
	}

	return (*hookScriptRef)(r), nil
}

type Log struct {
	Level  string `yaml:"level,omitempty"`
	Format string `yaml:"format,omitempty"`
}
