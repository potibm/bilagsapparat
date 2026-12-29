package backup

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func open(t *testing.T, path string) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	return db
}

func write(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func TestRun(t *testing.T) {
	ctx := context.Background()
	data, target := t.TempDir(), filepath.Join(t.TempDir(), "backup")
	now := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

	// a database that is in use, with its latest row still in the write-ahead log
	db := open(t, filepath.Join(data, "app.db"))
	require.NoError(t, db.Exec("PRAGMA journal_mode = WAL").Error)
	require.NoError(t, db.Exec("CREATE TABLE receipts (name text)").Error)
	require.NoError(t, db.Exec("INSERT INTO receipts VALUES ('first')").Error)

	write(t, filepath.Join(data, "uploads", "ab", "one.pdf"), "one")
	write(t, filepath.Join(data, "uploads", "ab", ".upload-123"), "half")

	result, err := Run(ctx, data, "app", target, now)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(target, "app-20260801-120000.db"), result.Database)
	assert.Equal(t, 1, result.NewFiles)

	var count int
	require.NoError(t, open(t, result.Database).Raw("SELECT count(*) FROM receipts").Scan(&count).Error)
	assert.Equal(t, 1, count)

	assert.FileExists(t, filepath.Join(target, "uploads", "ab", "one.pdf"))
	assert.NoFileExists(t, filepath.Join(target, "uploads", "ab", ".upload-123"))

	// the next backup only adds what is new and keeps the earlier snapshot
	write(t, filepath.Join(data, "uploads", "cd", "two.pdf"), "two")

	second, err := Run(ctx, data, "app", target, now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, 1, second.NewFiles)
	assert.FileExists(t, result.Database)
}

func TestRunWithoutDatabase(t *testing.T) {
	data := t.TempDir()

	_, err := Run(context.Background(), data, "app", t.TempDir(), time.Now())

	require.Error(t, err)
	assert.NoFileExists(t, filepath.Join(data, "app.db"), "no empty database is created")
}

// A failed backup must say so and must not leave something that looks like a complete snapshot.
func TestRunFailures(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	snapshot := "app-20260801-120000.db"

	database := func(t *testing.T) string {
		t.Helper()

		data := t.TempDir()
		require.NoError(t, open(t, filepath.Join(data, "app.db")).Exec("CREATE TABLE t (x)").Error)

		return data
	}

	t.Run("target is a file", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "file")
		write(t, target, "x")

		_, err := Run(ctx, database(t), "app", target, now)

		require.ErrorContains(t, err, "creating the backup directory")
	})

	t.Run("damaged database", func(t *testing.T) {
		data, target := t.TempDir(), t.TempDir()
		write(t, filepath.Join(data, "app.db"), "this is not a database, just a long enough line of text")

		_, err := Run(ctx, data, "app", target, now)

		require.Error(t, err)
		assert.NoFileExists(t, filepath.Join(target, snapshot))
	})

	t.Run("leftover of an interrupted run", func(t *testing.T) {
		target := t.TempDir()
		write(t, filepath.Join(target, snapshot+".partial"), "half")

		_, err := Run(ctx, database(t), "app", target, now)

		require.NoError(t, err)
		assert.NoFileExists(t, filepath.Join(target, snapshot+".partial"))
	})

	t.Run("uploads cannot be written", func(t *testing.T) {
		data, target := database(t), t.TempDir()
		write(t, filepath.Join(data, "uploads", "ab", "one.pdf"), "one")
		write(t, filepath.Join(target, "uploads"), "a file in the way")

		_, err := Run(ctx, data, "app", target, now)

		require.ErrorContains(t, err, "copying the uploads")
	})

	t.Run("a receipt cannot be written", func(t *testing.T) {
		data, target := database(t), t.TempDir()
		write(t, filepath.Join(data, "uploads", "ab", "one.pdf"), "one")
		require.NoError(t, os.MkdirAll(filepath.Join(target, "uploads", "ab", "one.pdf.partial"), 0o750))

		_, err := Run(ctx, data, "app", target, now)

		require.ErrorContains(t, err, "copying the uploads")
		assert.NoFileExists(t, filepath.Join(target, "uploads", "ab", "one.pdf"))
	})
}
