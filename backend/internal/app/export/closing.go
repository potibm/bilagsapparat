package export

import (
	"fmt"
	"slices"
	"strings"

	"github.com/potibm/bilagsapparat/internal/app/closing"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
	"github.com/potibm/bilagsapparat/internal/app/xlsx"
)

// Closing is what the closing sheets of the workbook show (nil leaves them out).
type Closing struct {
	Income        []store.IncomeSource
	Summary       closing.Summary
	DefaultRateBP int
	// CashRegister is set when the module is on.
	CashRegister  bool
	Register      *store.CashRegister
	Denominations []int64
	Handovers     []store.CashHandover
	Checks        []closing.CheckResult
	// Pots are set when the surplus allocation module is on.
	Pots        []string
	Allocations map[string]int64
	Previous    []PreviousEvent
}

// PreviousEvent is an earlier event in the surplus sheet.
type PreviousEvent struct {
	Name        string
	Income      int64
	Expenses    int64
	HasIncome   bool
	Allocations map[string]int64
}

func closingSheets(data *store.ExportData, c *Closing, l Labels) []*xlsx.Sheet {
	sheets := []*xlsx.Sheet{incomeSheet(c, l)}

	if c.CashRegister {
		sheets = append(sheets, cashSheet(c, l), handoversSheet(c, l), cashIncomeSheet(c, l))
	}

	if len(c.Checks) > 0 {
		sheets = append(sheets, reconciliationSheet(c, l))
	}

	return append(sheets, taxesSheet(data, c, l), surplusSheet(data, c, l))
}

func incomeSheet(c *Closing, l Labels) *xlsx.Sheet {
	vat := fmt.Sprintf("ROUND(@%s*@%s/(1+@%s),2)", l.Gross, l.VATRate, l.VATRate)

	sheet := &xlsx.Sheet{
		Name: l.Income, Table: l.IncomeTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.Kind, Width: widthMedium},
			{Name: l.Name, Width: widthLong},
			{Name: l.Date, Kind: xlsx.Date, Width: widthDate},
			{Name: l.Count, Kind: xlsx.Integer, Width: widthShort, Total: true},
			{Name: l.Gross, Kind: xlsx.Money, Total: true},
			{Name: l.VATRate, Kind: xlsx.Percent, Width: widthShort},
			{Name: l.VAT, Kind: xlsx.Money, Formula: vat, Total: true},
			{Name: l.Net, Kind: xlsx.Money, Formula: "@" + l.Gross + "-@" + l.VAT, Total: true},
			{Name: l.Fees, Kind: xlsx.Money, Total: true},
			{Name: l.Imported, Width: widthShort},
		},
	}

	for _, source := range c.Income {
		imported := ""
		if source.Importer != "" {
			imported = source.Importer
		}

		sheet.Rows = append(sheet.Rows, []any{
			source.Kind, source.Name, source.Date, source.Count, source.GrossAmount, source.TaxRateBP,
			nil, nil, source.Fees, imported,
		})
	}

	if c.hasRegisterIncome() {
		sheet.Rows = append(sheet.Rows, []any{
			store.IncomeCash, l.CashRegister, nil, nil, cashIncomeRef(l), c.DefaultRateBP,
			nil, nil, int64(0), "",
		})
	}

	return sheet
}

// The rows of the cash income sheet, as spreadsheet row numbers (row 1 is the header).
const (
	rowOpening = iota + 2
	rowHandovers
	rowFinalCount
	rowCashIncome
)

func (c *Closing) counted() bool {
	return c.Register != nil && c.Register.CountedAt != nil
}

// hasRegisterIncome follows closing.Summarize: the cash register has an income once there is a final count
// or a handover.
func (c *Closing) hasRegisterIncome() bool {
	return c.CashRegister && (c.counted() || len(c.Handovers) > 0)
}

// cashIncomeRef points to the cash income of the cash income sheet.
func cashIncomeRef(l Labels) xlsx.Formula {
	return xlsx.Formula(fmt.Sprintf("'%s'!B%d", l.CashIncome, rowCashIncome))
}

// cashIncomeSheet derives the cash taken: handovers + final count − opening balance.
func cashIncomeSheet(c *Closing, l Labels) *xlsx.Sheet {
	sheet := &xlsx.Sheet{
		Name: l.CashIncome, Table: l.CashIncomeTable,
		Columns: []xlsx.Column{
			{Name: l.Item, Width: widthName},
			{Name: l.Amount, Kind: xlsx.Money, CompareWith: l.AppValue},
			{Name: l.AppValue, Kind: xlsx.Money},
		},
	}

	var (
		opening, finalCount int64
		finalCountCell      any = int64(0)
	)

	if c.Register != nil {
		opening = c.Register.OpeningBalance
	}

	// A saved but unfinished count is not part of the income.
	if c.counted() {
		finalCount = c.Register.CountedTotal()
		finalCountCell = xlsx.Formula(fmt.Sprintf("SUM(%s[%s])", l.CashTable, l.Amount))
	}

	sheet.Rows = [][]any{
		{l.OpeningBalance, opening, opening},
		{l.Handovers, xlsx.Formula(fmt.Sprintf("SUM(%s[%s])", l.HandoversTable, l.Amount)), c.Summary.Handovers},
		{l.FinalCount, finalCountCell, finalCount},
	}

	if c.hasRegisterIncome() {
		income := xlsx.Formula(fmt.Sprintf("B%d+B%d-B%d", rowHandovers, rowFinalCount, rowOpening))
		sheet.Rows = append(sheet.Rows, []any{l.CashIncome, income, c.Summary.RegisterIncome})
	}

	return sheet
}

func cashSheet(c *Closing, l Labels) *xlsx.Sheet {
	sheet := &xlsx.Sheet{
		Name: l.CashCount, Table: l.CashTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.Denomination, Kind: xlsx.Money},
			{Name: l.Count, Kind: xlsx.Integer, Width: widthShort},
			{Name: l.Amount, Kind: xlsx.Money, Formula: "@" + l.Denomination + "*@" + l.Count, Total: true},
		},
	}

	for _, denomination := range c.Denominations {
		count := 0
		if c.Register != nil {
			count = c.Register.Counts[fmt.Sprint(denomination)]
		}

		sheet.Rows = append(sheet.Rows, []any{denomination, count})
	}

	return sheet
}

func handoversSheet(c *Closing, l Labels) *xlsx.Sheet {
	sheet := &xlsx.Sheet{
		Name: l.Handovers, Table: l.HandoversTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.Shift, Width: widthName},
			{Name: l.HandedAt, Width: widthText},
			{Name: l.Amount, Kind: xlsx.Money, Total: true},
			{Name: l.ShiftLead, Width: widthText},
			{Name: l.ReceivedBy, Width: widthText},
			{Name: l.Confirmed, Kind: xlsx.Bool, Width: widthShort},
			{Name: l.Notes, Width: widthLong},
		},
	}

	for _, handover := range c.Handovers {
		handedAt := ""
		if handover.HandedAt != nil {
			handedAt = strings.Replace(*handover.HandedAt, "T", " ", 1)
		}

		sheet.Rows = append(sheet.Rows, []any{
			handover.Shift, handedAt, handover.Amount, handover.ShiftLead, handover.ReceivedBy,
			handover.Confirmed, handover.Notes,
		})
	}

	return sheet
}

func reconciliationSheet(c *Closing, l Labels) *xlsx.Sheet {
	left, right := l.Amount+" "+l.Left, l.Amount+" "+l.Right
	difference := "@" + right + "-@" + left
	differencePct := fmt.Sprintf(`IF(@%s=0,"",@%s/ABS(@%s))`, left, l.Difference, left)
	ok := fmt.Sprintf("ABS(@%s)<=MAX(ABS(@%s),ABS(@%s))*@%s", l.Difference, left, right, l.Tolerance)

	sheet := &xlsx.Sheet{
		Name: l.Reconciliation, Table: l.ReconciliationTable,
		Columns: []xlsx.Column{
			{Name: l.Check, Width: widthText},
			{Name: l.Left, Width: widthPath},
			{Name: left, Kind: xlsx.Money},
			{Name: l.Right, Width: widthPath},
			{Name: right, Kind: xlsx.Money},
			{Name: l.Difference, Kind: xlsx.Money, Formula: difference},
			{Name: l.DifferencePct, Kind: xlsx.Percent, Formula: differencePct},
			{Name: l.Tolerance, Kind: xlsx.Percent, Width: widthShort},
			{Name: l.OK, Width: widthShort, Formula: ok},
		},
	}

	for _, check := range c.Checks {
		sheet.Rows = append(sheet.Rows, []any{
			check.Key, termList(check.Left), check.LeftSum, termList(check.Right), check.RightSum,
			nil, nil, int(check.TolerancePercent * percentBP), nil,
		})
	}

	return sheet
}

// percentBP converts a percentage to basis points (the percent columns' unit).
const percentBP = 100

func termList(terms []closing.Term) string {
	keys := make([]string, 0, len(terms))
	for _, term := range terms {
		keys = append(keys, term.Key)
	}

	return strings.Join(keys, " + ")
}

// taxesSheet compares the VAT on income with the VAT on expenses per rate, with SUMIFS over both tables.
func taxesSheet(data *store.ExportData, c *Closing, l Labels) *xlsx.Sheet {
	sum := func(table string) string {
		return fmt.Sprintf("SUMIFS(%s[%s],%s[%s],@%s)", table, l.VAT, table, l.VATRate, l.VATRate)
	}

	sheet := &xlsx.Sheet{
		Name: l.Taxes, Table: l.TaxesTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.VATRate, Kind: xlsx.Percent},
			{Name: l.IncomeVAT, Kind: xlsx.Money, Formula: sum(l.IncomeTable), Total: true, Width: widthText},
			{Name: l.ExpenseVAT, Kind: xlsx.Money, Formula: sum(l.ExpensesTable), Total: true, Width: widthText},
			{Name: l.Difference, Kind: xlsx.Money, Formula: "@" + l.IncomeVAT + "-@" + l.ExpenseVAT, Total: true},
		},
	}

	rates := []int{}

	for _, line := range expenseLines(data) {
		rates = append(rates, line.rateBP)
	}

	for _, source := range c.Income {
		rates = append(rates, source.TaxRateBP)
	}

	if c.Summary.RegisterIncome != 0 {
		rates = append(rates, c.DefaultRateBP)
	}

	slices.Sort(rates)

	for _, rate := range slices.Compact(rates) {
		sheet.Rows = append(sheet.Rows, []any{rate})
	}

	return sheet
}

// surplusSheet lists income, expenses, surplus and allocations of this and the previous events.
func surplusSheet(data *store.ExportData, c *Closing, l Labels) *xlsx.Sheet {
	// Empty for events without recorded income (their surplus is unknown).
	surplus := fmt.Sprintf(`IF(@%s="","",@%s-@%s)`, l.Income, l.Income, l.Expenses)
	columns := []xlsx.Column{
		{Name: l.Event, Width: widthName},
		{Name: l.Income, Kind: xlsx.Money},
		{Name: l.Expenses, Kind: xlsx.Money},
		{Name: l.Surplus, Kind: xlsx.Money, Formula: surplus},
	}

	for _, pot := range c.Pots {
		columns = append(columns, xlsx.Column{Name: potName(pot), Kind: xlsx.Money})
	}

	sheet := &xlsx.Sheet{Name: l.Surplus, Table: l.SurplusTable, Columns: columns}

	row := func(name string, income, expenses int64, hasIncome bool, allocations map[string]int64) []any {
		values := []any{name, nil, expenses, nil}
		if hasIncome {
			values[1] = income
		}

		for _, pot := range c.Pots {
			if amount, ok := allocations[pot]; ok {
				values = append(values, amount)
			} else {
				values = append(values, nil)
			}
		}

		return values
	}

	sheet.Rows = append(sheet.Rows, row(data.Event.Name, c.Summary.Income, c.Summary.Expenses, true,
		c.Allocations))

	for _, previous := range c.Previous {
		sheet.Rows = append(sheet.Rows, row(previous.Name, previous.Income, previous.Expenses, previous.HasIncome,
			previous.Allocations))
	}

	return sheet
}

// potName turns a pot key into a column name ("prize_money" → "Prize money").
func potName(pot string) string {
	name := strings.ReplaceAll(pot, "_", " ")
	if name == "" {
		return name
	}

	return strings.ToUpper(name[:1]) + name[1:]
}
