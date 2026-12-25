package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testInstanceConfig mirrors docs/config.example.yaml with all modules enabled.
func testInstanceConfig() InstanceConfig {
	return InstanceConfig{
		Party: PartyConfig{Name: "Example Party", Logo: "/style/logo.svg"},
		Locale: LocaleConfig{
			UILanguage:     "en",
			ExportLanguage: "de",
			NumberLocale:   "de-DE",
			Currency:       "EUR",
		},
		Tax: TaxConfig{AmountBasis: AmountBasisNet, VATRates: []float64{0, 7, 19}, DefaultVATRate: 19},
		PaymentMethods: []PaymentMethodConfig{
			{Key: "bank_transfer", Label: "Bank transfer"},
			{Key: "debit_card", Label: "Debit card"},
			{Key: "paypal", Label: "PayPal"},
		},
		Modules: ModulesConfig{
			Reimbursements:      true,
			CashRegister:        true,
			SalesReconciliation: true,
			SurplusAllocation:   true,
			EInvoice:            true,
		},
		Importers: ImportersConfig{Presale: "deineticket", Card: "sumup", POS: "kasseapparat"},
		Checks: []CheckConfig{
			{
				Key:              "cash_register",
				Left:             []string{"cash_opening", "cash_handovers"},
				Right:            []string{"cash_count"},
				TolerancePercent: 2,
			},
			{
				Key:              "money_vs_sales",
				Left:             []string{"cash", "card", "presale"},
				Right:            []string{"sales_tickets", "sales_merch", "presale"},
				TolerancePercent: 2,
			},
		},
		SurplusAllocation: SurplusAllocationConfig{Pots: []string{"prize_money", "reserve"}},
		Seed:              SeedConfig{Template: "evoke"},
	}
}

func testConfig() *Config {
	return &Config{
		App: AppConfig{
			GinMode:     "debug",
			Environment: "development",
			LogLevel:    "info",
			LogFormat:   "text",
			DbFilename:  "test.db",
			FrontendURL: "http://localhost:3000",
			Port:        8080,
		},
		Sentry:         SentryConfig{Environment: "development", Version: "1.0.0"},
		Format:         FormatConfig{Date: DateFormatConfig{Locale: "de-DE"}},
		InstanceConfig: testInstanceConfig(),
	}
}

func TestInstanceConfig_Valid(t *testing.T) {
	assert.NoError(t, testConfig().Validate())
}

func TestInstanceConfig_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(c *Config)
		wantErr string
	}{
		{"missing party name", func(c *Config) { c.Party.Name = "" }, "Party.Name"},
		{"unknown ui language", func(c *Config) { c.Locale.UILanguage = "fr" }, "UILanguage"},
		{"invalid currency", func(c *Config) { c.Locale.Currency = "EURO" }, "Currency"},
		{"invalid number locale", func(c *Config) { c.Locale.NumberLocale = "german" }, "locale.number_locale"},
		{"invalid amount basis", func(c *Config) { c.Tax.AmountBasis = "both" }, "AmountBasis"},
		{"no vat rates", func(c *Config) { c.Tax.VATRates = nil }, "VATRates"},
		{"vat rate out of range", func(c *Config) { c.Tax.VATRates = []float64{0, 119} }, "VATRates"},
		{"duplicate vat rate", func(c *Config) { c.Tax.VATRates = []float64{0, 7, 7, 19} }, "more than once"},
		{"default vat rate not allowed", func(c *Config) { c.Tax.DefaultVATRate = 16 }, "default_vat_rate"},
		{
			"payment method key not snake_case",
			func(c *Config) { c.PaymentMethods[0].Key = "Bank-Transfer" },
			"snake_case",
		},
		{
			"duplicate payment method",
			func(c *Config) { c.PaymentMethods[1].Key = "bank_transfer" },
			"'bank_transfer' is used more than once",
		},
		{"payment method without label", func(c *Config) { c.PaymentMethods[0].Label = "" }, "Label"},
		{"unknown importer", func(c *Config) { c.Importers.Card = "stripe" }, "Card"},
		{
			"sales reconciliation without pos importer",
			func(c *Config) { c.Importers.POS = ImporterNone },
			"modules.sales_reconciliation",
		},
		{
			"unknown check term",
			func(c *Config) { c.Checks[0].Right = []string{"cash_counted"} },
			"unknown term 'cash_counted'",
		},
		{
			"check term of a disabled module",
			func(c *Config) { c.Modules.CashRegister = false },
			"needs modules.cash_register",
		},
		{"check without right side", func(c *Config) { c.Checks[0].Right = nil }, "Right"},
		{
			"surplus allocation without pots",
			func(c *Config) { c.SurplusAllocation.Pots = nil },
			"surplus_allocation.pots",
		},
		{"unknown seed template", func(c *Config) { c.Seed.Template = "assembly" }, "Template"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.modify(cfg)

			err := cfg.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestInstanceConfig_DisabledModulesRelaxRules(t *testing.T) {
	cfg := testConfig()
	cfg.Modules = ModulesConfig{}
	cfg.Importers.POS = ImporterNone
	cfg.Checks = []CheckConfig{{Key: "money", Left: []string{"cash", "card"}, Right: []string{"presale"}}}
	cfg.SurplusAllocation.Pots = nil
	cfg.PaymentMethods = nil

	assert.NoError(t, cfg.Validate())
}

func TestPercentToBasisPoints(t *testing.T) {
	assert.Equal(t, 0, PercentToBasisPoints(0))
	assert.Equal(t, 700, PercentToBasisPoints(7))
	assert.Equal(t, 1900, PercentToBasisPoints(19))
	assert.Equal(t, 550, PercentToBasisPoints(5.5))
	assert.Equal(t, []int{0, 700, 1900}, TaxConfig{VATRates: []float64{0, 7, 19}}.VATRatesBasisPoints())
}

func TestApplyDerivedDefaults(t *testing.T) {
	t.Run("date locale falls back to number locale", func(t *testing.T) {
		cfg := testConfig()
		cfg.Format.Date.Locale = ""
		cfg.ApplyDerivedDefaults()
		assert.Equal(t, "de-DE", cfg.Format.Date.Locale)
	})

	t.Run("explicit date locale wins", func(t *testing.T) {
		cfg := testConfig()
		cfg.Format.Date.Locale = "en-GB"
		cfg.ApplyDerivedDefaults()
		assert.Equal(t, "en-GB", cfg.Format.Date.Locale)
	})

	t.Run("auth group defaults", func(t *testing.T) {
		cfg := testConfig()
		cfg.Auth = &AuthConfig{Type: "oidc", Name: "Dex", AuthorityURL: "https://dex.test", ClientID: "c"}
		cfg.ApplyDerivedDefaults()
		assert.Equal(t, DefaultGroupsClaim, cfg.Auth.GroupsClaim)
		assert.Equal(t, DefaultAdminGroup, cfg.Auth.AdminGroup)
		assert.Equal(t, DefaultAuthScope+" "+GroupsScope, cfg.Auth.Scope)
	})

	t.Run("groups scope is derived from admin group", func(t *testing.T) {
		cfg := testConfig()
		cfg.Auth = &AuthConfig{
			Type: "oidc", Name: "Dex", AuthorityURL: "https://dex.test", ClientID: "c",
			Scope: "openid profile email",
		}
		cfg.ApplyDerivedDefaults()
		assert.Equal(t, "openid profile email groups", cfg.Auth.Scope)
	})

	t.Run("explicit groups scope is kept", func(t *testing.T) {
		cfg := testConfig()
		cfg.Auth = &AuthConfig{
			Type: "oidc", Name: "Dex", AuthorityURL: "https://dex.test", ClientID: "c",
			Scope: "openid groups profile",
		}
		cfg.ApplyDerivedDefaults()
		assert.Equal(t, "openid groups profile", cfg.Auth.Scope)
	})

	t.Run("no auth stays off", func(t *testing.T) {
		cfg := testConfig()
		cfg.ApplyDerivedDefaults()
		assert.Nil(t, cfg.Auth)
	})
}

func TestInitViper_InstanceDefaultsAreValid(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	InitViper()

	var cfg Config
	require.NoError(t, viper.Unmarshal(&cfg))

	cfg.ApplyDerivedDefaults()

	assert.Nil(t, cfg.Auth, "defaults must not switch authentication on")
	assert.Equal(t, DefaultPartyName, cfg.Party.Name)
	assert.Equal(t, "de-DE", cfg.Format.Date.Locale)
	assert.Len(t, cfg.PaymentMethods, 3)
	assert.Equal(t, "bank_transfer", cfg.PaymentMethods[0].Key)
	assert.Len(t, cfg.Checks, 2)
	assert.Equal(t, []string{"prize_money"}, cfg.SurplusAllocation.Pots)
	assert.NoError(t, cfg.InstanceConfig.Validate())
}

func TestAuthConfig_Admins(t *testing.T) {
	cfg := testConfig()
	cfg.Auth = &AuthConfig{
		Type:         "oidc",
		Name:         "Dex",
		AuthorityURL: "https://dex.test",
		ClientID:     "c",
		Admins:       []string{"admin@example.com"},
	}
	require.NoError(t, cfg.Validate())

	cfg.Auth.Admins = append(cfg.Auth.Admins, "")
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Admins")
}
