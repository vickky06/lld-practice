package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/viveksingh/rate-limiter/internal/middleware"
	"github.com/viveksingh/rate-limiter/internal/models"
	"github.com/viveksingh/rate-limiter/internal/store"
)

func main() {
	// Pre-configured client rate limit strategies — loaded at boot time.
	// Each client gets a strategy chosen via the factory.
	configs := []models.ClientConfig{
		{
			ClientID:    "client-alpha",
			Strategy:    models.TokenBucket,
			MaxRequests: 100,
			WindowSize:  time.Minute,
			RefillRate:  100,
		},
		{
			ClientID:    "client-beta",
			Strategy:    models.FixedWindow,
			MaxRequests: 50,
			WindowSize:  time.Minute,
		},
		{
			ClientID:    "client-gamma",
			Strategy:    models.SlidingWindow,
			MaxRequests: 200,
			WindowSize:  time.Minute,
		},
	}

	// Boot: factory creates a concrete limiter for each client, store holds them
	clientStore, err := store.NewClientStore(configs)
	if err != nil {
		log.Fatalf("failed to initialize client store: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})
	mux.HandleFunc("PUT /admin/clients/{clientID}/strategy", middleware.UpdateStrategy(clientStore))

	// Wrap mux with rate-limit middleware
	handler := middleware.RateLimit(clientStore)(mux)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
