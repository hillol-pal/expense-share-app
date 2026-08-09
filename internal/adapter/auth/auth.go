package auth

import (
	"context"
	"net/http"
)

// Principal is the authenticated caller (stub until Keycloak).
type Principal struct {
	UserID string
	Email  string
	// Subject is the OIDC sub when Keycloak is enabled.
	Subject string
}

type ctxKey struct{}

// Middleware is a placeholder identity layer.
// Today: optional X-User-ID header for local dev.
// Later: validate Bearer JWT against Keycloak JWKS.
type Middleware struct {
	Enabled bool
}

func (m Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Dev identity: allow callers to pass X-User-ID when auth is off.
		uid := r.Header.Get("X-User-ID")
		if m.Enabled {
			// TODO(P3): parse Authorization: Bearer <jwt>, validate via JWKS.
			http.Error(w, "auth enabled but Keycloak not configured", http.StatusNotImplemented)
			return
		}
		if uid != "" {
			ctx := context.WithValue(r.Context(), ctxKey{}, Principal{UserID: uid})
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}

// FromContext returns Principal if present.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
