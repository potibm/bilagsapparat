package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/einvoice"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// ApplyEInvoiceRequest names the uploaded e-invoice whose data is taken over into its expense.
type ApplyEInvoiceRequest struct {
	DocumentID int64 `json:"document_id" binding:"required,gt=0"`
}

// ApplyEInvoiceResponse is the updated expense, plus what the review should check by hand.
type ApplyEInvoiceResponse struct {
	Expense       *store.Expense `json:"expense"`
	VendorCreated bool           `json:"vendor_created"`
	Warnings      []string       `json:"warnings"`
}

// applyEInvoice fills the expense from the e-invoice attached to it: vendor (found by IBAN or name, else
// created), invoice number, dates, payment reference, IBAN and the tax breakdown.
func (h *Handler) applyEInvoice(c *gin.Context) {
	var request ApplyEInvoiceRequest
	if !bind(c, &request) {
		return
	}

	expense, ok := h.expenseForAction(c)
	if !ok {
		return
	}

	if expense.ReviewStatus != store.ReviewSubmitted {
		respondProblem(c, http.StatusConflict, "the expense has been "+expense.ReviewStatus+"; reopen it to edit")

		return
	}

	document, err := h.store.GetDocument(c.Request.Context(), request.DocumentID)
	if err != nil || document.ExpenseID == nil || *document.ExpenseID != expense.ID {
		respondProblem(c, http.StatusNotFound, "the document does not belong to this expense")

		return
	}

	invoice := document.EInvoice
	if invoice == nil {
		respondProblem(c, http.StatusUnprocessableEntity, "the document is no e-invoice")

		return
	}

	if invoice.CreditNote || invoice.GrossTotal < 0 {
		respondProblem(c, http.StatusUnprocessableEntity,
			"credit notes are not booked as expenses; record the refund as other income in the closing")

		return
	}

	response := ApplyEInvoiceResponse{Expense: expense, Warnings: []string{}}

	warnings, created, err := h.fillFromEInvoice(c.Request.Context(), expense, invoice)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	response.Warnings = append(response.Warnings, warnings...)
	response.VendorCreated = created

	if err := h.store.UpdateExpense(c.Request.Context(), expense); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, response)
}

// fillFromEInvoice copies the invoice's data onto the expense (vendor, number, dates, IBAN, reference, tax
// lines). It returns what the review should check by hand and whether a vendor was created.
func (h *Handler) fillFromEInvoice(
	ctx context.Context, expense *store.Expense, invoice *domain.EInvoice,
) (warnings []string, vendorCreated bool, err error) {
	vendorWarnings, vendorCreated, err := h.applyInvoiceVendor(ctx, expense, invoice)
	if err != nil {
		return nil, false, err
	}

	applyInvoiceFields(expense, invoice)

	warnings = append(warnings, vendorWarnings...)
	warnings = append(warnings, h.applyInvoiceTaxLines(expense, invoice)...)

	return warnings, vendorCreated, nil
}

// applyInvoiceVendor sets the vendor of the invoice and warns when its IBAN differs from the master data.
func (h *Handler) applyInvoiceVendor(
	ctx context.Context, expense *store.Expense, invoice *domain.EInvoice,
) (warnings []string, created bool, err error) {
	iban := invoice.IBAN
	if iban != "" && !domain.ValidIBAN(iban) {
		warnings = append(warnings, "the IBAN on the invoice is invalid and was not taken over")
		iban = ""
	}

	vendor, created, err := h.store.VendorForInvoice(ctx, invoice.SellerName, iban)
	if err != nil {
		return nil, false, err
	}

	if vendor == nil {
		return append(warnings, "the invoice names no seller; choose the vendor by hand"), false, nil
	}

	expense.VendorID = &vendor.ID

	if iban != "" {
		expense.PayeeIBAN = iban

		if vendor.IBAN != "" && vendor.IBAN != iban {
			warnings = append(warnings, fmt.Sprintf(
				"the invoice's IBAN %s differs from the vendor's master data (%s) — check before paying",
				iban, vendor.IBAN))
		}
	}

	return warnings, created, nil
}

func applyInvoiceFields(expense *store.Expense, invoice *domain.EInvoice) {
	if invoice.Number != "" {
		expense.InvoiceNumber = invoice.Number
	}

	if invoice.IssueDate != "" {
		date := invoice.IssueDate
		expense.Date = &date
	}

	if invoice.DueDate != "" {
		due := invoice.DueDate
		expense.DueDate = &due
	}

	if invoice.PaymentReference != "" {
		expense.PaymentReference = invoice.PaymentReference
	}
}

// applyInvoiceTaxLines replaces the tax lines with the invoice's breakdown when currency and rates fit the
// configuration; otherwise the lines stay and a warning says why.
func (h *Handler) applyInvoiceTaxLines(expense *store.Expense, invoice *domain.EInvoice) []string {
	if invoice.Currency != "" && !strings.EqualFold(invoice.Currency, h.cfg.Locale.Currency) {
		return []string{fmt.Sprintf("the invoice is in %s, not %s — enter the amounts by hand",
			invoice.Currency, h.cfg.Locale.Currency)}
	}

	if len(invoice.TaxLines) == 0 {
		return []string{"the invoice has no tax breakdown — the amounts were not changed"}
	}

	allowed := h.cfg.Tax.VATRatesBasisPoints()
	lines := make([]store.ExpenseTaxLine, 0, len(invoice.TaxLines))

	var gross int64

	for _, line := range invoice.TaxLines {
		if !slices.Contains(allowed, line.TaxRateBP) {
			return []string{fmt.Sprintf("the VAT rate %.2f %% is not configured — the amounts were not changed",
				float64(line.TaxRateBP)/100)} //nolint:mnd // basis points to percent
		}

		lines = append(lines, store.ExpenseTaxLine{
			TaxRateBP: line.TaxRateBP, NetAmount: line.NetAmount, TaxAmount: line.TaxAmount,
		})
		gross += line.NetAmount + line.TaxAmount
	}

	expense.TaxLines = lines

	if invoice.GrossTotal != 0 && gross != invoice.GrossTotal {
		return []string{"the tax breakdown does not add up to the invoice total — check the amounts"}
	}

	return nil
}

// inspectEInvoice reads an e-invoice without storing it, so quick capture can fill in the amount, the due
// date and "invoice" before the receipt is saved. 422 when the file holds none.
func (h *Handler) inspectEInvoice(c *gin.Context) {
	header, err := c.FormFile(uploadField)
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "multipart field \"file\" is required")

		return
	}

	if header.Size > MaxUploadBytes {
		h.respondUploadError(c, errUploadTooLarge)

		return
	}

	file, err := header.Open()
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "reading the upload failed")

		return
	}

	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes))
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "reading the upload failed")

		return
	}

	invoice, err := einvoice.Parse(content)
	if err != nil {
		respondProblem(c, http.StatusUnprocessableEntity, "the file holds no e-invoice")

		return
	}

	c.JSON(http.StatusOK, invoice)
}
