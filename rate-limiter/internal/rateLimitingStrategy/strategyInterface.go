package ratelimitingstrategy

import "github.com/viveksingh/rate-limiter/internal/models"

type RateLimiter interface {
	Allow(clientID string) models.RateLimitResult
}
