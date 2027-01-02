package gorm

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var eventListSpec = listSpec{
	sortFields: map[string]string{
		"id":        "id",
		"name":      "LOWER(name)",
		"year":      "year",
		"starts_at": "starts_at",
		"status":    "status",
		"is_active": "is_active",
	},
	filterFields: map[string]string{"status": "status", "year": "year", "is_active": "is_active"},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": searchFilter("LOWER(name) LIKE ?"),
	},
	defaultSort: "year",
}

var eventBudgetItemListSpec = listSpec{
	sortFields: map[string]string{
		"id":                    "id",
		"master_budget_item_id": "master_budget_item_id",
		"forecast_amount":       "forecast_amount",
		"is_complete":           "is_complete",
	},
	filterFields: map[string]string{
		"event_id":              "event_id",
		"master_budget_item_id": "master_budget_item_id",
		"is_complete":           "is_complete",
	},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": searchFilter("master_budget_item_id IN (SELECT id FROM master_budget_items " +
			`WHERE LOWER(name) LIKE ? OR LOWER("key") LIKE ?)`),
	},
	defaultSort: "id",
}

func (s *Store) ListEvents(ctx context.Context, q ListQuery) ([]Event, int64, error) {
	return listRecords[Event](ctx, s.db, q, eventListSpec)
}

func (s *Store) GetEvent(ctx context.Context, id int64) (*Event, error) {
	return getRecord[Event](ctx, s.db, id)
}

func (s *Store) CreateEvent(ctx context.Context, event *Event) error {
	event.IsActive = false

	return s.changeEvents(ctx, event, func(tx *gorm.DB) error {
		return translateError(tx.Create(event).Error)
	})
}

// UpdateEvent saves the event. It does not take over the caller's active mark, but locking or reopening an
// event can move the mark (see ensureActiveEvent). The active event can only be locked when no other event
// is open (ErrActiveEvent).
func (s *Store) UpdateEvent(ctx context.Context, event *Event) error {
	return s.changeEvents(ctx, event, func(tx *gorm.DB) error {
		var current Event
		if err := tx.First(&current, event.ID).Error; err != nil {
			return translateError(err)
		}

		if event.Status == EventStatusLocked {
			if err := ensureNotNeededAsActive(tx, &current); err != nil {
				return err
			}
		}

		event.IsActive = current.IsActive

		return translateError(tx.Save(event).Error)
	})
}

// DeleteEvent soft-deletes an event without budget items. The active one only when no other event is open.
func (s *Store) DeleteEvent(ctx context.Context, id int64) error {
	if err := ensureUnused(ctx, s.db, &EventBudgetItem{}, "event_id", id); err != nil {
		return err
	}

	return s.changeEvents(ctx, nil, func(tx *gorm.DB) error {
		var current Event
		if err := tx.Limit(1).Find(&current, id).Error; err != nil {
			return translateError(err)
		}

		if err := ensureNotNeededAsActive(tx, &current); err != nil {
			return err
		}

		return translateError(tx.Delete(&Event{}, id).Error)
	})
}

// ActivateEvent moves the active mark to the given event, which must not be locked.
func (s *Store) ActivateEvent(ctx context.Context, id int64) (*Event, error) {
	var event Event

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&event, id).Error; err != nil {
			return translateError(err)
		}

		if event.Status == EventStatusLocked {
			return ErrActivateLocked
		}

		// The previous one first: only one event can carry the mark.
		if err := tx.Model(&Event{}).Where("is_active AND id <> ?", id).Update("is_active", false).Error; err != nil {
			return translateError(err)
		}

		return translateError(tx.Model(&event).Update("is_active", true).Error)
	})
	if err != nil {
		return nil, err
	}

	return &event, nil
}

// changeEvents runs a change of events and restores the active mark in the same transaction. A given event
// is updated with the resulting mark.
func (s *Store) changeEvents(ctx context.Context, event *Event, change func(*gorm.DB) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := change(tx); err != nil {
			return err
		}

		if err := ensureActiveEvent(tx); err != nil {
			return err
		}

		if event == nil {
			return nil
		}

		return translateError(tx.Model(&Event{}).Where("id = ?", event.ID).Pluck("is_active", &event.IsActive).Error)
	})
}

// ensureNotNeededAsActive refuses to take the active event out of use while another event is open.
func ensureNotNeededAsActive(tx *gorm.DB, event *Event) error {
	if !event.IsActive {
		return nil
	}

	var others int64
	if err := tx.Model(&Event{}).Where("id <> ? AND status <> ?", event.ID, EventStatusLocked).
		Count(&others).Error; err != nil {
		return translateError(err)
	}

	if others > 0 {
		return ErrActiveEvent
	}

	return nil
}

// ensureActiveEvent keeps the rule that exactly one event is active as long as one is open. A locked event
// loses the mark; without an active one it goes to the running event, else the upcoming one in planning,
// else the latest being closed.
func ensureActiveEvent(db *gorm.DB) error {
	if err := db.Model(&Event{}).Where("is_active AND status = ?", EventStatusLocked).
		Update("is_active", false).Error; err != nil {
		return fmt.Errorf("unmarking locked events: %w", err)
	}

	var active int64
	if err := db.Model(&Event{}).Where("is_active").Count(&active).Error; err != nil {
		return fmt.Errorf("counting active events: %w", err)
	}

	if active > 0 {
		return nil
	}

	var candidates []Event
	if err := db.Where("status <> ?", EventStatusLocked).
		Order(clauseStatusOrder + ", CASE status WHEN 'planning' THEN year ELSE -year END, id").
		Limit(1).Find(&candidates).Error; err != nil {
		return fmt.Errorf("looking for an event to activate: %w", err)
	}

	if len(candidates) == 0 {
		return nil
	}

	if err := db.Model(&candidates[0]).Update("is_active", true).Error; err != nil {
		return fmt.Errorf("activating an event: %w", err)
	}

	return nil
}

// PreviousEvent returns the latest event before the given one (by year, then start date). Gaps between
// years are normal, so this is not simply year − 1. Returns ErrNotFound when there is none.
func (s *Store) PreviousEvent(ctx context.Context, event *Event) (*Event, error) {
	var previous Event

	err := s.db.WithContext(ctx).
		Where("id <> ? AND (year < ? OR (year = ? AND starts_at < ?))",
			event.ID, event.Year, event.Year, event.StartsAt).
		Order("year DESC, starts_at DESC, id DESC").
		First(&previous).Error
	if err != nil {
		return nil, translateError(err)
	}

	return &previous, nil
}

func (s *Store) ListEventBudgetItems(ctx context.Context, q ListQuery) ([]EventBudgetItem, int64, error) {
	items, total, err := listRecords[EventBudgetItem](ctx, s.db, q, eventBudgetItemListSpec)
	if err != nil {
		return nil, 0, err
	}

	pointers := make([]*EventBudgetItem, 0, len(items))
	for i := range items {
		pointers = append(pointers, &items[i])
	}

	if err := s.fillActuals(ctx, pointers); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (s *Store) GetEventBudgetItem(ctx context.Context, id int64) (*EventBudgetItem, error) {
	item, err := getRecord[EventBudgetItem](ctx, s.db, id)
	if err != nil {
		return nil, err
	}

	if err := s.fillActuals(ctx, []*EventBudgetItem{item}); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Store) CreateEventBudgetItem(ctx context.Context, item *EventBudgetItem) error {
	if err := s.ensureEventBudgetItemReferences(ctx, item); err != nil {
		return err
	}

	if err := translateError(s.db.WithContext(ctx).Create(item).Error); err != nil {
		return err
	}

	return s.fillActuals(ctx, []*EventBudgetItem{item})
}

func (s *Store) UpdateEventBudgetItem(ctx context.Context, item *EventBudgetItem) error {
	if err := s.ensureEventBudgetItemReferences(ctx, item); err != nil {
		return err
	}

	if err := translateError(s.db.WithContext(ctx).Save(item).Error); err != nil {
		return err
	}

	return s.fillActuals(ctx, []*EventBudgetItem{item})
}

// DeleteEventBudgetItem soft-deletes an event budget item without expenses.
func (s *Store) DeleteEventBudgetItem(ctx context.Context, id int64) error {
	if err := ensureUnused(ctx, s.db, &Expense{}, "event_budget_item_id", id); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Delete(&EventBudgetItem{}, id).Error)
}

func (s *Store) ensureEventBudgetItemReferences(ctx context.Context, item *EventBudgetItem) error {
	if err := ensureExists[Event](ctx, s, "event", item.EventID); err != nil {
		return err
	}

	return ensureExists[MasterBudgetItem](ctx, s, "budget item", item.MasterBudgetItemID)
}

// RolloverProposal is one recurring budget item of the previous event, offered for a new event.
type RolloverProposal struct {
	MasterBudgetItemID int64  `json:"master_budget_item_id"`
	Key                string `json:"key"`
	Name               string `json:"name"`
	CategoryID         int64  `json:"category_id"`
	PreviousForecast   int64  `json:"previous_forecast"`
	PreviousActual     int64  `json:"previous_actual"`
	ProposedForecast   int64  `json:"proposed_forecast"`
	AlreadyPlanned     bool   `json:"already_planned"`
}

// RolloverItem is one budget item to create for the event.
type RolloverItem struct {
	MasterBudgetItemID int64 `json:"master_budget_item_id" binding:"required,gt=0"`
	ForecastAmount     int64 `json:"forecast_amount"       binding:"gte=0"`
}

// Rollover returns the previous event (nil if there is none) and its recurring budget items with a proposed
// forecast: the previous actual, or the previous forecast while there is no actual.
func (s *Store) Rollover(ctx context.Context, eventID int64) (*Event, []RolloverProposal, error) {
	event, err := s.GetEvent(ctx, eventID)
	if err != nil {
		return nil, nil, err
	}

	previous, err := s.PreviousEvent(ctx, event)
	if errors.Is(err, ErrNotFound) {
		return nil, []RolloverProposal{}, nil
	}

	if err != nil {
		return nil, nil, err
	}

	var rows []struct {
		EventBudgetItem

		Key        string
		Name       string
		CategoryID int64
		Recurring  bool
	}

	err = s.db.WithContext(ctx).
		Table("event_budget_items").
		Select(`event_budget_items.*, m."key", m.name, m.category_id, m.recurring`).
		Joins("JOIN master_budget_items m ON m.id = event_budget_items.master_budget_item_id AND m.deleted_at IS NULL").
		Where("event_budget_items.event_id = ? AND event_budget_items.deleted_at IS NULL AND m.recurring", previous.ID).
		Order("m.category_id, m.name").
		Scan(&rows).Error
	if err != nil {
		return nil, nil, fmt.Errorf("loading previous budget: %w", err)
	}

	planned, err := s.plannedItemIDs(ctx, eventID)
	if err != nil {
		return nil, nil, err
	}

	previousItems := make([]*EventBudgetItem, 0, len(rows))
	for i := range rows {
		previousItems = append(previousItems, &rows[i].EventBudgetItem)
	}

	if err := s.fillActuals(ctx, previousItems); err != nil {
		return nil, nil, err
	}

	proposals := make([]RolloverProposal, 0, len(rows))

	for _, row := range rows {
		proposed := row.Actual
		if proposed == 0 {
			proposed = row.ForecastAmount
		}

		proposals = append(proposals, RolloverProposal{
			MasterBudgetItemID: row.MasterBudgetItemID,
			Key:                row.Key,
			Name:               row.Name,
			CategoryID:         row.CategoryID,
			PreviousForecast:   row.ForecastAmount,
			PreviousActual:     row.Actual,
			ProposedForecast:   proposed,
			AlreadyPlanned:     planned[row.MasterBudgetItemID],
		})
	}

	return previous, proposals, nil
}

// ApplyRollover creates the given budget items for the event in one transaction. Items the event already
// has are skipped. It returns the number of created items.
func (s *Store) ApplyRollover(ctx context.Context, eventID int64, items []RolloverItem) (int, error) {
	if err := ensureExists[Event](ctx, s, "event", eventID); err != nil {
		return 0, err
	}

	planned, err := s.plannedItemIDs(ctx, eventID)
	if err != nil {
		return 0, err
	}

	created := 0

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if planned[item.MasterBudgetItemID] {
				continue
			}

			if err := ensureExists[MasterBudgetItem](ctx, s, "budget item", item.MasterBudgetItemID); err != nil {
				return err
			}

			record := EventBudgetItem{
				EventID:            eventID,
				MasterBudgetItemID: item.MasterBudgetItemID,
				ForecastAmount:     item.ForecastAmount,
			}
			if err := tx.Create(&record).Error; err != nil {
				return translateError(err)
			}

			planned[item.MasterBudgetItemID] = true
			created++
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return created, nil
}

func (s *Store) plannedItemIDs(ctx context.Context, eventID int64) (map[int64]bool, error) {
	var ids []int64
	if err := s.db.WithContext(ctx).Model(&EventBudgetItem{}).
		Where("event_id = ?", eventID).
		Pluck("master_budget_item_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("loading planned items: %w", err)
	}

	planned := make(map[int64]bool, len(ids))
	for _, id := range ids {
		planned[id] = true
	}

	return planned, nil
}
