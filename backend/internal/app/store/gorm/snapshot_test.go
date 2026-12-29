package gorm

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotDatabase(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	source, target := filepath.Join(dir, "app.db"), filepath.Join(dir, "copy.db")

	db, err := newStore(source)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.CreateEvent(adminCtx(), &Event{Name: "Party 2026", Year: 2026}))

	require.NoError(t, SnapshotDatabase(ctx, source, target))

	copied, err := newStore(target)
	require.NoError(t, err)
	t.Cleanup(func() { _ = copied.Close() })

	_, total, err := copied.ListEvents(ctx, ListQuery{End: 10})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)

	require.Error(t, SnapshotDatabase(ctx, source, target), "an existing file is not overwritten")
}
