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

	// Denied — estimate when the weighted count will drop below the limit.
	// weight = prevCounter*(1-fraction) + currCounter
	// We need: prevCounter*(1-f) + currCounter < maxRequests
	// Solving for f: f > 1 - (maxRequests - currCounter) / prevCounter
	// Then retryAfter = f*windowSize - elapsed_in_current_window
	excess := weight + 1 - float64(sw.maxRequests)
	elapsedInWindow := now.Sub(sw.windowStart)

	var retryAfter time.Duration
	if sw.prevCounter > 0 && excess <= float64(sw.prevCounter) {
		// Previous window's weight is still contributing; calculate when enough decays
		neededFraction := (float64(sw.prevCounter) - float64(sw.maxRequests-sw.currCounter)) / float64(sw.prevCounter)
		if neededFraction < 0 {
			neededFraction = 0
		}
		retryAfter = time.Duration(neededFraction*float64(sw.windowSize)) - elapsedInWindow
		if retryAfter < 0 {
			retryAfter = 0
		}
	} else {
		// All excess comes from the current window; must wait for the window to rotate
		retryAfter = sw.windowSize - elapsedInWindow
	}

	return models.RateLimitResult{
		Allowed:    false,
		Limit:      sw.maxRequests,
		Remaining:  0,
		RetryAfter: retryAfter,
	}
}
