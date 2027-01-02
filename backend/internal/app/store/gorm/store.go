package gorm

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/potibm/bilagsapparat/internal/app/config"
)

type Store struct {
	db *gorm.DB
	// amountBasis (net | gross) decides which expense amount counts as actual in the budget.
	amountBasis string
}

// allModels is applied to the database via AutoMigrate and dropped again by
// PurgeAll. The GORM models of the business logic belong here.
var allModels = []any{
	&User{},
	&Event{},
	&MasterCategory{},
	&MasterBudgetItem{},
	&EventBudgetItem{},
	&Vendor{},
	&Expense{},
	&ExpenseTaxLine{},
	&Document{},
	&IncomeSource{},
	&CashRegister{},
	&CashHandover{},
}

func NewSqliteStore(filename string) (*Store, error) {
	if filename == "" {
		filename = config.DefaultDBFilename
	}

	dbPath := filepath.Join(config.DataDirname, filename+".db")

	// _pragma=foreign_keys(1) applies to every pooled connection. A one-off
	// PRAGMA foreign_keys = ON would only affect a single connection.
	dsn := fmt.Sprintf("%s?_busy_timeout=5000&_pragma=foreign_keys(1)", dbPath)

	return newStore(dsn)
}

func NewSqliteInMemoryStore() (*Store, error) {
	dsn := "file::memory:?cache=shared&_pragma=foreign_keys(1)"

	return newStore(dsn)
}

// NewSqliteNamedMemoryStore opens an in-memory database of its own (tests): stores with different names
// do not share data, unlike NewSqliteInMemoryStore.
func NewSqliteNamedMemoryStore(name string) (*Store, error) {
	return newStore("file:" + name + "?mode=memory&cache=shared&_pragma=foreign_keys(1)")
}

func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying database connection: %w", err)
	}

	return sqlDB.Close()
}

func (s *Store) PurgeAll() error {
	return s.runWithoutForeignKeys(func(db *gorm.DB) error {
		if err := db.Migrator().DropTable(allModels...); err != nil {
			return fmt.Errorf("failed to drop tables: %w", err)
		}

		if err := db.AutoMigrate(allModels...); err != nil {
			return fmt.Errorf("failed to recreate tables: %w", err)
		}

		return nil
	})
}

func newStore(dsn string) (*Store, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: newGormLogger()})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying database connection: %w", err)
	}

	if _, err := sqlDB.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		return nil, fmt.Errorf("failed to set journal mode: %w", err)
	}

	s := &Store{db: db}

	if err := s.runWithoutForeignKeys(func(migDB *gorm.DB) error {
		return migDB.AutoMigrate(allModels...)
	}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := RegisterAuditCallbacks(db); err != nil {
		return nil, fmt.Errorf("failed to register audit callbacks: %w", err)
	}

	// Databases from before the mark have no active event yet.
	if err := ensureActiveEvent(db); err != nil {
		return nil, err
	}

	return s, nil
}

// SetAmountBasis sets which expense amount (net or gross) counts as actual; the default is net.
func (s *Store) SetAmountBasis(basis string) {
	s.amountBasis = basis
}

// runWithoutForeignKeys runs fn on a GORM handle bound to one pinned connection with foreign-key
// enforcement disabled, then restores the pragma before the connection returns to the pool.
//
// SQLite's PRAGMA foreign_keys is per connection and is a no-op inside a transaction. GORM's SQLite
// migrator only disables it for AlterColumn and DropTable, not for CreateConstraint/DropConstraint/
// DropColumn, which also rebuild a table via DROP TABLE. Rebuilding a referenced table (e.g. expenses,
// referenced by expense_tax_lines and documents) would fail with "FOREIGN KEY constraint failed"
// otherwise.
func (s *Store) runWithoutForeignKeys(fn func(db *gorm.DB) error) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying database connection: %w", err)
	}

	ctx := context.Background()

	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire database connection: %w", err)
	}

	defer func() {
		_, _ = conn.ExecContext(ctx, "PRAGMA foreign_keys = ON")
		_ = conn.Close()
	}()

	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("failed to disable foreign keys: %w", err)
	}

	migDB, err := gorm.Open(sqlite.Dialector{Conn: conn}, &gorm.Config{Logger: newGormLogger()})
	if err != nil {
		return fmt.Errorf("failed to open migration handle: %w", err)
	}

	return fn(migDB)
}
