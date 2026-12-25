package middleware

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	sloggin "github.com/samber/slog-gin"
)

// RoleOptions decide who is an admin: members of AdminGroup (read from GroupsClaim) and everyone listed in
// Admins, matched case-insensitively against email, preferred_username or subject.
type RoleOptions struct {
	GroupsClaim string
	AdminGroup  string
	Admins      []string
}

// IdentityFromClaims builds the identity of a validated token.
func IdentityFromClaims(claims jwt.MapClaims, opts RoleOptions) *domain.Identity {
	identity := &domain.Identity{
		Subject:  stringClaim(claims, "sub"),
		Email:    stringClaim(claims, "email"),
		Username: stringClaim(claims, "preferred_username"),
		Name:     stringClaim(claims, "name"),
		Groups:   stringListClaim(claims, opts.GroupsClaim),
	}

	if identity.Name == "" {
		identity.Name = firstNonEmpty(identity.Username, identity.Email, identity.Subject)
	}

	identity.IsAdmin = isAdmin(identity, opts)

	return identity
}

func isAdmin(identity *domain.Identity, opts RoleOptions) bool {
	if opts.AdminGroup != "" && slices.Contains(identity.Groups, opts.AdminGroup) {
		return true
	}

	for _, admin := range opts.Admins {
		for _, value := range []string{identity.Email, identity.Username, identity.Subject} {
			if value != "" && strings.EqualFold(strings.TrimSpace(admin), value) {
				return true
			}
		}
	}

	return false
}

// AnonymousAdmin is used when authentication is switched off: every request acts as one admin.
func AnonymousAdmin() gin.HandlerFunc {
	identity := &domain.Identity{Subject: "anonymous", Name: "Anonymous", IsAdmin: true}

	return func(c *gin.Context) {
		setIdentity(c, identity)
		c.Next()
	}
}

// RequireAdmin rejects requests of non-admins with 403. It must run after the auth middleware.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := domain.IdentityFromContext(c.Request.Context())
		if !ok {
			abortWithProblem(c, http.StatusUnauthorized, "Unauthorized", "authentication required")

			return
		}

		if !identity.IsAdmin {
			slog.Info("Admin access denied", "user_id", identity.Subject, "path", c.Request.URL.Path)
			abortWithProblem(c, http.StatusForbidden, "Forbidden", "admin role required")

			return
		}

		c.Next()
	}
}

func setIdentity(c *gin.Context, identity *domain.Identity) {
	c.Set("userID", identity.Subject)
	sloggin.AddCustomAttributes(c, slog.String("user_id", identity.Subject))
	c.Request = c.Request.WithContext(domain.WithIdentity(c.Request.Context(), identity))
}

// abortWithProblem answers with an RFC 7807 problem, like the helpers in package hub.
func abortWithProblem(c *gin.Context, status int, title, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, gin.H{
		"type":     "about:blank",
		"title":    title,
		"status":   status,
		"detail":   detail,
		"instance": c.Request.RequestURI,
	})
}

func stringClaim(claims jwt.MapClaims, name string) string {
	value, _ := claims[name].(string)

	return value
}

// stringListClaim reads a claim that is either a list of strings or a single string.
func stringListClaim(claims jwt.MapClaims, name string) []string {
	if name == "" {
		return nil
	}

	switch value := claims[name].(type) {
	case string:
		return []string{value}
	case []string:
		return value
	case []any:
		result := make([]string, 0, len(value))

		for _, item := range value {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}

		return result
	default:
		return nil
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}
