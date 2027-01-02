package gorm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

var (
	// ErrInvalidSortField is the client's mistake (React Admin sends _sort from the column headers): 400.
	ErrInvalidSortField = errors.New("invalid sort field")
	// ErrNotFound means the record does not exist (or is soft-deleted).
	ErrNotFound = errors.New("record not found")
	// ErrDuplicate means a unique key (name, key, event + item) is already taken.
	ErrDuplicate = errors.New("record already exists")
	// ErrInUse means the record is still referenced and cannot be deleted.
	ErrInUse = errors.New("record is still in use")
	// ErrInvalidReference means a referenced record (category, event, budget item) does not exist.
	ErrInvalidReference = errors.New("referenced record does not exist")
	// ErrActiveEvent means the active event would be locked or deleted while another one is open.
	ErrActiveEvent = errors.New("this is the active event; make another event active first")
	// ErrActivateLocked means a locked event was to be made active.
	ErrActivateLocked = errors.New("a locked event cannot be the active one")
)

const defaultPageSize = 25

// ListQuery is a React Admin list request (`_start`, `_end`, `_sort`, `_order`, `id`, filters).
type ListQuery struct {
	Start   int
	End     int
	Sort    string
	Order   string
	IDs     []int64
	Filters map[string]string
}

// listSpec says which sort and filter parameters a list accepts, mapped to columns.
type listSpec struct {
	sortFields   map[string]string
	filterFields map[string]string
	// customFilters handle filters that are not a plain column comparison (e.g. "missing receipt").
	customFilters map[string]func(query *gorm.DB, value string) *gorm.DB
	// preloads are associations loaded with every record of the page.
	preloads    []string
	defaultSort string
}

func listRecords[T any](
	ctx context.Context, db *gorm.DB, q ListQuery, spec listSpec,
) (records []T, total int64, err error) {
	sort := q.Sort
	if sort == "" {
		sort = spec.defaultSort
	}

	sortColumn, ok := spec.sortFields[sort]
	if !ok {
		return nil, 0, fmt.Errorf("%w: %s", ErrInvalidSortField, sort)
	}

	order := "ASC"
	if strings.EqualFold(q.Order, "DESC") {
		order = "DESC"
	}

	query := db.WithContext(ctx).Model(new(T))

	if len(q.IDs) > 0 {
		query = query.Where("id IN ?", q.IDs)
	}

	for name, value := range q.Filters {
		if custom, ok := spec.customFilters[name]; ok {
			query = custom(query, value)

			continue
		}

		column, known := spec.filterFields[name]
		if !known {
			continue
		}

		query = query.Where(column+" = ?", filterValue(value))
	}

	// A session makes the filtered query safe to reuse for both the count and the page.
	query = query.Session(&gorm.Session{})

	if err = query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("counting records: %w", err)
	}

	limit := q.End - q.Start
	if limit <= 0 {
		// Without a range, a request for certain IDs (React Admin's getMany) gets all of them.
		limit = max(defaultPageSize, len(q.IDs))
	}

	page := query.Order(sortColumn + " " + order + ", id ASC").Limit(limit).Offset(max(q.Start, 0))
	for _, association := range spec.preloads {
		page = page.Preload(association)
	}

	err = page.Find(&records).Error
	if err != nil {
		return nil, 0, fmt.Errorf("listing records: %w", err)
	}

	return records, total, nil
}

// searchFilter is the "q" filter of autocomplete inputs and search boxes: a case-insensitive substring match
// on any of the given SQL expressions (column names or subqueries using the same parameter).
func searchFilter(conditions ...string) func(*gorm.DB, string) *gorm.DB {
	return func(query *gorm.DB, value string) *gorm.DB {
		term := strings.TrimSpace(strings.ToLower(value))
		if term == "" {
			return query
		}

		like := "%" + term + "%"
		args := make([]any, 0, len(conditions))

		for _, condition := range conditions {
			for range strings.Count(condition, "?") {
				args = append(args, like)
			}
		}

		return query.Where("("+strings.Join(conditions, " OR ")+")", args...)
	}
}

// filterValue turns "true"/"false" into booleans, so filters on bool columns match SQLite's 1/0.
func filterValue(value string) any {
	switch value {
	case "true":
		return true
	case "false":
		return false
	default:
		return value
	}
}

func getRecord[T any](ctx context.Context, db *gorm.DB, id int64) (*T, error) {
	var record T
	if err := db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, translateError(err)
	}

	return &record, nil
}

// translateError maps database errors to the store's sentinel errors.
func translateError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case strings.Contains(err.Error(), "UNIQUE constraint failed"):
		return fmt.Errorf("%w: %w", ErrDuplicate, err)
	case strings.Contains(err.Error(), "FOREIGN KEY constraint failed"):
		return fmt.Errorf("%w: %w", ErrInUse, err)
	default:
		return err
	}
}

// ensureUnused fails with ErrInUse when any row of model matches the condition.
func ensureUnused(ctx context.Context, db *gorm.DB, model any, column string, id int64) error {
	var count int64
	if err := db.WithContext(ctx).Model(model).Where(column+" = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("checking references: %w", err)
	}

	if count > 0 {
		return ErrInUse
	}

	return nil
}
