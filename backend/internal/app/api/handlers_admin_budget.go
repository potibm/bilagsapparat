package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

type EventBudgetItemRequest struct {
	EventID            int64 `json:"event_id"              binding:"required,gt=0"`
	MasterBudgetItemID int64 `json:"master_budget_item_id" binding:"required,gt=0"`
	ForecastAmount     int64 `json:"forecast_amount"       binding:"gte=0"`
	IsComplete         bool  `json:"is_complete"`
}

func (r *EventBudgetItemRequest) apply(item *store.EventBudgetItem) {
	item.EventID = r.EventID
	item.MasterBudgetItemID = r.MasterBudgetItemID
	item.ForecastAmount = r.ForecastAmount
	item.IsComplete = r.IsComplete
}

func (h *Handler) listEventBudgetItems(c *gin.Context) {
	items, total, err := h.store.ListEventBudgetItems(c.Request.Context(), parseListQuery(c))
	h.respondList(c, items, total, err)
}

func (h *Handler) getEventBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.store.GetEventBudgetItem(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) createEventBudgetItem(c *gin.Context) {
	var request EventBudgetItemRequest
	if !bind(c, &request) || !h.ensureBudgetEditable(c, request.EventID) {
		return
	}

	var item store.EventBudgetItem
	request.apply(&item)

	if err := h.store.CreateEventBudgetItem(c.Request.Context(), &item); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) updateEventBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request EventBudgetItemRequest
	if !bind(c, &request) {
		return
	}

	item, err := h.store.GetEventBudgetItem(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	// Moving an item between events must respect the lock of both events.
	if !h.ensureBudgetEditable(c, item.EventID) || !h.ensureBudgetEditable(c, request.EventID) {
		return
	}

	request.apply(item)

	if err := h.store.UpdateEventBudgetItem(c.Request.Context(), item); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) deleteEventBudgetItem(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.store.GetEventBudgetItem(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if !h.ensureBudgetEditable(c, item.EventID) {
		return
	}

	if err := h.store.DeleteEventBudgetItem(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// ensureBudgetEditable is ensureEventEditable for a referenced event: an unknown event is a bad request.
func (h *Handler) ensureBudgetEditable(c *gin.Context, eventID int64) bool {
	_, err := h.store.GetEvent(c.Request.Context(), eventID)
	if errors.Is(err, store.ErrNotFound) {
		respondProblem(c, http.StatusBadRequest, "unknown event")

		return false
	}

	return h.ensureEventEditable(c, eventID)
}
