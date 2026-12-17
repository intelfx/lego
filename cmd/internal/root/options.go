package root

import (
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
)

// Options are the command-line options of the configuration file mode.
// They are not stored in the configuration, so they are not saved in the configuration backup.
type Options struct {
	// CertificateIDs are the IDs of the certificates to process. If empty, all the certificates are processed.
	CertificateIDs []string

	// RenewForce renews the certificates even if they are not due for renewal.
	RenewForce bool

	// Renew overrides the renewal options of all the certificates.
	Renew RenewOverrides

	// DeployForce runs the deploy hooks of the certificates that are not due for renewal.
	DeployForce bool

	// KeepGoingHooks processes the other certificates after a hook failure of a certificate.
	KeepGoingHooks bool

	// KeepGoingObtain processes the other certificates after a failure to obtain or renew a certificate.
	KeepGoingObtain bool
}

// RenewOverrides are the renewal options of the certificates that are overridden by the command line.
// The nil fields are not overridden.
type RenewOverrides struct {
	Days                   *int
	ReuseKey               *bool
	DisableRandomSleep     *bool
	ARIDisable             *bool
	ARIWaitToRenewDuration *time.Duration
}

// apply returns a copy of the renewal options, with the overrides.
func (o RenewOverrides) apply(renew *configuration.RenewConfiguration) *configuration.RenewConfiguration {
	result := configuration.RenewConfiguration{}
	if renew != nil {
		result = *renew
	}

	ari := configuration.ARIConfiguration{}
	if result.ARI != nil {
		ari = *result.ARI
	}

	result.ARI = &ari

	override(&result.Days, o.Days)
	override(&result.ReuseKey, o.ReuseKey)
	override(&result.DisableRandomSleep, o.DisableRandomSleep)
	override(&result.ARI.Disable, o.ARIDisable)
	override(&result.ARI.WaitToRenewDuration, o.ARIWaitToRenewDuration)

	return &result
}

func override[T any](dst, value *T) {
	if value != nil {
		*dst = *value
	}
}
