package gorm

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestStore opens an in-memory database of its own, so tests do not share data.
func newTestStore(t *testing.T) *Store {
	t.Helper()

	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())

	s, err := NewSqliteNamedMemoryStore(name)
	require.NoError(t, err)

	t.Cleanup(func() { _ = s.Close() })

	return s
}

func adminCtx() context.Context {
	return context.WithValue(context.Background(), domain.UserIDKey, "admin-sub")
}

func strPtr(s string) *string { return &s }

func seedBasics(t *testing.T, s *Store) (category MasterCategory, rent, oneOff MasterBudgetItem) {
	t.Helper()

	ctx := adminCtx()
	category = MasterCategory{Name: "Venue", Position: 10}
	require.NoError(t, s.CreateCategory(ctx, &category))

	rent = MasterBudgetItem{Key: "venue_rent", Name: "Venue rent", CategoryID: category.ID, Recurring: true}
	require.NoError(t, s.CreateBudgetItem(ctx, &rent))

	oneOff = MasterBudgetItem{Key: "anniversary_cake", Name: "Anniversary cake", CategoryID: category.ID}
	require.NoError(t, s.CreateBudgetItem(ctx, &oneOff))

	return category, rent, oneOff
}

func TestCategoriesAndBudgetItems(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	category, rent, oneOff := seedBasics(t, s)

	assert.Equal(t, "admin-sub", category.CreatedBy, "audit columns are filled from the context")
	assert.False(t, oneOff.Recurring, "an explicit false must survive the insert")

	t.Run("duplicate key", func(t *testing.T) {
		dup := MasterBudgetItem{Key: "venue_rent", Name: "Again", CategoryID: category.ID}
		assert.ErrorIs(t, s.CreateBudgetItem(ctx, &dup), ErrDuplicate)
	})

	t.Run("unknown category", func(t *testing.T) {
		item := MasterBudgetItem{Key: "x", Name: "X", CategoryID: 999}
		assert.ErrorIs(t, s.CreateBudgetItem(ctx, &item), ErrInvalidReference)
	})

	t.Run("list with filter and sort", func(t *testing.T) {
		items, total, err := s.ListBudgetItems(ctx, ListQuery{
			Sort: "key", Order: "DESC", End: 10, Filters: map[string]string{"recurring": "true"},
		})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		assert.Equal(t, rent.ID, items[0].ID)
	})

	t.Run("invalid sort field", func(t *testing.T) {
		_, _, err := s.ListBudgetItems(ctx, ListQuery{Sort: "drop table"})
		assert.ErrorIs(t, err, ErrInvalidSortField)
	})

	t.Run("category with items cannot be deleted", func(t *testing.T) {
		assert.ErrorIs(t, s.DeleteCategory(ctx, category.ID), ErrInUse)
	})

	t.Run("deleted key can be reused", func(t *testing.T) {
		require.NoError(t, s.DeleteBudgetItem(ctx, oneOff.ID))

		again := MasterBudgetItem{Key: "anniversary_cake", Name: "Cake", CategoryID: category.ID}
		assert.NoError(t, s.CreateBudgetItem(ctx, &again))
	})
}

func TestEventBudgetAndRollover(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	_, rent, oneOff := seedBasics(t, s)

	e2024 := Event{Name: "Party 2024", Year: 2024, StartsAt: strPtr("2024-08-16")}
	e2026 := Event{Name: "Party 2026", Year: 2026}

	require.NoError(t, s.CreateEvent(ctx, &e2024))
	require.NoError(t, s.CreateEvent(ctx, &e2026))
	assert.Equal(t, EventStatusPlanning, e2024.Status)

	t.Run("dates stay calendar dates", func(t *testing.T) {
		loaded, err := s.GetEvent(ctx, e2024.ID)
		require.NoError(t, err)
		assert.Equal(t, "2024-08-16", *loaded.StartsAt)
	})

	t.Run("no previous event", func(t *testing.T) {
		previous, proposals, err := s.Rollover(ctx, e2024.ID)
		require.NoError(t, err)
		assert.Nil(t, previous)
		assert.Empty(t, proposals)
	})

	require.NoError(t, s.CreateEventBudgetItem(ctx, &EventBudgetItem{
		EventID: e2024.ID, MasterBudgetItemID: rent.ID, ForecastAmount: 150000,
	}))
	require.NoError(t, s.CreateEventBudgetItem(ctx, &EventBudgetItem{
		EventID: e2024.ID, MasterBudgetItemID: oneOff.ID, ForecastAmount: 5000,
	}))

	t.Run("duplicate item per event", func(t *testing.T) {
		err := s.CreateEventBudgetItem(ctx, &EventBudgetItem{EventID: e2024.ID, MasterBudgetItemID: rent.ID})
		assert.ErrorIs(t, err, ErrDuplicate)
	})

	t.Run("effective is at least the forecast while open", func(t *testing.T) {
		items, _, err := s.ListEventBudgetItems(ctx, ListQuery{
			Filters: map[string]string{"event_id": "1"},
			Sort:    "forecast_amount",
			Order:   "DESC",
		})
		require.NoError(t, err)
		require.Len(t, items, 2)
		assert.EqualValues(t, 150000, items[0].Effective)
	})

	t.Run("rollover offers recurring items of the previous event (gap years are fine)", func(t *testing.T) {
		previous, proposals, err := s.Rollover(ctx, e2026.ID)
		require.NoError(t, err)
		require.NotNil(t, previous)
		assert.Equal(t, e2024.ID, previous.ID)
		require.Len(t, proposals, 1)
		assert.Equal(t, "venue_rent", proposals[0].Key)
		assert.EqualValues(t, 150000, proposals[0].ProposedForecast)
		assert.False(t, proposals[0].AlreadyPlanned)
	})

	t.Run("apply rollover is idempotent", func(t *testing.T) {
		items := []RolloverItem{{MasterBudgetItemID: rent.ID, ForecastAmount: 160000}}

		created, err := s.ApplyRollover(ctx, e2026.ID, items)
		require.NoError(t, err)
		assert.Equal(t, 1, created)

		created, err = s.ApplyRollover(ctx, e2026.ID, items)
		require.NoError(t, err)
		assert.Equal(t, 0, created)

		_, proposals, err := s.Rollover(ctx, e2026.ID)
		require.NoError(t, err)
		assert.True(t, proposals[0].AlreadyPlanned)
	})

	t.Run("event with budget cannot be deleted", func(t *testing.T) {
		assert.ErrorIs(t, s.DeleteEvent(ctx, e2024.ID), ErrInUse)
	})
}

func TestComputeEffective(t *testing.T) {
	open := EventBudgetItem{ForecastAmount: 1000, Actual: 400}
	open.ComputeEffective()
	assert.EqualValues(t, 1000, open.Effective)

	over := EventBudgetItem{ForecastAmount: 1000, Actual: 1400}
	over.ComputeEffective()
	assert.EqualValues(t, 1400, over.Effective)

	done := EventBudgetItem{ForecastAmount: 1000, Actual: 400, IsComplete: true}
	done.ComputeEffective()
	assert.EqualValues(t, 400, done.Effective)
}

func TestUsers(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := time.Now()

	user, err := s.UpsertUser(ctx, UserIdentity{Subject: "sub-1", Name: "Ada", Email: "ada@example.com"}, now)
	require.NoError(t, err)
	assert.False(t, user.IsAdmin)

	_, err = s.UpdatePayout(ctx, "sub-1", "DE89370400440532013000", "Ada Lovelace", "")
	require.NoError(t, err)

	user, err = s.UpsertUser(ctx, UserIdentity{Subject: "sub-1", Name: "Ada L.", IsAdmin: true}, now)
	require.NoError(t, err)
	assert.Equal(t, "Ada L.", user.Name)
	assert.True(t, user.IsAdmin)
	assert.Equal(t, "DE89370400440532013000", user.PayoutIBAN, "login must not clear payout details")

	_, err = s.UpdatePayout(ctx, "unknown", "", "", "")
	assert.ErrorIs(t, err, ErrNotFound)

	users, total, err := s.ListUsers(ctx, ListQuery{})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Len(t, users, 1)
}

func TestSeedMasterData(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	categories := []SeedCategory{{Name: "Venue", Items: []SeedBudgetItem{
		{Key: "venue_rent", Name: "Venue rent", Recurring: true},
		{Key: "misc_venue", Name: "Misc (Venue)", Recurring: true, IsFallback: true},
	}}}

	seeded, err := s.SeedMasterData(ctx, categories)
	require.NoError(t, err)
	assert.True(t, seeded)

	seeded, err = s.SeedMasterData(ctx, categories)
	require.NoError(t, err)
	assert.False(t, seeded, "seeding runs only on an empty database")

	items, total, err := s.ListBudgetItems(ctx, ListQuery{Filters: map[string]string{"category_id": "1"}})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	assert.Len(t, items, 2)
}

func TestSearchFilters(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	_, rent, _ := seedBasics(t, s)

	event := Event{Name: "Party 2026", Year: 2026}
	require.NoError(t, s.CreateEvent(ctx, &event))
	require.NoError(t, s.CreateEventBudgetItem(ctx, &EventBudgetItem{EventID: event.ID, MasterBudgetItemID: rent.ID}))

	items, total, err := s.ListBudgetItems(ctx, ListQuery{Filters: map[string]string{"q": "RENT"}})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, rent.ID, items[0].ID)

	_, total, err = s.ListBudgetItems(ctx, ListQuery{Filters: map[string]string{"q": "venue_r"}})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total, "the key matches too")

	_, total, err = s.ListBudgetItems(ctx, ListQuery{Filters: map[string]string{"q": "  "}})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total, "an empty search filters nothing")

	planned, _, err := s.ListEventBudgetItems(ctx, ListQuery{Filters: map[string]string{"q": "rent"}})
	require.NoError(t, err)
	require.Len(t, planned, 1)
	assert.Equal(t, "Venue rent", planned[0].Name)

	_, total, err = s.ListEventBudgetItems(ctx, ListQuery{Filters: map[string]string{"q": "cake"}})
	require.NoError(t, err)
	assert.EqualValues(t, 0, total)

	_, total, err = s.ListCategories(ctx, ListQuery{Filters: map[string]string{"q": "ven"}})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)

	_, total, err = s.ListEvents(ctx, ListQuery{Filters: map[string]string{"q": "2026"}})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
}

func TestListByIDsWithoutRange(t *testing.T) {
	s := newTestStore(t)
	ctx := adminCtx()
	category, _, _ := seedBasics(t, s)

	var ids []int64

	for i := range defaultPageSize + 5 {
		item := MasterBudgetItem{Key: fmt.Sprintf("item_%d", i), Name: "Item", CategoryID: category.ID}
		require.NoError(t, s.CreateBudgetItem(ctx, &item))

		ids = append(ids, item.ID)
	}

	items, total, err := s.ListBudgetItems(ctx, ListQuery{IDs: ids})
	require.NoError(t, err)
	assert.EqualValues(t, len(ids), total)
	assert.Len(t, items, len(ids), "React Admin's getMany sends no range and needs every record")
}
