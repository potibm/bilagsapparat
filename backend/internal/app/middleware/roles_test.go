package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityFromClaims(t *testing.T) {
	opts := RoleOptions{
		GroupsClaim: "groups",
		AdminGroup:  "bilagsapparat_admin",
		Admins:      []string{" Admin@Example.com "},
	}

	tests := []struct {
		name      string
		claims    jwt.MapClaims
		wantAdmin bool
		wantName  string
	}{
		{
			name:      "member of the admin group",
			claims:    jwt.MapClaims{"sub": "u1", "name": "Ada", "groups": []any{"crew", "bilagsapparat_admin"}},
			wantAdmin: true,
			wantName:  "Ada",
		},
		{
			name:      "listed admin by email, case-insensitive",
			claims:    jwt.MapClaims{"sub": "u2", "email": "admin@example.com"},
			wantAdmin: true,
			wantName:  "admin@example.com",
		},
		{
			name:      "groups claim as a single string",
			claims:    jwt.MapClaims{"sub": "u3", "groups": "bilagsapparat_admin", "preferred_username": "kim"},
			wantAdmin: true,
			wantName:  "kim",
		},
		{
			name:      "regular user",
			claims:    jwt.MapClaims{"sub": "u4", "email": "user@example.com", "groups": []any{"crew", 42}},
			wantAdmin: false,
			wantName:  "user@example.com",
		},
		{
			name:      "no claims besides subject",
			claims:    jwt.MapClaims{"sub": "u5"},
			wantAdmin: false,
			wantName:  "u5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			identity := IdentityFromClaims(tt.claims, opts)

			assert.Equal(t, tt.claims["sub"], identity.Subject)
			assert.Equal(t, tt.wantAdmin, identity.IsAdmin)
			assert.Equal(t, tt.wantName, identity.Name)
		})
	}
}

func TestIdentityFromClaims_ListedBySubject(t *testing.T) {
	identity := IdentityFromClaims(jwt.MapClaims{"sub": "abc-123"}, RoleOptions{Admins: []string{"abc-123"}})

	assert.True(t, identity.IsAdmin)
}

func TestIdentityFromClaims_EmptyAdminGroupMatchesNothing(t *testing.T) {
	identity := IdentityFromClaims(jwt.MapClaims{"sub": "u", "groups": []any{""}}, RoleOptions{GroupsClaim: "groups"})

	assert.False(t, identity.IsAdmin)
}

func newRouter(handlers ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/test", append(handlers, func(c *gin.Context) {
		identity, _ := domain.IdentityFromContext(c.Request.Context())
		userID, _ := c.Request.Context().Value(domain.UserIDKey).(string)
		c.JSON(http.StatusOK, gin.H{"id": identity.Subject, "user_id": userID})
	})...)

	return r
}

func withIdentity(identity *domain.Identity) gin.HandlerFunc {
	return func(c *gin.Context) {
		setIdentity(c, identity)
		c.Next()
	}
}

func serve(r *gin.Engine) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/test", http.NoBody))

	return w
}

func TestRequireAdmin(t *testing.T) {
	t.Run("admin passes", func(t *testing.T) {
		w := serve(newRouter(withIdentity(&domain.Identity{Subject: "a", IsAdmin: true}), RequireAdmin()))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"id":"a","user_id":"a"}`, w.Body.String())
	})

	t.Run("regular user gets 403 problem", func(t *testing.T) {
		w := serve(newRouter(withIdentity(&domain.Identity{Subject: "u"}), RequireAdmin()))

		require.Equal(t, http.StatusForbidden, w.Code)
		assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
		assert.Contains(t, w.Body.String(), `"title":"Forbidden"`)
	})

	t.Run("no identity gets 401", func(t *testing.T) {
		w := serve(newRouter(RequireAdmin()))

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAnonymousAdmin(t *testing.T) {
	w := serve(newRouter(AnonymousAdmin(), RequireAdmin()))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"id":"anonymous","user_id":"anonymous"}`, w.Body.String())
}
