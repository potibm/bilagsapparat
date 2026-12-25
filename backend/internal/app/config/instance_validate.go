package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var validKey = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Validate checks the rules of the instance configuration that struct tags cannot express:
// key formats, uniqueness, cross references and module dependencies.
func (i *InstanceConfig) Validate() error {
	var errs []error

	if !validLocale.MatchString(i.Locale.NumberLocale) {
		errs = append(errs, fmt.Errorf("locale.number_locale '%s' is not a valid locale", i.Locale.NumberLocale))
	}

	errs = append(errs, i.Tax.validate()...)
	errs = append(errs, i.validatePaymentMethods()...)
	errs = append(errs, i.validateChecks()...)
	errs = append(errs, i.validateSurplusAllocation()...)

	if i.Modules.SalesReconciliation && i.Importers.POS == ImporterNone {
		errs = append(errs, errors.New("modules.sales_reconciliation needs importers.pos (not 'none')"))
	}

	return errors.Join(errs...)
}

func (t TaxConfig) validate() []error {
	var errs []error

	rates := t.VATRatesBasisPoints()
	if dup, ok := firstDuplicate(rates); ok {
		percent := float64(dup) / basisPointsPerPercent
		errs = append(errs, fmt.Errorf("tax.vat_rates contains %v%% more than once", percent))
	}

	if !slices.Contains(rates, PercentToBasisPoints(t.DefaultVATRate)) {
		errs = append(errs, fmt.Errorf("tax.default_vat_rate %v%% is not one of tax.vat_rates", t.DefaultVATRate))
	}

	return errs
}

func (i *InstanceConfig) validatePaymentMethods() []error {
	keys := make([]string, 0, len(i.PaymentMethods))
	for _, pm := range i.PaymentMethods {
		keys = append(keys, pm.Key)
	}

	return validateKeys("payment_methods", keys)
}

func (i *InstanceConfig) validateChecks() []error {
	keys := make([]string, 0, len(i.Checks))
	for _, check := range i.Checks {
		keys = append(keys, check.Key)
	}

	errs := validateKeys("checks", keys)

	for _, check := range i.Checks {
		for _, term := range slices.Concat(check.Left, check.Right) {
			module, known := checkTerms[term]

			switch {
			case !known:
				errs = append(errs, fmt.Errorf("check '%s': unknown term '%s'", check.Key, term))
			case module != "" && !i.Modules.Enabled(module):
				errs = append(errs, fmt.Errorf("check '%s': term '%s' needs modules.%s", check.Key, term, module))
			}
		}
	}

	return errs
}

func (i *InstanceConfig) validateSurplusAllocation() []error {
	errs := validateKeys("surplus_allocation.pots", i.SurplusAllocation.Pots)

	if i.Modules.SurplusAllocation && len(i.SurplusAllocation.Pots) == 0 {
		errs = append(errs, errors.New("modules.surplus_allocation needs at least one surplus_allocation.pots entry"))
	}

	return errs
}

// validateKeys checks that every key is snake_case and unique.
func validateKeys(section string, keys []string) []error {
	var errs []error

	for _, key := range keys {
		if !validKey.MatchString(key) {
			errs = append(errs, fmt.Errorf("%s: key '%s' must be snake_case", section, key))
		}
	}

	if dup, ok := firstDuplicate(keys); ok {
		errs = append(errs, fmt.Errorf("%s: key '%s' is used more than once", section, dup))
	}

	return errs
}

func firstDuplicate[T comparable](values []T) (T, bool) {
	seen := make(map[T]struct{}, len(values))

	for _, v := range values {
		if _, ok := seen[v]; ok {
			return v, true
		}

		seen[v] = struct{}{}
	}

	var zero T

	return zero, false
}
