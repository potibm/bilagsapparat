package middleware

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	defaultTimeout              = 10 * time.Second
	defaultJWKSRefreshInterval  = 1 * time.Hour
	defaultJWKSRefreshRateLimit = 5 * time.Minute
)

// OIDCDiscovery represents the necessary fields from the /.well-known/openid-configuration.
type OIDCDiscovery struct {
	JwksURI string `json:"jwks_uri"`
	Issuer  string `json:"issuer"`
}

// AuthOptions configure AuthMiddleware.
type AuthOptions struct {
	IssuerURL     string
	SkipTLSVerify bool
	Roles         RoleOptions
}

// AuthMiddleware creates a gin handler to verify JWT access tokens. It stores the resolved *domain.Identity
// (including the admin role) and the subject as domain.UserIDKey in the request context.
func AuthMiddleware(ctx context.Context, opts AuthOptions) (gin.HandlerFunc, error) {
	client, err := buildHTTPClient(opts.SkipTLSVerify)
	if err != nil {
		return nil, err
	}

	jwks, expectedIssuer, err := initJWKS(ctx, client, opts.IssuerURL)
	if err != nil {
		return nil, err
	}

	return func(c *gin.Context) {
		reqLogger := slog.With(
			"ip", c.ClientIP(),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
		)

		tokenString, err := extractBearerToken(c.GetHeader("Authorization"))
		if err != nil {
			reqLogger.Warn("Invalid authorization header", "error", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})

			return
		}

		claims, err := validateToken(tokenString, jwks, expectedIssuer)
		if err != nil {
			reqLogger.Warn("Token verification failed", "error", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})

			return
		}

		setIdentity(c, IdentityFromClaims(claims, opts.Roles))

		c.Next()
	}, nil
}

// buildHTTPClient configures an HTTP client with an optional TLS verification skip.
func buildHTTPClient(skipTLSVerify bool) (*http.Client, error) {
	baseTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok || baseTransport == nil {
		return nil, errors.New("default HTTP transport is not *http.Transport")
	}

	transport := baseTransport.Clone()
	if skipTLSVerify {
		// #nosec G402 -- for local dev environments
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // NOSONAR
	}

	return &http.Client{
		Transport: transport,
		Timeout:   defaultTimeout,
	}, nil
}

// initJWKS fetches the OIDC discovery document and initializes the JWKS keyfunc.
func initJWKS(ctx context.Context, client *http.Client, issuerURL string) (*keyfunc.JWKS, string, error) {
	discoveryURL := strings.TrimRight(issuerURL, "/") + "/.well-known/openid-configuration"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, http.NoBody)
	if err != nil {
		return nil, "", fmt.Errorf("error creating discovery request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("error fetching OIDC discovery document: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("OIDC discovery returned status: %s", resp.Status)
	}

	var discovery OIDCDiscovery
	if err := json.NewDecoder(resp.Body).Decode(&discovery); err != nil {
		return nil, "", fmt.Errorf("error decoding OIDC discovery document: %w", err)
	}

	// Initialize keyfunc which will automatically fetch and cache the JWKS
	options := keyfunc.Options{
		Client: client,
		Ctx:    ctx,
		RefreshErrorHandler: func(err error) {
			slog.Error("Error refreshing JWKS", "error", err)
		},
		RefreshInterval:   defaultJWKSRefreshInterval,
		RefreshUnknownKID: true,
		RefreshRateLimit:  defaultJWKSRefreshRateLimit,
	}

	jwks, err := keyfunc.Get(discovery.JwksURI, options)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get JWKS: %w", err)
	}

	return jwks, discovery.Issuer, nil
}

// extractBearerToken parses the Authorization header and returns the token string.
func extractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("missing Authorization header")
	}

	parts := strings.Fields(authHeader)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", errors.New("invalid token format")
	}

	return parts[1], nil
}

// validateToken validates the JWT signature, checks issuer and subject, and returns the claims.
func validateToken(tokenString string, jwks *keyfunc.JWKS, expectedIssuer string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, jwks.Keyfunc)
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims structure")
	}

	iss, ok := claims["iss"].(string)
	if !ok || iss != expectedIssuer {
		return nil, errors.New("invalid issuer")
	}

	if sub, ok := claims["sub"].(string); !ok || sub == "" {
		return nil, errors.New("missing subject in token")
	}

	return claims, nil
}
