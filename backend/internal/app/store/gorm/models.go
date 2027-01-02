//nolint:lll // struct tags are more readable on one line
package gorm

import "time"

// Event status values: planning → running → closing → locked.
const (
	EventStatusPlanning = "planning"
	EventStatusRunning  = "running"
	EventStatusClosing  = "closing"
	EventStatusLocked   = "locked"
)

// Event is one edition of the party. Dates are plain calendar dates (YYYY-MM-DD), stored as text: the SQLite
// driver would turn a DATE column into a timestamp ("2026-08-14T00:00:00Z").
type Event struct {
	GormModel
	AuditModel

	Name          string           `json:"name"           gorm:"not null"`
	Year          int              `json:"year"           gorm:"not null;index"`
	StartsAt      *string          `json:"starts_at"      gorm:"type:varchar(10)"`
	EndsAt        *string          `json:"ends_at"        gorm:"type:varchar(10)"`
	Status        string           `json:"status"         gorm:"not null;default:planning;index"`
	Allocations   map[string]int64 `json:"allocations"    gorm:"serializer:json"`
	DecidedAt     *time.Time       `json:"decided_at"`
	DecidedBy     *string          `json:"decided_by"`
	LegacySummary *LegacySummary   `json:"legacy_summary" gorm:"serializer:json"`
	// IsActive marks the event quick capture books on. As long as an event is open, exactly one is active
	// (ensureActiveEvent); it is moved with ActivateEvent only.
	IsActive bool `json:"is_active" gorm:"not null;default:false;uniqueIndex:idx_events_active,where:is_active AND deleted_at IS NULL"`
	// ControlFigures are totals read off other systems for the checks (e.g. "pos_cash", "pos_card" from the
	// POS), entered by hand. Minor units.
	ControlFigures map[string]int64 `json:"control_figures" gorm:"serializer:json"`
}

// LegacySummary holds the totals of a past event imported without detail data. Amounts in minor units.
type LegacySummary struct {
	Income      int64            `json:"income"`
	Sponsoring  int64            `json:"sponsoring"`
	Expenses    int64            `json:"expenses"`
	Surplus     int64            `json:"surplus"`
	Allocations map[string]int64 `json:"allocations,omitempty"`
}

// MasterCategory is a global top-level bucket for budget items.
type MasterCategory struct {
	GormModel
	AuditModel

	Name     string `json:"name"     gorm:"not null;uniqueIndex:idx_category_name,where:deleted_at IS NULL"`
	Position int    `json:"position" gorm:"not null;default:0"`
}

// MasterBudgetItem is a global budget item with a stable key, comparable across events.
type MasterBudgetItem struct {
	GormModel
	AuditModel

	Key        string          `json:"key"         gorm:"not null;uniqueIndex:idx_budget_item_key,where:deleted_at IS NULL"`
	Name       string          `json:"name"        gorm:"not null"`
	CategoryID int64           `json:"category_id" gorm:"not null;index"`
	Category   *MasterCategory `json:"-"           gorm:"constraint:OnDelete:RESTRICT"`
	Recurring  bool            `json:"recurring"   gorm:"not null"`
	IsFallback bool            `json:"is_fallback" gorm:"not null;default:false"`
}

// EventBudgetItem is a master budget item planned for one event.
// Actual and Effective are computed from the expenses, not stored.
type EventBudgetItem struct {
	GormModel
	AuditModel

	EventID            int64             `json:"event_id"              gorm:"not null;uniqueIndex:idx_event_budget_item,where:deleted_at IS NULL"`
	Event              *Event            `json:"-"                     gorm:"constraint:OnDelete:RESTRICT"`
	MasterBudgetItemID int64             `json:"master_budget_item_id" gorm:"not null;uniqueIndex:idx_event_budget_item,where:deleted_at IS NULL"`
	MasterBudgetItem   *MasterBudgetItem `json:"-"                     gorm:"constraint:OnDelete:RESTRICT"`
	ForecastAmount     int64             `json:"forecast_amount"       gorm:"not null;default:0"`
	IsComplete         bool              `json:"is_complete"           gorm:"not null;default:false"`

	Actual    int64  `json:"actual"    gorm:"-"`
	Effective int64  `json:"effective" gorm:"-"`
	Key       string `json:"key"       gorm:"-"`
	Name      string `json:"name"      gorm:"-"`
}

// ComputeEffective applies the budget rule: while the item is open, the forecast is the floor;
// once complete, only the actual counts.
func (i *EventBudgetItem) ComputeEffective() {
	if i.IsComplete {
		i.Effective = i.Actual

		return
	}

	i.Effective = max(i.ForecastAmount, i.Actual)
}

// User mirrors an OIDC identity. It is created or updated whenever the user calls the API.
type User struct {
	GormModel

	OIDCSub      string     `json:"oidc_sub"      gorm:"column:oidc_sub;not null;uniqueIndex"`
	Name         string     `json:"name"          gorm:"not null"`
	Email        string     `json:"email"`
	IsAdmin      bool       `json:"is_admin"      gorm:"not null;default:false"`
	LastSeenAt   *time.Time `json:"last_seen_at"`
	PayoutIBAN   string     `json:"payout_iban"   gorm:"column:payout_iban"`
	PayoutName   string     `json:"payout_name"`
	PayoutPaypal string     `json:"payout_paypal" gorm:"column:payout_paypal"`
}
