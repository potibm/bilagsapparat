package gorm

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var categoryListSpec = listSpec{
	sortFields: map[string]string{"id": "id", "name": "LOWER(name)", "position": "position"},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": searchFilter("LOWER(name) LIKE ?"),
	},
	defaultSort: "position",
}

var budgetItemListSpec = listSpec{
	sortFields: map[string]string{
		"id":          "id",
		"key":         `"key"`,
		"name":        "LOWER(name)",
		"category_id": "category_id",
		"recurring":   "recurring",
	},
	filterFields: map[string]string{"category_id": "category_id", "recurring": "recurring"},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": searchFilter("LOWER(name) LIKE ?", `LOWER("key") LIKE ?`),
	},
	defaultSort: "name",
}

func (s *Store) ListCategories(ctx context.Context, q ListQuery) ([]MasterCategory, int64, error) {
	return listRecords[MasterCategory](ctx, s.db, q, categoryListSpec)
}

func (s *Store) GetCategory(ctx context.Context, id int64) (*MasterCategory, error) {
	return getRecord[MasterCategory](ctx, s.db, id)
}

func (s *Store) CreateCategory(ctx context.Context, category *MasterCategory) error {
	return translateError(s.db.WithContext(ctx).Create(category).Error)
}

func (s *Store) UpdateCategory(ctx context.Context, category *MasterCategory) error {
	return translateError(s.db.WithContext(ctx).Save(category).Error)
}

// DeleteCategory soft-deletes a category without budget items.
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	if err := ensureUnused(ctx, s.db, &MasterBudgetItem{}, "category_id", id); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Delete(&MasterCategory{}, id).Error)
}

func (s *Store) ListBudgetItems(ctx context.Context, q ListQuery) ([]MasterBudgetItem, int64, error) {
	return listRecords[MasterBudgetItem](ctx, s.db, q, budgetItemListSpec)
}

func (s *Store) GetBudgetItem(ctx context.Context, id int64) (*MasterBudgetItem, error) {
	return getRecord[MasterBudgetItem](ctx, s.db, id)
}

func (s *Store) CreateBudgetItem(ctx context.Context, item *MasterBudgetItem) error {
	if err := s.ensureCategoryExists(ctx, item.CategoryID); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Create(item).Error)
}

func (s *Store) UpdateBudgetItem(ctx context.Context, item *MasterBudgetItem) error {
	if err := s.ensureCategoryExists(ctx, item.CategoryID); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Save(item).Error)
}

// DeleteBudgetItem soft-deletes a budget item that no event uses.
func (s *Store) DeleteBudgetItem(ctx context.Context, id int64) error {
	if err := ensureUnused(ctx, s.db, &EventBudgetItem{}, "master_budget_item_id", id); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Delete(&MasterBudgetItem{}, id).Error)
}

func (s *Store) ensureCategoryExists(ctx context.Context, id int64) error {
	return ensureExists[MasterCategory](ctx, s, "category", id)
}

// ensureExists returns ErrInvalidReference when the referenced record does not exist.
func ensureExists[T any](ctx context.Context, s *Store, name string, id int64) error {
	_, err := getRecord[T](ctx, s.db, id)

	switch {
	case errors.Is(err, ErrNotFound):
		return fmt.Errorf("%w: %s %d", ErrInvalidReference, name, id)
	case err != nil:
		return err
	default:
		return nil
	}
}
