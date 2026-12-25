package domain

import "context"

// IdentityKey is the request context key holding the authenticated *Identity.
const IdentityKey ContextKey = "identity"

// Identity is the authenticated user of a request, as resolved from the access token.
type Identity struct {
	Subject  string   `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email,omitempty"`
	Username string   `json:"username,omitempty"`
	Groups   []string `json:"-"`
	IsAdmin  bool     `json:"is_admin"`
}

// WithIdentity stores the identity in the context, together with its subject as UserIDKey for the audit columns.
func WithIdentity(ctx context.Context, identity *Identity) context.Context {
	ctx = context.WithValue(ctx, IdentityKey, identity)

	return context.WithValue(ctx, UserIDKey, identity.Subject)
}

// IdentityFromContext returns the identity stored by the auth middleware, if any.
func IdentityFromContext(ctx context.Context) (*Identity, bool) {
	identity, ok := ctx.Value(IdentityKey).(*Identity)

	return identity, ok && identity != nil
}
