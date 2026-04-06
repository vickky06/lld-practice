package main

import (
	"fmt"
	"time"

	"github.com/viveksingh/lru-cache/internal/cache"
)

func main() {
	orch := cache.GetOrchestrator()
	users := orch.AddCache("users", 5*time.Second, 3)

	// Start background cleanup every 2 seconds
	stop := users.StartCleanup(2 * time.Second)
	defer close(stop)

	users.Put("a", "alice")
	users.Put("b", "bob")
	users.Put("c", "charlie")

	val, err := users.Get("a")
	fmt.Printf("Get a: %v, err: %v\n", val, err)

	val, err = users.Get("z")
	fmt.Printf("Get z: %v, err: %v\n", val, err)

	// Evicts "b" (least recently used — "a" was accessed above)
	users.Put("d", "dave")

	val, err = users.Get("b")
	fmt.Printf("Get b (evicted): %v, err: %v\n", val, err)

	val, err = users.Get("c")
	fmt.Printf("Get c: %v, err: %v\n", val, err)

	// Wait for TTL to expire
	fmt.Println("\nWaiting 6s for TTL expiry...")
	time.Sleep(6 * time.Second)

	val, err = users.Get("a")
	fmt.Printf("Get a (expired): %v, err: %v\n", val, err)

	users.Delete("d")
	val, err = users.Get("d")
	fmt.Printf("Get d (deleted): %v, err: %v\n", val, err)
}
