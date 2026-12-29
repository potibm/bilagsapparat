package gorm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

var (
	// ErrInvalidExpense means the expense is inconsistent (e.g. no tax lines, negative amounts).
	ErrInvalidExpense = errors.New("invalid expense")
	// ErrDuplicateInvoice means the vendor's invoice number is already booked on another expense.
	ErrDuplicateInvoice = errors.New("this vendor's invoice number is already booked")
)

var expenseListSpec = listSpec{
	sortFields: map[string]string{
		"id":             "id",
		"date":           "date",
		"due_date":       "due_date IS NULL, due_date", // without due date last
		"gross_amount":   "gross_amount",
		"net_amount":     "net_amount",
		"review_status":  "review_status",
		"payment_status": "payment_status",
		"created_at":     "created_at",
	},
	filterFields: map[string]string{
		"event_id":             "event_id",
		"event_budget_item_id": "event_budget_item_id",
		"review_status":        "review_status",
		"payment_status":       "payment_status",
		"payment_method":       "payment_method",
		"submitted_by_id":      "submitted_by_id",
		"source":               "source",
		"vendor_id":            "vendor_id",
	},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		// Receipts the accountant will ask for: app expenses without a (non-voided) document.
		"missing_receipt": func(query *gorm.DB, value string) *gorm.DB {
			if value != "true" {
				return query
			}

			return query.Where("source = ? AND review_status <> ? AND NOT EXISTS (SELECT 1 FROM documents d "+
				"WHERE d.expense_id = expenses.id AND d.voided_at IS NULL AND d.deleted_at IS NULL "+
				"AND COALESCE(d.kind, '') <> ?)", SourceApp, ReviewRejected, DocumentKindOriginal)
		},
		// Reviewed open invoices and reimbursements: the "to transfer" list.
		"to_transfer": func(query *gorm.DB, value string) *gorm.DB {
			if value != "true" {
				return query
			}

			return query.Where("payment_status IN ? AND review_status = ?",
				[]string{PaymentInvoiceOpen, PaymentReimbursementPending}, ReviewReviewed)
		},
		// Open invoices and reimbursements that still wait for the review (not yet "to transfer").
		"open_unreviewed": func(query *gorm.DB, value string) *gorm.DB {
			if value != "true" {
				return query
			}

			return query.Where("payment_status IN ? AND review_status = ?",
				[]string{PaymentInvoiceOpen, PaymentReimbursementPending}, ReviewSubmitted)
		},
		"q": func(query *gorm.DB, value string) *gorm.DB {
			like := "%" + strings.ToLower(value) + "%"

			return query.Where("LOWER(description) LIKE ? OR LOWER(invoice_number) LIKE ? OR vendor_id IN "+
				"(SELECT id FROM vendors WHERE name_key LIKE ? AND deleted_at IS NULL)", like, like, like)
		},
	},
	preloads:    []string{"TaxLines", "Documents"},
	defaultSort: "id",
}

func (s *Store) ListExpenses(ctx context.Context, q ListQuery) ([]Expense, int64, error) {
	expenses, total, err := listRecords[Expense](ctx, s.db, q, expenseListSpec)
	if err != nil {
		return nil, 0, err
	}

	pointers := make([]*Expense, 0, len(expenses))
	for i := range expenses {
		pointers = append(pointers, &expenses[i])
	}

	if err := s.fillExpenseNames(ctx, pointers); err != nil {
		return nil, 0, err
	}

	return expenses, total, nil
}

func (s *Store) GetExpense(ctx context.Context, id int64) (*Expense, error) {
	var expense Expense
	if err := s.db.WithContext(ctx).Preload("TaxLines").Preload("Documents").First(&expense, id).Error; err != nil {
		return nil, translateError(err)
	}

	if err := s.fillExpenseNames(ctx, []*Expense{&expense}); err != nil {
		return nil, err
	}

	return &expense, nil
}

// CreateExpense stores the expense with its tax lines. The event is taken from the budget item.
func (s *Store) CreateExpense(ctx context.Context, expense *Expense) error {
	if err := s.prepareExpense(ctx, expense); err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).Omit("Documents").Create(expense).Error; err != nil {
		return translateError(err)
	}

	return s.fillExpenseNames(ctx, []*Expense{expense})
}

// UpdateExpense saves the expense and replaces its tax lines.
func (s *Store) UpdateExpense(ctx context.Context, expense *Expense) error {
	if err := s.prepareExpense(ctx, expense); err != nil {
		return err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("TaxLines", "Documents").Save(expense).Error; err != nil {
			return translateError(err)
		}

		if err := tx.Where("expense_id = ?", expense.ID).Delete(&ExpenseTaxLine{}).Error; err != nil {
			return fmt.Errorf("replacing tax lines: %w", err)
		}

		for i := range expense.TaxLines {
			expense.TaxLines[i].ID = 0
			expense.TaxLines[i].ExpenseID = expense.ID
		}

		if err := tx.Create(&expense.TaxLines).Error; err != nil {
			return fmt.Errorf("replacing tax lines: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	return s.fillExpenseNames(ctx, []*Expense{expense})
}

// expenseStateColumns are the columns the status actions (review, reopen, pay, unpay) change.
var expenseStateColumns = []string{
	"review_status", "review_note", "reviewed_at", "reviewed_by", "payment_status", "paid_at",
}

// SaveExpenseState saves only the review and payment state of the expense (the status actions).
func (s *Store) SaveExpenseState(ctx context.Context, expense *Expense) error {
	err := s.db.WithContext(ctx).Model(expense).Select(expenseStateColumns).Updates(expense).Error
	if err != nil {
		return translateError(err)
	}

	return s.fillExpenseNames(ctx, []*Expense{expense})
}

// DeleteExpense soft-deletes the expense. Its documents stay (they are never deleted).
func (s *Store) DeleteExpense(ctx context.Context, id int64) error {
	return translateError(s.db.WithContext(ctx).Delete(&Expense{}, id).Error)
}

// prepareExpense checks the references and the tax lines and derives event, net and gross.
func (s *Store) prepareExpense(ctx context.Context, expense *Expense) error {
	item, err := getRecord[EventBudgetItem](ctx, s.db, expense.EventBudgetItemID)
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%w: event budget item %d", ErrInvalidReference, expense.EventBudgetItemID)
	}

	if err != nil {
		return err
	}

	expense.EventID = item.EventID

	if err := s.ensureVendorInvoiceUnique(ctx, expense); err != nil {
		return err
	}

	if len(expense.TaxLines) == 0 {
		return fmt.Errorf("%w: at least one tax line is required", ErrInvalidExpense)
	}

	var net, gross int64

	for _, line := range expense.TaxLines {
		if line.NetAmount < 0 || line.TaxAmount < 0 || line.TaxRateBP < 0 {
			return fmt.Errorf("%w: negative amounts or rates", ErrInvalidExpense)
		}

		net += line.NetAmount
		gross += line.NetAmount + line.TaxAmount
	}

	expense.NetAmount = net
	expense.GrossAmount = gross

	return nil
}

// ensureVendorInvoiceUnique rejects a second expense with the same vendor and invoice number.
func (s *Store) ensureVendorInvoiceUnique(ctx context.Context, expense *Expense) error {
	if expense.VendorID == nil || strings.TrimSpace(expense.InvoiceNumber) == "" {
		return nil
	}

	if err := ensureExists[Vendor](ctx, s, "vendor", *expense.VendorID); err != nil {
		return err
	}

	var count int64

	err := s.db.WithContext(ctx).Model(&Expense{}).
		Where("vendor_id = ? AND LOWER(invoice_number) = LOWER(?) AND id <> ?",
			*expense.VendorID, strings.TrimSpace(expense.InvoiceNumber), expense.ID).
		Count(&count).Error
	if err != nil {
		return fmt.Errorf("checking invoice number: %w", err)
	}

	if count > 0 {
		return ErrDuplicateInvoice
	}

	return nil
}

// actuals sums the expenses per event budget item, on the configured amount basis.
func (s *Store) actuals(ctx context.Context, itemIDs []int64) (map[int64]int64, error) {
	result := make(map[int64]int64, len(itemIDs))
	if len(itemIDs) == 0 {
		return result, nil
	}

	column := "net_amount"
	if s.amountBasis == "gross" {
		column = "gross_amount"
	}

	var rows []struct {
		EventBudgetItemID int64
		Total             int64
	}

	err := s.db.WithContext(ctx).Model(&Expense{}).
		Select("event_budget_item_id, SUM("+column+") AS total").
		Where("event_budget_item_id IN ? AND review_status <> ?", itemIDs, ReviewRejected).
		Group("event_budget_item_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("summing expenses: %w", err)
	}

	for _, row := range rows {
		result[row.EventBudgetItemID] = row.Total
	}

	return result, nil
}

// fillActuals sets Actual and Effective of the given event budget items.
func (s *Store) fillActuals(ctx context.Context, items []*EventBudgetItem) error {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}

	totals, err := s.actuals(ctx, ids)
	if err != nil {
		return err
	}

	names, err := s.budgetItemNames(ctx, ids)
	if err != nil {
		return err
	}

	for _, item := range items {
		item.Actual = totals[item.ID]
		item.ComputeEffective()
		item.Key = names[item.ID].Key
		item.Name = names[item.ID].Name
	}

	return nil
}

type budgetItemName struct {
	ID   int64
	Key  string
	Name string
}

// budgetItemNames returns key and name of the master budget item behind each event budget item.
func (s *Store) budgetItemNames(ctx context.Context, eventBudgetItemIDs []int64) (map[int64]budgetItemName, error) {
	result := make(map[int64]budgetItemName, len(eventBudgetItemIDs))
	if len(eventBudgetItemIDs) == 0 {
		return result, nil
	}

	var rows []budgetItemName

	err := s.db.WithContext(ctx).
		Table("event_budget_items e").
		Select(`e.id, m."key", m.name`).
		Joins("JOIN master_budget_items m ON m.id = e.master_budget_item_id").
		Where("e.id IN ?", eventBudgetItemIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("loading budget item names: %w", err)
	}

	for _, row := range rows {
		result[row.ID] = row
	}

	return result, nil
}

// fillExpenseNames sets the budget item name of each expense.
func (s *Store) fillExpenseNames(ctx context.Context, expenses []*Expense) error {
	ids := make([]int64, 0, len(expenses))
	for _, expense := range expenses {
		ids = append(ids, expense.EventBudgetItemID)
	}

	names, err := s.budgetItemNames(ctx, ids)
	if err != nil {
		return err
	}

	vendorIDs := make([]int64, 0, len(expenses))

	for _, expense := range expenses {
		expense.BudgetItemName = names[expense.EventBudgetItemID].Name

		if expense.VendorID != nil {
			vendorIDs = append(vendorIDs, *expense.VendorID)
		}
	}

	if err := s.fillSubmitterNames(ctx, expenses); err != nil {
		return err
	}

	if len(vendorIDs) == 0 {
		return nil
	}

	var vendors []Vendor
	if err := s.db.WithContext(ctx).Unscoped().Where("id IN ?", vendorIDs).Find(&vendors).Error; err != nil {
		return fmt.Errorf("loading vendor names: %w", err)
	}

	vendorNames := make(map[int64]string, len(vendors))
	for _, vendor := range vendors {
		vendorNames[vendor.ID] = vendor.Name
	}

	for _, expense := range expenses {
		if expense.VendorID != nil {
			expense.VendorName = vendorNames[*expense.VendorID]
		}
	}

	return nil
}

func (s *Store) fillSubmitterNames(ctx context.Context, expenses []*Expense) error {
	ids := []int64{}

	for _, expense := range expenses {
		if expense.SubmittedByID != nil {
			ids = append(ids, *expense.SubmittedByID)
		}
	}

	names, err := s.userNames(ctx, ids)
	if err != nil {
		return err
	}

	for _, expense := range expenses {
		if expense.SubmittedByID != nil {
			expense.SubmittedByName = names[*expense.SubmittedByID]
		}
	}

	return nil
}

// CreateDocument stores the metadata of an uploaded file.
func (s *Store) CreateDocument(ctx context.Context, document *Document) error {
	return translateError(s.db.WithContext(ctx).Create(document).Error)
}

func (s *Store) GetDocument(ctx context.Context, id int64) (*Document, error) {
	return getRecord[Document](ctx, s.db, id)
}

// DocumentEventID is the event of the expense a document belongs to.
func (s *Store) DocumentEventID(ctx context.Context, documentID int64) (int64, error) {
	var eventID int64

	result := s.db.WithContext(ctx).Model(&Document{}).
		Joins("JOIN expenses ON expenses.id = documents.expense_id").
		Where("documents.id = ?", documentID).
		Select("expenses.event_id").
		Scan(&eventID)
	if result.Error != nil {
		return 0, fmt.Errorf("looking up the event of document %d: %w", documentID, result.Error)
	}

	if result.RowsAffected == 0 {
		return 0, ErrNotFound
	}

	return eventID, nil
}

// DocumentsBySHA256 returns the non-voided documents with that content hash (duplicate detection).
func (s *Store) DocumentsBySHA256(ctx context.Context, sha string) ([]Document, error) {
	var documents []Document

	err := s.db.WithContext(ctx).Where("sha256 = ? AND voided_at IS NULL", sha).Find(&documents).Error
	if err != nil {
		return nil, fmt.Errorf("looking up documents: %w", err)
	}

	return documents, nil
}

// VoidDocument marks a document as void; the file stays. The original photo of a scan is voided with it.
func (s *Store) VoidDocument(ctx context.Context, id int64, reason string) (*Document, error) {
	document, err := s.GetDocument(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.voidOne(ctx, document, reason); err != nil {
		return nil, err
	}

	if document.OriginalID != nil {
		original, err := s.GetDocument(ctx, *document.OriginalID)
		if err != nil {
			return nil, err
		}

		if err := s.voidOne(ctx, original, reason); err != nil {
			return nil, err
		}
	}

	return document, nil
}

func (s *Store) voidOne(ctx context.Context, document *Document, reason string) error {
	if document.VoidedAt != nil {
		return nil
	}

	now := s.db.NowFunc()
	document.VoidedAt = &now
	document.VoidReason = reason

	return translateError(s.db.WithContext(ctx).Save(document).Error)
}

// CaptureEvent is the event receipts are captured for: the running one, else the newest in planning, else
// the newest being closed. Locked events never are. Returns ErrNotFound when there is none.
func (s *Store) CaptureEvent(ctx context.Context) (*Event, error) {
	var event Event

	err := s.db.WithContext(ctx).
		Where("status <> ?", EventStatusLocked).
		Order(clauseStatusOrder).
		Order("year DESC, id DESC").
		First(&event).Error
	if err != nil {
		return nil, translateError(err)
	}

	return &event, nil
}

const clauseStatusOrder = "CASE status WHEN 'running' THEN 0 WHEN 'planning' THEN 1 ELSE 2 END"

// BudgetItemOption is an event budget item as offered in quick capture.
type BudgetItemOption struct {
	ID           int64  `json:"id"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	CategoryID   int64  `json:"category_id"`
	CategoryName string `json:"category_name"`
	IsFallback   bool   `json:"is_fallback"`
}

// BudgetItemOptions lists the event's budget items, grouped by category (in category order).
func (s *Store) BudgetItemOptions(ctx context.Context, eventID int64) ([]BudgetItemOption, error) {
	options := []BudgetItemOption{}

	err := s.db.WithContext(ctx).
		Table("event_budget_items e").
		Select(`e.id, m."key", m.name, c.id AS category_id, c.name AS category_name, m.is_fallback`).
		Joins("JOIN master_budget_items m ON m.id = e.master_budget_item_id AND m.deleted_at IS NULL").
		Joins("JOIN master_categories c ON c.id = m.category_id AND c.deleted_at IS NULL").
		Where("e.event_id = ? AND e.deleted_at IS NULL", eventID).
		Order("c.position, c.name, m.is_fallback, m.name").
		Scan(&options).Error
	if err != nil {
		return nil, fmt.Errorf("listing budget items: %w", err)
	}

	return options, nil
}
