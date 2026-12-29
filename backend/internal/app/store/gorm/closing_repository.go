package gorm

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

const whereEventID = "event_id = ?"

// ListIncomeSources returns the income sources of an event (kind, then date and name).
func (s *Store) ListIncomeSources(ctx context.Context, eventID int64) ([]IncomeSource, error) {
	var sources []IncomeSource

	err := s.db.WithContext(ctx).Where(whereEventID, eventID).Order("kind, date, name, id").Find(&sources).Error
	if err != nil {
		return nil, fmt.Errorf("loading income sources: %w", err)
	}

	return sources, nil
}

// GetIncomeSource returns one income source.
func (s *Store) GetIncomeSource(ctx context.Context, id int64) (*IncomeSource, error) {
	return getRecord[IncomeSource](ctx, s.db, id)
}

// SaveIncomeSource creates or updates an income source and books its fees as an expense (on the event's
// "payment fees" budget item). It reports whether the fees could not be booked because the event has no such
// item and none can be created.
func (s *Store) SaveIncomeSource(ctx context.Context, source *IncomeSource) (feesBooked bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txStore := &Store{db: tx, amountBasis: s.amountBasis}

		if err := tx.Omit("FeeExpenseID").Save(source).Error; err != nil {
			return translateError(err)
		}

		booked, err := txStore.bookFees(ctx, source)
		feesBooked = booked

		return err
	})

	return feesBooked, err
}

// DeleteIncomeSource soft-deletes an income source and its fee expense.
func (s *Store) DeleteIncomeSource(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source, err := getRecord[IncomeSource](ctx, tx, id)
		if err != nil {
			return err
		}

		return (&Store{db: tx, amountBasis: s.amountBasis}).deleteIncomeSource(ctx, source)
	})
}

func (s *Store) deleteIncomeSource(ctx context.Context, source *IncomeSource) error {
	if source.FeeExpenseID != nil {
		if err := s.db.WithContext(ctx).Delete(&Expense{}, *source.FeeExpenseID).Error; err != nil {
			return fmt.Errorf("deleting fee expense: %w", err)
		}
	}

	if err := s.db.WithContext(ctx).Delete(source).Error; err != nil {
		return translateError(err)
	}

	return nil
}

// ReplaceImportedIncome replaces the income sources an importer created for an event (re-importing the same
// file must not duplicate them).
func (s *Store) ReplaceImportedIncome(
	ctx context.Context, eventID int64, kind, importer string, sources []IncomeSource,
) (feesBooked bool, err error) {
	feesBooked = true

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txStore := &Store{db: tx, amountBasis: s.amountBasis}

		var previous []IncomeSource
		if err := tx.Where("event_id = ? AND kind = ? AND importer = ?", eventID, kind, importer).
			Find(&previous).Error; err != nil {
			return fmt.Errorf("loading imported income: %w", err)
		}

		for i := range previous {
			if err := txStore.deleteIncomeSource(ctx, &previous[i]); err != nil {
				return err
			}
		}

		for i := range sources {
			sources[i].EventID, sources[i].Kind, sources[i].Importer = eventID, kind, importer

			if err := tx.Omit("FeeExpenseID").Create(&sources[i]).Error; err != nil {
				return translateError(err)
			}

			booked, err := txStore.bookFees(ctx, &sources[i])
			if err != nil {
				return err
			}

			feesBooked = feesBooked && booked
		}

		return nil
	})

	return feesBooked, err
}

// bookFees keeps the fee expense of an income source in step with its fees.
func (s *Store) bookFees(ctx context.Context, source *IncomeSource) (bool, error) {
	db := s.db.WithContext(ctx)

	if source.Fees <= 0 {
		if source.FeeExpenseID != nil {
			if err := db.Delete(&Expense{}, *source.FeeExpenseID).Error; err != nil {
				return false, fmt.Errorf("deleting fee expense: %w", err)
			}

			source.FeeExpenseID = nil

			return true, s.saveFeeLink(ctx, source)
		}

		return true, nil
	}

	itemID, err := s.feesBudgetItem(ctx, source.EventID)
	if err != nil || itemID == 0 {
		return false, err
	}

	expense := &Expense{}
	if source.FeeExpenseID != nil {
		if expense, err = getRecord[Expense](ctx, s.db, *source.FeeExpenseID); err != nil {
			expense = &Expense{}
		}
	}

	expense.EventBudgetItemID = itemID
	expense.Description = "Fees: " + source.Name
	expense.Date = source.Date
	expense.Source = SourceIncome
	expense.ReviewStatus = ReviewReviewed
	expense.PaymentStatus = PaymentPaidByOrg
	expense.TaxLines = []ExpenseTaxLine{{TaxRateBP: 0, NetAmount: source.Fees, TaxAmount: 0}}

	if expense.ID == 0 {
		err = s.CreateExpense(ctx, expense)
	} else {
		err = s.UpdateExpense(ctx, expense)
	}

	if err != nil {
		return false, err
	}

	source.FeeExpenseID = &expense.ID

	return true, s.saveFeeLink(ctx, source)
}

func (s *Store) saveFeeLink(ctx context.Context, source *IncomeSource) error {
	err := s.db.WithContext(ctx).Model(source).Update("fee_expense_id", source.FeeExpenseID).Error
	if err != nil {
		return fmt.Errorf("linking fee expense: %w", err)
	}

	return nil
}

// feesBudgetItem returns the event's "payment fees" budget item, adding it to the event when the master item
// exists but was not planned (0 when there is no such master item).
func (s *Store) feesBudgetItem(ctx context.Context, eventID int64) (int64, error) {
	var master MasterBudgetItem

	err := s.db.WithContext(ctx).Where(`"key" = ?`, FeesBudgetItemKey).First(&master).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("finding the fees budget item: %w", err)
	}

	var item EventBudgetItem

	err = s.db.WithContext(ctx).
		Where("event_id = ? AND master_budget_item_id = ?", eventID, master.ID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		item = EventBudgetItem{EventID: eventID, MasterBudgetItemID: master.ID}
		if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
			return 0, translateError(err)
		}

		return item.ID, nil
	}

	if err != nil {
		return 0, fmt.Errorf("finding the fees budget item: %w", err)
	}

	return item.ID, nil
}

// GetCashRegister returns the cash register of an event (ErrNotFound when none was recorded yet).
func (s *Store) GetCashRegister(ctx context.Context, eventID int64) (*CashRegister, error) {
	var register CashRegister

	err := s.db.WithContext(ctx).Where(whereEventID, eventID).First(&register).Error
	if err != nil {
		return nil, translateError(err)
	}

	return &register, nil
}

// SaveCashRegister creates or updates the cash register of an event.
func (s *Store) SaveCashRegister(ctx context.Context, register *CashRegister) error {
	existing, err := s.GetCashRegister(ctx, register.EventID)

	switch {
	case err == nil:
		register.ID = existing.ID
		register.CreatedAt = existing.CreatedAt
	case !errors.Is(err, ErrNotFound):
		return err
	}

	return translateError(s.db.WithContext(ctx).Save(register).Error)
}

// ListCashHandovers returns the shift handovers of an event in time order.
func (s *Store) ListCashHandovers(ctx context.Context, eventID int64) ([]CashHandover, error) {
	var handovers []CashHandover

	err := s.db.WithContext(ctx).Where(whereEventID, eventID).Order("handed_at, id").Find(&handovers).Error
	if err != nil {
		return nil, fmt.Errorf("loading handovers: %w", err)
	}

	return handovers, nil
}

// GetCashHandover returns one handover.
func (s *Store) GetCashHandover(ctx context.Context, id int64) (*CashHandover, error) {
	return getRecord[CashHandover](ctx, s.db, id)
}

// SaveCashHandover creates or updates a handover.
func (s *Store) SaveCashHandover(ctx context.Context, handover *CashHandover) error {
	return translateError(s.db.WithContext(ctx).Save(handover).Error)
}

// DeleteCashHandover soft-deletes a handover.
func (s *Store) DeleteCashHandover(ctx context.Context, id int64) error {
	return translateError(s.db.WithContext(ctx).Delete(&CashHandover{}, id).Error)
}

// ExpenseTotals are the sums of an event's expenses the closing needs (rejected ones left out).
type ExpenseTotals struct {
	Net         int64 `json:"net"`
	Gross       int64 `json:"gross"`
	VAT         int64 `json:"vat"`
	Fees        int64 `json:"fees"`       // fee expenses booked from income sources (part of the totals)
	OpenCount   int64 `json:"open_count"` // invoices and reimbursements still to transfer
	OpenGross   int64 `json:"open_gross"` // their gross sum
	Unreviewed  int64 `json:"unreviewed"` // expenses still waiting for the review
	HasExpenses bool  `json:"has_expenses"`
}

// ExpenseTotals sums an event's expenses.
func (s *Store) ExpenseTotals(ctx context.Context, eventID int64) (*ExpenseTotals, error) {
	var totals ExpenseTotals

	row := s.db.WithContext(ctx).Model(&Expense{}).
		Select(`COALESCE(SUM(net_amount), 0), COALESCE(SUM(gross_amount), 0),
			COALESCE(SUM(CASE WHEN source = ? THEN net_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN payment_status IN ? THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN payment_status IN ? THEN gross_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN review_status = ? THEN 1 ELSE 0 END), 0),
			COUNT(*)`,
			SourceIncome,
			[]string{PaymentInvoiceOpen, PaymentReimbursementPending},
			[]string{PaymentInvoiceOpen, PaymentReimbursementPending},
			ReviewSubmitted).
		Where("event_id = ? AND review_status <> ?", eventID, ReviewRejected).Row()

	var count int64
	if err := row.Scan(&totals.Net, &totals.Gross, &totals.Fees, &totals.OpenCount, &totals.OpenGross,
		&totals.Unreviewed, &count); err != nil {
		return nil, fmt.Errorf("summing expenses: %w", err)
	}

	totals.VAT = totals.Gross - totals.Net
	totals.HasExpenses = count > 0

	return &totals, nil
}

// EventsBefore returns the events before this one, latest first (the previous events for the comparison).
func (s *Store) EventsBefore(ctx context.Context, event *Event, limit int) ([]Event, error) {
	var events []Event

	err := s.db.WithContext(ctx).
		Where("id <> ? AND (year < ? OR (year = ? AND starts_at < ?))",
			event.ID, event.Year, event.Year, event.StartsAt).
		Order("year DESC, starts_at DESC, id DESC").Limit(limit).Find(&events).Error
	if err != nil {
		return nil, fmt.Errorf("loading previous events: %w", err)
	}

	return events, nil
}

// SaveControlFigures stores the hand-entered totals of other systems (e.g. POS cash and card sales).
func (s *Store) SaveControlFigures(ctx context.Context, event *Event, figures map[string]int64) error {
	event.ControlFigures = figures

	return translateError(s.db.WithContext(ctx).Model(event).Select("control_figures").Updates(event).Error)
}

// SaveClosingDecision stores the surplus allocation of an event; deciding again overwrites it.
func (s *Store) SaveClosingDecision(
	ctx context.Context, event *Event, allocations map[string]int64, decidedBy string,
) error {
	now := time.Now()
	event.Allocations = allocations
	event.DecidedAt = &now
	event.DecidedBy = &decidedBy

	err := s.db.WithContext(ctx).Model(event).
		Select("allocations", "decided_at", "decided_by").Updates(event).Error

	return translateError(err)
}
