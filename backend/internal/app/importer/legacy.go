// Package importer reads external files (legacy exports, later presale/card/POS reports) into the store.
package importer

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/potibm/bilagsapparat/internal/app/config"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// Legacy CSV columns. Category, Billing_Account and Billing_Account_Name form the master data hierarchy.
const (
	colYear        = "Year"
	colItem        = "Item"
	colCategory    = "Category"
	colKey         = "Billing_Account"
	colKeyName     = "Billing_Account_Name"
	colNet         = "Net_Cost"
	colVATRate     = "VAT_Rate"
	centsPerUnit   = 100
	basisPerUnit   = 100 // basis points per percent
	fullRateBP     = 10000
	minLegacyYear  = 1980
	maxLegacyYear  = 2200
	fallbackLegacy = "Imported"
)

var (
	// ErrInvalidCSV means the file cannot be imported as a whole (missing columns, unreadable rows).
	ErrInvalidCSV = errors.New("invalid legacy CSV")

	keyFormat = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// LegacyRow is one expense line of the legacy export. Amounts are minor units, the VAT rate is basis points.
type LegacyRow struct {
	Line       int
	Year       int
	Item       string
	Category   string
	Key        string
	KeyName    string
	Net        int64
	VATRateBP  int
	VATAmount  int64
	GrossTotal int64
}

// ParseLegacyCSV reads the legacy expense CSV (as written by cat.py). VAT and gross are computed from net and
// rate, never taken from the file: those columns were corrupted in earlier exports.
func ParseLegacyCSV(r io.Reader) ([]LegacyRow, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("%w: reading header: %w", ErrInvalidCSV, err)
	}

	index := map[string]int{}
	for i, name := range header {
		index[strings.TrimSpace(strings.TrimPrefix(name, "\uFEFF"))] = i
	}

	// Category and name are required: without them the master data would be built from guesses.
	for _, required := range []string{colYear, colCategory, colKey, colKeyName, colNet, colVATRate} {
		if _, ok := index[required]; !ok {
			return nil, fmt.Errorf("%w: missing column %s", ErrInvalidCSV, required)
		}
	}

	var (
		rows []LegacyRow
		errs []error
	)

	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", ErrInvalidCSV, line, err)
		}

		row, err := parseLegacyRecord(line, record, index)
		if err != nil {
			errs = append(errs, err)

			continue
		}

		rows = append(rows, row)
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCSV, errors.Join(errs...))
	}

	return rows, nil
}

func parseLegacyRecord(line int, record []string, index map[string]int) (LegacyRow, error) {
	field := func(name string) string {
		i, ok := index[name]
		if !ok || i >= len(record) {
			return ""
		}

		return strings.TrimSpace(record[i])
	}

	year, err := strconv.Atoi(field(colYear))
	if err != nil || year < minLegacyYear || year > maxLegacyYear {
		return LegacyRow{}, fmt.Errorf("line %d: invalid year %q", line, field(colYear))
	}

	key := field(colKey)
	if !keyFormat.MatchString(key) {
		return LegacyRow{}, fmt.Errorf("line %d: invalid billing account %q", line, key)
	}

	net, err := parseAmount(field(colNet))
	if err != nil {
		return LegacyRow{}, fmt.Errorf("line %d: invalid net cost: %w", line, err)
	}

	rate, err := parseRate(field(colVATRate))
	if err != nil {
		return LegacyRow{}, fmt.Errorf("line %d: invalid VAT rate: %w", line, err)
	}

	vat := roundHalfAway(float64(net) * float64(rate) / fullRateBP)

	return LegacyRow{
		Line:       line,
		Year:       year,
		Item:       field(colItem),
		Category:   field(colCategory),
		Key:        key,
		KeyName:    field(colKeyName),
		Net:        net,
		VATRateBP:  rate,
		VATAmount:  vat,
		GrossTotal: net + vat,
	}, nil
}

// parseAmount reads a decimal with a dot ("123.45") into minor units.
func parseAmount(value string) (int64, error) {
	if value == "" {
		return 0, errors.New("empty")
	}

	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", value)
	}

	return roundHalfAway(f * centsPerUnit), nil
}

// parseRate reads "19", "19.0" or "19.0%" into basis points.
func parseRate(value string) (int, error) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(value), "%"), 64)
	if err != nil || f < 0 || f > basisPerUnit {
		return 0, fmt.Errorf("%q is not a percentage", value)
	}

	return int(roundHalfAway(f * basisPerUnit)), nil
}

func roundHalfAway(f float64) int64 {
	return int64(math.Round(f))
}

// LegacyOptions control how rows become records.
type LegacyOptions struct {
	// PartyName names new events: "<PartyName> <Year>".
	PartyName string
	// AmountBasis (net | gross) decides which amount goes into the forecast.
	AmountBasis string
}

// LegacySummary reports what an import did.
type LegacySummary struct {
	Rows                    int
	EventsCreated           int
	EventsExisting          int
	CategoriesCreated       int
	BudgetItemsCreated      int
	BudgetItemsUpdated      int
	EventBudgetItemsSet     int
	EventBudgetItemsCreated int
	ExpensesCreated         int
	ExpensesReplaced        int
	Years                   []int
}

type budgetKey struct {
	year int
	key  string
}

// ImportLegacy creates events (one per year, status locked), categories and budget items (by key), the event
// budget (per event and budget item: the sum as forecast, marked complete) and one expense per row
// (source=import, reviewed, paid by the organization). Running it again updates the same records and replaces
// the imported expenses; expenses captured in the app are never touched.
func ImportLegacy(
	ctx context.Context, db *store.Store, rows []LegacyRow, opts LegacyOptions,
) (LegacySummary, error) {
	summary := LegacySummary{Rows: len(rows)}

	itemIDs, err := importMasterData(ctx, db, rows, &summary)
	if err != nil {
		return summary, err
	}

	totals := map[budgetKey]int64{}

	for _, row := range rows {
		amount := row.Net
		if opts.AmountBasis == config.AmountBasisGross {
			amount = row.GrossTotal
		}

		totals[budgetKey{row.Year, row.Key}] += amount
	}

	eventIDs, err := importEvents(ctx, db, rows, opts.PartyName, &summary)
	if err != nil {
		return summary, err
	}

	keys := make([]budgetKey, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		if keys[i].year != keys[j].year {
			return keys[i].year < keys[j].year
		}

		return keys[i].key < keys[j].key
	})

	budgetIDs := map[budgetKey]int64{}

	for _, k := range keys {
		id, created, err := db.SetEventBudgetForecast(ctx, eventIDs[k.year], itemIDs[k.key], totals[k], true)
		if err != nil {
			return summary, fmt.Errorf("event %d, budget item %s: %w", k.year, k.key, err)
		}

		budgetIDs[k] = id
		summary.EventBudgetItemsSet++

		if created {
			summary.EventBudgetItemsCreated++
		}
	}

	if err := importExpenses(ctx, db, rows, eventIDs, budgetIDs, &summary); err != nil {
		return summary, err
	}

	return summary, nil
}

func importExpenses(
	ctx context.Context,
	db *store.Store,
	rows []LegacyRow,
	eventIDs map[int]int64,
	budgetIDs map[budgetKey]int64,
	summary *LegacySummary,
) error {
	byYear := map[int][]store.Expense{}

	for _, row := range rows {
		byYear[row.Year] = append(byYear[row.Year], store.Expense{
			EventBudgetItemID: budgetIDs[budgetKey{row.Year, row.Key}],
			Description:       row.Item,
			ReviewStatus:      store.ReviewReviewed,
			PaymentStatus:     store.PaymentPaidByOrg,
			ImportRef:         "legacy:" + strconv.Itoa(row.Line),
			TaxLines: []store.ExpenseTaxLine{{
				TaxRateBP: row.VATRateBP,
				NetAmount: row.Net,
				TaxAmount: row.VATAmount,
			}},
		})
	}

	for _, year := range summary.Years {
		removed, err := db.ReplaceImportedExpenses(ctx, eventIDs[year], byYear[year])
		if err != nil {
			return fmt.Errorf("expenses of %d: %w", year, err)
		}

		summary.ExpensesCreated += len(byYear[year])
		summary.ExpensesReplaced += removed
	}

	return nil
}

func importMasterData(
	ctx context.Context, db *store.Store, rows []LegacyRow, summary *LegacySummary,
) (map[string]int64, error) {
	categoryIDs := map[string]int64{}
	itemIDs := map[string]int64{}

	for _, row := range rows {
		if _, done := itemIDs[row.Key]; done {
			continue
		}

		categoryName := row.Category
		if categoryName == "" {
			categoryName = fallbackLegacy
		}

		categoryID, known := categoryIDs[categoryName]
		if !known {
			category, created, err := db.CategoryByName(ctx, categoryName)
			if err != nil {
				return nil, fmt.Errorf("category %q: %w", categoryName, err)
			}

			categoryID = category.ID
			categoryIDs[categoryName] = categoryID

			if created {
				summary.CategoriesCreated++
			}
		}

		name := row.KeyName
		if name == "" {
			name = row.Key
		}

		item, created, err := db.UpsertBudgetItemByKey(ctx, row.Key, name, categoryID)
		if err != nil {
			return nil, fmt.Errorf("budget item %s: %w", row.Key, err)
		}

		itemIDs[row.Key] = item.ID

		if created {
			summary.BudgetItemsCreated++
		} else {
			summary.BudgetItemsUpdated++
		}
	}

	return itemIDs, nil
}

func importEvents(
	ctx context.Context, db *store.Store, rows []LegacyRow, partyName string, summary *LegacySummary,
) (map[int]int64, error) {
	eventIDs := map[int]int64{}

	for _, row := range rows {
		if _, done := eventIDs[row.Year]; done {
			continue
		}

		event, err := db.EventByYear(ctx, row.Year)

		switch {
		case err == nil:
			summary.EventsExisting++
		case errors.Is(err, store.ErrNotFound):
			event = &store.Event{
				Name:   strings.TrimSpace(partyName + " " + strconv.Itoa(row.Year)),
				Year:   row.Year,
				Status: store.EventStatusLocked,
			}
			if err := db.CreateEvent(ctx, event); err != nil {
				return nil, fmt.Errorf("creating event %d: %w", row.Year, err)
			}

			summary.EventsCreated++
		default:
			return nil, err
		}

		eventIDs[row.Year] = event.ID
		summary.Years = append(summary.Years, row.Year)
	}

	sort.Ints(summary.Years)

	return eventIDs, nil
}
