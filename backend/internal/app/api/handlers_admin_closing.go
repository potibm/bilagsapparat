package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/closing"
	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/importer"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// previousEventsShown is how many earlier events the closing compares with.
const previousEventsShown = 5

// ClosingResponse is the whole closing page of an event.
type ClosingResponse struct {
	Event         *store.Event          `json:"event"`
	Modules       ClosingModules        `json:"modules"`
	AmountBasis   string                `json:"amount_basis"`
	Denominations []int64               `json:"denominations"`
	Pots          []string              `json:"pots"`
	Importers     map[string]string     `json:"importers"`
	IncomeSources []store.IncomeSource  `json:"income_sources"`
	CashRegister  *CashRegisterView     `json:"cash_register"`
	Handovers     []store.CashHandover  `json:"handovers"`
	Summary       closing.Summary       `json:"summary"`
	Checks        []closing.CheckResult `json:"checks"`
	Previous      []PreviousEventView   `json:"previous"`
}

// ClosingModules are the closing modules switched on.
type ClosingModules struct {
	CashRegister      bool `json:"cash_register"`
	SurplusAllocation bool `json:"surplus_allocation"`
}

// CashRegisterView is the cash register with its counted total.
type CashRegisterView struct {
	*store.CashRegister

	CountedTotal int64 `json:"counted_total"`
}

// PreviousEventView is an earlier event in the comparison.
type PreviousEventView struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Year        int              `json:"year"`
	Income      int64            `json:"income"`
	Expenses    int64            `json:"expenses"`
	Surplus     int64            `json:"surplus"`
	HasIncome   bool             `json:"has_income"`
	Allocations map[string]int64 `json:"allocations"`
	Legacy      bool             `json:"legacy"`
}

func (h *Handler) getClosing(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	h.respondClosing(c, id)
}

func (h *Handler) respondClosing(c *gin.Context, eventID int64) {
	ctx := c.Request.Context()

	event, err := h.store.GetEvent(ctx, eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	input, err := h.closingInput(ctx, eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	summary := closing.Summarize(*input, closing.SettingsFrom(h.cfg))

	previous, err := h.previousEvents(ctx, event)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	response := ClosingResponse{
		Event: event,
		Modules: ClosingModules{
			CashRegister: h.cfg.Modules.CashRegister, SurplusAllocation: h.cfg.Modules.SurplusAllocation,
		},
		AmountBasis:   h.cfg.Tax.AmountBasis,
		Denominations: closing.Denominations(h.cfg.Locale.Currency),
		Pots:          h.cfg.SurplusAllocation.Pots,
		Importers:     map[string]string{"presale": h.cfg.Importers.Presale},
		IncomeSources: input.Income,
		Handovers:     input.Handovers,
		Summary:       summary,
		Checks:        closing.Evaluate(h.cfg.Checks, summary),
		Previous:      previous,
	}

	if input.Register != nil {
		response.CashRegister = &CashRegisterView{
			CashRegister: input.Register,
			CountedTotal: input.Register.CountedTotal(),
		}
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) closingInput(ctx context.Context, eventID int64) (*closing.Input, error) {
	event, err := h.store.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}

	income, err := h.store.ListIncomeSources(ctx, eventID)
	if err != nil {
		return nil, err
	}

	register, err := h.store.GetCashRegister(ctx, eventID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	handovers, err := h.store.ListCashHandovers(ctx, eventID)
	if err != nil {
		return nil, err
	}

	expenses, err := h.store.ExpenseTotals(ctx, eventID)
	if err != nil {
		return nil, err
	}

	return &closing.Input{
		ControlFigures: event.ControlFigures,
		Income:         income,
		Register:       register,
		Handovers:      handovers,
		Expenses:       expenses,
	}, nil
}

func (h *Handler) previousEvents(ctx context.Context, event *store.Event) ([]PreviousEventView, error) {
	events, err := h.store.EventsBefore(ctx, event, previousEventsShown)
	if err != nil {
		return nil, err
	}

	views := make([]PreviousEventView, 0, len(events))

	for i := range events {
		view, err := h.eventResult(ctx, &events[i])
		if err != nil {
			return nil, err
		}

		views = append(views, view)
	}

	return views, nil
}

// eventResult is the income, expenses, surplus and allocation of an event, from the records or from the past
// figures entered for an event closed before the app.
func (h *Handler) eventResult(ctx context.Context, event *store.Event) (PreviousEventView, error) {
	view := PreviousEventView{
		ID: event.ID, Name: event.Name, Year: event.Year, Allocations: event.Allocations,
	}

	input, err := h.closingInput(ctx, event.ID)
	if err != nil {
		return view, err
	}

	summary := closing.Summarize(*input, closing.SettingsFrom(h.cfg))
	view.Income, view.Expenses, view.Surplus = summary.Income, summary.Expenses, summary.Surplus
	view.HasIncome = summary.HasIncome

	// Past figures: income and allocations from there; the expenses stay the imported ones (or the entered
	// total when there are none).
	if legacy := event.LegacySummary; legacy != nil {
		view.Legacy, view.HasIncome = true, true
		view.Income = legacy.Income + legacy.Sponsoring

		if !input.Expenses.HasExpenses {
			view.Expenses = legacy.Expenses
		}

		view.Surplus = view.Income - view.Expenses

		if view.Allocations == nil {
			view.Allocations = legacy.Allocations
		}
	}

	return view, nil
}

// IncomeSourceRequest is the editable part of an income source.
type IncomeSourceRequest struct {
	EventID     int64   `json:"event_id"     binding:"required,gt=0"`
	Kind        string  `json:"kind"         binding:"required,oneof=presale card cash sponsor other"`
	Name        string  `json:"name"         binding:"required,max=200"`
	Date        *string `json:"date"         binding:"omitempty,datetime=2006-01-02"`
	Count       int     `json:"count"        binding:"gte=0"`
	GrossAmount int64   `json:"gross_amount" binding:"gte=0"`
	TaxRateBP   int     `json:"tax_rate_bp"  binding:"gte=0"`
	Fees        int64   `json:"fees"         binding:"gte=0"`
	Notes       string  `json:"notes"        binding:"max=1000"`
}

// IncomeSourceResponse is the saved income source; fees_booked is false when the event has no "payment fees"
// budget item to book the fees on.
type IncomeSourceResponse struct {
	store.IncomeSource

	FeesBooked bool `json:"fees_booked"`
}

func (h *Handler) createIncomeSource(c *gin.Context) {
	h.saveIncomeSource(c, &store.IncomeSource{})
}

func (h *Handler) updateIncomeSource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	source, err := h.store.GetIncomeSource(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.saveIncomeSource(c, source)
}

func (h *Handler) saveIncomeSource(c *gin.Context, source *store.IncomeSource) {
	var request IncomeSourceRequest
	if !bind(c, &request) {
		return
	}

	if source.ID != 0 && source.EventID != request.EventID {
		respondProblem(c, http.StatusBadRequest, "an income source cannot move to another event")

		return
	}

	if !slices.Contains(h.cfg.Tax.VATRatesBasisPoints(), request.TaxRateBP) {
		respondProblem(c, http.StatusBadRequest, "tax_rate_bp is not a configured VAT rate")

		return
	}

	if !h.ensureEventEditable(c, request.EventID) {
		return
	}

	source.EventID, source.Kind, source.Name = request.EventID, request.Kind, strings.TrimSpace(request.Name)
	source.Date, source.Count, source.GrossAmount = emptyToNil(request.Date), request.Count, request.GrossAmount
	source.TaxRateBP, source.Fees, source.Notes = request.TaxRateBP, request.Fees, strings.TrimSpace(request.Notes)

	status := http.StatusOK
	if source.ID == 0 {
		status = http.StatusCreated
	}

	booked, err := h.store.SaveIncomeSource(c.Request.Context(), source)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(status, IncomeSourceResponse{IncomeSource: *source, FeesBooked: booked})
}

func (h *Handler) deleteIncomeSource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	source, err := h.store.GetIncomeSource(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if !h.ensureEventEditable(c, source.EventID) {
		return
	}

	if err := h.store.DeleteIncomeSource(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// importPresale reads a ticket shop export (generic CSV) into income sources, one per article; importing
// again replaces the previous import.
func (h *Handler) importPresale(c *gin.Context) {
	eventID, ok := parseID(c)
	if !ok || !h.ensureEventEditable(c, eventID) {
		return
	}

	if h.cfg.Importers.Presale != importer.GenericCSV {
		respondProblem(c, http.StatusNotImplemented,
			fmt.Sprintf("the presale importer %q is not available yet; use generic_csv", h.cfg.Importers.Presale))

		return
	}

	header, err := c.FormFile(uploadField)
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "multipart field \"file\" is required")

		return
	}

	file, err := header.Open()
	if err != nil {
		respondProblem(c, http.StatusBadRequest, "reading the upload failed")

		return
	}

	defer func() { _ = file.Close() }()

	result, err := importer.ParsePresaleCSV(file, config.PercentToBasisPoints(h.cfg.Tax.DefaultVATRate))
	if err != nil {
		respondProblem(c, http.StatusUnprocessableEntity, err.Error())

		return
	}

	booked, err := h.store.ReplaceImportedIncome(c.Request.Context(), eventID, store.IncomePresale,
		importer.GenericCSV, result.Sources)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"rows": result.Rows, "sources": len(result.Sources), "fees_booked": booked})
}

// CashRegisterRequest is the opening balance and the count per denomination.
type CashRegisterRequest struct {
	OpeningBalance int64          `json:"opening_balance" binding:"gte=0"`
	Counts         map[string]int `json:"counts"`
	// Counted marks the final count as done (it then adds to the cash income).
	Counted bool `json:"counted"`
}

func (h *Handler) saveCashRegister(c *gin.Context) {
	eventID, ok := parseID(c)
	if !ok {
		return
	}

	if !h.cfg.Modules.CashRegister {
		respondProblem(c, http.StatusNotFound, "the cash register module is switched off")

		return
	}

	var request CashRegisterRequest
	if !bind(c, &request) || !h.ensureEventEditable(c, eventID) {
		return
	}

	counts, ok := h.validCounts(c, request.Counts)
	if !ok {
		return
	}

	register := &store.CashRegister{EventID: eventID, OpeningBalance: request.OpeningBalance, Counts: counts}

	// A finished count keeps its time and person when only the opening balance changes.
	existing, err := h.store.GetCashRegister(c.Request.Context(), eventID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		h.respondStoreError(c, err)

		return
	}

	switch {
	case request.Counted && existing != nil && existing.CountedAt != nil:
		register.CountedAt, register.CountedBy = existing.CountedAt, existing.CountedBy
	case request.Counted:
		now := time.Now()
		register.CountedAt = &now
		register.CountedBy = callerName(c)
	}

	if err := h.store.SaveCashRegister(c.Request.Context(), register); err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.respondClosing(c, eventID)
}

// validCounts keeps the counts of known denominations (zero counts dropped); unknown denominations or
// negative counts are a bad request.
func (h *Handler) validCounts(c *gin.Context, requested map[string]int) (map[string]int, bool) {
	allowed := map[string]bool{}
	for _, denomination := range closing.Denominations(h.cfg.Locale.Currency) {
		allowed[fmt.Sprint(denomination)] = true
	}

	counts := map[string]int{}

	for denomination, count := range requested {
		if !allowed[denomination] || count < 0 {
			respondProblem(c, http.StatusBadRequest, "unknown denomination or negative count: "+denomination)

			return nil, false
		}

		if count > 0 {
			counts[denomination] = count
		}
	}

	return counts, true
}

func callerName(c *gin.Context) string {
	identity, ok := domain.IdentityFromContext(c.Request.Context())
	if !ok {
		return ""
	}

	if identity.Name != "" {
		return identity.Name
	}

	return identity.Email
}

// CashHandoverRequest is a shift handover.
type CashHandoverRequest struct {
	EventID    int64   `json:"event_id"    binding:"required,gt=0"`
	Shift      string  `json:"shift"       binding:"required,max=100"`
	HandedAt   *string `json:"handed_at"   binding:"omitempty,datetime=2006-01-02T15:04"`
	Amount     int64   `json:"amount"      binding:"gte=0"`
	ReceivedBy string  `json:"received_by" binding:"max=100"`
	ShiftLead  string  `json:"shift_lead"  binding:"max=100"`
	Confirmed  bool    `json:"confirmed"`
	Notes      string  `json:"notes"       binding:"max=1000"`
}

func (h *Handler) createCashHandover(c *gin.Context) {
	h.saveCashHandover(c, &store.CashHandover{})
}

func (h *Handler) updateCashHandover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	handover, err := h.store.GetCashHandover(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.saveCashHandover(c, handover)
}

func (h *Handler) saveCashHandover(c *gin.Context, handover *store.CashHandover) {
	if !h.cfg.Modules.CashRegister {
		respondProblem(c, http.StatusNotFound, "the cash register module is switched off")

		return
	}

	var request CashHandoverRequest
	if !bind(c, &request) || !h.ensureEventEditable(c, request.EventID) {
		return
	}

	if handover.ID != 0 && handover.EventID != request.EventID {
		respondProblem(c, http.StatusBadRequest, "a handover cannot move to another event")

		return
	}

	status := http.StatusOK
	if handover.ID == 0 {
		status = http.StatusCreated
	}

	handover.EventID, handover.Shift, handover.HandedAt = request.EventID, request.Shift, emptyToNil(request.HandedAt)
	handover.Amount, handover.ReceivedBy, handover.ShiftLead = request.Amount, request.ReceivedBy, request.ShiftLead
	handover.Confirmed, handover.Notes = request.Confirmed, request.Notes

	if err := h.store.SaveCashHandover(c.Request.Context(), handover); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(status, handover)
}

func (h *Handler) deleteCashHandover(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	handover, err := h.store.GetCashHandover(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if !h.ensureEventEditable(c, handover.EventID) {
		return
	}

	if err := h.store.DeleteCashHandover(c.Request.Context(), id); err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

// ControlFiguresRequest holds the totals read off other systems for the checks; null removes a figure.
type ControlFiguresRequest struct {
	PosCash *int64 `json:"pos_cash" binding:"omitempty,gte=0"`
	PosCard *int64 `json:"pos_card" binding:"omitempty,gte=0"`
}

// saveControlFigures stores the hand-entered POS totals (cash and card sales) the checks compare with.
func (h *Handler) saveControlFigures(c *gin.Context) {
	eventID, ok := parseID(c)
	if !ok {
		return
	}

	var request ControlFiguresRequest
	if !bind(c, &request) || !h.ensureEventEditable(c, eventID) {
		return
	}

	figures := map[string]int64{}

	for key, value := range map[string]*int64{"pos_cash": request.PosCash, "pos_card": request.PosCard} {
		if value != nil {
			figures[key] = *value
		}
	}

	event, err := h.store.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if err := h.store.SaveControlFigures(c.Request.Context(), event, figures); err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.respondClosing(c, eventID)
}

// DecisionRequest allocates the surplus to the configured pots.
type DecisionRequest struct {
	Allocations map[string]int64 `json:"allocations" binding:"required"`
}

// decideClosing stores the surplus allocation. The pots must be configured and together may not exceed the
// surplus; deciding again overwrites the previous decision.
func (h *Handler) decideClosing(c *gin.Context) {
	eventID, ok := parseID(c)
	if !ok {
		return
	}

	if !h.cfg.Modules.SurplusAllocation {
		respondProblem(c, http.StatusNotFound, "the surplus allocation module is switched off")

		return
	}

	var request DecisionRequest
	if !bind(c, &request) || !h.ensureEventEditable(c, eventID) {
		return
	}

	var total int64

	for pot, amount := range request.Allocations {
		if !slices.Contains(h.cfg.SurplusAllocation.Pots, pot) || amount < 0 {
			respondProblem(c, http.StatusBadRequest, "unknown pot or negative amount: "+pot)

			return
		}

		total += amount
	}

	input, err := h.closingInput(c.Request.Context(), eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	surplus := closing.Summarize(*input, closing.SettingsFrom(h.cfg)).Surplus
	if total > max(surplus, 0) {
		respondProblem(c, http.StatusUnprocessableEntity, "the allocations exceed the surplus")

		return
	}

	event, err := h.store.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	if err := h.store.SaveClosingDecision(c.Request.Context(), event, request.Allocations, callerName(c)); err != nil {
		h.respondStoreError(c, err)

		return
	}

	h.respondClosing(c, eventID)
}
