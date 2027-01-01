package gorm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newActiveTestStore(t *testing.T) *Store {
	t.Helper()

	s, err := NewSqliteNamedMemoryStore(t.Name())
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	return s
}

func addEvent(t *testing.T, s *Store, year int, status string) *Event {
	t.Helper()

	event := &Event{Name: "Party", Year: year, Status: status}
	require.NoError(t, s.CreateEvent(context.Background(), event))

	return event
}

func activeID(t *testing.T, s *Store) int64 {
	t.Helper()

	event, err := s.CaptureEvent(context.Background())
	require.NoError(t, err)

	return event.ID
}

func TestActiveEventStaysWhenAnotherIsCreated(t *testing.T) {
	s := newActiveTestStore(t)

	first := addEvent(t, s, 2027, EventStatusPlanning)
	later := addEvent(t, s, 2028, EventStatusPlanning)

	assert.True(t, first.IsActive)
	assert.False(t, later.IsActive)
	assert.Equal(t, first.ID, activeID(t, s))
}

func TestActivateEvent(t *testing.T) {
	ctx := context.Background()
	s := newActiveTestStore(t)
	first := addEvent(t, s, 2027, EventStatusClosing)
	second := addEvent(t, s, 2028, EventStatusPlanning)
	locked := addEvent(t, s, 2025, EventStatusLocked)

	activated, err := s.ActivateEvent(ctx, second.ID)
	require.NoError(t, err)
	assert.True(t, activated.IsActive)
	assert.Equal(t, second.ID, activeID(t, s))

	reloaded, err := s.GetEvent(ctx, first.ID)
	require.NoError(t, err)
	assert.False(t, reloaded.IsActive)

	_, err = s.ActivateEvent(ctx, locked.ID)
	require.ErrorIs(t, err, ErrActivateLocked)

	_, err = s.ActivateEvent(ctx, 999)
	require.ErrorIs(t, err, ErrNotFound)
}

func TestActiveEventCannotBeLockedOrDeletedWhileAnotherIsOpen(t *testing.T) {
	ctx := context.Background()
	s := newActiveTestStore(t)
	active := addEvent(t, s, 2027, EventStatusClosing)
	addEvent(t, s, 2028, EventStatusPlanning)

	locked := *active
	locked.Status = EventStatusLocked
	require.ErrorIs(t, s.UpdateEvent(ctx, &locked), ErrActiveEvent)
	require.ErrorIs(t, s.DeleteEvent(ctx, active.ID), ErrActiveEvent)
	assert.Equal(t, active.ID, activeID(t, s))
}

func TestLockingTheOnlyOpenEventEndsCapture(t *testing.T) {
	ctx := context.Background()
	s := newActiveTestStore(t)
	event := addEvent(t, s, 2027, EventStatusClosing)

	event.Status = EventStatusLocked
	require.NoError(t, s.UpdateEvent(ctx, event))
	assert.False(t, event.IsActive)

	_, err := s.CaptureEvent(ctx)
	require.ErrorIs(t, err, ErrNotFound)

	// Reopened, it is the only open event again and so the active one.
	event.Status = EventStatusClosing
	require.NoError(t, s.UpdateEvent(ctx, event))
	assert.True(t, event.IsActive)
}

// Databases from before the mark: the running event, else the upcoming one, else the one being closed.
func TestActiveEventOfAnExistingDatabase(t *testing.T) {
	s := newActiveTestStore(t)
	addEvent(t, s, 2026, EventStatusClosing)
	upcoming := addEvent(t, s, 2027, EventStatusPlanning)
	addEvent(t, s, 2028, EventStatusPlanning)
	require.NoError(t, s.db.Exec("UPDATE events SET is_active = false").Error)

	require.NoError(t, ensureActiveEvent(s.db))
	assert.Equal(t, upcoming.ID, activeID(t, s))
}
