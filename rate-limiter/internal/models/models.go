package models

import "time"

type StrategyType string

const (
	FixedWindow   StrategyType = "fixed_window"
	SlidingWindow StrategyType = "sliding_window"
	TokenBucket   StrategyType = "token_bucket"
)

type ClientConfig struct {
	ClientID    string
	Strategy    StrategyType
	MaxRequests int64
	WindowSize  time.Duration
	RefillRate  int64 // tokens per WindowSize (token bucket only)
}

type RateLimitResult struct {
	Allowed    bool
	Limit      int64
	Remaining  int64
	RetryAfter time.Duration
}
