package gorm

import (
	"context"
	"errors"
	"fmt"
)

// ExportBudgetItem is an event budget item with what the workbook shows next to it.
type ExportBudgetItem struct {
	EventBudgetItem

	CategoryName string
	// PreviousActual is the actual of the same master budget item in the previous event (0 when none).
	PreviousActual int64
}

// ExportData is everything the workbook and the accountant ZIP of one event contain.
type ExportData struct {
	Event       *Event
	Previous    *Event // nil for the first event
	BudgetItems []ExportBudgetItem
	// Expenses of the event except rejected ones, with tax lines, documents, vendor and budget item names.
	Expenses []Expense
	// Categories maps event budget item IDs to the category name.
	Categories map[int64]string
	// Users maps user IDs to names (who paid or submitted).
	Users map[int64]string
}

// ExportData loads one event for the Excel export and the accountant ZIP.
func (s *Store) ExportData(ctx context.Context, eventID int64) (*ExportData, error) {
	event, err := s.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}

	data := &ExportData{Event: event}

	if data.Previous, err = s.PreviousEvent(ctx, event); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	if err := s.exportBudgetItems(ctx, data); err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).
		Preload("TaxLines").
		Preload("Documents", "voided_at IS NULL").
		Where("event_id = ? AND review_status <> ?", eventID, ReviewRejected).
		Order("date, id").
		Find(&data.Expenses).Error
	if err != nil {
		return nil, fmt.Errorf("loading expenses: %w", err)
	}

	pointers := make([]*Expense, 0, len(data.Expenses))
	for i := range data.Expenses {
		pointers = append(pointers, &data.Expenses[i])
	}

	if err := s.fillExpenseNames(ctx, pointers); err != nil {
		return nil, err
	}

	if data.Users, err = s.exportUsers(ctx, data.Expenses); err != nil {
		return nil, err
	}

	return data, nil
}

type exportItemRow struct {
	ID                 int64
	MasterBudgetItemID int64
	CategoryName       string
	Position           int
}

func (s *Store) exportItemRows(ctx context.Context, eventID int64) ([]exportItemRow, error) {
	var rows []exportItemRow

	err := s.db.WithContext(ctx).
		Table("event_budget_items e").
		Select("e.id, e.master_budget_item_id, c.name AS category_name, c.position").
		Joins("JOIN master_budget_items m ON m.id = e.master_budget_item_id").
		Joins("JOIN master_categories c ON c.id = m.category_id").
		Where("e.event_id = ? AND e.deleted_at IS NULL", eventID).
		Order(`c.position, c.name, m."key"`).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("loading budget items: %w", err)
	}

	return rows, nil
}

func (s *Store) exportBudgetItems(ctx context.Context, data *ExportData) error {
	rows, err := s.exportItemRows(ctx, data.Event.ID)
	if err != nil {
		return err
	}

	previous, err := s.previousActuals(ctx, data.Previous)
	if err != nil {
		return err
	}

	data.Categories = make(map[int64]string, len(rows))
	data.BudgetItems = make([]ExportBudgetItem, 0, len(rows))

	for _, row := range rows {
		item, err := s.GetEventBudgetItem(ctx, row.ID)
		if err != nil {
			return err
		}

		data.Categories[row.ID] = row.CategoryName
		data.BudgetItems = append(data.BudgetItems, ExportBudgetItem{
			EventBudgetItem: *item,
			CategoryName:    row.CategoryName,
			PreviousActual:  previous[row.MasterBudgetItemID],
		})
	}

	return nil
}

// previousActuals returns the actuals of the previous event per master budget item.
func (s *Store) previousActuals(ctx context.Context, previous *Event) (map[int64]int64, error) {
	result := map[int64]int64{}
	if previous == nil {
		return result, nil
	}

	rows, err := s.exportItemRows(ctx, previous.ID)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	totals, err := s.actuals(ctx, ids)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.MasterBudgetItemID] += totals[row.ID]
	}

	return result, nil
}

func (s *Store) exportUsers(ctx context.Context, expenses []Expense) (map[int64]string, error) {
	ids := []int64{}

	for _, expense := range expenses {
		for _, id := range []*int64{expense.PaidByID, expense.SubmittedByID} {
			if id != nil {
				ids = append(ids, *id)
			}
		}
	}

	return s.userNames(ctx, ids)
}

// userNames maps user IDs to names, including users that are gone.
func (s *Store) userNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	users := map[int64]string{}
	if len(ids) == 0 {
		return users, nil
	}

	var rows []User
	if err := s.db.WithContext(ctx).Unscoped().Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("loading users: %w", err)
	}

	for _, user := range rows {
		users[user.ID] = user.Name
	}

	return users, nil
}
