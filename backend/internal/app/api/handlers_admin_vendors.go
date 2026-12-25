package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// VendorRequest is the editable part of a vendor.
type VendorRequest struct {
	Name                string `json:"name"                   binding:"required,max=200"`
	IBAN                string `json:"iban"                   binding:"max=42"`
	PayeeName           string `json:"payee_name"             binding:"max=140"`
	DefaultBudgetItemID *int64 `json:"default_budget_item_id" binding:"omitempty,gt=0"`
	Notes               string `json:"notes"                  binding:"max=1000"`
}

func (r *VendorRequest) apply(c *gin.Context, vendor *store.Vendor) bool {
	iban := domain.NormalizeIBAN(r.IBAN)
	if iban != "" && !domain.ValidIBAN(iban) {
		respondProblem(c, http.StatusBadRequest, "iban is not a valid IBAN")

		return false
	}

	vendor.Name = r.Name
	vendor.IBAN = iban
	vendor.PayeeName = strings.TrimSpace(r.PayeeName)
	vendor.DefaultBudgetItemID = r.DefaultBudgetItemID
	vendor.Notes = strings.TrimSpace(r.Notes)

	return true
}

func (h *Handler) listVendors(c *gin.Context) {
	vendors, total, err := h.store.ListVendors(c.Request.Context(), parseListQuery(c))
	h.respondList(c, vendors, total, err)
}

func (h *Handler) getVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	vendor, err := h.store.GetVendor(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, vendor)
}

func (h *Handler) createVendor(c *gin.Context) {
	var request VendorRequest
	if !bind(c, &request) {
		return
	}

	var vendor store.Vendor
	if !request.apply(c, &vendor) {
		return
	}

	if err := h.store.CreateVendor(c.Request.Context(), &vendor); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, vendor)
}

func (h *Handler) updateVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request VendorRequest
	if !bind(c, &request) {
		return
	}

	vendor, err := h.store.GetVendor(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if !request.apply(c, vendor) {
		return
	}

	if err := h.store.UpdateVendor(c.Request.Context(), vendor); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, vendor)
}

func (h *Handler) deleteVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.store.DeleteVendor(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// getVendorSuggestion answers which event budget item and IBAN to prefill when this vendor is picked for an
// expense of the given event (?event_id=).
func (h *Handler) getVendorSuggestion(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	eventID, err := strconv.ParseInt(c.Query("event_id"), 10, 64)
	if err != nil || eventID <= 0 {
		respondProblem(c, http.StatusBadRequest, "event_id is required")

		return
	}

	vendor, err := h.store.GetVendor(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	item, err := h.store.SuggestBudgetItem(c.Request.Context(), id, eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	payeeName := vendor.PayeeName
	if payeeName == "" {
		payeeName = vendor.Name
	}

	c.JSON(http.StatusOK, gin.H{"event_budget_item_id": item, "iban": vendor.IBAN, "payee_name": payeeName})
}
