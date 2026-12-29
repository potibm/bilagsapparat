package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

var (
	jpegBytes = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x42}, 64)...)
	pdfBytes  = []byte("%PDF-1.4\n% test\n")
	member    = &domain.Identity{Subject: "member-sub", Name: "Bo Member", Email: "bo@example.com"}
)

// upload posts a multipart form with an optional file.
func (a *testAPI) upload(
	path string, fields map[string]string, fileName string, content []byte,
) *httptest.ResponseRecorder {
	a.t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		require.NoError(a.t, writer.WriteField(name, value))
	}

	if content != nil {
		part, err := writer.CreateFormFile("file", fileName)
		require.NoError(a.t, err)

		_, err = part.Write(content)
		require.NoError(a.t, err)
	}

	require.NoError(a.t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)

	return w
}

// setupBudget creates a category, two budget items and an event with both planned; returns their ids.
func setupBudget(a *testAPI) (eventID, rentBudgetID, miscBudgetID int64) {
	categoryID := a.create("/api/admin/categories", map[string]any{"name": "Venue", "position": 10})
	rentID := a.create("/api/admin/budget-items",
		map[string]any{"key": "venue_rent", "name": "Venue rent", "category_id": categoryID})
	miscID := a.create("/api/admin/budget-items",
		map[string]any{"key": "misc_venue", "name": "Misc", "category_id": categoryID, "is_fallback": true})

	eventID = a.create("/api/admin/events", map[string]any{"name": "Party 2026", "year": 2026, "status": "running"})
	rentBudgetID = a.create("/api/admin/event-budget-items",
		map[string]any{"event_id": eventID, "master_budget_item_id": rentID, "forecast_amount": 100000})
	miscBudgetID = a.create("/api/admin/event-budget-items",
		map[string]any{"event_id": eventID, "master_budget_item_id": miscID})

	return eventID, rentBudgetID, miscBudgetID
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var value T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &value), w.Body.String())

	return value
}

func TestAdminExpenses(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)

	vendorID := a.create("/api/admin/vendors", map[string]any{
		"name": "Hall GmbH", "iban": "de89 3704 0044 0532 0130 00", "payee_name": "Hall GmbH",
	})

	t.Run("tax lines with computed VAT", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/expenses", map[string]any{
			"event_budget_item_id": rentBudgetID,
			"vendor_id":            vendorID,
			"invoice_number":       "R-1",
			"payment_status":       "invoice_open",
			"due_date":             "2026-09-01",
			"tax_lines": []map[string]any{
				{"tax_rate_bp": 1900, "net_amount": 50000},
				{"tax_rate_bp": 700, "net_amount": 1000, "tax_amount": 70},
			},
		})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		expense := decode[map[string]any](t, w)
		assert.EqualValues(t, 51000, expense["net_amount"])
		assert.EqualValues(t, 60570, expense["gross_amount"])
		assert.EqualValues(t, eventID, expense["event_id"])
		assert.Equal(t, "submitted", expense["review_status"])
		assert.Equal(t, "Hall GmbH", expense["vendor_name"])
		assert.Equal(t, "DE89370400440532013000", expense["payee_iban"], "IBAN from the vendor's master data")
	})

	t.Run("same vendor invoice twice", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/expenses", map[string]any{
			"event_budget_item_id": rentBudgetID, "vendor_id": vendorID, "invoice_number": "r-1",
			"gross_amount": 100, "payment_status": "invoice_open",
		})
		assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	})

	t.Run("gross only is split at the default rate", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/expenses", map[string]any{
			"event_budget_item_id": rentBudgetID, "gross_amount": 11900,
			"payment_status": "paid_by_org", "payment_method": "debit_card",
		})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"net_amount":10000`)
	})

	for name, body := range map[string]map[string]any{
		"unknown VAT rate": {
			"event_budget_item_id": rentBudgetID, "payment_status": "invoice_open",
			"tax_lines": []map[string]any{{"tax_rate_bp": 1600, "net_amount": 100}},
		},
		"paid by org without method": {
			"event_budget_item_id": rentBudgetID, "gross_amount": 100, "payment_status": "paid_by_org",
		},
		"unknown payment method": {
			"event_budget_item_id": rentBudgetID, "gross_amount": 100, "payment_status": "paid_by_org",
			"payment_method": "bitcoin",
		},
		"no amount": {"event_budget_item_id": rentBudgetID, "payment_status": "invoice_open"},
	} {
		t.Run(name, func(t *testing.T) {
			w := a.do(http.MethodPost, "/api/admin/expenses", body)
			assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		})
	}

	t.Run("actual shows up in the budget", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/event-budget-items/%d", rentBudgetID), nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"actual":61000`)
		assert.Contains(t, w.Body.String(), `"effective":100000`)
	})

	t.Run("to transfer and missing receipts", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/expenses?to_transfer=true", nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "0", w.Header().Get("X-Total-Count"), "not reviewed yet")

		w = a.do(http.MethodGet, "/api/admin/expenses?open_unreviewed=true", nil)
		assert.Equal(t, "1", w.Header().Get("X-Total-Count"))

		w = a.do(http.MethodPost, "/api/admin/expenses/1/review", map[string]any{"decision": "reviewed"})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		w = a.do(http.MethodGet, "/api/admin/expenses?to_transfer=true", nil)
		assert.Equal(t, "1", w.Header().Get("X-Total-Count"))

		w = a.do(http.MethodGet, "/api/admin/expenses?missing_receipt=true", nil)
		assert.Equal(t, "2", w.Header().Get("X-Total-Count"))
	})

	t.Run("upload, download and void a document", func(t *testing.T) {
		w := a.upload("/api/admin/expenses/1/documents", nil, "invoice.pdf", pdfBytes)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		document := decode[map[string]any](t, w)
		assert.Equal(t, "application/pdf", document["content_type"])
		assert.Empty(t, document["duplicate_of"])

		id := int64(document["id"].(float64))
		w = a.do(http.MethodGet, fmt.Sprintf("/api/admin/documents/%d/file", id), nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, pdfBytes, w.Body.Bytes())
		assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))

		w = a.upload("/api/admin/expenses/2/documents", nil, "same.pdf", pdfBytes)
		require.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"duplicate_of":[{`, "same content is flagged")

		w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/documents/%d/void", id), map[string]any{"reason": "dup"})
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"void_reason":"dup"`)

		w = a.upload("/api/admin/expenses/1/documents", nil, "notes.txt", []byte("just text"))
		assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
	})

	t.Run("locked event", func(t *testing.T) {
		w := a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d", eventID),
			map[string]any{"name": "Party 2026", "year": 2026, "status": "locked"})
		require.Equal(t, http.StatusOK, w.Code)

		w = a.do(http.MethodDelete, "/api/admin/expenses/1", nil)
		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

func TestExpenseStatusActions(t *testing.T) {
	a := newTestAPI(t, admin)
	_, rentBudgetID, _ := setupBudget(a)

	invoice := map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 11900, "payment_status": "invoice_open",
	}
	id := a.create("/api/admin/expenses", invoice)
	path := func(action string) string { return fmt.Sprintf("/api/admin/expenses/%d%s", id, action) }

	t.Run("the form cannot record a transfer", func(t *testing.T) {
		paid := map[string]any{
			"event_budget_item_id": rentBudgetID, "gross_amount": 11900, "payment_status": "invoice_paid",
		}
		w := a.do(http.MethodPut, path(""), paid)
		assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	})

	t.Run("paying an unreviewed expense needs confirmation", func(t *testing.T) {
		w := a.do(http.MethodPost, path("/pay"), map[string]any{"paid_at": "2026-08-01"})
		assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())

		w = a.do(http.MethodPost, path("/pay"), map[string]any{"paid_at": "2026-08-01", "confirm_review": true})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		expense := decode[map[string]any](t, w)
		assert.Equal(t, "invoice_paid", expense["payment_status"])
		assert.Equal(t, "2026-08-01", expense["paid_at"])
		assert.Equal(t, "reviewed", expense["review_status"])
		assert.NotNil(t, expense["reviewed_at"])
	})

	t.Run("reviewed expenses are read-only until reopened", func(t *testing.T) {
		w := a.do(http.MethodPut, path(""), invoice)
		assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())

		w = a.do(http.MethodPost, path("/reopen"), nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		paid := map[string]any{
			"event_budget_item_id": rentBudgetID, "gross_amount": 23800, "payment_status": "invoice_paid",
		}
		w = a.do(http.MethodPut, path(""), paid)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"paid_at":"2026-08-01"`, "the transfer stays recorded")

		w = a.do(http.MethodPut, path(""), invoice)
		assert.Equal(t, http.StatusConflict, w.Code, "a paid invoice is unpaid by its own action")
	})

	t.Run("unpay and reject", func(t *testing.T) {
		w := a.do(http.MethodPost, path("/review"), map[string]any{"decision": "rejected"})
		assert.Equal(t, http.StatusBadRequest, w.Code, "a rejection needs a note")

		w = a.do(http.MethodPost, path("/review"), map[string]any{"decision": "rejected", "note": "private"})
		assert.Equal(t, http.StatusConflict, w.Code, "paid expenses cannot be rejected")

		w = a.do(http.MethodPost, path("/unpay"), nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"paid_at":null`)

		w = a.do(http.MethodPost, path("/review"), map[string]any{"decision": "rejected", "note": "private"})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"review_note":"private"`)

		w = a.do(http.MethodPost, path("/pay"), map[string]any{"paid_at": "2026-08-02", "confirm_review": true})
		assert.Equal(t, http.StatusConflict, w.Code, "rejected expenses are not paid")

		w = a.do(http.MethodGet, fmt.Sprintf("/api/admin/event-budget-items/%d", rentBudgetID), nil)
		assert.Contains(t, w.Body.String(), `"actual":0`, "rejected expenses do not count")
	})
}

func TestLockedEventDocuments(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)
	id := a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 11900, "payment_status": "invoice_open",
	})
	upload := fmt.Sprintf("/api/admin/expenses/%d/documents", id)

	w := a.upload(upload, nil, "IMG_0001.jpg", jpegBytes)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	void := fmt.Sprintf("/api/admin/documents/%d/void", decode[struct{ ID int64 }](t, w).ID)

	w = a.do(http.MethodPut, fmt.Sprintf("/api/admin/events/%d", eventID),
		map[string]any{"name": "Party 2026", "year": 2026, "status": "locked"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = a.upload(upload, nil, "invoice.pdf", pdfBytes)
	assert.Equal(t, http.StatusCreated, w.Code, "a late receipt can still be attached")

	w = a.do(http.MethodPost, void, map[string]any{"reason": "wrong file"})
	assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())

	w = a.do(http.MethodGet, fmt.Sprintf("/api/admin/expenses/%d", id), nil)
	assert.NotContains(t, w.Body.String(), "wrong file")

	w = a.do(http.MethodPost, "/api/admin/documents/999/void", map[string]any{"reason": "wrong file"})
	assert.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
}

// uploadScan posts a scanned receipt together with its original photo.
func (a *testAPI) uploadScan(path string, scan, original []byte) *httptest.ResponseRecorder {
	a.t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	for field, content := range map[string][]byte{"file": scan, "original": original} {
		part, err := writer.CreateFormFile(field, field+".jpg")
		require.NoError(a.t, err)

		_, err = part.Write(content)
		require.NoError(a.t, err)
	}

	require.NoError(a.t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)

	return w
}

func TestScannedReceipt(t *testing.T) {
	a := newTestAPI(t, admin)
	_, rentBudgetID, _ := setupBudget(a)

	id := a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 500, "payment_status": "invoice_open",
	})

	photo := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x17}, 64)...)

	w := a.uploadScan(fmt.Sprintf("/api/admin/expenses/%d/documents", id), jpegBytes, photo)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	upload := decode[map[string]any](t, w)
	original, ok := upload["original"].(map[string]any)
	require.True(t, ok, "the original photo is stored next to the scan")
	assert.Equal(t, "original", original["kind"])
	assert.Equal(t, original["id"], upload["original_id"])

	w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/documents/%v/void", upload["id"]), map[string]any{"reason": "x"})
	require.Equal(t, http.StatusOK, w.Code)

	w = a.do(http.MethodGet, fmt.Sprintf("/api/admin/expenses/%d", id), nil)
	expense := decode[map[string]any](t, w)

	for _, document := range expense["documents"].([]any) {
		assert.NotNil(t, document.(map[string]any)["voided_at"], "scan and original are voided together")
	}
}

func TestApplyEInvoice(t *testing.T) {
	a := newTestAPI(t, admin)
	_, rentBudgetID, _ := setupBudget(a)

	invoiceXML, err := os.ReadFile("../einvoice/testdata/xrechnung-cii.xml")
	require.NoError(t, err)

	id := a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "gross_amount": 100, "payment_status": "invoice_open",
	})

	w := a.upload(fmt.Sprintf("/api/admin/expenses/%d/documents", id), nil, "rechnung.xml", invoiceXML)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	upload := decode[map[string]any](t, w)
	parsed, ok := upload["einvoice"].(map[string]any)
	require.True(t, ok, "the e-invoice is read on upload")
	assert.Equal(t, "RE-2026-0815", parsed["number"])

	w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/expenses/%d/apply-einvoice", id),
		map[string]any{"document_id": upload["id"]})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	result := decode[map[string]any](t, w)
	assert.Equal(t, true, result["vendor_created"])
	assert.Empty(t, result["warnings"])

	expense := result["expense"].(map[string]any)
	assert.Equal(t, "RE-2026-0815", expense["invoice_number"])
	assert.Equal(t, "2026-08-15", expense["date"])
	assert.Equal(t, "2026-09-14", expense["due_date"])
	assert.Equal(t, "DE89370400440532013000", expense["payee_iban"])
	assert.Equal(t, "Hallen Vermietung GmbH", expense["vendor_name"])
	assert.EqualValues(t, 254050, expense["gross_amount"])
	assert.Len(t, expense["tax_lines"], 2)

	t.Run("a second invoice of the vendor reuses it", func(t *testing.T) {
		other := a.create("/api/admin/expenses", map[string]any{
			"event_budget_item_id": rentBudgetID, "gross_amount": 100, "payment_status": "invoice_open",
		})
		changed := bytes.Replace(invoiceXML, []byte("RE-2026-0815<"), []byte("RE-2026-0816<"), 1)

		w := a.upload(fmt.Sprintf("/api/admin/expenses/%d/documents", other), nil, "zweite.xml", changed)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		doc := decode[map[string]any](t, w)
		w = a.do(http.MethodPost, fmt.Sprintf("/api/admin/expenses/%d/apply-einvoice", other),
			map[string]any{"document_id": doc["id"]})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"vendor_created":false`)
	})

	t.Run("only the expense's own documents", func(t *testing.T) {
		other := a.create("/api/admin/expenses", map[string]any{
			"event_budget_item_id": rentBudgetID, "gross_amount": 100, "payment_status": "invoice_open",
		})
		w := a.do(http.MethodPost, fmt.Sprintf("/api/admin/expenses/%d/apply-einvoice", other),
			map[string]any{"document_id": upload["id"]})
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestCaptureEInvoice(t *testing.T) {
	a := newTestAPI(t, admin)
	_, rentBudgetID, _ := setupBudget(a)

	invoiceXML, err := os.ReadFile("../einvoice/testdata/xrechnung-cii.xml")
	require.NoError(t, err)

	w := a.upload("/api/me/einvoice", nil, "rechnung.xml", invoiceXML)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"gross_total":254050`)

	w = a.upload("/api/me/einvoice", nil, "photo.jpg", jpegBytes)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	w = a.upload("/api/me/expenses", map[string]string{
		"event_budget_item_id": strconv.FormatInt(rentBudgetID, 10),
		"gross_amount":         "254050",
		"paid_by":              "invoice",
	}, "rechnung.xml", invoiceXML)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	result := decode[map[string]any](t, w)
	expense := result["expense"].(map[string]any)
	assert.Equal(t, "RE-2026-0815", expense["invoice_number"], "taken over on capture")
	assert.Equal(t, "2026-09-14", expense["due_date"])
	assert.Len(t, expense["tax_lines"], 2)
	assert.NotNil(t, expense["vendor_id"])
	assert.Empty(t, result["einvoice_warnings"])
}

func TestQuickCapture(t *testing.T) {
	a := newTestAPI(t, admin)
	_, rentBudgetID, miscBudgetID := setupBudget(a)

	a.identity = member

	w := a.do(http.MethodPut, "/api/me/profile",
		map[string]any{"payout_iban": "DE89370400440532013000", "payout_name": "Bo Member"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	t.Run("capture context", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/me/capture", nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		context := decode[struct {
			Event       struct{ Name string }
			BudgetItems []struct {
				ID         int64
				Name       string
				IsFallback bool `json:"is_fallback"`
			} `json:"budget_items"`
		}](t, w)
		assert.Equal(t, "Party 2026", context.Event.Name)
		require.Len(t, context.BudgetItems, 2)
		assert.Equal(t, rentBudgetID, context.BudgetItems[0].ID, "fallback items come last")
		assert.True(t, context.BudgetItems[1].IsFallback)
	})

	fields := func(paidBy string) map[string]string {
		return map[string]string{
			"event_budget_item_id": strconv.FormatInt(miscBudgetID, 10),
			"gross_amount":         "2380",
			"paid_by":              paidBy,
		}
	}

	t.Run("paid by me, with photo", func(t *testing.T) {
		w := a.upload("/api/me/expenses", fields("me"), "IMG_0001.jpg", jpegBytes)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		body := w.Body.String()
		assert.Contains(t, body, `"payment_status":"reimbursement_pending"`)
		assert.Contains(t, body, `"iban":"DE89370400440532013000"`, "payout details are snapshotted")
		assert.Contains(t, body, `"net_amount":2000`)
		assert.Contains(t, body, `"content_type":"image/jpeg"`)
	})

	t.Run("admins see who submitted and where to pay", func(t *testing.T) {
		a.identity = admin
		defer func() { a.identity = member }()

		for _, path := range []string{"/api/admin/expenses/1", "/api/admin/expenses"} {
			w := a.do(http.MethodGet, path, nil)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), `"submitted_by_name":"`+member.Name+`"`)
			assert.Contains(t, w.Body.String(), `"iban":"DE89370400440532013000"`)
		}
	})

	t.Run("paid by the organization needs a known method", func(t *testing.T) {
		w := a.upload("/api/me/expenses", fields("org"), "", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)

		f := fields("org")
		f["payment_method"] = "bank_transfer"
		w = a.upload("/api/me/expenses", f, "", nil)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"payment_status":"paid_by_org"`)
	})

	t.Run("invoice with due date", func(t *testing.T) {
		f := fields("invoice")
		f["due_date"] = "2026-12-31"
		w := a.upload("/api/me/expenses", f, "invoice.pdf", pdfBytes)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"due_date":"2026-12-31"`)
	})

	t.Run("rejected file stores nothing", func(t *testing.T) {
		w := a.upload("/api/me/expenses", fields("me"), "virus.exe", []byte("MZ\x90\x00binary"))
		assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
	})

	t.Run("own expenses only", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/me/expenses", nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "3", w.Header().Get("X-Total-Count"))

		w = a.do(http.MethodGet, "/api/me/documents/1/file", nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, jpegBytes, w.Body.Bytes())

		a.identity = &domain.Identity{Subject: "other-sub", Name: "Other"}
		defer func() { a.identity = member }()

		w = a.do(http.MethodGet, "/api/me/expenses", nil)
		assert.Equal(t, "0", w.Header().Get("X-Total-Count"))

		w = a.do(http.MethodGet, "/api/me/expenses/1", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)

		w = a.do(http.MethodGet, "/api/me/documents/1/file", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("members cannot use the admin expense API", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/expenses", nil)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})
}

func TestDetectContentType(t *testing.T) {
	assert.Equal(t, "image/jpeg", detectContentType(jpegBytes, "x.jpg"))
	assert.Equal(t, "application/pdf", detectContentType(pdfBytes, "x.bin"))
	assert.Equal(t, "text/xml", detectContentType([]byte(`<?xml version="1.0"?><Invoice/>`), "x.xml"))
	assert.Equal(t, "image/heic", detectContentType([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p'}, "IMG_1.HEIC"))
	assert.Equal(t, "receipt.jpg", sanitizeFileName(`C:\photos\receipt.jpg`, ".jpg"))
	assert.Equal(t, "document.pdf", sanitizeFileName("", ".pdf"))
}

func TestVendorsAPI(t *testing.T) {
	a := newTestAPI(t, admin)
	eventID, rentBudgetID, _ := setupBudget(a)

	t.Run("invalid IBAN", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/vendors", map[string]any{"name": "X", "iban": "DE00123"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	vendorID := a.create("/api/admin/vendors", map[string]any{"name": "Dixi Service"})

	t.Run("duplicate name", func(t *testing.T) {
		w := a.do(http.MethodPost, "/api/admin/vendors", map[string]any{"name": "dixi  service"})
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("no suggestion yet", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/vendors/%d/suggestion?event_id=%d", vendorID, eventID), nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"event_budget_item_id":null`)
	})

	a.create("/api/admin/expenses", map[string]any{
		"event_budget_item_id": rentBudgetID, "vendor_id": vendorID, "gross_amount": 39270,
		"payment_status": "paid_by_org", "payment_method": "bank_transfer",
	})

	t.Run("suggestion from the last expense", func(t *testing.T) {
		w := a.do(http.MethodGet, fmt.Sprintf("/api/admin/vendors/%d/suggestion?event_id=%d", vendorID, eventID), nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), fmt.Sprintf(`"event_budget_item_id":%d`, rentBudgetID))
	})

	t.Run("list shows usage, vendor in use cannot be deleted", func(t *testing.T) {
		w := a.do(http.MethodGet, "/api/admin/vendors?q=dixi", nil)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "1", w.Header().Get("X-Total-Count"))
		assert.Contains(t, w.Body.String(), `"expense_count":1`)

		w = a.do(http.MethodDelete, fmt.Sprintf("/api/admin/vendors/%d", vendorID), nil)
		assert.Equal(t, http.StatusConflict, w.Code)
	})
}
