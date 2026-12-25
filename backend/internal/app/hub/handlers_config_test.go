package hub

import (
	"encoding/json"
	"testing"

	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/stretchr/testify/assert"
)

func TestMapToPublicConfig(t *testing.T) {
	internalCfg := &config.Config{
		App: config.AppConfig{
			Version:            "1.2.3",
			Environment:        "production",
			EnvironmentMessage: "Hello World",
			RedisURL:           "redis://:supersecret@localhost:6379/0",
		},
		Sentry: config.SentryConfig{
			DSN:         "https://secret@sentry.io/123",
			Environment: "prod",
			Version:     "v1",
		},
	}

	public := mapToPublicConfig(internalCfg)

	// Verification
	assert.Equal(t, "1.2.3", public.Version)
	assert.Equal(t, "production", public.Environment)
	assert.Equal(t, "Hello World", public.EnvironmentMessage)
	assert.Equal(t, "https://secret@sentry.io/123", public.Sentry.DSN)

	// Secrets must never leave the public config.
	payload, err := json.Marshal(public)
	assert.NoError(t, err)
	assert.NotContains(t, string(payload), "supersecret")
	assert.NotContains(t, string(payload), "redis_url")
}

func TestMapToPublicConfig_Instance(t *testing.T) {
	internalCfg := &config.Config{
		Auth: &config.AuthConfig{
			Type:         "oidc",
			Name:         "Dex",
			AuthorityURL: "https://dex.bilagsapparat.test/dex",
			ClientID:     "react-admin-client",
			GroupsClaim:  "groups",
			AdminGroup:   "secret_admins",
		},
		InstanceConfig: config.InstanceConfig{
			Party:  config.PartyConfig{Name: "Evoke"},
			Locale: config.LocaleConfig{UILanguage: "en", NumberLocale: "de-DE", Currency: "EUR"},
			Tax: config.TaxConfig{
				AmountBasis:    config.AmountBasisNet,
				VATRates:       []float64{0, 7, 19},
				DefaultVATRate: 19,
			},
			Modules:   config.ModulesConfig{Reimbursements: true},
			Importers: config.ImportersConfig{Presale: "deineticket"},
		},
	}

	public := mapToPublicConfig(internalCfg)

	assert.Equal(t, "Evoke", public.Party.Name)
	assert.Equal(t, "EUR", public.Locale.Currency)
	assert.Equal(t, []int{0, 700, 1900}, public.Tax.VATRatesBP)
	assert.Equal(t, 1900, public.Tax.DefaultVATRateBP)
	assert.True(t, public.Modules.Reimbursements)
	assert.NotNil(t, public.PaymentMethods, "payment_methods must be an array, not null")
	assert.Equal(t, "https://dex.bilagsapparat.test/dex", public.Auth.Authority)

	payload, err := json.Marshal(public)
	assert.NoError(t, err)
	assert.NotContains(t, string(payload), "secret_admins")
	assert.NotContains(t, string(payload), "groups_claim")
	assert.NotContains(t, string(payload), "importers")
}
