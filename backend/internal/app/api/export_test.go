package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func zipEntries(t *testing.T, content []byte) map[string][]byte {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	require.NoError(t, err)

	entries := map[string][]byte{}

	for _, file := range reader.File {
		handle, err := file.Open()
		require.NoError(t, err)

		data, err := io.ReadAll(handle)
		require.NoError(t, err)

		entries[file.Name] = data
	}

	return entries
}

func TestExport(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)

	expenseID := a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 11900, "payment_status": "invoice_open",
		"description": "Hall", "date": "2026-08-01",
	})
	w := a.upload(fmt.Sprintf("/api/admin/expenses/%d/documents", expenseID), nil, "Rechnung Halle.jpg", jpegBytes)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	documentID := decode[map[string]any](t, w)["id"]
	documentPath := fmt.Sprintf("documents/%d-%v-Rechnung_Halle.jpg", expenseID, documentID)

	t.Run("workbook", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/events/%d/export.xlsx", eventID), nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Header().Get("Content-Disposition"), ".xlsx")

		entries := zipEntries(t, w.Body.Bytes())
		require.Contains(t, entries, "xl/worksheets/sheet3.xml")

		expenses := string(entries["xl/worksheets/sheet1.xml"])
		assert.Contains(t, expenses, "venue_rent")
		assert.Contains(t, expenses, "<v>100.00</v>", "net of 119.00 at 19 %")
		assert.Contains(t, expenses, documentPath, "the workbook names the receipt's path in the ZIP")

		workbook := string(entries["xl/workbook.xml"])
		for _, sheet := range []string{"Income", "Cash register", "Handovers", "Reconciliation", "Taxes", "Surplus"} {
			assert.Contains(t, workbook, `name="`+sheet+`"`)
		}

		budget := string(entries["xl/worksheets/sheet3.xml"])
		assert.Contains(t, budget, "SUMIFS(Expenses[Net],Expenses[Budget key],Budget[[#This Row],[Budget key]])")
	})

	t.Run("accountant ZIP", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/events/%d/export.zip", eventID), nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		entries := zipEntries(t, w.Body.Bytes())
		assert.Equal(t, jpegBytes, entries[documentPath])
		assert.Contains(t, entries, "party-2026.xlsx")
		assert.Contains(t, string(entries["party-2026-expenses.csv"]), "Hall")
	})

	t.Run("unknown event", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/events/999/export.xlsx", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
