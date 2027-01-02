package export

// Labels are the sheet, table and column names of the export, in locale.export_language.
type Labels struct {
	Expenses, Categories, Budget                     string // sheet names (also table names, without spaces)
	ExpensesTable, CategoriesTable, BudgetTable      string
	Total                                            string
	Date, Vendor, Description, InvoiceNumber         string
	BudgetKey, BudgetItem, Category                  string
	Net, VATRate, VAT, VATCheck, Gross               string
	PaymentStatus, DueDate, PaidAt, PaymentMethod    string
	PaidBy, ReviewStatus, Source, Documents, Expense string
	Previous, Forecast, Actual, AppActual            string
	Effective, AppEffective, Change, Complete        string

	// Closing sheets.
	Income, CashCount, Handovers, Reconciliation, Taxes, Surplus string
	IncomeTable, CashTable, HandoversTable                       string
	ReconciliationTable, TaxesTable, SurplusTable                string
	Kind, Name, Count, Fees, Imported                            string
	Denomination, Amount, Shift, HandedAt, ShiftLead, ReceivedBy string
	Confirmed, Notes, Check, Left, Right, Difference             string
	DifferencePct, Tolerance, OK, IncomeVAT, ExpenseVAT, Event   string
	CashRegister                                                 string
	CashIncome, CashIncomeTable, Item, AppValue                  string
	OpeningBalance, FinalCount                                   string
}

//nolint:dupl // the same labels in two languages
var labels = map[string]Labels{
	"en": {
		Expenses: "Expenses", Categories: "Categories", Budget: "Budget",
		ExpensesTable: "Expenses", CategoriesTable: "Categories", BudgetTable: "Budget",
		Total: "Total",
		Date:  "Date", Vendor: "Vendor", Description: "Description", InvoiceNumber: "Invoice no.",
		BudgetKey: "Budget key", BudgetItem: "Budget item", Category: "Category",
		Net: "Net", VATRate: "VAT rate", VAT: "VAT", VATCheck: "VAT check", Gross: "Gross",
		PaymentStatus: "Payment status", DueDate: "Due date", PaidAt: "Paid at", PaymentMethod: "Payment method",
		PaidBy: "Paid by", ReviewStatus: "Review status", Source: "Source", Documents: "Documents",
		Expense:  "Expense ID",
		Previous: "Previous event", Forecast: "Forecast", Actual: "Actual", AppActual: "App actual",
		Effective: "Effective", AppEffective: "App effective", Change: "Change", Complete: "Complete",
		Income: "Income", CashCount: "Cash register", Handovers: "Handovers", Reconciliation: "Reconciliation",
		Taxes: "Taxes", Surplus: "Surplus",
		IncomeTable: "Income", CashTable: "CashCount", HandoversTable: "Handovers",
		ReconciliationTable: "Reconciliation", TaxesTable: "Taxes", SurplusTable: "Surplus",
		Kind: "Kind", Name: "Name", Count: "Count", Fees: "Fees", Imported: "Imported",
		Denomination: "Denomination", Amount: "Amount", Shift: "Shift", HandedAt: "Handed at",
		ShiftLead: "Shift lead", ReceivedBy: "Received by", Confirmed: "Confirmed", Notes: "Notes",
		Check: "Check", Left: "Left", Right: "Right", Difference: "Difference", DifferencePct: "Difference %",
		Tolerance: "Tolerance", OK: "OK", IncomeVAT: "VAT on income", ExpenseVAT: "VAT on expenses",
		Event: "Event", CashRegister: "Cash register",
		CashIncome: "Cash income", CashIncomeTable: "CashIncome", Item: "Item", AppValue: "App value",
		OpeningBalance: "Opening balance", FinalCount: "Final count",
	},
	"de": {
		Expenses: "Ausgaben", Categories: "Kategorien", Budget: "Budget",
		ExpensesTable: "Ausgaben", CategoriesTable: "Kategorien", BudgetTable: "Budget",
		Total: "Summe",
		Date:  "Datum", Vendor: "Lieferant", Description: "Beschreibung", InvoiceNumber: "Rechnungsnr.",
		BudgetKey: "Posten-Schlüssel", BudgetItem: "Budgetposten", Category: "Kategorie",
		Net: "Netto", VATRate: "MwSt-Satz", VAT: "MwSt", VATCheck: "MwSt-Prüfung", Gross: "Brutto",
		PaymentStatus: "Zahlstatus", DueDate: "Fällig am", PaidAt: "Bezahlt am", PaymentMethod: "Zahlart",
		PaidBy: "Ausgelegt von", ReviewStatus: "Prüfstatus", Source: "Quelle", Documents: "Belege",
		Expense:  "Ausgaben-ID",
		Previous: "Vorjahr", Forecast: "Prognose", Actual: "Ist", AppActual: "Ist (App)",
		Effective: "Wirksam", AppEffective: "Wirksam (App)", Change: "Veränderung", Complete: "Abgeschlossen",
		Income: "Einnahmen", CashCount: "Kasse", Handovers: "Übergaben", Reconciliation: "Abgleich",
		Taxes: "Steuern", Surplus: "Überschuss",
		IncomeTable: "Einnahmen", CashTable: "Kassenzaehlung", HandoversTable: "Uebergaben",
		ReconciliationTable: "Abgleich", TaxesTable: "Steuern", SurplusTable: "Ueberschuss",
		Kind: "Art", Name: "Name", Count: "Anzahl", Fees: "Gebühren", Imported: "Importiert",
		Denomination: "Stückelung", Amount: "Betrag", Shift: "Schicht", HandedAt: "Übergeben am",
		ShiftLead: "Schichtleitung", ReceivedBy: "Empfangen von", Confirmed: "Bestätigt", Notes: "Notizen",
		Check: "Prüfung", Left: "Links", Right: "Rechts", Difference: "Differenz", DifferencePct: "Differenz %",
		Tolerance: "Toleranz", OK: "OK", IncomeVAT: "USt Einnahmen", ExpenseVAT: "Vorsteuer",
		Event: "Event", CashRegister: "Kasse",
		CashIncome: "Bareinnahme", CashIncomeTable: "Bareinnahme", Item: "Posten", AppValue: "Wert (App)",
		OpeningBalance: "Anfangsbestand", FinalCount: "Schlusszählung",
	},
}

// LabelsFor returns the labels of a language (English when unknown).
func LabelsFor(language string) Labels {
	if l, ok := labels[language]; ok {
		return l
	}

	return labels["en"]
}
