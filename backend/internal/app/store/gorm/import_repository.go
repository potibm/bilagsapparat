package gorm

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// The methods in this file serve importers and seeders: they match records by their natural key (category
// name, budget item key, event year) so that running an import twice does not create duplicates.

// CategoryByName returns the category with that name, creating it after the existing ones if needed.
func (s *Store) CategoryByName(ctx context.Context, name string) (category *MasterCategory, created bool, err error) {
	var existing MasterCategory

	err = s.db.WithContext(ctx).Where("name = ?", name).First(&existing).Error
	if err == nil {
		return &existing, false, nil
	}

	if !errors.Is(translateError(err), ErrNotFound) {
		return nil, false, err
	}

	var maxPosition int
	if err := s.db.WithContext(ctx).Model(&MasterCategory{}).
		Select("COALESCE(MAX(position), 0)").Scan(&maxPosition).Error; err != nil {
		return nil, false, fmt.Errorf("reading category positions: %w", err)
	}

	category = &MasterCategory{Name: name, Position: maxPosition + categoryPositionStep}
	if err := s.CreateCategory(ctx, category); err != nil {
		return nil, false, err
	}

	return category, true, nil
}

// UpsertBudgetItemByKey creates the budget item or updates its name and category. Recurring and fallback
// flags of existing items are left alone (admins may have changed them).
func (s *Store) UpsertBudgetItemByKey(
	ctx context.Context, key, name string, categoryID int64,
) (item *MasterBudgetItem, created bool, err error) {
	var existing MasterBudgetItem

	err = s.db.WithContext(ctx).Where(`"key" = ?`, key).First(&existing).Error
	if err != nil && !errors.Is(translateError(err), ErrNotFound) {
		return nil, false, err
	}

	if err == nil {
		if existing.Name == name && existing.CategoryID == categoryID {
			return &existing, false, nil
		}

		existing.Name = name
		existing.CategoryID = categoryID

		return &existing, false, s.UpdateBudgetItem(ctx, &existing)
	}

	item = &MasterBudgetItem{Key: key, Name: name, CategoryID: categoryID, Recurring: true}
	if err := s.CreateBudgetItem(ctx, item); err != nil {
		return nil, false, err
	}

	return item, true, nil
}

// EventByYear returns the first event of that year, or ErrNotFound.
func (s *Store) EventByYear(ctx context.Context, year int) (*Event, error) {
	var event Event
	if err := s.db.WithContext(ctx).Where("year = ?", year).Order("id").First(&event).Error; err != nil {
		return nil, translateError(err)
	}

	return &event, nil
}

// SetEventBudgetForecast creates the event budget item or overwrites its forecast and completion. It returns
// the event budget item's id.
func (s *Store) SetEventBudgetForecast(
	ctx context.Context, eventID, itemID, forecast int64, complete bool,
) (id int64, created bool, err error) {
	var existing EventBudgetItem

	err = s.db.WithContext(ctx).
		Where("event_id = ? AND master_budget_item_id = ?", eventID, itemID).
		First(&existing).Error
	if err != nil && !errors.Is(translateError(err), ErrNotFound) {
		return 0, false, err
	}

	if err == nil {
		existing.ForecastAmount = forecast
		existing.IsComplete = complete

		return existing.ID, false, s.UpdateEventBudgetItem(ctx, &existing)
	}

	item := EventBudgetItem{
		EventID:            eventID,
		MasterBudgetItemID: itemID,
		ForecastAmount:     forecast,
		IsComplete:         complete,
	}

	if err := s.CreateEventBudgetItem(ctx, &item); err != nil {
		return 0, false, err
	}

	return item.ID, true, nil
}

// ReplaceImportedExpenses removes the event's earlier imported expenses (source=import) and stores the new
// ones, in one transaction. Expenses captured in the app are not touched. It returns how many it removed.
func (s *Store) ReplaceImportedExpenses(ctx context.Context, eventID int64, expenses []Expense) (int, error) {
	for i := range expenses {
		expenses[i].Source = SourceImport
		if err := s.prepareExpense(ctx, &expenses[i]); err != nil {
			return 0, err
		}

		if expenses[i].EventID != eventID {
			return 0, fmt.Errorf("%w: expense belongs to another event", ErrInvalidExpense)
		}
	}

	removed := 0

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		old := tx.Model(&Expense{}).Unscoped().Select("id").Where("event_id = ? AND source = ?", eventID, SourceImport)

		if err := tx.Where("expense_id IN (?)", old).Delete(&ExpenseTaxLine{}).Error; err != nil {
			return fmt.Errorf("removing imported tax lines: %w", err)
		}

		result := tx.Unscoped().Where("event_id = ? AND source = ?", eventID, SourceImport).Delete(&Expense{})
		if result.Error != nil {
			return fmt.Errorf("removing imported expenses: %w", result.Error)
		}

		removed = int(result.RowsAffected)

		if len(expenses) == 0 {
			return nil
		}

		if err := tx.Omit("Documents").CreateInBatches(&expenses, importBatchSize).Error; err != nil {
			return translateError(err)
		}

		return nil
	})

	return removed, err
}

const importBatchSize = 100

// CountEvents returns the number of (not deleted) events.
func (s *Store) CountEvents(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&Event{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("counting events: %w", err)
	}

	return count, nil
}

// AllBudgetItems returns every budget item, ordered by category and name.
func (s *Store) AllBudgetItems(ctx context.Context) ([]MasterBudgetItem, error) {
	var items []MasterBudgetItem
	if err := s.db.WithContext(ctx).Order("category_id, name").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("listing budget items: %w", err)
	}

	return items, nil
}
