package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/seed"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

var seedTestData bool

func NewDatabaseSeedCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Fills an empty database with the master data template (seed.template)",
		Long: "Seeds categories and budget items from the configured template (only into an empty database; the " +
			"server does the same on first start). With --test-data it also generates realistic test data: past " +
			"events with budgets, an event being closed, one in planning, and users with payout details.",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return ensureAppInfrastructure()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDatabaseSeed(cmd.Context(), seedTestData)
		},
	}

	cmd.Flags().BoolVarP(&seedTestData, "test-data", "t", false,
		"Also generate realistic test data (only into a database without events)")

	return cmd
}

func runDatabaseSeed(ctx context.Context, withTestData bool) error {
	if ctx == nil {
		ctx = context.Background()
	}

	ctx = context.WithValue(ctx, domain.UserIDKey, "cli:seed")
	logger := slog.Default()

	dbStore, err := store.NewSqliteStore(Cfg.App.DbFilename)
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	defer func() {
		if err := dbStore.Close(); err != nil {
			logger.Error("failed to close database", "error", err)
		}
	}()

	if err := seed.Run(ctx, dbStore, Cfg.Seed.Template, logger); err != nil {
		return fmt.Errorf("seeding master data: %w", err)
	}

	if !withTestData {
		return nil
	}

	summary, err := seed.TestData(ctx, dbStore, seed.TestDataOptions{PartyName: Cfg.Party.Name, Now: time.Now()})
	if errors.Is(err, seed.ErrNotEmpty) {
		return errors.New("the database already has events; run `database reset` first to generate test data")
	}

	if err != nil {
		return fmt.Errorf("generating test data: %w", err)
	}

	logger.Info("Generated test data",
		"events", summary.Events, "event_budget_items", summary.EventBudgetItems, "users", summary.Users)

	return nil
}
