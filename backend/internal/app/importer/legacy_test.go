package importer

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/potibm/bilagsapparat/internal/app/config"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

func loadFixture(t *testing.T) []LegacyRow {
	t.Helper()

	file, err := os.Open("testdata/legacy.csv")
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	rows, err := ParseLegacyCSV(file)
	require.NoError(t, err)

	return rows
}

func TestParseLegacyCSV(t *testing.T) {
	rows := loadFixture(t)
	require.Len(t, rows, 8)

	van := rows[0]
	assert.Equal(t, 2019, van.Year)
	assert.Equal(t, "Van 7,5t", van.Item, "quoted commas stay in the item")
	assert.Equal(t, "truck_rental", van.Key)
	assert.Equal(t, "Logistics & Vehicles", van.Category)
	assert.EqualValues(t, 10000, van.Net)
	assert.Equal(t, 1900, van.VATRateBP)
	assert.EqualValues(t, 1900, van.VATAmount)
	assert.EqualValues(t, 11900, van.GrossTotal)

	flyer := rows[2]
	assert.EqualValues(t, 12345, flyer.Net)
	assert.EqualValues(t, 2346, flyer.VATAmount, "computed from net and rate, rounded per row")

	assert.Empty(t, rows[6].Item)
}

func TestParseLegacyCSV_Errors(t *testing.T) {
	_, err := ParseLegacyCSV(strings.NewReader("Year,Item\n2019,x\n"))
	require.ErrorIs(t, err, ErrInvalidCSV)
	assert.Contains(t, err.Error(), "missing column")

	// An older export without the master data columns must not be imported.
	_, err = ParseLegacyCSV(strings.NewReader("Year,Category,Billing_Account,Net_Cost,VAT_Rate\n2019,,x,1,19\n"))
	require.ErrorIs(t, err, ErrInvalidCSV)
	assert.Contains(t, err.Error(), "missing column Billing_Account_Name")

	csv := "Year,Category,Billing_Account,Billing_Account_Name,Net_Cost,VAT_Rate\n" +
		"2019,Transport,Truck Rental,Trucks,10,19\n" +
		"20x9,Transport,truck_rental,Trucks,10,19\n" +
		"2019,Transport,truck_rental,Trucks,1.234,19\n" +
		"2019,Transport,truck_rental,Trucks,10,190%\n"
	_, err = ParseLegacyCSV(strings.NewReader(csv))
	require.ErrorIs(t, err, ErrInvalidCSV)
	assert.Contains(t, err.Error(), "line 2: invalid billing account")
	assert.Contains(t, err.Error(), "line 3: invalid year")
	assert.Contains(t, err.Error(), "line 5: invalid VAT rate")
	assert.NotContains(t, err.Error(), "line 4", "a dot is a decimal separator")
}

func newStore(t *testing.T) *store.Store {
	t.Helper()

	db, err := store.NewSqliteNamedMemoryStore(strings.ReplaceAll(t.Name(), "/", "_"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

func TestImportLegacy(t *testing.T) {
	ctx := context.Background()
	db := newStore(t)
	rows := loadFixture(t)
	opts := LegacyOptions{PartyName: "Evoke", AmountBasis: config.AmountBasisNet}

	summary, err := ImportLegacy(ctx, db, rows, opts)
	require.NoError(t, err)
	assert.Equal(t, 2, summary.EventsCreated)
	assert.Equal(t, []int{2019, 2022}, summary.Years)
	assert.Equal(t, 4, summary.CategoriesCreated)
	assert.Equal(t, 5, summary.BudgetItemsCreated)
	assert.Equal(t, 7, summary.EventBudgetItemsCreated)
	assert.Equal(t, 8, summary.ExpensesCreated)
	assert.Equal(t, 0, summary.ExpensesReplaced)

	event, err := db.EventByYear(ctx, 2019)
	require.NoError(t, err)
	assert.Equal(t, "Evoke 2019", event.Name)
	assert.Equal(t, store.EventStatusLocked, event.Status)

	items, _, err := db.ListEventBudgetItems(ctx, store.ListQuery{
		Filters: map[string]string{"event_id": "1"}, Sort: "forecast_amount", Order: "DESC",
	})
	require.NoError(t, err)
	require.Len(t, items, 4)
	assert.EqualValues(t, 20000, items[0].ForecastAmount, "two identical truck rows add up")
	assert.EqualValues(t, 20000, items[0].Actual, "the imported expenses are the actual")
	assert.True(t, items[0].IsComplete)

	expenses, total, err := db.ListExpenses(ctx, store.ListQuery{Filters: map[string]string{"event_id": "1"}})
	require.NoError(t, err)
	assert.EqualValues(t, 5, total)
	assert.Equal(t, store.SourceImport, expenses[0].Source)
	assert.Equal(t, store.ReviewReviewed, expenses[0].ReviewStatus)
	assert.Equal(t, "Van 7,5t", expenses[0].Description)
	assert.EqualValues(t, 11900, expenses[0].GrossAmount)

	// An expense captured in the app must survive a re-import.
	captured := store.Expense{
		EventBudgetItemID: items[0].ID,
		ReviewStatus:      store.ReviewSubmitted,
		PaymentStatus:     store.PaymentPaidByOrg,
		Source:            store.SourceApp,
		TaxLines:          []store.ExpenseTaxLine{{TaxRateBP: 1900, NetAmount: 100, TaxAmount: 19}},
	}
	require.NoError(t, db.CreateExpense(ctx, &captured))

	t.Run("second run updates instead of duplicating", func(t *testing.T) {
		again, err := ImportLegacy(ctx, db, rows, opts)
		require.NoError(t, err)
		assert.Equal(t, 0, again.EventsCreated)
		assert.Equal(t, 2, again.EventsExisting)
		assert.Equal(t, 0, again.CategoriesCreated)
		assert.Equal(t, 0, again.BudgetItemsCreated)
		assert.Equal(t, 0, again.EventBudgetItemsCreated)
		assert.Equal(t, 8, again.ExpensesCreated)
		assert.Equal(t, 8, again.ExpensesReplaced)

		_, total, err := db.ListExpenses(ctx, store.ListQuery{})
		require.NoError(t, err)
		assert.EqualValues(t, 9, total, "8 imported (replaced) + 1 captured")

		count, err := db.CountEvents(ctx)
		require.NoError(t, err)
		assert.EqualValues(t, 2, count)
	})

	t.Run("gross basis", func(t *testing.T) {
		gross := LegacyOptions{PartyName: "Evoke", AmountBasis: config.AmountBasisGross}
		_, err := ImportLegacy(ctx, db, rows, gross)
		require.NoError(t, err)

		items, _, err := db.ListEventBudgetItems(ctx, store.ListQuery{
			Filters: map[string]string{"event_id": "1"}, Sort: "forecast_amount", Order: "DESC",
		})
		require.NoError(t, err)
		assert.EqualValues(t, 23800, items[0].ForecastAmount)
	})
}

func TestImportLegacy_ExistingMasterData(t *testing.T) {
	ctx := context.Background()
	db := newStore(t)

	seeded, err := db.SeedMasterData(ctx, []store.SeedCategory{{
		Name:  "Logistics & Vehicles",
		Items: []store.SeedBudgetItem{{Key: "truck_rental", Name: "Old name", Recurring: false}},
	}})
	require.NoError(t, err)
	require.True(t, seeded)

	summary, err := ImportLegacy(ctx, db, loadFixture(t), LegacyOptions{PartyName: "Evoke"})
	require.NoError(t, err)
	assert.Equal(t, 3, summary.CategoriesCreated, "the seeded category is reused")
	assert.Equal(t, 4, summary.BudgetItemsCreated)

	all, err := db.AllBudgetItems(ctx)
	require.NoError(t, err)

	for _, item := range all {
		if item.Key == "truck_rental" {
			assert.Equal(t, "Truck & van rental", item.Name, "name follows the CSV")
			assert.False(t, item.Recurring, "flags set by admins are kept")
		}
	}
}
