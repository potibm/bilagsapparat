package api

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupFeesItem adds the "payment fees" master budget item, the item fees of income sources are booked on.
func setupFeesItem(a *testAPI) {
	categoryID := a.create("/api/admin/categories", map[string]any{"name": "Fees", "position": 90})
	a.create("/api/admin/budget-items",
		map[string]any{"key": "payment_fees", "name": "Payment fees", "category_id": categoryID})
}

func closingState(t *testing.T, a *testAPI, eventID int64) map[string]any {
	t.Helper()

	w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/events/%d/closing", eventID), nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	return decode[map[string]any](t, w)
}

func assertFeesBooked(t *testing.T, a *testAPI, eventID, rentBudgetID int64) {
	t.Helper()

	w := a.do(http.MethodPost, "/api/admin/income-sources", map[string]any{
		"event_id": eventID, "kind": "presale", "name": "Tickets", "gross_amount": 238000,
		"tax_rate_bp": 1900, "fees": 5000,
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"fees_booked":true`)

	source := decode[map[string]any](t, w)
	feeExpense := source["fee_expense_id"]
	require.NotNil(t, feeExpense)

	w = a.do(http.MethodPut, fmt.Sprintf("/api/admin/expenses/%v", feeExpense), map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 1, "payment_status": "invoice_open",
	})
	assert.Equal(t, http.StatusConflict, w.Code, "fee expenses change through their income source")
}

func TestClosing(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)
	setupFeesItem(a)

	// 1000.00 rent (net basis: 840.34 net)
	a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 100000, "payment_status": "invoice_open",
	})

	t.Run("income with fees books an expense", func(t *testing.T) {
		assertFeesBooked(t, a, eventID, rentBudgetID)
	})

	a.create("/api/admin/income-sources", map[string]any{
		"event_id": eventID, "kind": "sponsor", "name": "Sponsor", "gross_amount": 50000, "tax_rate_bp": 0,
	})

	t.Run("cash register and handovers", func(t *testing.T) {
		w := a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d/cash-register", eventID), map[string]any{
			"opening_balance": 20000, "counts": map[string]int{"5000": 4, "1000": 3, "200": 5}, "counted": true,
		})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		w = a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d/cash-register", eventID), map[string]any{
			"counts": map[string]int{"50": 1},
		})
		assert.Equal(t, http.StatusBadRequest, w.Code, "50 cent coins go into the other coins")

		a.create("/api/admin/cash-handovers", map[string]any{
			"event_id": eventID, "shift": "Friday night", "amount": 21000, "handed_at": "2026-08-14T23:00",
		})
	})

	state := closingState(t, a, eventID)
	summary := state["summary"].(map[string]any)

	// handovers 210.00 + left at the final count 50×4 + 10×3 + 2×5 = 240.00 − opening 200.00 → cash 250.00
	assert.EqualValues(t, 25000, summary["register_income"])
	assert.EqualValues(t, 24000, summary["cash_counted"])
	assert.EqualValues(t, 21000, summary["handovers"])

	// income gross 2380 + 500 + 250 = 3130.00; VAT 380 + 0 + 39.92 → net 2710.08
	assert.EqualValues(t, 313000, summary["income_gross"])
	assert.EqualValues(t, 271008, summary["income_net"])
	// expenses net: 840.34 rent + 50.00 fees
	assert.EqualValues(t, 89034, summary["expenses"])
	assert.EqualValues(t, 5000, summary["fees"])
	assert.EqualValues(t, 271008-89034, summary["surplus"])
	assert.EqualValues(t, 1, summary["open_transfers"])

	checks := state["checks"].([]any)
	require.Len(t, checks, 1)
	check := checks[0].(map[string]any)
	assert.Equal(t, "cash_vs_pos", check["key"])
	assert.Equal(t, false, check["available"], "no POS figure entered yet")

	t.Run("control figures", func(t *testing.T) {
		w := a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d/closing/control-figures", eventID),
			map[string]any{"pos_cash": 25300})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		check := decode[map[string]any](t, w)["checks"].([]any)[0].(map[string]any)
		// cash 250.00 vs POS cash 253.00: 1.2 % off, within 2 %
		assert.EqualValues(t, 25000, check["left_sum"])
		assert.EqualValues(t, 25300, check["right_sum"])
		assert.Equal(t, true, check["available"])
		assert.Equal(t, true, check["ok"])
	})

	t.Run("decision", func(t *testing.T) {
		path := fmt.Sprintf("/api/admin/events/%d/closing/decision", eventID)

		w := a.do(http.MethodPut, path, map[string]any{"allocations": map[string]int64{"prize_money": 99999999}})
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code, "more than the surplus")

		w = a.do(http.MethodPut, path, map[string]any{"allocations": map[string]int64{"beer": 100}})
		assert.Equal(t, http.StatusBadRequest, w.Code, "unknown pot")

		w = a.do(http.MethodPut, path, map[string]any{"allocations": map[string]int64{"prize_money": 100000}})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		event := decode[map[string]any](t, w)["event"].(map[string]any)
		assert.EqualValues(t, 100000, event["allocations"].(map[string]any)["prize_money"])
		assert.NotNil(t, event["decided_at"])
	})

	t.Run("past figures of a previous event", func(t *testing.T) {
		pastID := a.create("/api/admin/events", map[string]any{"name": "Party 2025", "year": 2025})
		path := fmt.Sprintf("/api/admin/events/%d", pastID)

		w := a.do(http.MethodPut, path, map[string]any{
			"name": "Party 2025", "year": 2025,
			"legacy_summary": map[string]any{"income": 300000, "allocations": map[string]int64{"beer": 1}},
		})
		assert.Equal(t, http.StatusBadRequest, w.Code, "unknown pot")

		w = a.do(http.MethodPut, path, map[string]any{
			"name": "Party 2025", "year": 2025,
			"legacy_summary": map[string]any{
				"income": 300000, "sponsoring": 50000, "allocations": map[string]int64{"prize_money": 100000},
			},
		})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var previous map[string]any

		for _, entry := range closingState(t, a, eventID)["previous"].([]any) {
			if entry.(map[string]any)["name"] == "Party 2025" {
				previous = entry.(map[string]any)
			}
		}

		require.NotNil(t, previous)
		assert.EqualValues(t, 350000, previous["income"])
		assert.EqualValues(t, 0, previous["expenses"], "no expenses imported for it")
		assert.EqualValues(t, 350000, previous["surplus"])
		assert.Equal(t, true, previous["has_income"])
		assert.EqualValues(t, 100000, previous["allocations"].(map[string]any)["prize_money"])
	})

	t.Run("presale import replaces the previous import", func(t *testing.T) {
		csv := []byte("Datum;Artikel;Anzahl;Einzelpreis;Gebühren\n01.06.2026;Ticket;2;45,00;1,80\n")
		path := fmt.Sprintf("/api/admin/events/%d/import/presale", eventID)

		for range 2 {
			w := a.upload(path, nil, "presale.csv", csv)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		}

		sources := closingState(t, a, eventID)["income_sources"].([]any)
		imported := 0

		for _, source := range sources {
			if source.(map[string]any)["importer"] == "generic_csv" {
				imported++
			}
		}

		assert.Equal(t, 1, imported)
	})

	t.Run("deleting an income source deletes its fees", func(t *testing.T) {
		sources := closingState(t, a, eventID)["income_sources"].([]any)
		before := closingState(t, a, eventID)["summary"].(map[string]any)["fees"].(float64)

		for _, source := range sources {
			fields := source.(map[string]any)
			if fields["name"] == "Tickets" {
				w := a.do(http.MethodDelete, fmt.Sprintf("/api/admin/income-sources/%v", fields["id"]), nil)
				require.Equal(t, http.StatusOK, w.Code)
			}
		}

		after := closingState(t, a, eventID)["summary"].(map[string]any)["fees"].(float64)
		assert.InDelta(t, before-5000, after, 0.1)
	})
}
