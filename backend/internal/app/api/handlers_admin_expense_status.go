package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// ReviewRequest records the review of a submitted expense. A rejection needs a note (shown to the submitter).
type ReviewRequest struct {
	Decision string `json:"decision" binding:"required,oneof=reviewed rejected"`
	Note     string `json:"note"     binding:"max=500"`
}

// PayRequest records the transfer of an open invoice or reimbursement. An expense that is not reviewed yet is
// only paid with confirm_review, which reviews it in the same step.
type PayRequest struct {
	PaidAt        string `json:"paid_at"        binding:"required,datetime=2006-01-02"`
	ConfirmReview bool   `json:"confirm_review"`
}

func (h *Handler) reviewExpense(c *gin.Context) {
	var request ReviewRequest
	if !bind(c, &request) {
		return
	}

	expense, ok := h.expenseForAction(c)
	if !ok {
		return
	}

	switch {
	case expense.ReviewStatus != store.ReviewSubmitted:
		respondProblem(c, http.StatusConflict, "the expense has already been "+expense.ReviewStatus)

		return
	case request.Decision == store.ReviewRejected && request.Note == "":
		respondProblem(c, http.StatusBadRequest, "a rejection needs a note for the submitter")

		return
	case request.Decision == store.ReviewRejected && store.IsSettled(expense.PaymentStatus):
		respondProblem(c, http.StatusConflict, "the expense has been paid; mark it as unpaid first")

		return
	}

	markReviewed(c, expense, request.Decision)
	expense.ReviewNote = request.Note

	h.saveExpenseState(c, expense)
}

func (h *Handler) reopenExpense(c *gin.Context) {
	expense, ok := h.expenseForAction(c)
	if !ok {
		return
	}

	if expense.ReviewStatus == store.ReviewSubmitted {
		respondProblem(c, http.StatusConflict, "the expense is not reviewed")

		return
	}

	expense.ReviewStatus = store.ReviewSubmitted
	expense.ReviewNote = ""
	expense.ReviewedAt = nil
	expense.ReviewedBy = ""

	h.saveExpenseState(c, expense)
}

func (h *Handler) payExpense(c *gin.Context) {
	var request PayRequest
	if !bind(c, &request) {
		return
	}

	expense, ok := h.expenseForAction(c)
	if !ok {
		return
	}

	settled := store.SettledStatus(expense.PaymentStatus)

	switch {
	case settled == "":
		respondProblem(c, http.StatusConflict, "only open invoices and pending reimbursements can be marked as paid")

		return
	case expense.ReviewStatus == store.ReviewRejected:
		respondProblem(c, http.StatusConflict, "the expense has been rejected")

		return
	case expense.ReviewStatus == store.ReviewSubmitted && !request.ConfirmReview:
		respondProblem(c, http.StatusConflict, "the expense is not reviewed yet; confirm to review and pay it")

		return
	case expense.ReviewStatus == store.ReviewSubmitted:
		markReviewed(c, expense, store.ReviewReviewed)
	}

	expense.PaymentStatus = settled
	expense.PaidAt = &request.PaidAt

	h.saveExpenseState(c, expense)
}

func (h *Handler) unpayExpense(c *gin.Context) {
	expense, ok := h.expenseForAction(c)
	if !ok {
		return
	}

	open := store.OpenStatus(expense.PaymentStatus)
	if open == "" {
		respondProblem(c, http.StatusConflict, "the expense is not marked as paid")

		return
	}

	expense.PaymentStatus = open
	expense.PaidAt = nil

	h.saveExpenseState(c, expense)
}

// expenseForAction loads the expense of a status action; imported expenses and locked events are refused.
func (h *Handler) expenseForAction(c *gin.Context) (*store.Expense, bool) {
	id, ok := parseID(c)
	if !ok {
		return nil, false
	}

	expense, err := h.store.GetExpense(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return nil, false
	}

	if !ensureAppExpense(c, expense) || !h.ensureEventEditable(c, expense.EventID) {
		return nil, false
	}

	return expense, true
}

func markReviewed(c *gin.Context, expense *store.Expense, decision string) {
	now := time.Now()

	expense.ReviewStatus = decision
	expense.ReviewedAt = &now
	expense.ReviewedBy = ""

	if identity, ok := domain.IdentityFromContext(c.Request.Context()); ok {
		expense.ReviewedBy = identity.Name
		if expense.ReviewedBy == "" {
			expense.ReviewedBy = identity.Email
		}
	}
}

func (h *Handler) saveExpenseState(c *gin.Context, expense *store.Expense) {
	if err := h.store.SaveExpenseState(c.Request.Context(), expense); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, expense)
}
