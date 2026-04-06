# LRU Cache

A thread-safe LRU (Least Recently Used) cache implementation in Go with TTL (Time-To-Live) support.

## Features

- **LRU Eviction** — Automatically evicts the least recently used entry when capacity is reached
- **TTL Support** — Keys expire after a configurable duration; expired keys are cleaned up on access
- **Thread-Safe** — All operations are protected by a mutex, safe for concurrent goroutine access
- **Background Cleanup** — Optional background goroutine to periodically sweep expired keys
- **Multiple Named Caches** — Orchestrator manages multiple independent cache instances via a singleton

## Project Structure

```
├── main.go                       # Demo usage
└── internal/
    └── cache/
        ├── node.go               # Cache entry with key, value, and TTL expiry
        ├── dll.go                # Doubly linked list for LRU ordering
        ├── lru_cache.go          # Core LRU cache (Get, Put, Delete, cleanup)
        └── orchestrator.go       # Singleton manager for named cache instances
```

## Usage

```go
package main

import (
    "fmt"
    "time"

    "github.com/viveksingh/lru-cache/internal/cache"
)

func main() {
    orch := cache.GetOrchestrator()
    c := orch.AddCache("users", 10*time.Second, 100)

    // Start background cleanup of expired keys
    stop := c.StartCleanup(5 * time.Second)
    defer close(stop)

    c.Put("key1", "value1")

    val, err := c.Get("key1")
    fmt.Println(val, err) // value1 <nil>

    c.Delete("key1")
}
```

## API

| Method | Description |
|--------|-------------|
| `Get(key string) (Value, error)` | Returns the value for a key, refreshes TTL, moves to front |
| `Put(key string, value any) (bool, error)` | Adds or updates a key-value pair, evicts LRU if at capacity |
| `Delete(key string)` | Removes a key from the cache |
| `StartCleanup(interval time.Duration) chan struct{}` | Starts a background goroutine to remove expired keys; close the returned channel to stop |

## Running

```bash
go run .
```
