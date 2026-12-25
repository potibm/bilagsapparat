package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/middleware"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

type testAPI struct {
	t        *testing.T
	router   *gin.Engine
	identity *domain.Identity
}

// testConfig is a small but complete instance configuration (EUR, net, 0/7/19 %).
func testConfig() *config.Config {
	return &config.Config{InstanceConfig: config.InstanceConfig{
		Party:  config.PartyConfig{Name: "Test Party"},
		Locale: config.LocaleConfig{UILanguage: "en", ExportLanguage: "en", NumberLocale: "de-DE", Currency: "EUR"},
		Tax:    config.TaxConfig{AmountBasis: config.AmountBasisNet, VATRates: []float64{0, 7, 19}, DefaultVATRate: 19},
		PaymentMethods: []config.PaymentMethodConfig{
			{Key: "bank_transfer", Label: "Bank transfer"},
			{Key: "debit_card", Label: "Debit card"},
		},
		Modules:   config.ModulesConfig{Reimbursements: true, CashRegister: true, SurplusAllocation: true},
		Importers: config.ImportersConfig{Presale: "generic_csv", Card: "none", POS: "none"},
		Checks: []config.CheckConfig{{
			Key: "cash_vs_pos", Left: []string{"cash"}, Right: []string{"pos_cash"}, TolerancePercent: 2,
		}},
		SurplusAllocation: config.SurplusAllocationConfig{Pots: []string{"prize_money", "reserve"}},
	}}
}

// newTestAPI wires the handler like the hub does, with a fixed identity instead of OIDC.
func newTestAPI(t *testing.T, identity *domain.Identity) *testAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)

	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	db, err := store.NewSqliteNamedMemoryStore(name)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	h := New(db, testConfig(), slog.Default(), t.TempDir())

	a := &testAPI{t: t, identity: identity}

	setIdentity := func(c *gin.Context) {
		c.Request = c.Request.WithContext(domain.WithIdentity(c.Request.Context(), a.identity))
		c.Next()
	}

	r := gin.New()
	h.RegisterAdminRoutes(r.Group("/api/admin", setIdentity, middleware.RequireAdmin()))
	h.RegisterUserRoutes(r.Group("/api/me", setIdentity))
	a.router = r

	return a
}

func (a *testAPI) do(method, path string, body any) *httptest.ResponseRecorder {
	a.t.Helper()

	var reader *bytes.Reader

	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(a.t, err)

		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)

	return w
}

// create posts the body and returns the new record's id.
func (a *testAPI) create(path string, body any) int64 {
	a.t.Helper()

	w := a.do(http.MethodPost, path, body)
	require.Equal(a.t, http.StatusCreated, w.Code, w.Body.String())

	var created struct {
		ID int64 `json:"id"`
	}
	require.NoError(a.t, json.Unmarshal(w.Body.Bytes(), &created))

	return created.ID
}

var admin = &domain.Identity{Subject: "admin-sub", Name: "Admin", IsAdmin: true}

func TestMasterDataAndBudget(t *testing.T) {
	a := newTestAPI(t, admin)

	categoryID := a.create("/api/admin/categories", map[string]any{"name": "Venue", "position": 10})

	t.Run("invalid key", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/budget-items",
			map[string]any{"key": "Venue Rent", "name": "Venue rent", "category_id": categoryID})
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
	})

	t.Run("unknown category", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/budget-items",
			map[string]any{"key": "venue_rent", "name": "Venue rent", "category_id": 999})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	rentID := a.create("/api/admin/budget-items",
		map[string]any{"key": "venue_rent", "name": "Venue rent", "category_id": categoryID})

	t.Run("duplicate key", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/budget-items",
			map[string]any{"key": "venue_rent", "name": "Again", "category_id": categoryID})
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("recurring defaults to true", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/budget-items/%d", rentID), nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"recurring":true`)
	})

	eventID := a.create("/api/admin/events", map[string]any{"name": "Party 2026", "year": 2026})
	itemID := a.create("/api/admin/event-budget-items",
		map[string]any{"event_id": eventID, "master_budget_item_id": rentID, "forecast_amount": 150000})

	t.Run("list speaks the React Admin protocol", func(t *testing.T) {
		path := fmt.Sprintf("/api/admin/event-budget-items?event_id=%d&_start=0&_end=10", eventID)
		w := a.do(http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "1", w.Header().Get("X-Total-Count"))
		assert.Contains(t, w.Body.String(), `"effective":150000`)
	})

	t.Run("invalid sort field", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/events?_sort=password", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("category in use", func(t *testing.T) {
		w := a.do(http.MethodDelete, fmt.Sprintf("/api/admin/categories/%d", categoryID), nil)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("locked event refuses budget changes", func(t *testing.T) {
		w := a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d", eventID),
			map[string]any{"name": "Party 2026", "year": 2026, "status": "locked"})
		require.Equal(t, http.StatusOK, w.Code)

		w = a.do(http.MethodPut, fmt.Sprintf("/api/admin/event-budget-items/%d", itemID),
			map[string]any{"event_id": eventID, "master_budget_item_id": rentID, "forecast_amount": 1})
		assert.Equal(t, http.StatusConflict, w.Code)

		w = a.do(http.MethodDelete, fmt.Sprintf("/api/admin/event-budget-items/%d", itemID), nil)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("event dates", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/events",
			map[string]any{"name": "X", "year": 2027, "starts_at": "2027-08-07", "ends_at": "2027-08-06"})
		assert.Equal(t, http.StatusBadRequest, w.Code)

		w = a.do(http.MethodPost, "/api/admin/events",
			map[string]any{"name": "X", "year": 2027, "starts_at": "07.08.2027"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestRolloverEndpoints(t *testing.T) {
	a := newTestAPI(t, admin)

	categoryID := a.create("/api/admin/categories", map[string]any{"name": "Venue"})
	rentID := a.create("/api/admin/budget-items",
		map[string]any{"key": "venue_rent", "name": "Venue rent", "category_id": categoryID})
	previousID := a.create("/api/admin/events", map[string]any{"name": "Party 2024", "year": 2024})
	nextID := a.create("/api/admin/events", map[string]any{"name": "Party 2026", "year": 2026})
	a.create("/api/admin/event-budget-items",
		map[string]any{"event_id": previousID, "master_budget_item_id": rentID, "forecast_amount": 120000})

	w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/events/%d/rollover", nextID), nil)
	require.Equal(t, http.StatusOK, w.Code)

	var proposal RolloverResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &proposal))
	require.NotNil(t, proposal.PreviousEvent)
	assert.Equal(t, "Party 2024", proposal.PreviousEvent.Name)
	require.Len(t, proposal.Items, 1)
	assert.EqualValues(t, 120000, proposal.Items[0].ProposedForecast)

	w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/events/%d/rollover", nextID), map[string]any{
		"items": []map[string]any{{"master_budget_item_id": rentID, "forecast_amount": 130000}},
	})
	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"created":1}`, w.Body.String())

	w = a.do(http.MethodGet, fmt.Sprintf("/api/admin/events/%d/rollover", previousID), nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"previous_event":null,"items":[]}`, w.Body.String())
}

func TestProfile(t *testing.T) {
	user := &domain.Identity{Subject: "user-sub", Name: "Bo", Email: "bo@example.com"}
	a := newTestAPI(t, user)

	t.Run("regular users cannot use the admin API", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/events", nil)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("profile is created on first contact", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/me/profile", nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"name":"Bo","email":"bo@example.com","is_admin":false,
			"payout_iban":"","payout_name":"","payout_paypal":""}`, w.Body.String())
	})

	t.Run("invalid IBAN", func(t *testing.T) {
		w := a.do(http.MethodPut, "/api/me/profile",
			map[string]any{"payout_iban": "DE89 3704 0044 0532 0130 01", "payout_name": "Bo"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("IBAN needs an account holder", func(t *testing.T) {
		w := a.do(http.MethodPut, "/api/me/profile", map[string]any{"payout_iban": "DE89370400440532013000"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("valid payout details are normalized", func(t *testing.T) {
		w := a.do(http.MethodPut, "/api/me/profile", map[string]any{
			"payout_iban":   "de89 3704 0044 0532 0130 00",
			"payout_name":   " Bo Example ",
			"payout_paypal": "bo@example.com",
		})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"payout_iban":"DE89370400440532013000"`)
		assert.Contains(t, w.Body.String(), `"payout_name":"Bo Example"`)
	})
}
