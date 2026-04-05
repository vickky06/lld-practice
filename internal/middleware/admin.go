package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/viveksingh/rate-limiter/internal/models"
	"github.com/viveksingh/rate-limiter/internal/store"
)

type updateStrategyRequest struct {
	Strategy    models.StrategyType `json:"strategy"`
	MaxRequests int64               `json:"max_requests"`
	WindowSize  string              `json:"window_size"` // e.g. "1m", "30s"
	RefillRate  int64               `json:"refill_rate"`
}

func UpdateStrategy(cs *store.ClientStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientID := r.PathValue("clientID")
		if clientID == "" {
			http.Error(w, "missing client ID", http.StatusBadRequest)
			return
		}

		var req updateStrategyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		windowSize, err := time.ParseDuration(req.WindowSize)
		if err != nil {
			http.Error(w, "invalid window_size: use Go duration format (e.g. \"1m\", \"30s\")", http.StatusBadRequest)
			return
		}

		cfg := models.ClientConfig{
			ClientID:    clientID,
			Strategy:    req.Strategy,
			MaxRequests: req.MaxRequests,
			WindowSize:  windowSize,
			RefillRate:  req.RefillRate,
		}

		if err := cs.UpdateLimiter(cfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":   "updated",
			"client":   clientID,
			"strategy": string(req.Strategy),
		})
	}
}
