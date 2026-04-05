package ratelimitingstrategy

import (
	"sync"
	"time"

	"github.com/viveksingh/rate-limiter/internal/models"
)

type FixedWindow struct {
	mu          sync.Mutex
	maxRequests int64
	windowSize  time.Duration
	windowStart time.Time
	counter     int64
}

func NewFixedWindow(cfg models.ClientConfig) *FixedWindow {
	return &FixedWindow{
		maxRequests: cfg.MaxRequests,
		windowSize:  cfg.WindowSize,
		windowStart: time.Now(),
	}
}

func (fw *FixedWindow) Allow(clientID string) models.RateLimitResult {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()

	// Reset window if expired
	if now.Sub(fw.windowStart) >= fw.windowSize {
		fw.windowStart = now
		fw.counter = 0
	}

	if fw.counter < fw.maxRequests {
		fw.counter++
		return models.RateLimitResult{
			Allowed:   true,
			Limit:     fw.maxRequests,
			Remaining: fw.maxRequests - fw.counter,
		}
	}

	return models.RateLimitResult{
		Allowed:    false,
		Limit:      fw.maxRequests,
		Remaining:  0,
		RetryAfter: fw.windowSize - now.Sub(fw.windowStart),
	}
}
