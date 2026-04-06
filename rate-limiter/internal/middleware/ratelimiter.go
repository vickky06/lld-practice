package middleware

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/viveksingh/rate-limiter/internal/store"
)

const ClientIDHeader = "X-API-Key"

func RateLimit(cs *store.ClientStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Exempt health endpoint
			if r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			clientID := r.Header.Get(ClientIDHeader)
			if clientID == "" {
				http.Error(w, "missing API key", http.StatusUnauthorized)
				return
			}

			limiter, ok := cs.GetLimiter(clientID)
			if !ok {
				http.Error(w, "unknown client", http.StatusForbidden)
				return
			}

			result := limiter.Allow(clientID)

			w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(result.Limit, 10))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))

			if !result.Allowed {
				w.Header().Set("Retry-After", fmt.Sprintf("%.0f", result.RetryAfter.Seconds()))
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
