package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// categoryPositionStep leaves room between seeded categories for ones added later.
const categoryPositionStep = 10

// SeedCategory is a category with its budget items, as defined in a seed template.
type SeedCategory struct {
	Name  string           `mapstructure:"name"`
	Items []SeedBudgetItem `mapstructure:"items"`
}

type SeedBudgetItem struct {
	Key        string `mapstructure:"key"`
	Name       string `mapstructure:"name"`
	Recurring  bool   `mapstructure:"recurring"`
	IsFallback bool   `mapstructure:"fallback"`
}

// SeedMasterData creates the categories and budget items when there are no categories yet (first start).
// It reports whether it seeded anything.
func (s *Store) SeedMasterData(ctx context.Context, categories []SeedCategory) (bool, error) {
	var count int64
	if err := s.db.WithContext(ctx).Unscoped().Model(&MasterCategory{}).Count(&count).Error; err != nil {
		return false, fmt.Errorf("counting categories: %w", err)
	}

	if count > 0 {
		return false, nil
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for position, seedCategory := range categories {
			category := MasterCategory{Name: seedCategory.Name, Position: (position + 1) * categoryPositionStep}
			if err := tx.Create(&category).Error; err != nil {
				return fmt.Errorf("creating category %q: %w", seedCategory.Name, translateError(err))
			}

			for _, seedItem := range seedCategory.Items {
				item := MasterBudgetItem{
					Key:        seedItem.Key,
					Name:       seedItem.Name,
					CategoryID: category.ID,
					Recurring:  seedItem.Recurring,
					IsFallback: seedItem.IsFallback,
				}
				if err := tx.Create(&item).Error; err != nil {
					return fmt.Errorf("creating budget item %q: %w", seedItem.Key, translateError(err))
				}
			}
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	return true, nil
}
