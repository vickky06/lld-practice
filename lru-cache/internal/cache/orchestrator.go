package cache

import (
	"sync"
	"time"
)

type Orchestrator struct {
	CacheMap map[string]*LruCache
	Mu       sync.Mutex
}

var (
	instance *Orchestrator
	once     sync.Once
)

func GetOrchestrator() *Orchestrator {
	once.Do(func() {
		instance = &Orchestrator{
			CacheMap: make(map[string]*LruCache),
		}
	})
	return instance
}

func (orch *Orchestrator) AddCache(name string, ttl time.Duration, capacity int64) *LruCache {
	orch.Mu.Lock()
	defer orch.Mu.Unlock()
	if existing, ok := orch.CacheMap[name]; ok {
		return existing
	}
	lru := NewLruCache(ttl, capacity)
	orch.CacheMap[name] = lru
	return lru
}

func (orch *Orchestrator) GetCache(name string) *LruCache {
	orch.Mu.Lock()
	defer orch.Mu.Unlock()
	return orch.CacheMap[name]
}

func (orch *Orchestrator) RemoveCache(name string) {
	orch.Mu.Lock()
	defer orch.Mu.Unlock()
	delete(orch.CacheMap, name)
}
