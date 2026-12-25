package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/importer"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

func NewImportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import",
		Short: "Import data from external files",
	}
}

func NewImportLegacyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "legacy <file.csv>",
		Short: "Import past events and their budgets from a legacy expense CSV",
		Long: "Reads a legacy expense CSV (columns Year, Category, Billing_Account, Billing_Account_Name, Net_Cost, " +
			"VAT_Rate) and creates one locked event per year, the categories and budget items, and per event and " +
			"budget item the summed amount as forecast (marked complete) plus one expense per row (source=import). " +
			"Safe to run again: records are matched by year and key, imported expenses are replaced.",
		Args: cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return ensureAppInfrastructure()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runImportLegacy(cmd.Context(), args[0])
		},
	}
}

func runImportLegacy(ctx context.Context, path string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	ctx = context.WithValue(ctx, domain.UserIDKey, "cli:import")

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening %s: %w", path, err)
	}

	defer func() { _ = file.Close() }()

	rows, err := importer.ParseLegacyCSV(file)
	if err != nil {
		return err
	}

	dbStore, err := store.NewSqliteStore(Cfg.App.DbFilename)
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	defer func() {
		if err := dbStore.Close(); err != nil {
			slog.Error("failed to close database", "error", err)
		}
	}()

	dbStore.SetAmountBasis(Cfg.Tax.AmountBasis)

	summary, err := importer.ImportLegacy(ctx, dbStore, rows, importer.LegacyOptions{
		PartyName:   Cfg.Party.Name,
		AmountBasis: Cfg.Tax.AmountBasis,
	})
	if err != nil {
		return fmt.Errorf("import failed: %w", err)
	}

	slog.Info("Legacy import finished",
		"rows", summary.Rows,
		"years", summary.Years,
		"events_created", summary.EventsCreated,
		"events_existing", summary.EventsExisting,
		"categories_created", summary.CategoriesCreated,
		"budget_items_created", summary.BudgetItemsCreated,
		"budget_items_updated", summary.BudgetItemsUpdated,
		"event_budget_items", summary.EventBudgetItemsSet,
		"expenses_created", summary.ExpensesCreated,
		"expenses_replaced", summary.ExpensesReplaced,
		"amount_basis", Cfg.Tax.AmountBasis,
	)

	return nil
}
