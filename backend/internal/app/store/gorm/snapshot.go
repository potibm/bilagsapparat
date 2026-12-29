package gorm

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// SnapshotDatabase writes a consistent copy of the database file at source to target, which must not exist.
// It works while the server is running and, unlike NewSqliteStore, does not migrate the source.
func SnapshotDatabase(ctx context.Context, source, target string) error {
	db, err := gorm.Open(sqlite.Open(source+"?_busy_timeout=5000"), &gorm.Config{Logger: newGormLogger()})
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	defer func() {
		sqlDB, err := db.DB()
		if err == nil {
			err = sqlDB.Close()
		}

		if err != nil {
			slog.Warn("closing database failed", "error", err)
		}
	}()

	if err := db.WithContext(ctx).Exec("VACUUM INTO ?", target).Error; err != nil {
		return fmt.Errorf("copying database: %w", err)
	}

	return nil
}
