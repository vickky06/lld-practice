package cache

import (
	"fmt"
	"sync"
	"time"
)

type LruCache struct {
	KeyValue    map[string]*DllNode
	Dll         *DoublyLinkedList
	TTL         time.Duration
	MaxCapacity int64
	Mu          sync.Mutex
}

func (c *LruCache) Get(key string) (Value, error) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if key == "" {
		return nil, fmt.Errorf("empty key")
	}
	if node, ok := c.KeyValue[key]; ok {
		if node.Node.HasExpired() {
			c.Dll.Remove(node)
			delete(c.KeyValue, key)
			return nil, fmt.Errorf("expired key: %s", key)
		}
		c.Dll.MoveToFront(node)
		node.Node.SetTTL(c.TTL)
		return node.Node.Value, nil
	}
	return nil, fmt.Errorf("key not found: %s", key)
}

func (c *LruCache) Put(key string, value any) (bool, error) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if key == "" || value == nil {
		return false, fmt.Errorf("invalid key or value")
	}
	if node, ok := c.KeyValue[key]; ok {
		c.Dll.MoveToFront(node)
		node.Node.SetTTL(c.TTL)
		node.Node.SetValue(value)
		return true, nil
	}
	if c.Dll.GetSize() >= c.MaxCapacity {
		evicted := c.Dll.RemoveLastNode()
		if evicted != nil {
			delete(c.KeyValue, evicted.Key)
		}
	}
	newNode := CreateNode(key, value, c.TTL)
	dlnNode := CreateDllNode(newNode)
	c.Dll.AddFront(dlnNode)
	c.KeyValue[key] = dlnNode
	return true, nil
}

func (c *LruCache) Delete(key string) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if key == "" {
		return
	}
	if node, ok := c.KeyValue[key]; ok {
		c.Dll.Remove(node)
		delete(c.KeyValue, key)
	}
}

// StartCleanup runs a background goroutine that removes expired keys at the given interval.
// Close the returned channel to stop the cleanup goroutine.
func (c *LruCache) StartCleanup(interval time.Duration) chan struct{} {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.removeExpired()
			case <-stop:
				return
			}
		}
	}()
	return stop
}

func (c *LruCache) removeExpired() {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	for key, node := range c.KeyValue {
		if node.Node.HasExpired() {
			c.Dll.Remove(node)
			delete(c.KeyValue, key)
		}
	}
}

func NewLruCache(cacheTtl time.Duration, maxCap int64) *LruCache {
	return &LruCache{
		KeyValue:    make(map[string]*DllNode),
		Dll:         NewDoublyLinkedList(),
		TTL:         cacheTtl,
		MaxCapacity: maxCap,
	}
}
