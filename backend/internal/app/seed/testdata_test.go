package seed

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

var testNow = time.Date(2026, time.November, 27, 12, 0, 0, 0, time.UTC)

func seededStore(t *testing.T, name string) *store.Store {
	t.Helper()

	db, err := store.NewSqliteNamedMemoryStore(strings.ReplaceAll(t.Name()+"_"+name, "/", "_"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, Run(context.Background(), db, "evoke", slog.Default()))

	return db
}

func TestTestData(t *testing.T) {
	ctx := context.Background()
	db := seededStore(t, "a")

	summary, err := TestData(ctx, db, TestDataOptions{PartyName: "Evoke", Now: testNow})
	require.NoError(t, err)
	assert.Equal(t, 5, summary.Events)
	assert.Equal(t, 7, summary.Users)
	assert.Positive(t, summary.EventBudgetItems)

	events, _, err := db.ListEvents(ctx, store.ListQuery{Sort: "year", End: 10})
	require.NoError(t, err)
	require.Len(t, events, 5)

	years := make([]int, 0, len(events))
	for _, e := range events {
		years = append(years, e.Year)
	}

	assert.Equal(t, []int{2021, 2022, 2024, 2025, 2026}, years, "with a gap year")
	assert.Equal(t, store.EventStatusPlanning, events[4].Status)
	assert.Equal(t, store.EventStatusClosing, events[3].Status)
	assert.Equal(t, "Evoke 2026", events[4].Name)
	assert.Equal(t, "2026-08-14", *events[4].StartsAt)
	assert.Equal(t, "2026-08-16", *events[4].EndsAt)

	t.Run("rollover has proposals", func(t *testing.T) {
		previous, proposals, err := db.Rollover(ctx, events[4].ID)
		require.NoError(t, err)
		assert.Equal(t, "Evoke 2025", previous.Name)
		assert.NotEmpty(t, proposals)
	})

	t.Run("users have valid payout details", func(t *testing.T) {
		users, _, err := db.ListUsers(ctx, store.ListQuery{End: 20})
		require.NoError(t, err)
		require.Len(t, users, 7)

		admins := 0

		for _, u := range users {
			assert.True(t, domain.ValidIBAN(u.PayoutIBAN), u.PayoutIBAN)
			assert.Equal(t, u.Name, u.PayoutName)

			if u.IsAdmin {
				admins++
			}
		}

		assert.Equal(t, 1, admins)
	})

	t.Run("only into an empty instance", func(t *testing.T) {
		_, err := TestData(ctx, db, TestDataOptions{PartyName: "Evoke", Now: testNow})
		assert.ErrorIs(t, err, ErrNotEmpty)
	})
}

func TestTestData_Reproducible(t *testing.T) {
	ctx := context.Background()
	forecasts := func(db *store.Store) []int64 {
		_, err := TestData(ctx, db, TestDataOptions{PartyName: "Evoke", Now: testNow})
		require.NoError(t, err)

		items, _, err := db.ListEventBudgetItems(ctx, store.ListQuery{End: 1000})
		require.NoError(t, err)

		result := make([]int64, 0, len(items))
		for _, item := range items {
			assert.Zero(t, item.ForecastAmount%500, "rounded to 5 units")
			result = append(result, item.ForecastAmount)
		}

		return result
	}

	assert.Equal(t, forecasts(seededStore(t, "a")), forecasts(seededStore(t, "b")))
}

func TestTestData_NeedsMasterData(t *testing.T) {
	db, err := store.NewSqliteNamedMemoryStore(t.Name())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = TestData(context.Background(), db, TestDataOptions{Now: testNow})
	assert.ErrorIs(t, err, ErrNoMasterData)
}
