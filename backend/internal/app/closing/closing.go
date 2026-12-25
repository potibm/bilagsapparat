// Package closing computes the closing of an event from its records: income (by kind and in total), the
// surplus, what is still to be transferred, the configured reconciliation checks and the comparison with the
// previous events. Nothing here is stored; the decision (allocations per pot) lives on the event.
package closing

import (
	"math"
	"slices"

	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// Input is what the closing of one event is computed from.
type Input struct {
	// ControlFigures are the event's hand-entered totals of other systems (e.g. pos_cash, pos_card).
	ControlFigures map[string]int64
	Income         []store.IncomeSource
	Register       *store.CashRegister // nil when no count was recorded
	Handovers      []store.CashHandover
	Expenses       *store.ExpenseTotals
}

// Settings are the parts of the configuration the closing depends on.
type Settings struct {
	AmountBasis    string
	DefaultRateBP  int
	CashRegister   bool
	SalesAvailable bool
}

// SettingsFrom reads the closing settings from the configuration.
func SettingsFrom(cfg *config.Config) Settings {
	return Settings{
		AmountBasis:    cfg.Tax.AmountBasis,
		DefaultRateBP:  config.PercentToBasisPoints(cfg.Tax.DefaultVATRate),
		CashRegister:   cfg.Modules.CashRegister,
		SalesAvailable: false, // POS sales counts come with the sales reconciliation step
	}
}

// Summary is the money side of the closing. Amounts in minor units.
type Summary struct {
	IncomeByKind map[string]int64 `json:"income_by_kind"` // gross, cash including the register's income
	IncomeGross  int64            `json:"income_gross"`
	IncomeVAT    int64            `json:"income_vat"`
	IncomeNet    int64            `json:"income_net"`
	// Income and Expenses follow tax.amount_basis; Surplus = Income − Expenses.
	Income      int64 `json:"income"`
	Expenses    int64 `json:"expenses"`
	Surplus     int64 `json:"surplus"`
	ExpensesVAT int64 `json:"expenses_vat"`
	Fees        int64 `json:"fees"`
	CashOpening int64 `json:"cash_opening"`
	CashCounted int64 `json:"cash_counted"`
	// RegisterIncome is the cash taken: handovers + the final count (what is left in the register) − opening.
	RegisterIncome  int64 `json:"register_income"`
	Handovers       int64 `json:"handovers"`
	OpenTransfers   int64 `json:"open_transfers"`
	OpenTransferSum int64 `json:"open_transfer_sum"`
	Unreviewed      int64 `json:"unreviewed"`
	HasIncome       bool  `json:"has_income"`
	// ControlFigures are the hand-entered totals of other systems the checks compare with.
	ControlFigures map[string]int64 `json:"control_figures"`
}

// Summarize computes the summary of an event.
func Summarize(in Input, settings Settings) Summary {
	summary := Summary{IncomeByKind: map[string]int64{}, ControlFigures: in.ControlFigures}
	if summary.ControlFigures == nil {
		summary.ControlFigures = map[string]int64{}
	}

	for _, source := range in.Income {
		summary.IncomeByKind[source.Kind] += source.GrossAmount
		_, tax := domain.SplitGross(source.GrossAmount, source.TaxRateBP)
		summary.IncomeGross += source.GrossAmount
		summary.IncomeVAT += tax
		summary.HasIncome = true
	}

	for _, handover := range in.Handovers {
		summary.Handovers += handover.Amount
	}

	if settings.CashRegister {
		addRegisterIncome(&summary, in, settings.DefaultRateBP)
	}

	summary.IncomeNet = summary.IncomeGross - summary.IncomeVAT

	if in.Expenses != nil {
		summary.Fees = in.Expenses.Fees
		summary.ExpensesVAT = in.Expenses.VAT
		summary.OpenTransfers = in.Expenses.OpenCount
		summary.OpenTransferSum = in.Expenses.OpenGross
		summary.Unreviewed = in.Expenses.Unreviewed
		summary.Expenses = in.Expenses.Net
	}

	summary.Income = summary.IncomeNet

	if settings.AmountBasis == config.AmountBasisGross {
		summary.Income = summary.IncomeGross
		if in.Expenses != nil {
			summary.Expenses = in.Expenses.Gross
		}
	}

	summary.Surplus = summary.Income - summary.Expenses

	return summary
}

// addRegisterIncome adds the cash register's income: everything taken out during the event (shift handovers)
// plus what is left at the final count, minus the opening balance put in at the start. The final count can also
// be recorded as the last handover instead (then there is no count). The register's cash is taken at the default
// VAT rate until POS sales give the real split.
func addRegisterIncome(summary *Summary, in Input, defaultRateBP int) {
	counted := in.Register != nil && in.Register.CountedAt != nil
	if !counted && len(in.Handovers) == 0 {
		return
	}

	if in.Register != nil {
		summary.CashOpening = in.Register.OpeningBalance
		summary.CashCounted = in.Register.CountedTotal()
	}

	remaining := int64(0)
	if counted {
		remaining = summary.CashCounted
	}

	summary.RegisterIncome = summary.Handovers + remaining - summary.CashOpening
	_, tax := domain.SplitGross(summary.RegisterIncome, defaultRateBP)
	summary.IncomeByKind[store.IncomeCash] += summary.RegisterIncome
	summary.IncomeGross += summary.RegisterIncome
	summary.IncomeVAT += tax
	summary.HasIncome = true
}

// Term is one summand of a check.
type Term struct {
	Key    string `json:"key"`
	Amount int64  `json:"amount"`
}

// CheckResult is a configured reconciliation check, evaluated.
type CheckResult struct {
	Key              string   `json:"key"`
	Left             []Term   `json:"left"`
	Right            []Term   `json:"right"`
	LeftSum          int64    `json:"left_sum"`
	RightSum         int64    `json:"right_sum"`
	Difference       int64    `json:"difference"`         // right − left
	DifferencePct    *float64 `json:"difference_percent"` // of left; nil when left is 0
	TolerancePercent float64  `json:"tolerance_percent"`
	OK               bool     `json:"ok"`
	// Available is false while a term has no data source yet (POS sales).
	Available bool `json:"available"`
}

var salesTerms = []string{"sales_tickets", "sales_merch", "sales_other"}

func termValue(key string, summary Summary) (int64, bool) {
	switch key {
	case store.IncomeCash, store.IncomeCard, store.IncomePresale, store.IncomeSponsor, store.IncomeOther:
		return summary.IncomeByKind[key], true
	case "cash_opening":
		return summary.CashOpening, true
	case "cash_handovers":
		return summary.Handovers, true
	case "cash_count":
		return summary.CashCounted, true
	case "pos_cash", "pos_card":
		value, ok := summary.ControlFigures[key]

		return value, ok
	default:
		return 0, !slices.Contains(salesTerms, key)
	}
}

// Evaluate computes the configured checks.
func Evaluate(checks []config.CheckConfig, summary Summary) []CheckResult {
	results := make([]CheckResult, 0, len(checks))

	for _, check := range checks {
		result := CheckResult{Key: check.Key, TolerancePercent: check.TolerancePercent, Available: true}
		result.Left, result.LeftSum = terms(check.Left, summary, &result.Available)
		result.Right, result.RightSum = terms(check.Right, summary, &result.Available)
		result.Difference = result.RightSum - result.LeftSum

		if result.LeftSum != 0 {
			pct := float64(result.Difference) / math.Abs(float64(result.LeftSum)) * percent
			result.DifferencePct = &pct
		}

		scale := math.Max(math.Abs(float64(result.LeftSum)), math.Abs(float64(result.RightSum)))
		result.OK = result.Available && math.Abs(float64(result.Difference)) <= scale*check.TolerancePercent/percent
		results = append(results, result)
	}

	return results
}

const percent = 100

func terms(keys []string, summary Summary, available *bool) (list []Term, sum int64) {
	list = make([]Term, 0, len(keys))

	for _, key := range keys {
		value, ok := termValue(key, summary)
		*available = *available && ok

		list = append(list, Term{Key: key, Amount: value})
		sum += value
	}

	return list, sum
}

// OtherCoins is the "denomination" of the small coins, entered as one amount: a count of minor units.
const OtherCoins int64 = 1

// Denominations are what the final count asks for, in minor units, largest first: the notes and the large
// coins one by one, then OtherCoins for everything smaller as one amount (cents do not matter at a party).
func Denominations(currency string) []int64 {
	switch currency {
	case "CHF":
		return []int64{100000, 20000, 10000, 5000, 2000, 1000, 500, 200, 100, OtherCoins}
	case "SEK", "NOK", "DKK":
		return []int64{100000, 50000, 20000, 10000, 5000, 2000, 1000, 500, 200, 100, OtherCoins}
	default: // EUR and anything with the same notes and coins
		return []int64{50000, 20000, 10000, 5000, 2000, 1000, 500, 200, 100, OtherCoins}
	}
}
