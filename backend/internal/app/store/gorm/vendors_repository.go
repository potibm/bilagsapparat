package gorm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

var vendorListSpec = listSpec{
	sortFields: map[string]string{"id": "id", "name": "name_key"},
	filterFields: map[string]string{
		"default_budget_item_id": "default_budget_item_id",
	},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": func(query *gorm.DB, value string) *gorm.DB {
			return query.Where("name_key LIKE ?", "%"+VendorNameKey(value)+"%")
		},
	},
	defaultSort: "name",
}

// VendorNameKey normalizes a vendor name for uniqueness and search ("  Hall GmbH " → "hall gmbh").
func VendorNameKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

func (s *Store) ListVendors(ctx context.Context, q ListQuery) ([]Vendor, int64, error) {
	vendors, total, err := listRecords[Vendor](ctx, s.db, q, vendorListSpec)
	if err != nil {
		return nil, 0, err
	}

	if err := s.fillVendorCounts(ctx, vendors); err != nil {
		return nil, 0, err
	}

	return vendors, total, nil
}

func (s *Store) GetVendor(ctx context.Context, id int64) (*Vendor, error) {
	vendor, err := getRecord[Vendor](ctx, s.db, id)
	if err != nil {
		return nil, err
	}

	counts := []Vendor{*vendor}
	if err := s.fillVendorCounts(ctx, counts); err != nil {
		return nil, err
	}

	vendor.ExpenseCount = counts[0].ExpenseCount

	return vendor, nil
}

func (s *Store) CreateVendor(ctx context.Context, vendor *Vendor) error {
	if err := s.prepareVendor(ctx, vendor); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Create(vendor).Error)
}

func (s *Store) UpdateVendor(ctx context.Context, vendor *Vendor) error {
	if err := s.prepareVendor(ctx, vendor); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Save(vendor).Error)
}

// DeleteVendor soft-deletes a vendor without expenses.
func (s *Store) DeleteVendor(ctx context.Context, id int64) error {
	if err := ensureUnused(ctx, s.db, &Expense{}, "vendor_id", id); err != nil {
		return err
	}

	return translateError(s.db.WithContext(ctx).Delete(&Vendor{}, id).Error)
}

// VendorForInvoice finds the vendor of an e-invoice: by IBAN first, then by name. Without a match a vendor is
// created from the invoice (created = true). An empty name and IBAN give no vendor.
func (s *Store) VendorForInvoice(ctx context.Context, name, iban string) (*Vendor, bool, error) {
	var vendor Vendor

	if iban != "" {
		err := s.db.WithContext(ctx).Where("iban = ?", iban).Order("id").First(&vendor).Error
		if err == nil {
			return &vendor, false, nil
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, fmt.Errorf("finding vendor by IBAN: %w", err)
		}
	}

	key := VendorNameKey(name)
	if key == "" {
		return nil, false, nil
	}

	err := s.db.WithContext(ctx).Where("name_key = ?", key).First(&vendor).Error
	if err == nil {
		return &vendor, false, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, fmt.Errorf("finding vendor by name: %w", err)
	}

	vendor = Vendor{Name: name, IBAN: iban}
	if err := s.CreateVendor(ctx, &vendor); err != nil {
		return nil, false, err
	}

	return &vendor, true, nil
}

func (s *Store) prepareVendor(ctx context.Context, vendor *Vendor) error {
	vendor.Name = strings.Join(strings.Fields(vendor.Name), " ")
	vendor.NameKey = VendorNameKey(vendor.Name)

	if vendor.NameKey == "" {
		return fmt.Errorf("%w: vendor name is required", ErrInvalidReference)
	}

	if vendor.DefaultBudgetItemID != nil {
		return ensureExists[MasterBudgetItem](ctx, s, "budget item", *vendor.DefaultBudgetItemID)
	}

	return nil
}

func (s *Store) fillVendorCounts(ctx context.Context, vendors []Vendor) error {
	if len(vendors) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(vendors))
	for _, vendor := range vendors {
		ids = append(ids, vendor.ID)
	}

	var rows []struct {
		VendorID int64
		Count    int64
	}

	err := s.db.WithContext(ctx).Model(&Expense{}).
		Select("vendor_id, COUNT(*) AS count").
		Where("vendor_id IN ?", ids).
		Group("vendor_id").
		Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("counting vendor expenses: %w", err)
	}

	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.VendorID] = row.Count
	}

	for i := range vendors {
		vendors[i].ExpenseCount = counts[vendors[i].ID]
	}

	return nil
}

// SuggestBudgetItem proposes the event budget item for a vendor's next expense: the budget item of the
// vendor's latest expense, else the vendor's default — if the event has that budget item. Returns nil when
// there is nothing to suggest.
func (s *Store) SuggestBudgetItem(ctx context.Context, vendorID, eventID int64) (*int64, error) {
	vendor, err := s.GetVendor(ctx, vendorID)
	if err != nil {
		return nil, err
	}

	var masterIDs []int64

	err = s.db.WithContext(ctx).
		Table("expenses x").
		Select("e.master_budget_item_id").
		Joins("JOIN event_budget_items e ON e.id = x.event_budget_item_id").
		Where("x.vendor_id = ? AND x.deleted_at IS NULL", vendorID).
		Order("x.id DESC").
		Limit(1).
		Pluck("e.master_budget_item_id", &masterIDs).Error
	if err != nil {
		return nil, fmt.Errorf("looking up the vendor's last expense: %w", err)
	}

	if vendor.DefaultBudgetItemID != nil {
		masterIDs = append(masterIDs, *vendor.DefaultBudgetItemID)
	}

	for _, masterID := range masterIDs {
		var item EventBudgetItem

		err := s.db.WithContext(ctx).
			Where("event_id = ? AND master_budget_item_id = ?", eventID, masterID).
			First(&item).Error
		if err == nil {
			return &item.ID, nil
		}

		if !errors.Is(translateError(err), ErrNotFound) {
			return nil, err
		}
	}

	return nil, nil //nolint:nilnil // "no suggestion" is a valid answer
}
