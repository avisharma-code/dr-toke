package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"
)

// Public rate limit: 120 requests per minute per IP.
func RateLimit() func(http.Handler) http.Handler {
	return httprate.LimitByIP(120, time.Minute)
}

// Stricter limit for write endpoints (survey submit, checkout initiate).
func RateLimitStrict() func(http.Handler) http.Handler {
	return httprate.LimitByIP(10, time.Minute)
}
