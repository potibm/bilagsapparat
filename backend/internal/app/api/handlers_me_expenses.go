package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// Who paid, as chosen in quick capture.
const (
	paidByMe      = "me"
	paidByOrg     = "org"
	paidByInvoice = "invoice"
)

// currentUser returns the caller's user record (synced by the user middleware).
func (h *Handler) currentUser(c *gin.Context) (*store.User, bool) {
	identity, ok := domain.IdentityFromContext(c.Request.Context())
	if !ok {
		respondProblem(c, http.StatusUnauthorized, "authentication required")

		return nil, false
	}

	user, err := h.store.GetUserBySubject(c.Request.Context(), identity.Subject)
	if err != nil {
		h.respondStoreError(c, err)

		return nil, false
	}

	return user, true
}

// getCaptureContext returns the event receipts are captured for and its budget items to choose from.
func (h *Handler) getCaptureContext(c *gin.Context) {
	event, err := h.store.CaptureEvent(c.Request.Context())
	if errors.Is(err, store.ErrNotFound) {
		respondProblem(c, http.StatusNotFound, "there is no event to capture receipts for")

		return
	}

	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	options, err := h.store.BudgetItemOptions(c.Request.Context(), event.ID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"event":        gin.H{"id": event.ID, "name": event.Name, "status": event.Status},
		"budget_items": options,
	})
}

// captureRequest are the form fields of quick capture (multipart, the photo in "file").
type captureRequest struct {
	EventBudgetItemID int64  `form:"event_budget_item_id" binding:"required,gt=0"`
	GrossAmount       int64  `form:"gross_amount"         binding:"required,gt=0"`
	PaidBy            string `form:"paid_by"              binding:"required,oneof=me org invoice"`
	PaymentMethod     string `form:"payment_method"`
	DueDate           string `form:"due_date"             binding:"omitempty,datetime=2006-01-02"`
	Date              string `form:"date"                 binding:"omitempty,datetime=2006-01-02"`
	Description       string `form:"description"          binding:"max=500"`
}

// captureExpense is quick capture: amount from the receipt, budget item, who paid, optional photo.
func (h *Handler) captureExpense(c *gin.Context) {
	user, ok := h.currentUser(c)
	if !ok {
		return
	}

	var request captureRequest
	if err := c.ShouldBind(&request); err != nil {
		respondProblem(c, http.StatusBadRequest, "Invalid request: "+err.Error())

		return
	}

	expense, ok := h.newCapturedExpense(c, &request, user)
	if !ok {
		return
	}

	// Validate the files before anything is stored.
	header, originalHeader, err := h.uploadedFiles(c)
	if err != nil {
		h.respondUploadError(c, err)

		return
	}

	if err := h.store.CreateExpense(c.Request.Context(), expense); err != nil {
		h.respondStoreError(c, err)

		return
	}

	response := gin.H{"expense": expense, "document": nil, "duplicate_of": []store.Document{}}

	if header != nil {
		upload, err := h.attachUpload(c.Request.Context(), header, originalHeader, expense.ID)
		if err != nil {
			h.respondUploadError(c, err)

			return
		}

		response["document"] = upload.Document
		response["duplicate_of"] = upload.DuplicateOf

		if warnings := h.captureEInvoice(c, expense, upload.EInvoice); warnings != nil {
			response["einvoice_warnings"] = warnings
		}
	}

	c.JSON(http.StatusCreated, response)
}

// captureEInvoice takes over the data of a captured e-invoice right away (vendor, number, dates, IBAN, tax
// lines instead of the typed amount). Credit notes are left to the review. Returns the warnings for the review.
func (h *Handler) captureEInvoice(c *gin.Context, expense *store.Expense, invoice *domain.EInvoice) []string {
	if invoice == nil || invoice.CreditNote || invoice.GrossTotal <= 0 {
		return nil
	}

	warnings, _, err := h.fillFromEInvoice(c.Request.Context(), expense, invoice)
	if err == nil {
		err = h.store.UpdateExpense(c.Request.Context(), expense)
	}

	if err != nil {
		// The receipt is saved; the review can still apply the e-invoice by hand.
		h.logger.Warn("taking over a captured e-invoice failed", "expense", expense.ID, "error", err.Error())

		return []string{"the e-invoice could not be taken over: " + err.Error()}
	}

	if warnings == nil {
		warnings = []string{}
	}

	return warnings
}

func (h *Handler) newCapturedExpense(c *gin.Context, r *captureRequest, user *store.User) (*store.Expense, bool) {
	item, err := h.store.GetEventBudgetItem(c.Request.Context(), r.EventBudgetItemID)
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "unknown budget item")

		return nil, false
	}

	if !h.ensureEventEditable(c, item.EventID) {
		return nil, false
	}

	rate := config.PercentToBasisPoints(h.cfg.Tax.DefaultVATRate)
	net, tax := domain.SplitGross(r.GrossAmount, rate)

	date := r.Date
	if date == "" {
		date = time.Now().Format(time.DateOnly)
	}

	expense := &store.Expense{
		EventBudgetItemID: r.EventBudgetItemID,
		Description:       strings.TrimSpace(r.Description),
		Date:              &date,
		ReviewStatus:      store.ReviewSubmitted,
		Source:            store.SourceApp,
		SubmittedByID:     &user.ID,
		TaxLines:          []store.ExpenseTaxLine{{TaxRateBP: rate, NetAmount: net, TaxAmount: tax}},
	}

	switch r.PaidBy {
	case paidByMe:
		if !h.cfg.Modules.Reimbursements {
			respondProblem(c, http.StatusBadRequest, "reimbursements are switched off for this instance")

			return nil, false
		}

		expense.PaymentStatus = store.PaymentReimbursementPending
		expense.PaidByID = &user.ID
		expense.PayoutSnapshot = &store.PayoutSnapshot{
			IBAN: user.PayoutIBAN, Name: user.PayoutName, Paypal: user.PayoutPaypal,
		}
	case paidByOrg:
		if !h.knownPaymentMethod(r.PaymentMethod) {
			respondProblem(c, http.StatusBadRequest, "choose one of the configured payment methods")

			return nil, false
		}

		expense.PaymentStatus = store.PaymentPaidByOrg
		expense.PaymentMethod = r.PaymentMethod
	case paidByInvoice:
		expense.PaymentStatus = store.PaymentInvoiceOpen
		expense.DueDate = emptyToNil(&r.DueDate)
	}

	return expense, true
}

// listMyExpenses lists the caller's own expenses (React Admin protocol).
func (h *Handler) listMyExpenses(c *gin.Context) {
	user, ok := h.currentUser(c)
	if !ok {
		return
	}

	q := parseListQuery(c)
	q.Filters["submitted_by_id"] = strconv.FormatInt(user.ID, 10)

	expenses, total, err := h.store.ListExpenses(c.Request.Context(), q)
	h.respondList(c, expenses, total, err)
}

// ownExpense loads an expense of the caller; someone else's expense is reported as not found.
func (h *Handler) ownExpense(c *gin.Context, id int64) (*store.Expense, bool) {
	user, ok := h.currentUser(c)
	if !ok {
		return nil, false
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return nil, false
	}

	if expense.SubmittedByID == nil || *expense.SubmittedByID != user.ID {
		respondProblem(c, http.StatusNotFound, "Not found")

		return nil, false
	}

	return expense, true
}

func (h *Handler) getMyExpense(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if expense, ok := h.ownExpense(c, id); ok {
		c.JSON(http.StatusOK, expense)
	}
}

// getMyDocumentFile serves a document of one of the caller's own expenses.
func (h *Handler) getMyDocumentFile(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	document, err := h.store.GetDocument(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if document.ExpenseID == nil {
		respondProblem(c, http.StatusNotFound, "Not found")

		return
	}

	if _, ok := h.ownExpense(c, *document.ExpenseID); ok {
		h.serveDocument(c, document)
	}
}
