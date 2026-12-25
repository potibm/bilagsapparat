// Package seed loads master data templates and seeds them on first start.
package seed

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/spf13/viper"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

//go:embed templates/*.yaml
var templates embed.FS

// ErrUnknownTemplate means there is no template file with that name.
var ErrUnknownTemplate = errors.New("unknown seed template")

type template struct {
	Categories []store.SeedCategory `mapstructure:"categories"`
}

// Load reads the named template (templates/<name>.yaml).
func Load(name string) ([]store.SeedCategory, error) {
	content, err := templates.ReadFile("templates/" + name + ".yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrUnknownTemplate, name)
	}

	if err != nil {
		return nil, fmt.Errorf("reading seed template %s: %w", name, err)
	}

	v := viper.New()
	v.SetConfigType("yaml")

	if err := v.ReadConfig(bytes.NewReader(content)); err != nil {
		return nil, fmt.Errorf("parsing seed template %s: %w", name, err)
	}

	var t template
	if err := v.Unmarshal(&t); err != nil {
		return nil, fmt.Errorf("decoding seed template %s: %w", name, err)
	}

	return t.Categories, nil
}

// Run seeds the template into an empty database. A missing template is logged, not fatal: the instance
// starts without master data and admins can enter it by hand.
func Run(ctx context.Context, db *store.Store, name string, logger *slog.Logger) error {
	categories, err := Load(name)
	if errors.Is(err, ErrUnknownTemplate) {
		logger.Warn("Seed template not available, starting without master data", "template", name)

		return nil
	}

	if err != nil {
		return err
	}

	seeded, err := db.SeedMasterData(ctx, categories)
	if err != nil {
		return fmt.Errorf("seeding master data: %w", err)
	}

	if seeded {
		logger.Info("Seeded master data", "template", name, "categories", len(categories))
	}

	return nil
}
