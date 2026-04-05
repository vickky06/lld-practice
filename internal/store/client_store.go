package store

import (
	"fmt"
	"sync"

	"github.com/viveksingh/rate-limiter/internal/models"
	rls "github.com/viveksingh/rate-limiter/internal/rateLimitingStrategy"
)

type ClientStore struct {
	mu       sync.RWMutex
	limiters map[string]rls.RateLimiter
}

func NewClientStore(configs []models.ClientConfig) (*ClientStore, error) {
	cs := &ClientStore{
		limiters: make(map[string]rls.RateLimiter, len(configs)),
	}
	for _, cfg := range configs {
		rl, err := rls.NewRateLimiter(cfg)
		if err != nil {
			return nil, fmt.Errorf("client %s: %w", cfg.ClientID, err)
		}
		cs.limiters[cfg.ClientID] = rl
	}
	return cs, nil
}

func (cs *ClientStore) GetLimiter(clientID string) (rls.RateLimiter, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	rl, ok := cs.limiters[clientID]
	return rl, ok
}

func (cs *ClientStore) UpdateLimiter(cfg models.ClientConfig) error {
	rl, err := rls.NewRateLimiter(cfg)
	if err != nil {
		return fmt.Errorf("client %s: %w", cfg.ClientID, err)
	}

	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.limiters[cfg.ClientID] = rl
	return nil
}
