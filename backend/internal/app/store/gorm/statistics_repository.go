package gorm

import (
	"context"
	"fmt"
)

// StatisticsItem is a master budget item planned for one event, with its actual on the amount basis.
type StatisticsItem struct {
	ID                 int64 `json:"-"`
	EventID            int64
	MasterBudgetItemID int64
	Key                string
	Name               string
	CategoryID         int64
	CategoryName       string
	CategoryPosition   int
	Forecast           int64
	IsComplete         bool
	Actual             int64
}

// StatisticsData is everything the statistics over the years are computed from.
type StatisticsData struct {
	// Events ordered from the oldest to the newest.
	Events []Event
	Items  []StatisticsItem
}

// StatisticsData loads all events and their planned budget items with actuals.
func (s *Store) StatisticsData(ctx context.Context) (*StatisticsData, error) {
	var data StatisticsData

	err := s.db.WithContext(ctx).Order("year, starts_at, id").Find(&data.Events).Error
	if err != nil {
		return nil, fmt.Errorf("loading events: %w", err)
	}

	err = s.db.WithContext(ctx).
		Table("event_budget_items e").
		Select(`e.id, e.event_id, e.master_budget_item_id, m."key", m.name, m.category_id,
			c.name AS category_name, c.position AS category_position,
			e.forecast_amount AS forecast, e.is_complete`).
		Joins("JOIN master_budget_items m ON m.id = e.master_budget_item_id").
		Joins("JOIN master_categories c ON c.id = m.category_id").
		Where("e.deleted_at IS NULL").
		Order(`c.position, c.name, m.name`).
		Scan(&data.Items).Error
	if err != nil {
		return nil, fmt.Errorf("loading budget items: %w", err)
	}

	ids := make([]int64, 0, len(data.Items))
	for _, item := range data.Items {
		ids = append(ids, item.ID)
	}

	totals, err := s.actuals(ctx, ids)
	if err != nil {
		return nil, err
	}

	for i := range data.Items {
		data.Items[i].Actual = totals[data.Items[i].ID]
	}

	return &data, nil
}
