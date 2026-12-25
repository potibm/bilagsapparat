package hub

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/potibm/bilagsapparat/internal/app/config"
)

type AppConfigPublic struct {
	Version            string                         `json:"version"`
	Environment        string                         `json:"environment"`
	EnvironmentMessage string                         `json:"environment_message"`
	DateLocale         string                         `json:"date_locale"`
	DateOptions        config.DateFormatOptionsConfig `json:"date_options"`
	Sentry             config.SentryConfig            `json:"sentry"`
	Auth               *AuthPublic                    `json:"auth,omitempty"`

	Party          config.PartyConfig           `json:"party"`
	Locale         config.LocaleConfig          `json:"locale"`
	Tax            TaxPublic                    `json:"tax"`
	PaymentMethods []config.PaymentMethodConfig `json:"payment_methods"`
	Modules        config.ModulesConfig         `json:"modules"`
	SurplusPots    []string                     `json:"surplus_pots"`
}

// AuthPublic is what the frontend needs for the OIDC login; group settings stay on the server.
type AuthPublic struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	Authority string `json:"authority"`
	ClientID  string `json:"client_id"`
	Scope     string `json:"scope"`
}

// TaxPublic carries VAT rates in basis points (1900 = 19 %), the unit the API uses for tax rates.
type TaxPublic struct {
	AmountBasis      string `json:"amount_basis"`
	VATRatesBP       []int  `json:"vat_rates_bp"`
	DefaultVATRateBP int    `json:"default_vat_rate_bp"`
}

func (s *Server) handleGetPublicConfig(c *gin.Context) {
	pub := mapToPublicConfig(&s.cfg)

	c.JSON(http.StatusOK, pub)
}

func mapToPublicConfig(cfg *config.Config) AppConfigPublic {
	paymentMethods := cfg.PaymentMethods
	if paymentMethods == nil {
		paymentMethods = []config.PaymentMethodConfig{}
	}

	return AppConfigPublic{
		Version:            cfg.App.Version,
		Environment:        cfg.App.Environment,
		EnvironmentMessage: cfg.App.EnvironmentMessage,
		Sentry:             cfg.Sentry,
		DateLocale:         cfg.Format.Date.Locale,
		DateOptions:        cfg.Format.Date.Options,
		Auth:               mapToPublicAuth(cfg.Auth),
		Party:              cfg.Party,
		Locale:             cfg.Locale,
		Tax: TaxPublic{
			AmountBasis:      cfg.Tax.AmountBasis,
			VATRatesBP:       cfg.Tax.VATRatesBasisPoints(),
			DefaultVATRateBP: config.PercentToBasisPoints(cfg.Tax.DefaultVATRate),
		},
		PaymentMethods: paymentMethods,
		Modules:        cfg.Modules,
		SurplusPots:    surplusPots(cfg),
	}
}

// surplusPots are the configured pots, when the surplus allocation module is on.
func surplusPots(cfg *config.Config) []string {
	if !cfg.Modules.SurplusAllocation || cfg.SurplusAllocation.Pots == nil {
		return []string{}
	}

	return cfg.SurplusAllocation.Pots
}

func mapToPublicAuth(auth *config.AuthConfig) *AuthPublic {
	if auth == nil {
		return nil
	}

	return &AuthPublic{
		Type:      auth.Type,
		Name:      auth.Name,
		Authority: auth.AuthorityURL,
		ClientID:  auth.ClientID,
		Scope:     auth.Scope,
	}
}
