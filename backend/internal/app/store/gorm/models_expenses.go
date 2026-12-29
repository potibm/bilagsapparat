//nolint:lll // struct tags are more readable on one line
package gorm

import (
	"time"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

// Review status of an expense: submitted → reviewed or rejected; "reopen" goes back to submitted. Reviewed and
// rejected expenses are read-only. Rejected ones count neither as actual nor as "to transfer".
const (
	ReviewSubmitted = "submitted"
	ReviewReviewed  = "reviewed"
	ReviewRejected  = "rejected"
)

// Payment status of an expense. Invoices: invoice_open → invoice_paid. Paid by a member:
// reimbursement_pending → reimbursed. Paid by the organization directly: paid_by_org.
const (
	PaymentInvoiceOpen          = "invoice_open"
	PaymentInvoicePaid          = "invoice_paid"
	PaymentPaidByOrg            = "paid_by_org"
	PaymentReimbursementPending = "reimbursement_pending"
	PaymentReimbursed           = "reimbursed"
)

// Source of an expense.
const (
	SourceApp    = "app"
	SourceImport = "import"
)

// Expense is one receipt or invoice, assigned to exactly one event budget item. Gross and net are kept in
// sync with the tax lines (net = Σ line net, gross = Σ line net + tax), so sums need no join.
type Expense struct {
	GormModel
	AuditModel

	EventID           int64            `json:"event_id"             gorm:"not null;index"`
	EventBudgetItemID int64            `json:"event_budget_item_id" gorm:"not null;index"`
	EventBudgetItem   *EventBudgetItem `json:"-"                    gorm:"constraint:OnDelete:RESTRICT"`
	VendorID          *int64           `json:"vendor_id"            gorm:"index"`
	Vendor            *Vendor          `json:"-"                    gorm:"constraint:OnDelete:RESTRICT"`
	Description       string           `json:"description"`
	InvoiceNumber     string           `json:"invoice_number"`
	Date              *string          `json:"date"                 gorm:"type:varchar(10)"`
	DueDate           *string          `json:"due_date"             gorm:"type:varchar(10)"`
	GrossAmount       int64            `json:"gross_amount"         gorm:"not null"`
	NetAmount         int64            `json:"net_amount"           gorm:"not null"`
	ReviewStatus      string           `json:"review_status"        gorm:"not null;index"`
	ReviewNote        string           `json:"review_note"`
	ReviewedAt        *time.Time       `json:"reviewed_at"`
	ReviewedBy        string           `json:"reviewed_by"`
	PaymentStatus     string           `json:"payment_status"       gorm:"not null;index"`
	PaymentMethod     string           `json:"payment_method"`
	PaidAt            *string          `json:"paid_at"              gorm:"type:varchar(10)"`
	PayeeIBAN         string           `json:"payee_iban"           gorm:"column:payee_iban"`
	PaymentReference  string           `json:"payment_reference"`
	SubmittedByID     *int64           `json:"submitted_by_id"      gorm:"index"`
	PaidByID          *int64           `json:"paid_by_id"           gorm:"index"`
	PayoutSnapshot    *PayoutSnapshot  `json:"payout_snapshot"      gorm:"serializer:json"`
	Source            string           `json:"source"               gorm:"not null;index"`
	ImportRef         string           `json:"-"                    gorm:"index"`
	BudgetItemName    string           `json:"budget_item_name"     gorm:"-"`
	VendorName        string           `json:"vendor_name"          gorm:"-"`
	SubmittedByName   string           `json:"submitted_by_name"    gorm:"-"`
	TaxLines          []ExpenseTaxLine `json:"tax_lines"            gorm:"constraint:OnDelete:CASCADE"`
	Documents         []Document       `json:"documents"            gorm:"constraint:OnDelete:RESTRICT"`
}

// Vendor is a supplier in the master data. Expenses refer to it, so suppliers that come back every year
// (venue, toilets, licensing, rental) stay one record: their IBAN is reused, their usual budget item is
// suggested and the same invoice number cannot be booked twice.
type Vendor struct {
	GormModel
	AuditModel

	Name                string `json:"name"                   gorm:"not null"`
	NameKey             string `json:"-"                      gorm:"not null;uniqueIndex:idx_vendor_name,where:deleted_at IS NULL"`
	IBAN                string `json:"iban"                   gorm:"column:iban"`
	PayeeName           string `json:"payee_name"`
	DefaultBudgetItemID *int64 `json:"default_budget_item_id" gorm:"index"`
	Notes               string `json:"notes"`
	ExpenseCount        int64  `json:"expense_count"          gorm:"-"`
}

// ExpenseTaxLine is one VAT rate of an expense. Lines are replaced as a whole when the expense is saved.
type ExpenseTaxLine struct {
	ID        int64 `json:"id"          gorm:"primaryKey"`
	ExpenseID int64 `json:"-"           gorm:"not null;index"`
	TaxRateBP int   `json:"tax_rate_bp" gorm:"column:tax_rate_bp;not null"`
	NetAmount int64 `json:"net_amount"  gorm:"not null"`
	TaxAmount int64 `json:"tax_amount"  gorm:"not null"`
}

// PayoutSnapshot are the payout details copied from the member's profile when a reimbursement is requested.
type PayoutSnapshot struct {
	IBAN   string `json:"iban"`
	Name   string `json:"name"`
	Paypal string `json:"paypal"`
}

// DocumentKindOriginal marks the unprocessed photo kept next to a scanned (cropped and straightened) receipt.
// It is archived but does not count as receipt on its own; every other kind ("" for older rows) is a receipt.
const DocumentKindOriginal = "original"

// Document is an uploaded file, stored unchanged under data/uploads and only served through authenticated
// endpoints. It is never overwritten or deleted, only voided. A scanned receipt points to its original photo.
type Document struct {
	GormModel
	AuditModel

	ExpenseID   *int64           `json:"expense_id"   gorm:"index"`
	Kind        string           `json:"kind"         gorm:"index"`
	OriginalID  *int64           `json:"original_id"`
	EventID     *int64           `json:"event_id"     gorm:"index"`
	FileName    string           `json:"file_name"    gorm:"not null"`
	ContentType string           `json:"content_type" gorm:"not null"`
	Size        int64            `json:"size"         gorm:"not null"`
	SHA256      string           `json:"sha256"       gorm:"column:sha256;not null;index"`
	StoragePath string           `json:"-"            gorm:"not null"`
	VoidedAt    *time.Time       `json:"voided_at"`
	VoidReason  string           `json:"void_reason"`
	EInvoice    *domain.EInvoice `json:"einvoice"     gorm:"column:einvoice;serializer:json"`
}

// IsSettled reports whether an invoice or reimbursement has been transferred ("mark as paid").
func IsSettled(paymentStatus string) bool {
	return paymentStatus == PaymentInvoicePaid || paymentStatus == PaymentReimbursed
}

// SettledStatus is the status after the transfer of an open invoice or pending reimbursement ("" otherwise).
func SettledStatus(paymentStatus string) string {
	switch paymentStatus {
	case PaymentInvoiceOpen:
		return PaymentInvoicePaid
	case PaymentReimbursementPending:
		return PaymentReimbursed
	default:
		return ""
	}
}

// OpenStatus is the status before the transfer of a paid invoice or reimbursement ("" otherwise).
func OpenStatus(paymentStatus string) string {
	switch paymentStatus {
	case PaymentInvoicePaid:
		return PaymentInvoiceOpen
	case PaymentReimbursed:
		return PaymentReimbursementPending
	default:
		return ""
	}
}

// IsPaid reports whether the money has left the organization (for the "to transfer" list).
func (e *Expense) IsPaid() bool {
	switch e.PaymentStatus {
	case PaymentInvoiceOpen, PaymentReimbursementPending:
		return false
	default:
		return true
	}
}
