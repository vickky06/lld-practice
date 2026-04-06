package trip

import (
	"ridesharingapp/internal/models"
	"ridesharingapp/internal/pricing"
	"sync"
)

type Trip struct {
	ID              string
	State           models.TripState
	PricingStrategy pricing.Strategy
	DriverID        string
	RiderID         string
	PickupLocation  string
	DropLocation    string
	mu              sync.Mutex
}

func (t *Trip) Lock()   { t.mu.Lock() }
func (t *Trip) Unlock() { t.mu.Unlock() }
