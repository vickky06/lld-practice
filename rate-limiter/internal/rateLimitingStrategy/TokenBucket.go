package ratelimitingstrategy

import (
	"sync"
	"time"

	"github.com/viveksingh/rate-limiter/internal/models"
)

type TokenBucket struct {
	mu         sync.Mutex
	capacity   int64
	tokens     float64
	refillRate float64 // tokens per second
	lastRefill time.Time
}

func NewTokenBucket(cfg models.ClientConfig) *TokenBucket {
	refillPerSec := float64(cfg.RefillRate) / cfg.WindowSize.Seconds()
	return &TokenBucket{
		capacity:   cfg.MaxRequests,
		tokens:     float64(cfg.MaxRequests), // start full
		refillRate: refillPerSec,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) Allow(clientID string) models.RateLimitResult {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()

	// Refill tokens
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}
	tb.lastRefill = now

	if tb.tokens >= 1.0 {
		tb.tokens--
		return models.RateLimitResult{
			Allowed:   true,
			Limit:     tb.capacity,
			Remaining: int64(tb.tokens),
		}
	}

	// Denied — estimate time until one token is available
	retryAfter := time.Duration((1.0 - tb.tokens) / tb.refillRate * float64(time.Second))
	return models.RateLimitResult{
		Allowed:    false,
		Limit:      tb.capacity,
		Remaining:  0,
		RetryAfter: retryAfter,
	}
}
