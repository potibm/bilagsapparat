package config

import (
	"strings"

	"github.com/spf13/viper"
)

const (
	DefaultPartyName      = "Bilagsapparat"
	DefaultNumberLocale   = "de-DE"
	DefaultCurrency       = "EUR"
	DefaultVATRate        = 19
	ReducedVATRate        = 7
	DefaultGroupsClaim    = "groups"
	DefaultAdminGroup     = "bilagsapparat_admin"
	DefaultAuthScope      = "openid profile email"
	GroupsScope           = "groups"
	DefaultSeedTemplate   = "demoparty-default"
	DefaultCheckTolerance = 2
)

// setInstanceDefaults registers the defaults of the instance sections (see docs/config.example.yaml).
// Lists (payment methods, VAT rates, checks, pots) are replaced as a whole when set in config.yaml.
func setInstanceDefaults() {
	viper.SetDefault("party.name", DefaultPartyName)
	viper.SetDefault("party.logo", "")

	viper.SetDefault("locale.ui_language", "en")
	viper.SetDefault("locale.export_language", "en")
	viper.SetDefault("locale.number_locale", DefaultNumberLocale)
	viper.SetDefault("locale.currency", DefaultCurrency)

	viper.SetDefault("tax.amount_basis", AmountBasisNet)
	viper.SetDefault("tax.vat_rates", []float64{0, ReducedVATRate, DefaultVATRate})
	viper.SetDefault("tax.default_vat_rate", DefaultVATRate)

	viper.SetDefault("payment_methods", []map[string]string{
		{"key": "bank_transfer", "label": "Bank transfer"},
		{"key": "debit_card", "label": "Debit card"},
		{"key": "paypal", "label": "PayPal"},
	})

	viper.SetDefault("modules.reimbursements", true)
	viper.SetDefault("modules.cash_register", true)
	viper.SetDefault("modules.sales_reconciliation", false)
	viper.SetDefault("modules.surplus_allocation", true)
	viper.SetDefault("modules.einvoice", true)

	viper.SetDefault("importers.presale", ImporterGenericCSV)
	viper.SetDefault("importers.card", ImporterGenericCSV)
	viper.SetDefault("importers.pos", ImporterNone)

	// The money taken in vs. what the POS sold, per payment kind (the POS totals are entered by hand on the
	// closing page; until then the checks show "no data").
	viper.SetDefault("checks", []map[string]any{
		{
			"key":               "cash_vs_pos",
			"left":              []string{"cash"},
			"right":             []string{"pos_cash"},
			"tolerance_percent": DefaultCheckTolerance,
		},
		{
			"key":               "card_vs_pos",
			"left":              []string{"card"},
			"right":             []string{"pos_card"},
			"tolerance_percent": DefaultCheckTolerance,
		},
	})

	viper.SetDefault("surplus_allocation.pots", []string{"prize_money"})

	viper.SetDefault("seed.template", DefaultSeedTemplate)

	// Known to viper (so AUTH_GROUPS_CLAIM / AUTH_ADMIN_GROUP work) without creating an auth section,
	// which would switch authentication on.
	_ = viper.BindEnv("auth.groups_claim")
	_ = viper.BindEnv("auth.admin_group")
	_ = viper.BindEnv("auth.scope")
}

// ApplyDerivedDefaults fills values that default to other configured values. Call it after unmarshalling
// and before Validate.
func (c *Config) ApplyDerivedDefaults() {
	if c.Format.Date.Locale == "" {
		c.Format.Date.Locale = c.Locale.NumberLocale
	}

	if c.Auth != nil {
		if c.Auth.GroupsClaim == "" {
			c.Auth.GroupsClaim = DefaultGroupsClaim
		}

		if c.Auth.AdminGroup == "" {
			c.Auth.AdminGroup = DefaultAdminGroup
		}

		if c.Auth.Scope == "" {
			c.Auth.Scope = DefaultAuthScope
		}

		// The admin role is read from the groups claim, but providers only put it into the
		// token when the "groups" scope is requested. Derive it so configuring admin_group
		// is enough; an explicit groups scope is left untouched.
		if c.Auth.AdminGroup != "" {
			c.Auth.Scope = ensureScope(c.Auth.Scope, GroupsScope)
		}
	}
}

// ensureScope appends want to a space-separated scope list unless it is already present.
func ensureScope(scope, want string) string {
	fields := strings.Fields(scope)

	for _, field := range fields {
		if field == want {
			return scope
		}
	}

	return strings.Join(append(fields, want), " ")
}
