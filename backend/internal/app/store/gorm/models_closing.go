//nolint:lll // struct tags are more readable on one line
package gorm

import (
	"strconv"
	"time"
)

// Income source kinds.
const (
	IncomePresale = "presale"
	IncomeCard    = "card"
	IncomeCash    = "cash"
	IncomeSponsor = "sponsor"
	IncomeOther   = "other"
)

// SourceIncome marks an expense booked automatically for the fees of an income source. It is changed through
// its income source only.
const SourceIncome = "income"

// FeesBudgetItemKey is the master budget item the fees of income sources are booked on.
const FeesBudgetItemKey = "payment_fees"

// IncomeSource is money the event took in: presale, card payments, cash, sponsors, other. Fees (e.g. of the
// ticket shop) are booked as an expense automatically (FeeExpenseID).
type IncomeSource struct {
	GormModel
	AuditModel

	EventID      int64   `json:"event_id"       gorm:"not null;index"`
	Kind         string  `json:"kind"           gorm:"not null;index"`
	Name         string  `json:"name"           gorm:"not null"`
	Date         *string `json:"date"           gorm:"type:varchar(10)"`
	Count        int     `json:"count"`
	GrossAmount  int64   `json:"gross_amount"   gorm:"not null"`
	TaxRateBP    int     `json:"tax_rate_bp"    gorm:"not null"`
	Fees         int64   `json:"fees"           gorm:"not null"`
	Notes        string  `json:"notes"`
	Importer     string  `json:"importer"       gorm:"index"`
	ImportRef    string  `json:"import_ref"`
	FeeExpenseID *int64  `json:"fee_expense_id"`
}

// CashRegister is the cash box of an event: opening balance and the closing count per denomination
// (denomination in minor units as key, e.g. "5000" for a 50 euro note). Cash income = count − opening balance.
type CashRegister struct {
	GormModel
	AuditModel

	EventID        int64          `json:"event_id"        gorm:"not null;uniqueIndex:idx_cash_register_event,where:deleted_at IS NULL"`
	OpeningBalance int64          `json:"opening_balance" gorm:"not null"`
	Counts         map[string]int `json:"counts"          gorm:"serializer:json"`
	CountedAt      *time.Time     `json:"counted_at"`
	CountedBy      string         `json:"counted_by"`
}

// CountedTotal is the value of the counted cash.
func (r *CashRegister) CountedTotal() int64 {
	var total int64

	for denomination, count := range r.Counts {
		value, err := strconv.ParseInt(denomination, 10, 64)
		if err == nil {
			total += value * int64(count)
		}
	}

	return total
}

// CashHandover is cash handed over at the end of a shift.
type CashHandover struct {
	GormModel
	AuditModel

	EventID    int64   `json:"event_id"    gorm:"not null;index"`
	Shift      string  `json:"shift"       gorm:"not null"`
	HandedAt   *string `json:"handed_at"   gorm:"type:varchar(16)"` // "YYYY-MM-DDTHH:MM"
	Amount     int64   `json:"amount"      gorm:"not null"`
	ReceivedBy string  `json:"received_by"`
	ShiftLead  string  `json:"shift_lead"`
	Confirmed  bool    `json:"confirmed"   gorm:"not null"`
	Notes      string  `json:"notes"`
}
