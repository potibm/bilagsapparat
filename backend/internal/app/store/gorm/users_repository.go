package gorm

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var userListSpec = listSpec{
	sortFields: map[string]string{
		"id":           "id",
		"name":         "LOWER(name)",
		"email":        "LOWER(email)",
		"is_admin":     "is_admin",
		"last_seen_at": "last_seen_at",
	},
	filterFields: map[string]string{"is_admin": "is_admin"},
	customFilters: map[string]func(*gorm.DB, string) *gorm.DB{
		"q": searchFilter("LOWER(name) LIKE ?", "LOWER(email) LIKE ?"),
	},
	defaultSort: "name",
}

// UserIdentity is what the login provides about a user.
type UserIdentity struct {
	Subject string
	Name    string
	Email   string
	IsAdmin bool
}

// UpsertUser creates the user on first contact and refreshes name, email, role and last-seen time afterwards.
// Payout details are never touched here.
func (s *Store) UpsertUser(ctx context.Context, identity UserIdentity, seenAt time.Time) (*User, error) {
	user := User{
		OIDCSub:    identity.Subject,
		Name:       identity.Name,
		Email:      identity.Email,
		IsAdmin:    identity.IsAdmin,
		LastSeenAt: &seenAt,
	}

	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "oidc_sub"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "email", "is_admin", "last_seen_at", "updated_at"}),
	}).Create(&user).Error
	if err != nil {
		return nil, translateError(err)
	}

	return s.GetUserBySubject(ctx, identity.Subject)
}

func (s *Store) GetUserBySubject(ctx context.Context, subject string) (*User, error) {
	var user User
	if err := s.db.WithContext(ctx).Where("oidc_sub = ?", subject).First(&user).Error; err != nil {
		return nil, translateError(err)
	}

	return &user, nil
}

// UpdatePayout stores the user's default payout details.
func (s *Store) UpdatePayout(ctx context.Context, subject, iban, name, paypal string) (*User, error) {
	result := s.db.WithContext(ctx).Model(&User{}).Where("oidc_sub = ?", subject).Updates(map[string]any{
		"payout_iban":   iban,
		"payout_name":   name,
		"payout_paypal": paypal,
	})
	if result.Error != nil {
		return nil, translateError(result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}

	return s.GetUserBySubject(ctx, subject)
}

func (s *Store) ListUsers(ctx context.Context, q ListQuery) ([]User, int64, error) {
	return listRecords[User](ctx, s.db, q, userListSpec)
}

func (s *Store) GetUser(ctx context.Context, id int64) (*User, error) {
	return getRecord[User](ctx, s.db, id)
}
