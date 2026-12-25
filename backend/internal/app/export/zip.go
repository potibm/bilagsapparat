package export

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
	"github.com/potibm/bilagsapparat/internal/app/xlsx"
)

// OpenDocument opens a stored document's file.
type OpenDocument func(document *store.Document) (io.ReadCloser, error)

// FileBaseName is the base of the export file names, e.g. "evoke-2026".
func FileBaseName(event *store.Event) string {
	name := strings.ToLower(strings.Trim(unsafeFileChars.ReplaceAllString(event.Name, "-"), "-"))
	if name == "" {
		name = "event"
	}

	if !strings.Contains(name, fmt.Sprint(event.Year)) {
		name = fmt.Sprintf("%s-%d", name, event.Year)
	}

	return name
}

// WriteCSV writes the expenses (one row per tax line) as CSV. German exports use ";" and decimal commas, as
// German Excel expects.
func WriteCSV(out io.Writer, data *store.ExportData, options Options) error {
	l := LabelsFor(options.Language)
	writer := csv.NewWriter(out)

	decimal := xlsx.Decimal

	if options.Language == "de" {
		writer.Comma = ';'
		decimal = func(value int64, decimals int) string {
			return strings.Replace(xlsx.Decimal(value, decimals), ".", ",", 1)
		}
	}

	header := []string{
		l.Date, l.Vendor, l.Description, l.InvoiceNumber, l.BudgetKey, l.BudgetItem, l.Category,
		l.Net, l.VATRate, l.VAT, l.Gross, l.PaymentStatus, l.DueDate, l.PaidAt, l.PaymentMethod, l.PaidBy,
		l.ReviewStatus, l.Source, l.Documents, l.Expense,
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("writing CSV: %w", err)
	}

	text := func(value *string) string {
		if value == nil {
			return ""
		}

		return *value
	}

	for _, line := range expenseLines(data) {
		expense := line.expense
		key, _ := budgetKey(data, expense.EventBudgetItemID)

		err := writer.Write([]string{
			text(expense.Date), expense.VendorName, expense.Description, expense.InvoiceNumber, key,
			expense.BudgetItemName, data.Categories[expense.EventBudgetItemID],
			decimal(line.net, 2), decimal(int64(line.rateBP), 2), decimal(line.tax, 2), //nolint:mnd // cents, %
			decimal(line.net+line.tax, 2), //nolint:mnd // cents
			expense.PaymentStatus, text(expense.DueDate), text(expense.PaidAt), expense.PaymentMethod,
			userName(data.Users, expense.PaidByID), expense.ReviewStatus, expense.Source,
			receiptPaths(expense), fmt.Sprint(expense.ID),
		})
		if err != nil {
			return fmt.Errorf("writing CSV: %w", err)
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return fmt.Errorf("writing CSV: %w", err)
	}

	return nil
}

// WriteZIP writes the accountant ZIP: the workbook, the expenses CSV and every receipt (originals of scans
// under documents/originals), under the paths the workbook names.
func WriteZIP(out io.Writer, data *store.ExportData, options Options, open OpenDocument) error {
	archive := zip.NewWriter(out)
	base := FileBaseName(data.Event)

	workbook, err := archive.Create(base + ".xlsx")
	if err != nil {
		return fmt.Errorf("writing ZIP: %w", err)
	}

	if err := Workbook(data, options).Write(workbook); err != nil {
		return err
	}

	expensesCSV, err := archive.Create(base + "-expenses.csv")
	if err != nil {
		return fmt.Errorf("writing ZIP: %w", err)
	}

	if err := WriteCSV(expensesCSV, data, options); err != nil {
		return err
	}

	for i := range data.Expenses {
		expense := &data.Expenses[i]

		for j := range expense.Documents {
			if err := addDocument(archive, expense, &expense.Documents[j], open); err != nil {
				return err
			}
		}
	}

	if err := archive.Close(); err != nil {
		return fmt.Errorf("writing ZIP: %w", err)
	}

	return nil
}

func addDocument(archive *zip.Writer, expense *store.Expense, document *store.Document, open OpenDocument) error {
	file, err := open(document)
	if err != nil {
		return fmt.Errorf("opening document %d: %w", document.ID, err)
	}

	defer func() { _ = file.Close() }()

	// Receipts are mostly JPEG and PDF, which do not compress further: stored, not deflated.
	writer, err := archive.CreateHeader(&zip.FileHeader{Name: DocumentPath(expense, document), Method: zip.Store})
	if err != nil {
		return fmt.Errorf("writing ZIP: %w", err)
	}

	if _, err := io.Copy(writer, file); err != nil {
		return fmt.Errorf("copying document %d: %w", document.ID, err)
	}

	return nil
}
