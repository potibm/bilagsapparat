package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// TaxLineRequest is one VAT rate of an expense. Without tax_amount the VAT is computed from net and rate.
type TaxLineRequest struct {
	TaxRateBP int    `json:"tax_rate_bp" binding:"gte=0,lte=10000"`
	NetAmount int64  `json:"net_amount"  binding:"gte=0"`
	TaxAmount *int64 `json:"tax_amount"  binding:"omitempty,gte=0"`
}

// ExpenseRequest is the admin's view of an expense. Without tax lines, gross_amount is split at the default
// VAT rate (like quick capture does). Review and transfer are separate actions (see handlers_admin_expense_status.go):
// the payment status here only chooses how the expense is paid (invoice, by the organization, by a member).
type ExpenseRequest struct {
	EventBudgetItemID int64            `json:"event_budget_item_id" binding:"required,gt=0"`
	VendorID          *int64           `json:"vendor_id"            binding:"omitempty,gt=0"`
	Description       string           `json:"description"          binding:"max=500"`
	InvoiceNumber     string           `json:"invoice_number"       binding:"max=100"`
	Date              *string          `json:"date"                 binding:"omitempty,datetime=2006-01-02"`
	DueDate           *string          `json:"due_date"             binding:"omitempty,datetime=2006-01-02"`
	GrossAmount       int64            `json:"gross_amount"         binding:"gte=0"`
	PaymentStatus     string           `json:"payment_status"       binding:"required,oneof=invoice_open invoice_paid paid_by_org reimbursement_pending reimbursed"` //nolint:lll // one validation tag
	PaymentMethod     string           `json:"payment_method"`
	PayeeIBAN         string           `json:"payee_iban"`
	PaymentReference  string           `json:"payment_reference"    binding:"max=140"`
	TaxLines          []TaxLineRequest `json:"tax_lines"            binding:"dive"`
}

func (h *Handler) listExpenses(c *gin.Context) {
	expenses, total, err := h.store.ListExpenses(c.Request.Context(), parseListQuery(c))
	h.respondList(c, expenses, total, err)
}

func (h *Handler) getExpense(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, expense)
}

func (h *Handler) createExpense(c *gin.Context) {
	var request ExpenseRequest
	if !bind(c, &request) {
		return
	}

	expense := store.Expense{ReviewStatus: store.ReviewSubmitted, Source: store.SourceApp}
	if !h.applyExpenseRequest(c, &request, &expense) {
		return
	}

	if err := h.store.CreateExpense(c.Request.Context(), &expense); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, expense)
}

func (h *Handler) updateExpense(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request ExpenseRequest
	if !bind(c, &request) {
		return
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if !ensureAppExpense(c, expense) {
		return
	}

	if expense.ReviewStatus != store.ReviewSubmitted {
		respondProblem(c, http.StatusConflict, "the expense has been "+expense.ReviewStatus+"; reopen it to edit")

		return
	}

	// Moving an expense must respect the lock of the event it leaves.
	if !h.ensureEventEditable(c, expense.EventID) || !h.applyExpenseRequest(c, &request, expense) {
		return
	}

	if err := h.store.UpdateExpense(c.Request.Context(), expense); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, expense)
}

func (h *Handler) deleteExpense(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if expense.Source == store.SourceIncome {
		respondProblem(c, http.StatusConflict, "fees are booked from their income source; change it there")

		return
	}

	if !h.ensureEventEditable(c, expense.EventID) {
		return
	}

	if err := h.store.DeleteExpense(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// applyExpenseRequest validates the request against the configuration and copies it onto the expense.
func (h *Handler) applyExpenseRequest(c *gin.Context, r *ExpenseRequest, expense *store.Expense) bool {
	lines, ok := h.taxLines(c, r.TaxLines, r.GrossAmount)
	if !ok || !validPaymentChange(c, expense.PaymentStatus, r.PaymentStatus) ||
		!h.validPayment(c, r.PaymentStatus, r.PaymentMethod) {
		return false
	}

	item, err := h.store.GetEventBudgetItem(c.Request.Context(), r.EventBudgetItemID)
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "unknown event budget item")

		return false
	}

	if !h.ensureEventEditable(c, item.EventID) {
		return false
	}

	expense.EventBudgetItemID = r.EventBudgetItemID
	expense.VendorID = r.VendorID
	expense.Description = strings.TrimSpace(r.Description)
	expense.InvoiceNumber = strings.TrimSpace(r.InvoiceNumber)
	expense.Date = emptyToNil(r.Date)
	expense.DueDate = emptyToNil(r.DueDate)
	expense.PaymentStatus = r.PaymentStatus
	expense.PaymentMethod = r.PaymentMethod
	expense.PayeeIBAN = domain.NormalizeIBAN(r.PayeeIBAN)
	expense.PaymentReference = strings.TrimSpace(r.PaymentReference)
	expense.TaxLines = lines

	return h.applyVendorDefaults(c, expense)
}

// validPaymentChange keeps transfers out of the form: a paid invoice or reimbursement keeps its status (use
// "mark as unpaid"), and an open one becomes paid only through "mark as paid".
func validPaymentChange(c *gin.Context, current, requested string) bool {
	switch {
	case store.IsSettled(current) && requested != current:
		respondProblem(c, http.StatusConflict, "the expense has been paid; mark it as unpaid first")

		return false
	case !store.IsSettled(current) && store.IsSettled(requested):
		respondProblem(c, http.StatusBadRequest, "use \"mark as paid\" to record a transfer")

		return false
	default:
		return true
	}
}

// ensureAppExpense rejects changes to imported expenses (they are replaced by re-running the import).
func ensureAppExpense(c *gin.Context, expense *store.Expense) bool {
	switch expense.Source {
	case store.SourceImport:
		respondProblem(c, http.StatusConflict, "imported expenses are read-only; re-run the import instead")

		return false
	case store.SourceIncome:
		respondProblem(c, http.StatusConflict, "fees are booked from their income source; change it there")

		return false
	default:
		return true
	}
}

// applyVendorDefaults takes the payee IBAN from the vendor's master data while the expense has none.
func (h *Handler) applyVendorDefaults(c *gin.Context, expense *store.Expense) bool {
	if expense.VendorID == nil {
		return true
	}

	vendor, err := h.store.GetVendor(c.Request.Context(), *expense.VendorID)
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "unknown vendor")

		return false
	}

	if expense.PayeeIBAN == "" {
		expense.PayeeIBAN = vendor.IBAN
	}

	return true
}

// taxLines checks the rates against the configuration and fills missing VAT amounts.
func (h *Handler) taxLines(c *gin.Context, requested []TaxLineRequest, gross int64) ([]store.ExpenseTaxLine, bool) {
	allowed := h.cfg.Tax.VATRatesBasisPoints()

	if len(requested) == 0 {
		if gross <= 0 {
			respondProblem(c, http.StatusBadRequest, "either tax_lines or gross_amount is required")

			return nil, false
		}

		rate := config.PercentToBasisPoints(h.cfg.Tax.DefaultVATRate)
		net, tax := domain.SplitGross(gross, rate)

		return []store.ExpenseTaxLine{{TaxRateBP: rate, NetAmount: net, TaxAmount: tax}}, true
	}

	lines := make([]store.ExpenseTaxLine, 0, len(requested))

	for _, line := range requested {
		if !slices.Contains(allowed, line.TaxRateBP) {
			respondProblem(c, http.StatusBadRequest, "tax rate is not one of the configured VAT rates")

			return nil, false
		}

		tax := domain.TaxFromNet(line.NetAmount, line.TaxRateBP)
		if line.TaxAmount != nil {
			tax = *line.TaxAmount
		}

		lines = append(lines, store.ExpenseTaxLine{
			TaxRateBP: line.TaxRateBP, NetAmount: line.NetAmount, TaxAmount: tax,
		})
	}

	return lines, true
}

// validPayment enforces the configured payment methods and the reimbursements module.
func (h *Handler) validPayment(c *gin.Context, status, method string) bool {
	switch {
	case (status == store.PaymentReimbursementPending || status == store.PaymentReimbursed) &&
		!h.cfg.Modules.Reimbursements:
		respondProblem(c, http.StatusBadRequest, "reimbursements are switched off for this instance")

		return false
	case status == store.PaymentPaidByOrg && method == "":
		respondProblem(c, http.StatusBadRequest, "payment_method is required when paid by the organization")

		return false
	case method != "" && !h.knownPaymentMethod(method):
		respondProblem(c, http.StatusBadRequest, "payment_method is not one of the configured payment methods")

		return false
	default:
		return true
	}
}

func (h *Handler) knownPaymentMethod(key string) bool {
	for _, method := range h.cfg.PaymentMethods {
		if method.Key == key {
			return true
		}
	}

	return false
}

func (h *Handler) uploadExpenseDocument(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	header, originalHeader, err := h.uploadedFiles(c)
	if err != nil {
		h.respondUploadError(c, err)

		return
	}

	if header == nil {
		respondProblem(c, http.StatusBadRequest, "multipart field \"file\" is required")

		return
	}

	response, err := h.attachUpload(c.Request.Context(), header, originalHeader, expense.ID)
	if err != nil {
		h.respondUploadError(c, err)

		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *Handler) getDocumentFile(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	document, err := h.store.GetDocument(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.serveDocument(c, document)
}

// VoidRequest gives the reason a document is voided (e.g. "wrong file").
type VoidRequest struct {
	Reason string `json:"reason" binding:"required,max=200"`
}

// voidDocument takes a document out of the books. Unlike an upload (a receipt may arrive late), this is refused
// for a locked event.
func (h *Handler) voidDocument(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request VoidRequest
	if !bind(c, &request) {
		return
	}

	if !h.ensureDocumentEditable(c, id) {
		return
	}

	document, err := h.store.VoidDocument(c.Request.Context(), id, request.Reason)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, document)
}

// ensureDocumentEditable is ensureEventEditable for the event of the document's expense.
func (h *Handler) ensureDocumentEditable(c *gin.Context, documentID int64) bool {
	document, err := h.store.GetDocument(c.Request.Context(), documentID)
	if err != nil {
		h.respondStoreError(c, err)

		return false
	}

	if document.ExpenseID == nil {
		return true
	}

	expense, err := h.store.GetExpense(c.Request.Context(), *document.ExpenseID)
	if err != nil {
		h.respondStoreError(c, err)

		return false
	}

	return h.ensureEventEditable(c, expense.EventID)
}
