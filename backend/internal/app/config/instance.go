//nolint:lll // struct tags can get long and it's more readable to keep them in one line
package config

import "math"

// InstanceConfig holds everything that makes one Bilagsapparat instance specific to its party.
// It is embedded into Config with ",squash", so its sections live at the top level of config.yaml.
// See docs/configuration.md and docs/config.example.yaml.
type InstanceConfig struct {
	Party             PartyConfig             `json:"party"              mapstructure:"party"`
	Locale            LocaleConfig            `json:"locale"             mapstructure:"locale"`
	Tax               TaxConfig               `json:"tax"                mapstructure:"tax"`
	PaymentMethods    []PaymentMethodConfig   `json:"payment_methods"    mapstructure:"payment_methods"    validate:"dive"`
	Modules           ModulesConfig           `json:"modules"            mapstructure:"modules"`
	Importers         ImportersConfig         `json:"importers"          mapstructure:"importers"`
	Checks            []CheckConfig           `json:"checks"             mapstructure:"checks"             validate:"dive"`
	SurplusAllocation SurplusAllocationConfig `json:"surplus_allocation" mapstructure:"surplus_allocation"`
	Seed              SeedConfig              `json:"seed"               mapstructure:"seed"`
}

type PartyConfig struct {
	Name string `json:"name" mapstructure:"name" validate:"required"`
	Logo string `json:"logo" mapstructure:"logo"`
}

// LocaleConfig: NumberLocale is the locale for numbers and dates (e.g. de-DE); it is also the default
// for format.date.locale.
type LocaleConfig struct {
	UILanguage     string `json:"ui_language"     mapstructure:"ui_language"     validate:"required,oneof=en de"`
	ExportLanguage string `json:"export_language" mapstructure:"export_language" validate:"required,oneof=en de"`
	NumberLocale   string `json:"number_locale"   mapstructure:"number_locale"   validate:"required"`
	Currency       string `json:"currency"        mapstructure:"currency"        validate:"required,iso4217"`
}

const (
	AmountBasisNet   = "net"
	AmountBasisGross = "gross"
)

// TaxConfig: VATRates and DefaultVATRate are percentages as written in the config file (e.g. 7, 19, 5.5).
type TaxConfig struct {
	AmountBasis    string    `json:"amount_basis"     mapstructure:"amount_basis"     validate:"required,oneof=net gross"`
	VATRates       []float64 `json:"vat_rates"        mapstructure:"vat_rates"        validate:"required,min=1,dive,gte=0,lte=100"`
	DefaultVATRate float64   `json:"default_vat_rate" mapstructure:"default_vat_rate" validate:"gte=0,lte=100"`
}

type PaymentMethodConfig struct {
	Key   string `json:"key"   mapstructure:"key"   validate:"required"`
	Label string `json:"label" mapstructure:"label" validate:"required"`
}

type ModulesConfig struct {
	Reimbursements      bool `json:"reimbursements"       mapstructure:"reimbursements"`
	CashRegister        bool `json:"cash_register"        mapstructure:"cash_register"`
	SalesReconciliation bool `json:"sales_reconciliation" mapstructure:"sales_reconciliation"`
	SurplusAllocation   bool `json:"surplus_allocation"   mapstructure:"surplus_allocation"`
	EInvoice            bool `json:"einvoice"             mapstructure:"einvoice"`
}

const (
	ImporterNone       = "none"
	ImporterGenericCSV = "generic_csv"
)

// ImportersConfig selects the adapter per income source. The names are the planned adapters
// (docs/importers.md); unknown names are rejected at startup.
type ImportersConfig struct {
	Presale string `json:"presale" mapstructure:"presale" validate:"required,oneof=none generic_csv pretix deineticket"`
	Card    string `json:"card"    mapstructure:"card"    validate:"required,oneof=none generic_csv sumup zettle"`
	POS     string `json:"pos"     mapstructure:"pos"     validate:"required,oneof=none generic_csv kasseapparat"`
}

// CheckConfig is a reconciliation rule: Σ left vs. Σ right, with a tolerance in percent.
type CheckConfig struct {
	Key              string   `json:"key"               mapstructure:"key"               validate:"required"`
	Left             []string `json:"left"              mapstructure:"left"              validate:"required,min=1,dive,required"`
	Right            []string `json:"right"             mapstructure:"right"             validate:"required,min=1,dive,required"`
	TolerancePercent float64  `json:"tolerance_percent" mapstructure:"tolerance_percent" validate:"gte=0,lte=100"`
}

type SurplusAllocationConfig struct {
	Pots []string `json:"pots" mapstructure:"pots" validate:"dive,required"`
}

type SeedConfig struct {
	Template string `json:"template" mapstructure:"template" validate:"required,oneof=demoparty-default evoke"`
}

// checkTerms lists the terms checks may sum up, and the module each one needs (empty = always available).
var checkTerms = map[string]string{
	"cash":           "",
	"card":           "",
	"presale":        "",
	"sponsor":        "",
	"other":          "",
	"cash_opening":   "cash_register",
	"cash_handovers": "cash_register",
	"cash_count":     "cash_register",
	"pos_cash":       "",
	"pos_card":       "",
	"sales_tickets":  "sales_reconciliation",
	"sales_merch":    "sales_reconciliation",
	"sales_other":    "sales_reconciliation",
}

const basisPointsPerPercent = 100

// PercentToBasisPoints converts a configured percentage (e.g. 19 or 5.5) to basis points (1900, 550),
// the unit tax rates are stored and transferred in.
func PercentToBasisPoints(percent float64) int {
	return int(math.Round(percent * basisPointsPerPercent))
}

// VATRatesBasisPoints returns the allowed VAT rates in basis points.
func (t TaxConfig) VATRatesBasisPoints() []int {
	result := make([]int, 0, len(t.VATRates))
	for _, rate := range t.VATRates {
		result = append(result, PercentToBasisPoints(rate))
	}

	return result
}

// Enabled reports whether the module with the given config key is switched on.
func (m ModulesConfig) Enabled(module string) bool {
	switch module {
	case "reimbursements":
		return m.Reimbursements
	case "cash_register":
		return m.CashRegister
	case "sales_reconciliation":
		return m.SalesReconciliation
	case "surplus_allocation":
		return m.SurplusAllocation
	case "einvoice":
		return m.EInvoice
	default:
		return false
	}
}
