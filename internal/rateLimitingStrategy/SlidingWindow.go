package ratelimitingstrategy

import (
	"sync"
	"time"

	"github.com/viveksingh/rate-limiter/internal/models"
)

type SlidingWindow struct {
	mu          sync.Mutex
	maxRequests int64
	windowSize  time.Duration
	prevCounter int64
	currCounter int64
	windowStart time.Time
}

func NewSlidingWindow(cfg models.ClientConfig) *SlidingWindow {
	return &SlidingWindow{
		maxRequests: cfg.MaxRequests,
		windowSize:  cfg.WindowSize,
		windowStart: time.Now(),
	}
}

func (sw *SlidingWindow) Allow(clientID string) models.RateLimitResult {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(sw.windowStart)

	// Advance windows — align windowStart to the latest window boundary
	if elapsed >= 2*sw.windowSize {
		// More than two windows passed — everything is stale
		// Align to the most recent window boundary rather than resetting to now,
		// so the window grid stays consistent.
		windows := int64(elapsed / sw.windowSize)
		sw.prevCounter = 0
		sw.currCounter = 0
		sw.windowStart = sw.windowStart.Add(time.Duration(windows) * sw.windowSize)
	} else if elapsed >= sw.windowSize {
		// One full window passed — rotate
		sw.prevCounter = sw.currCounter
		sw.currCounter = 0
		sw.windowStart = sw.windowStart.Add(sw.windowSize)
	}

	// Fraction of current window elapsed
	fraction := float64(now.Sub(sw.windowStart)) / float64(sw.windowSize)

	// Weighted request count
	weight := float64(sw.prevCounter)*(1.0-fraction) + float64(sw.currCounter)

	if int64(weight)+1 <= sw.maxRequests {
		sw.currCounter++
		remaining := max(sw.maxRequests-int64(weight)-1, 0)
		return models.RateLimitResult{
			Allowed:   true,
			Limit:     sw.maxRequests,
			Remaining: remaining,
		}
	}

	// Denied — estimate retry after as time until enough previous weight slides out
	retryAfter := sw.windowSize - now.Sub(sw.windowStart)
	return models.RateLimitResult{
		Allowed:    false,
		Limit:      sw.maxRequests,
		Remaining:  0,
		RetryAfter: retryAfter,
	}
}
