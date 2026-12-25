// Package export builds what leaves the app for the closing team and the accountant: the Excel workbook with
// live formulas (docs/excel-export.md), a CSV of the expenses and the ZIP with all receipts.
package export

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/potibm/bilagsapparat/internal/app/config"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
	"github.com/potibm/bilagsapparat/internal/app/xlsx"
)

// Options are the parts of the configuration the export depends on.
type Options struct {
	Language    string // locale.export_language
	Currency    string
	AmountBasis string // tax.amount_basis: which amount the budget compares (net or gross)
	// Closing adds the closing sheets (income, cash register, handovers, reconciliation, taxes, surplus).
	Closing *Closing
}

// OptionsFrom reads the export options from the configuration.
func OptionsFrom(cfg *config.Config) Options {
	return Options{
		Language:    cfg.Locale.ExportLanguage,
		Currency:    cfg.Locale.Currency,
		AmountBasis: cfg.Tax.AmountBasis,
	}
}

// Column widths (in characters) of the sheets.
const (
	widthTiny     = 9
	widthShort    = 10
	widthDate     = 11
	widthNumber   = 12
	widthMedium   = 14
	widthText     = 18
	widthCategory = 22
	widthName     = 24
	widthLong     = 28
	widthPath     = 40
)

var unsafeFileChars = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// DocumentPath is where a document lies in the accountant ZIP; the workbook names the same path.
func DocumentPath(expense *store.Expense, document *store.Document) string {
	name := strings.Trim(unsafeFileChars.ReplaceAllString(document.FileName, "_"), "_")
	if name == "" {
		name = "document"
	}

	folder := "documents"
	if document.Kind == store.DocumentKindOriginal {
		folder = path.Join(folder, "originals")
	}

	return path.Join(folder, fmt.Sprintf("%d-%d-%s", expense.ID, document.ID, name))
}

// receiptPaths lists the receipts of an expense (not the archived original photos).
func receiptPaths(expense *store.Expense) string {
	paths := make([]string, 0, len(expense.Documents))

	for i := range expense.Documents {
		if expense.Documents[i].Kind != store.DocumentKindOriginal {
			paths = append(paths, DocumentPath(expense, &expense.Documents[i]))
		}
	}

	return strings.Join(paths, "; ")
}

// expenseLine is one row of the expenses sheet: an expense's tax line.
type expenseLine struct {
	expense *store.Expense
	rateBP  int
	net     int64
	tax     int64
}

func expenseLines(data *store.ExportData) []expenseLine {
	lines := []expenseLine{}

	for i := range data.Expenses {
		expense := &data.Expenses[i]
		if len(expense.TaxLines) == 0 {
			lines = append(lines, expenseLine{
				expense: expense, net: expense.NetAmount, tax: expense.GrossAmount - expense.NetAmount,
			})

			continue
		}

		for _, line := range expense.TaxLines {
			lines = append(lines, expenseLine{
				expense: expense, rateBP: line.TaxRateBP, net: line.NetAmount, tax: line.TaxAmount,
			})
		}
	}

	return lines
}

func (o Options) basisColumn(l Labels) string {
	if o.AmountBasis == config.AmountBasisGross {
		return l.Gross
	}

	return l.Net
}

func userName(users map[int64]string, id *int64) string {
	if id == nil {
		return ""
	}

	return users[*id]
}

// Workbook builds the Excel workbook of an event: expenses (one row per tax line), categories and budget
// items, with live formulas over Excel tables and the app's own figures next to them.
func Workbook(data *store.ExportData, options Options) *xlsx.Workbook {
	l := LabelsFor(options.Language)

	sheets := []*xlsx.Sheet{
		expensesSheet(data, l),
		categoriesSheet(data, options, l),
		budgetSheet(data, options, l),
	}

	if options.Closing != nil {
		sheets = append(sheets, closingSheets(data, options.Closing, l)...)
	}

	return &xlsx.Workbook{Currency: options.Currency, Sheets: sheets}
}

func expensesSheet(data *store.ExportData, l Labels) *xlsx.Sheet {
	vatCheck := "ROUND(@" + l.Net + "*@" + l.VATRate + ",2)"

	sheet := &xlsx.Sheet{
		Name: l.Expenses, Table: l.ExpensesTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.Date, Kind: xlsx.Date, Width: widthDate},
			{Name: l.Vendor, Width: widthName},
			{Name: l.Description, Width: widthLong},
			{Name: l.InvoiceNumber, Width: widthMedium},
			{Name: l.BudgetKey, Width: widthText},
			{Name: l.BudgetItem, Width: widthName},
			{Name: l.Category, Width: widthCategory},
			{Name: l.Net, Kind: xlsx.Money, Total: true},
			{Name: l.VATRate, Kind: xlsx.Percent, Width: widthShort},
			{Name: l.VAT, Kind: xlsx.Money, Total: true},
			{Name: l.VATCheck, Kind: xlsx.Money, Formula: vatCheck, CompareWith: l.VAT},
			{Name: l.Gross, Kind: xlsx.Money, Formula: "@" + l.Net + "+@" + l.VAT, Total: true},
			{Name: l.PaymentStatus, Width: widthText},
			{Name: l.DueDate, Kind: xlsx.Date, Width: widthDate},
			{Name: l.PaidAt, Kind: xlsx.Date, Width: widthDate},
			{Name: l.PaymentMethod},
			{Name: l.PaidBy, Width: widthText},
			{Name: l.ReviewStatus},
			{Name: l.Source, Width: widthTiny},
			{Name: l.Documents, Width: widthPath},
			{Name: l.Expense, Kind: xlsx.Integer, Width: widthShort},
		},
	}

	for _, line := range expenseLines(data) {
		expense := line.expense
		key, _ := budgetKey(data, expense.EventBudgetItemID)
		sheet.Rows = append(sheet.Rows, []any{
			expense.Date, expense.VendorName, expense.Description, expense.InvoiceNumber,
			key, expense.BudgetItemName, data.Categories[expense.EventBudgetItemID],
			line.net, line.rateBP, line.tax, nil, nil,
			expense.PaymentStatus, expense.DueDate, expense.PaidAt, expense.PaymentMethod,
			userName(data.Users, expense.PaidByID), expense.ReviewStatus, expense.Source,
			receiptPaths(expense), expense.ID,
		})
	}

	return sheet
}

func budgetKey(data *store.ExportData, eventBudgetItemID int64) (string, bool) {
	for i := range data.BudgetItems {
		if data.BudgetItems[i].ID == eventBudgetItemID {
			return data.BudgetItems[i].Key, true
		}
	}

	return "", false
}

func categoriesSheet(data *store.ExportData, options Options, l Labels) *xlsx.Sheet {
	basis := options.basisColumn(l)
	sumBudget := func(column string) string {
		return fmt.Sprintf("SUMIFS(%s[%s],%s[%s],@%s)", l.BudgetTable, column, l.BudgetTable, l.Category, l.Category)
	}
	actual := fmt.Sprintf("SUMIFS(%s[%s],%s[%s],@%s)",
		l.ExpensesTable, basis, l.ExpensesTable, l.Category, l.Category)

	sheet := &xlsx.Sheet{
		Name: l.Categories, Table: l.CategoriesTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.Category, Width: widthLong},
			{Name: l.Previous, Kind: xlsx.Money, Total: true},
			{Name: l.Forecast, Kind: xlsx.Money, Formula: sumBudget(l.Forecast), Total: true},
			{Name: l.Actual, Kind: xlsx.Money, Total: true, CompareWith: l.AppActual, Formula: actual},
			{Name: l.AppActual, Kind: xlsx.Money, Total: true},
			{Name: l.Effective, Kind: xlsx.Money, Formula: sumBudget(l.Effective), Total: true},
			{Name: l.Change, Kind: xlsx.Money, Formula: "@" + l.Actual + "-@" + l.Previous, Total: true},
		},
	}

	type totals struct{ previous, actual int64 }

	order := []string{}
	byCategory := map[string]*totals{}

	for _, item := range data.BudgetItems {
		entry, ok := byCategory[item.CategoryName]
		if !ok {
			entry = &totals{}
			byCategory[item.CategoryName] = entry
			order = append(order, item.CategoryName)
		}

		entry.previous += item.PreviousActual
		entry.actual += item.Actual
	}

	for _, name := range order {
		entry := byCategory[name]
		sheet.Rows = append(sheet.Rows, []any{name, entry.previous, nil, nil, entry.actual, nil, nil})
	}

	return sheet
}

func budgetSheet(data *store.ExportData, options Options, l Labels) *xlsx.Sheet {
	basis := options.basisColumn(l)
	actual := fmt.Sprintf("SUMIFS(%s[%s],%s[%s],@%s)",
		l.ExpensesTable, basis, l.ExpensesTable, l.BudgetKey, l.BudgetKey)
	effective := fmt.Sprintf("IF(@%s,@%s,MAX(@%s,@%s))", l.Complete, l.Actual, l.Forecast, l.Actual)

	sheet := &xlsx.Sheet{
		Name: l.Budget, Table: l.BudgetTable, TotalLabel: l.Total,
		Columns: []xlsx.Column{
			{Name: l.BudgetKey, Width: widthCategory},
			{Name: l.BudgetItem, Width: widthLong},
			{Name: l.Category, Width: widthName},
			{Name: l.Forecast, Kind: xlsx.Money, Total: true},
			{Name: l.Complete, Kind: xlsx.Bool, Width: widthNumber},
			{Name: l.Actual, Kind: xlsx.Money, Total: true, CompareWith: l.AppActual, Formula: actual},
			{Name: l.AppActual, Kind: xlsx.Money, Total: true},
			{Name: l.Effective, Kind: xlsx.Money, Total: true, CompareWith: l.AppEffective, Formula: effective},
			{Name: l.AppEffective, Kind: xlsx.Money, Total: true},
			{Name: l.Previous, Kind: xlsx.Money, Total: true},
			{Name: l.Change, Kind: xlsx.Money, Formula: "@" + l.Actual + "-@" + l.Previous, Total: true},
		},
	}

	for _, item := range data.BudgetItems {
		sheet.Rows = append(sheet.Rows, []any{
			item.Key, item.Name, item.CategoryName, item.ForecastAmount, item.IsComplete,
			nil, item.Actual, nil, item.Effective, item.PreviousActual, nil,
		})
	}

	return sheet
}
