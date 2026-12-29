package cmd

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/potibm/bilagsapparat/internal/app/backup"
	"github.com/potibm/bilagsapparat/internal/app/config"
)

func NewDatabaseBackupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "backup <directory>",
		Short: "Back up the database and the uploaded receipts, also while the server is running",
		Long: "Writes a snapshot of the database to <directory>/<name>-<time>.db and adds new uploads to " +
			"<directory>/uploads. See docs/backup.md for restoring.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := backup.Run(cmd.Context(), config.DataDirname, Cfg.App.DbFilename, args[0], time.Now())
			if err != nil {
				return fmt.Errorf("backup failed: %w", err)
			}

			slog.Info("Backup written", "database", result.Database, "new_uploads", result.NewFiles)

			return nil
		},
	}
}
