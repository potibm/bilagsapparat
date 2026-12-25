package api

import (
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// userSyncInterval limits how often a user's row is refreshed from the token.
const userSyncInterval = 5 * time.Minute

// userSync mirrors the authenticated identity into the users table, at most every userSyncInterval per
// user unless name, email or role changed.
type userSync struct {
	store  *store.Store
	logger *slog.Logger
	mu     sync.Mutex
	seen   map[string]syncState
}

type syncState struct {
	at          time.Time
	fingerprint string
}

func newUserSync(db *store.Store, logger *slog.Logger) *userSync {
	return &userSync{store: db, logger: logger, seen: map[string]syncState{}}
}

func (u *userSync) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if identity, ok := domain.IdentityFromContext(c.Request.Context()); ok {
			u.sync(c, identity)
		}

		c.Next()
	}
}

func (u *userSync) sync(c *gin.Context, identity *domain.Identity) {
	now := time.Now()
	fingerprint := identity.Name + "\x00" + identity.Email + "\x00" + boolString(identity.IsAdmin)

	u.mu.Lock()
	state, known := u.seen[identity.Subject]
	u.mu.Unlock()

	if known && state.fingerprint == fingerprint && now.Sub(state.at) < userSyncInterval {
		return
	}

	_, err := u.store.UpsertUser(c.Request.Context(), store.UserIdentity{
		Subject: identity.Subject,
		Name:    identity.Name,
		Email:   identity.Email,
		IsAdmin: identity.IsAdmin,
	}, now)
	if err != nil {
		// Not fatal for the request; the next one retries.
		u.logger.Error("Failed to sync user", "error", err, "user_id", identity.Subject)

		return
	}

	u.mu.Lock()
	u.seen[identity.Subject] = syncState{at: now, fingerprint: fingerprint}
	u.mu.Unlock()
}

func boolString(b bool) string {
	if b {
		return "1"
	}

	return "0"
}

func (h *Handler) listUsers(c *gin.Context) {
	users, total, err := h.store.ListUsers(c.Request.Context(), parseListQuery(c))
	h.respondList(c, users, total, err)
}

func (h *Handler) getUser(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	user, err := h.store.GetUser(c.Request.Context(), id)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, user)
}

// Profile is the caller's own user record with the default payout details.
type Profile struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	IsAdmin      bool   `json:"is_admin"`
	PayoutIBAN   string `json:"payout_iban"`
	PayoutName   string `json:"payout_name"`
	PayoutPaypal string `json:"payout_paypal"`
}

// ProfileRequest sets the payout details: IBAN + account holder, and/or a PayPal address.
type ProfileRequest struct {
	PayoutIBAN   string `json:"payout_iban"   binding:"max=42"`
	PayoutName   string `json:"payout_name"   binding:"max=140"`
	PayoutPaypal string `json:"payout_paypal" binding:"omitempty,email"`
}

func toProfile(user *store.User) Profile {
	return Profile{
		Name:         user.Name,
		Email:        user.Email,
		IsAdmin:      user.IsAdmin,
		PayoutIBAN:   user.PayoutIBAN,
		PayoutName:   user.PayoutName,
		PayoutPaypal: user.PayoutPaypal,
	}
}

func (h *Handler) getProfile(c *gin.Context) {
	identity, ok := domain.IdentityFromContext(c.Request.Context())
	if !ok {
		respondProblem(c, http.StatusUnauthorized, "authentication required")

		return
	}

	user, err := h.store.GetUserBySubject(c.Request.Context(), identity.Subject)
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, toProfile(user))
}

func (h *Handler) updateProfile(c *gin.Context) {
	identity, ok := domain.IdentityFromContext(c.Request.Context())
	if !ok {
		respondProblem(c, http.StatusUnauthorized, "authentication required")

		return
	}

	var request ProfileRequest
	if !bind(c, &request) {
		return
	}

	iban := domain.NormalizeIBAN(request.PayoutIBAN)
	name := strings.TrimSpace(request.PayoutName)

	if iban != "" && !domain.ValidIBAN(iban) {
		respondProblem(c, http.StatusBadRequest, "payout_iban is not a valid IBAN")

		return
	}

	if iban != "" && name == "" {
		respondProblem(c, http.StatusBadRequest, "payout_name (account holder) is required with an IBAN")

		return
	}

	user, err := h.store.UpdatePayout(c.Request.Context(), identity.Subject, iban, name,
		strings.TrimSpace(request.PayoutPaypal))
	if err != nil {
		h.respondStoreError(c, err)

		return
	}

	c.JSON(http.StatusOK, toProfile(user))
}
