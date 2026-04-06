package ratelimitingstrategy

import (
	"fmt"

	"github.com/viveksingh/rate-limiter/internal/models"
)

func NewRateLimiter(cfg models.ClientConfig) (RateLimiter, error) {
	switch cfg.Strategy {
	case models.FixedWindow:
		return NewFixedWindow(cfg), nil
	case models.SlidingWindow:
		return NewSlidingWindow(cfg), nil
	case models.TokenBucket:
		return NewTokenBucket(cfg), nil
	default:
		return nil, fmt.Errorf("unknown strategy: %s", cfg.Strategy)
	}
}
