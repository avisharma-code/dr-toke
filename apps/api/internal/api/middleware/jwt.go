package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/dr-toke/api/internal/auth"
	"github.com/dr-toke/api/internal/config"
)

const (
	ctxAccountID ctxKey = "account_id"
	ctxHandle    ctxKey = "handle"
)

// JWT verifies the Bearer access token and attaches account id + handle to the
// request context. Returns 401 when missing/invalid/expired.
func JWT(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") {
				unauthorized(w)
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))

			claims, err := auth.ParseAccess(cfg.JWTSecret, token, time.Now())
			if err != nil {
				unauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), ctxAccountID, claims.Sub)
			ctx = context.WithValue(ctx, ctxHandle, claims.Handle)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AccountID returns the authenticated account id, or "" if unauthenticated.
func AccountID(ctx context.Context) string {
	if v, ok := ctx.Value(ctxAccountID).(string); ok {
		return v
	}
	return ""
}

// Handle returns the authenticated handle, or "" if unauthenticated.
func Handle(ctx context.Context) string {
	if v, ok := ctx.Value(ctxHandle).(string); ok {
		return v
	}
	return ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"authentication required"}`))
}
