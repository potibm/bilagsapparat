package api

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatistics(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)

	// 1190.00 gross → 1000.00 net at 19 %
	a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 119000, "payment_status": "invoice_open",
	})

	pastID := a.create("/api/admin/events", map[string]any{
		"name": "Party 2025", "year": 2025,
		"legacy_summary": map[string]any{"income": 300000, "sponsoring": 50000},
	})

	items := decode[[]map[string]any](t, a.do(http.MethodGet, "/api/admin/budget-items", nil))
	rentID := int64(0)

	for _, item := range items {
		if item["key"] == "venue_rent" {
			rentID = int64(item["id"].(float64))
		}
	}

	pastRentID := a.create("/api/admin/event-budget-items",
		map[string]any{"event_id": pastID, "master_budget_item_id": rentID, "forecast_amount": 80000})
	a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": pastRentID, "gross_amount": 107100, "payment_status": "invoice_open",
	})

	w := a.do(http.MethodGet, "/api/admin/statistics", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	stats := decode[map[string]any](t, w)
	assert.Equal(t, "net", stats["amount_basis"])

	events := stats["events"].([]any)
	require.Len(t, events, 2)

	past, current := events[0].(map[string]any), events[1].(map[string]any)
	assert.Equal(t, "Party 2025", past["name"], "oldest first")
	assert.EqualValues(t, 350000, past["income"], "past figures: income + sponsoring")
	assert.EqualValues(t, 90000, past["expenses"])
	assert.EqualValues(t, 260000, past["surplus"])
	assert.Equal(t, true, past["legacy"])
	assert.EqualValues(t, 80000, past["forecast"])
	assert.EqualValues(t, 90000, past["actual"])

	assert.EqualValues(t, eventID, current["id"])
	assert.EqualValues(t, 100000, current["forecast"])
	assert.EqualValues(t, 100000, current["actual"])
	assert.Equal(t, false, current["has_income"])

	categories := stats["categories"].([]any)
	require.Len(t, categories, 1)

	venue := categories[0].(map[string]any)
	assert.Equal(t, "Venue", venue["name"])
	assert.EqualValues(t, 90000, venue["actual"].(map[string]any)[strconv.FormatInt(pastID, 10)])
	assert.EqualValues(t, 100000, venue["actual"].(map[string]any)[strconv.FormatInt(eventID, 10)])

	budgetItems := stats["budget_items"].([]any)
	require.Len(t, budgetItems, 2, "rent and misc")

	rent := budgetItems[1].(map[string]any)
	assert.Equal(t, "venue_rent", rent["key"])
	assert.EqualValues(t, 80000, rent["forecast"].(map[string]any)[strconv.FormatInt(pastID, 10)])
	assert.Equal(t, false, rent["complete"].(map[string]any)[strconv.FormatInt(eventID, 10)])
}
