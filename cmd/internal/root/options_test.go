package root

import (
	"testing"
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/stretchr/testify/assert"
)

func TestRenewOverrides_apply(t *testing.T) {
	renew := &configuration.RenewConfiguration{
		ARI:      &configuration.ARIConfiguration{WaitToRenewDuration: time.Hour},
		Days:     30,
		ReuseKey: true,
	}

	overrides := RenewOverrides{
		Days:               new(10),
		ReuseKey:           new(false),
		DisableRandomSleep: new(true),
		ARIDisable:         new(true),
	}

	expected := &configuration.RenewConfiguration{
		ARI:                &configuration.ARIConfiguration{Disable: true, WaitToRenewDuration: time.Hour},
		Days:               10,
		ReuseKey:           false,
		DisableRandomSleep: true,
	}

	assert.Equal(t, expected, overrides.apply(renew))

	// The configuration is not modified.
	assert.Equal(t, &configuration.RenewConfiguration{
		ARI:      &configuration.ARIConfiguration{WaitToRenewDuration: time.Hour},
		Days:     30,
		ReuseKey: true,
	}, renew)
}

func TestRenewOverrides_apply_noOverrides(t *testing.T) {
	assert.Equal(t, &configuration.RenewConfiguration{ARI: &configuration.ARIConfiguration{}}, RenewOverrides{}.apply(nil))
}
