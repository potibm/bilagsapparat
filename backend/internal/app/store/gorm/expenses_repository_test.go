package gorm

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpenses(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	_, rent, _ := seedBasics(t, s)

	event := Event{Name: "Party 2026", Year: 2026}
	require.NoError(t, s.CreateEvent(ctx, &event))

	budget := EventBudgetItem{EventID: event.ID, MasterBudgetItemID: rent.ID, ForecastAmount: 100000}
	require.NoError(t, s.CreateEventBudgetItem(ctx, &budget))

	hall := Vendor{Name: "Hall GmbH"}
	require.NoError(t, s.CreateVendor(ctx, &hall))

	newExpense := func(lines ...ExpenseTaxLine) Expense {
		return Expense{
			EventBudgetItemID: budget.ID,
			VendorID:          &hall.ID,
			ReviewStatus:      ReviewSubmitted,
			PaymentStatus:     PaymentInvoiceOpen,
			Source:            SourceApp,
			TaxLines:          lines,
		}
	}

	invoice := newExpense(
		ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 50000, TaxAmount: 9500},
		ExpenseTaxLine{TaxRateBP: 700, NetAmount: 10000, TaxAmount: 700},
	)
	require.NoError(t, s.CreateExpense(ctx, &invoice))
	assert.Equal(t, event.ID, invoice.EventID, "event comes from the budget item")
	assert.EqualValues(t, 60000, invoice.NetAmount)
	assert.EqualValues(t, 70200, invoice.GrossAmount)

	t.Run("names the submitter", func(t *testing.T) {
		user, err := s.UpsertUser(ctx, UserIdentity{Subject: "bo", Name: "Bo Member"}, time.Now())
		require.NoError(t, err)

		submitted := newExpense(ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 100, TaxAmount: 19})
		submitted.SubmittedByID = &user.ID
		require.NoError(t, s.CreateExpense(ctx, &submitted))
		assert.Equal(t, "Bo Member", submitted.SubmittedByName)

		loaded, err := s.GetExpense(ctx, invoice.ID)
		require.NoError(t, err)
		assert.Empty(t, loaded.SubmittedByName, "entered by an admin")

		require.NoError(t, s.DeleteExpense(ctx, submitted.ID))
	})

	t.Run("needs a tax line and a known budget item", func(t *testing.T) {
		empty := newExpense()
		require.ErrorIs(t, s.CreateExpense(ctx, &empty), ErrInvalidExpense)

		unknown := newExpense(ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 1, TaxAmount: 0})
		unknown.EventBudgetItemID = 999
		require.ErrorIs(t, s.CreateExpense(ctx, &unknown), ErrInvalidReference)
	})

	t.Run("actual and effective in the budget", func(t *testing.T) {
		item, err := s.GetEventBudgetItem(ctx, budget.ID)
		require.NoError(t, err)
		assert.EqualValues(t, 60000, item.Actual, "net basis by default")
		assert.EqualValues(t, 100000, item.Effective, "forecast is the floor while open")
		assert.Equal(t, "Venue rent", item.Name)
		assert.Equal(t, "venue_rent", item.Key)

		s.SetAmountBasis("gross")
		defer s.SetAmountBasis("net")

		item, err = s.GetEventBudgetItem(ctx, budget.ID)
		require.NoError(t, err)
		assert.EqualValues(t, 70200, item.Actual)
	})

	t.Run("update replaces the tax lines", func(t *testing.T) {
		loaded, err := s.GetExpense(ctx, invoice.ID)
		require.NoError(t, err)
		require.Len(t, loaded.TaxLines, 2)
		assert.Equal(t, "Venue rent", loaded.BudgetItemName)
		assert.Equal(t, "Hall GmbH", loaded.VendorName)

		loaded.TaxLines = []ExpenseTaxLine{{TaxRateBP: 1900, NetAmount: 120000, TaxAmount: 22800}}
		require.NoError(t, s.UpdateExpense(ctx, loaded))

		again, err := s.GetExpense(ctx, invoice.ID)
		require.NoError(t, err)
		require.Len(t, again.TaxLines, 1)
		assert.EqualValues(t, 142800, again.GrossAmount)

		item, err := s.GetEventBudgetItem(ctx, budget.ID)
		require.NoError(t, err)
		assert.EqualValues(t, 120000, item.Effective, "actual above forecast")
	})

	t.Run("filters", func(t *testing.T) {
		paid := newExpense(ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 1000, TaxAmount: 190})
		paid.PaymentStatus = PaymentPaidByOrg
		require.NoError(t, s.CreateExpense(ctx, &paid))

		require.NoError(t, s.CreateDocument(ctx, &Document{
			ExpenseID: &paid.ID, FileName: "r.jpg", ContentType: "image/jpeg", Size: 3, SHA256: "abc",
			StoragePath: "x",
		}))

		missing, total, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"missing_receipt": "true"}})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		assert.Equal(t, invoice.ID, missing[0].ID)

		_, total, err = s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"to_transfer": "true"}})
		require.NoError(t, err)
		assert.EqualValues(t, 0, total, "only reviewed expenses are to transfer")

		unreviewed, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"open_unreviewed": "true"}})
		require.NoError(t, err)
		require.Len(t, unreviewed, 1)
		assert.Equal(t, invoice.ID, unreviewed[0].ID)

		invoice.ReviewStatus = ReviewReviewed
		require.NoError(t, s.SaveExpenseState(ctx, &invoice))

		open, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"to_transfer": "true"}})
		require.NoError(t, err)
		require.Len(t, open, 1)
		assert.Equal(t, invoice.ID, open[0].ID)

		byEvent, _, err := s.ListExpenses(ctx, ListQuery{
			Filters: map[string]string{"event_id": strconv.FormatInt(event.ID, 10)},
		})
		require.NoError(t, err)
		assert.Len(t, byEvent, 2)
		assert.Len(t, byEvent[1].Documents, 1, "documents are preloaded")

		search, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"q": "hall"}})
		require.NoError(t, err)
		assert.Len(t, search, 2)
	})

	t.Run("rejected expenses do not count", func(t *testing.T) {
		before, err := s.GetEventBudgetItem(ctx, budget.ID)
		require.NoError(t, err)

		rejected := newExpense(ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 5000, TaxAmount: 950})
		require.NoError(t, s.CreateExpense(ctx, &rejected))

		rejected.ReviewStatus = ReviewRejected
		rejected.ReviewNote = "private"
		require.NoError(t, s.SaveExpenseState(ctx, &rejected))

		after, err := s.GetEventBudgetItem(ctx, budget.ID)
		require.NoError(t, err)
		assert.Equal(t, before.Actual, after.Actual)

		loaded, err := s.GetExpense(ctx, rejected.ID)
		require.NoError(t, err)
		assert.Equal(t, "private", loaded.ReviewNote)
	})

	t.Run("an original photo alone is no receipt", func(t *testing.T) {
		photoOnly := newExpense(ExpenseTaxLine{TaxRateBP: 1900, NetAmount: 100, TaxAmount: 19})
		require.NoError(t, s.CreateExpense(ctx, &photoOnly))
		require.NoError(t, s.CreateDocument(ctx, &Document{
			ExpenseID: &photoOnly.ID, Kind: DocumentKindOriginal, FileName: "o.jpg", ContentType: "image/jpeg",
			SHA256: "orig", StoragePath: "o",
		}))

		missing, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"missing_receipt": "true"}})
		require.NoError(t, err)

		ids := make([]int64, 0, len(missing))
		for _, expense := range missing {
			ids = append(ids, expense.ID)
		}

		assert.Contains(t, ids, photoOnly.ID)
	})

	t.Run("budget item with expenses cannot be deleted", func(t *testing.T) {
		assert.ErrorIs(t, s.DeleteEventBudgetItem(ctx, budget.ID), ErrInUse)
	})

	t.Run("documents are voided, not deleted", func(t *testing.T) {
		doc := Document{
			ExpenseID: &invoice.ID, FileName: "a.pdf", ContentType: "application/pdf", SHA256: "dup", StoragePath: "y",
		}
		require.NoError(t, s.CreateDocument(ctx, &doc))

		dups, err := s.DocumentsBySHA256(ctx, "dup")
		require.NoError(t, err)
		assert.Len(t, dups, 1)

		voided, err := s.VoidDocument(ctx, doc.ID, "wrong file")
		require.NoError(t, err)
		assert.NotNil(t, voided.VoidedAt)

		dups, err = s.DocumentsBySHA256(ctx, "dup")
		require.NoError(t, err)
		assert.Empty(t, dups)

		missing, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"missing_receipt": "true"}})
		require.NoError(t, err)

		ids := make([]int64, 0, len(missing))
		for _, expense := range missing {
			ids = append(ids, expense.ID)
		}

		assert.Contains(t, ids, invoice.ID, "a voided document does not count as receipt")
	})
}

func TestVendors(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	_, rent, oneOff := seedBasics(t, s)

	e2025 := Event{Name: "Party 2025", Year: 2025}
	e2026 := Event{Name: "Party 2026", Year: 2026}

	require.NoError(t, s.CreateEvent(ctx, &e2025))
	require.NoError(t, s.CreateEvent(ctx, &e2026))

	budget := func(event Event, item MasterBudgetItem) EventBudgetItem {
		b := EventBudgetItem{EventID: event.ID, MasterBudgetItemID: item.ID}
		require.NoError(t, s.CreateEventBudgetItem(ctx, &b))

		return b
	}

	rent2025 := budget(e2025, rent)
	rent2026 := budget(e2026, rent)
	cake2026 := budget(e2026, oneOff)

	hall := Vendor{Name: "  Hall   GmbH ", IBAN: "DE89370400440532013000", DefaultBudgetItemID: &oneOff.ID}
	require.NoError(t, s.CreateVendor(ctx, &hall))
	assert.Equal(t, "Hall GmbH", hall.Name, "whitespace is normalized")

	t.Run("names are unique, ignoring case", func(t *testing.T) {
		dup := Vendor{Name: "hall gmbh"}
		assert.ErrorIs(t, s.CreateVendor(ctx, &dup), ErrDuplicate)
	})

	t.Run("suggestion falls back to the default budget item", func(t *testing.T) {
		suggested, err := s.SuggestBudgetItem(ctx, hall.ID, e2026.ID)
		require.NoError(t, err)
		require.NotNil(t, suggested)
		assert.Equal(t, cake2026.ID, *suggested)
	})

	book := func(budgetID int64, invoice string) error {
		expense := Expense{
			EventBudgetItemID: budgetID,
			VendorID:          &hall.ID,
			InvoiceNumber:     invoice,
			ReviewStatus:      ReviewSubmitted,
			PaymentStatus:     PaymentInvoiceOpen,
			Source:            SourceApp,
			TaxLines:          []ExpenseTaxLine{{TaxRateBP: 1900, NetAmount: 1000, TaxAmount: 190}},
		}

		return s.CreateExpense(ctx, &expense)
	}

	require.NoError(t, book(rent2025.ID, "R-2025-17"))

	t.Run("suggestion follows the vendor's last expense", func(t *testing.T) {
		suggested, err := s.SuggestBudgetItem(ctx, hall.ID, e2026.ID)
		require.NoError(t, err)
		require.NotNil(t, suggested)
		assert.Equal(t, rent2026.ID, *suggested, "same master budget item, in the new event")
	})

	t.Run("same invoice number twice", func(t *testing.T) {
		assert.ErrorIs(t, book(rent2026.ID, "r-2025-17"), ErrDuplicateInvoice)
		assert.NoError(t, book(rent2026.ID, ""), "receipts without number are fine")
	})

	t.Run("list with counts and search", func(t *testing.T) {
		vendors, total, err := s.ListVendors(ctx, ListQuery{Filters: map[string]string{"q": "HALL"}})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		assert.EqualValues(t, 2, vendors[0].ExpenseCount)

		expenses, _, err := s.ListExpenses(ctx, ListQuery{Filters: map[string]string{"q": "hall"}})
		require.NoError(t, err)
		assert.Len(t, expenses, 2, "expense search finds the vendor name")
	})

	t.Run("vendor with expenses cannot be deleted", func(t *testing.T) {
		assert.ErrorIs(t, s.DeleteVendor(ctx, hall.ID), ErrInUse)
	})
}

func TestDocumentEventID(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	_, rent, _ := seedBasics(t, s)

	event := Event{Name: "Party 2026", Year: 2026}
	require.NoError(t, s.CreateEvent(ctx, &event))

	budget := EventBudgetItem{EventID: event.ID, MasterBudgetItemID: rent.ID}
	require.NoError(t, s.CreateEventBudgetItem(ctx, &budget))

	expense := Expense{
		EventBudgetItemID: budget.ID,
		ReviewStatus:      ReviewSubmitted,
		PaymentStatus:     PaymentInvoiceOpen,
		Source:            SourceApp,
		TaxLines:          []ExpenseTaxLine{{TaxRateBP: 1900, NetAmount: 100, TaxAmount: 19}},
	}
	require.NoError(t, s.CreateExpense(ctx, &expense))

	document := Document{ExpenseID: &expense.ID, FileName: "a.pdf", SHA256: "abc", StoragePath: "a.pdf"}
	require.NoError(t, s.CreateDocument(ctx, &document))

	eventID, err := s.DocumentEventID(ctx, document.ID)
	require.NoError(t, err)
	assert.Equal(t, event.ID, eventID)

	_, err = s.DocumentEventID(ctx, 999)
	require.ErrorIs(t, err, ErrNotFound)
}
