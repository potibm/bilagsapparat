// Package backup copies the database and the uploaded receipts into a directory, from which they can be
// restored (see docs/backup.md).
package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

const (
	uploadsDir      = "uploads"
	partialSuffix   = ".partial"
	timestampFormat = "20060102-150405"
	dirPerm         = 0o750
	filePerm        = 0o600
)

// Result says what a backup wrote.
type Result struct {
	Database string
	NewFiles int
}

// Run writes <target>/<name>-<time>.db and adds the uploads that are not in <target>/uploads yet. Uploaded
// files are never changed or deleted, so all snapshots share them.
func Run(ctx context.Context, dataDir, name, target string, now time.Time) (Result, error) {
	source := filepath.Join(dataDir, name+".db")
	if _, err := os.Stat(source); err != nil {
		return Result{}, fmt.Errorf("no database to back up: %w", err)
	}

	if err := os.MkdirAll(target, dirPerm); err != nil {
		return Result{}, fmt.Errorf("creating the backup directory: %w", err)
	}

	result := Result{Database: filepath.Join(target, name+"-"+now.UTC().Format(timestampFormat)+".db")}

	// Written under another name first: an interrupted backup must not look like a complete one.
	partial := result.Database + partialSuffix
	if err := os.Remove(partial); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Result{}, fmt.Errorf("removing an unfinished backup: %w", err)
	}

	if err := store.SnapshotDatabase(ctx, source, partial); err != nil {
		return Result{}, err
	}

	if err := os.Rename(partial, result.Database); err != nil {
		return Result{}, fmt.Errorf("finishing the database backup: %w", err)
	}

	// After the database: every file the snapshot refers to exists by now.
	newFiles, err := addFiles(filepath.Join(dataDir, uploadsDir), filepath.Join(target, uploadsDir))
	if err != nil {
		return Result{}, fmt.Errorf("copying the uploads: %w", err)
	}

	result.NewFiles = newFiles

	return result, nil
}

// addFiles copies the files below source that are missing below target.
func addFiles(source, target string) (int, error) {
	if _, err := os.Stat(source); errors.Is(err, fs.ErrNotExist) {
		return 0, nil // nothing uploaded yet
	}

	copied := 0

	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		// names starting with a dot are uploads that are still being written
		if err != nil || entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			return err
		}

		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}

		destination := filepath.Join(target, relative)
		if _, err := os.Stat(destination); err == nil {
			return nil
		}

		copied++

		return copyFile(path, destination)
	})

	return copied, err
}

func copyFile(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), dirPerm); err != nil {
		return err
	}

	in, err := os.Open(source)
	if err != nil {
		return err
	}

	defer func() { _ = in.Close() }()

	partial := destination + partialSuffix

	out, err := os.OpenFile(partial, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filePerm)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, in)
	if err := errors.Join(err, out.Sync(), out.Close()); err != nil {
		return err
	}

	return os.Rename(partial, destination)
}
