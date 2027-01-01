package api

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// EventRequest is the editable part of an event. Allocations and decision are set by the closing, not here.
type EventRequest struct {
	Name     string  `json:"name"      binding:"required"`
	Year     int     `json:"year"      binding:"required,gte=1980,lte=2200"`
	StartsAt *string `json:"starts_at" binding:"omitempty,datetime=2006-01-02"`
	EndsAt   *string `json:"ends_at"   binding:"omitempty,datetime=2006-01-02"`
	Status   string  `json:"status"    binding:"omitempty,oneof=planning running closing locked"`
	// LegacySummary holds the figures of an event closed before the app (income, sponsoring, allocations);
	// its expenses come from the imported expenses. Empty figures remove it.
	LegacySummary *store.LegacySummary `json:"legacy_summary"`
}

func (r *EventRequest) apply(event *store.Event) {
	event.Name = r.Name
	event.Year = r.Year
	event.StartsAt = emptyToNil(r.StartsAt)
	event.EndsAt = emptyToNil(r.EndsAt)

	if r.Status != "" {
		event.Status = r.Status
	}

	event.LegacySummary = pastFigures(r.LegacySummary)
}

// pastFigures keeps what can be entered for a past event (income, sponsoring, allocations); expenses and
// surplus are computed. All empty → nil.
func pastFigures(summary *store.LegacySummary) *store.LegacySummary {
	if summary == nil {
		return nil
	}

	allocations := map[string]int64{}

	for pot, amount := range summary.Allocations {
		if amount != 0 {
			allocations[pot] = amount
		}
	}

	if summary.Income == 0 && summary.Sponsoring == 0 && len(allocations) == 0 {
		return nil
	}

	return &store.LegacySummary{Income: summary.Income, Sponsoring: summary.Sponsoring, Allocations: allocations}
}

func (h *Handler) validEvent(c *gin.Context, r *EventRequest) bool {
	if r.StartsAt != nil && r.EndsAt != nil && *r.EndsAt != "" && *r.EndsAt < *r.StartsAt {
		respondProblem(c, http.StatusBadRequest, "ends_at must not be before starts_at")

		return false
	}

	if summary := r.LegacySummary; summary != nil {
		if summary.Income < 0 || summary.Sponsoring < 0 {
			respondProblem(c, http.StatusBadRequest, "past income and sponsoring must not be negative")

			return false
		}

		for pot, amount := range summary.Allocations {
			if !slices.Contains(h.cfg.SurplusAllocation.Pots, pot) || amount < 0 {
				respondProblem(c, http.StatusBadRequest, "unknown pot or negative amount: "+pot)

				return false
			}
		}
	}

	return true
}

func (h *Handler) listEvents(c *gin.Context) {
	events, total, err := h.store.ListEvents(c.Request.Context(), parseListQuery(c))
	h.respondList(c, events, total, err)
}

func (h *Handler) getEvent(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	event, err := h.store.GetEvent(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, event)
}

func (h *Handler) createEvent(c *gin.Context) {
	var request EventRequest
	if !bind(c, &request) || !h.validEvent(c, &request) {
		return
	}

	event := store.Event{Status: store.EventStatusPlanning}
	request.apply(&event)

	if err := h.store.CreateEvent(c.Request.Context(), &event); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusCreated, event)
}

func (h *Handler) updateEvent(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request EventRequest
	if !bind(c, &request) || !h.validEvent(c, &request) {
		return
	}

	event, err := h.store.GetEvent(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	request.apply(event)

	if err := h.store.UpdateEvent(c.Request.Context(), event); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, event)
}

func (h *Handler) deleteEvent(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.store.DeleteEvent(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// activateEvent makes the event the one quick capture books on.
func (h *Handler) activateEvent(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	event, err := h.store.ActivateEvent(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, event)
}

// RolloverResponse is the rollover proposal for an event.
type RolloverResponse struct {
	PreviousEvent *store.Event             `json:"previous_event"`
	Items         []store.RolloverProposal `json:"items"`
}

func (h *Handler) getRollover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	previous, items, err := h.store.Rollover(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, RolloverResponse{PreviousEvent: previous, Items: items})
}

// RolloverRequest lists the budget items to create, with the forecast the admin confirmed.
type RolloverRequest struct {
	Items []store.RolloverItem `json:"items" binding:"dive"`
}

func (h *Handler) applyRollover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var request RolloverRequest
	if !bind(c, &request) || !h.ensureEventEditable(c, id) {
		return
	}

	created, err := h.store.ApplyRollover(c.Request.Context(), id, request.Items)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"created": created})
}

// ensureEventEditable refuses changes to the budget of a locked event (409).
func (h *Handler) ensureEventEditable(c *gin.Context, eventID int64) bool {
	event, err := h.store.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return false
	}

	if event.Status == store.EventStatusLocked {
		respondProblem(c, http.StatusConflict, "The event is locked")

		return false
	}

	return true
}

func emptyToNil(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}

	return s
}
