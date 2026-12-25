package hub

import (
	"embed"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/potibm/bilagsapparat/internal/app/config"
	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleGetMe(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns the identity without groups", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/me", http.NoBody)
		c.Request = c.Request.WithContext(domain.WithIdentity(c.Request.Context(), &domain.Identity{
			Subject: "u1",
			Name:    "Ada",
			Email:   "ada@example.com",
			Groups:  []string{"secret_group"},
			IsAdmin: true,
		}))

		handleGetMe(c)

		require.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"id":"u1","name":"Ada","email":"ada@example.com","is_admin":true}`, w.Body.String())
	})

	t.Run("401 without identity", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/me", http.NoBody)

		handleGetMe(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// Without an auth section, /api/me and /api/admin answer as an anonymous admin.
func TestRouter_WithoutAuth(t *testing.T) {
	srv, err := NewServer(Config{
		StaticFiles: embed.FS{},
		Cfg:         config.Config{App: config.AppConfig{GinMode: gin.TestMode}},
		RegisterAdminRoutes: func(g *gin.RouterGroup) {
			g.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
		},
		RegisterUserRoutes: func(g *gin.RouterGroup) {
			g.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "me-pong") })
		},
	})
	require.NoError(t, err)

	router, err := srv.setupRouter()
	require.NoError(t, err)

	for path, want := range map[string]string{
		"/api/me":         `"is_admin":true`,
		"/api/me/ping":    "me-pong",
		"/api/admin/ping": "pong",
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, http.NoBody))

		assert.Equal(t, http.StatusOK, w.Code, path)
		assert.Contains(t, w.Body.String(), want, path)
	}
}

func TestCors_SameOriginIsNotBlocked(t *testing.T) {
	srv, err := NewServer(Config{
		StaticFiles: embed.FS{},
		Cfg: config.Config{App: config.AppConfig{
			GinMode:          gin.TestMode,
			CorsAllowOrigins: []string{"http://localhost:3600", "https://*.trycloudflare.com"},
		}},
		RegisterAdminRoutes: func(g *gin.RouterGroup) {
			g.POST("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
		},
	})
	require.NoError(t, err)

	router, err := srv.setupRouter()
	require.NoError(t, err)

	post := func(host, origin string, headers map[string]string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/ping", http.NoBody)
		req.Host = host
		req.Header.Set("Origin", origin)

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		return w.Code
	}

	assert.Equal(t, http.StatusOK, post("bilagsapparat.test", "https://bilagsapparat.test", nil), "same origin")
	assert.Equal(t, http.StatusOK, post("127.0.0.1:3601", "https://bilagsapparat.test",
		map[string]string{"X-Forwarded-Host": "bilagsapparat.test"}), "same origin behind a proxy")
	assert.Equal(t, http.StatusOK, post("127.0.0.1:3601", "http://localhost:3600", nil), "listed origin")
	assert.Equal(t, http.StatusOK, post("127.0.0.1:3601", "https://abc-def.trycloudflare.com", nil), "wildcard")
	assert.Equal(t, http.StatusForbidden, post("bilagsapparat.test", "https://evil.example", nil), "foreign origin")
}
