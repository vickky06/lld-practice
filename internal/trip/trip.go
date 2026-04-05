package trip

import (
	"ridesharingapp/internal/pricing"
	"sync"
)

type TripState string

const (
	Requested  TripState = "REQUESTED"
	Accepted   TripState = "ACCEPTED"
	InProgress TripState = "IN_PROGRESS"
	Completed  TripState = "COMPLETED"
	Cancelled  TripState = "CANCELLED"
)

type Trip struct {
	ID              string
	State           TripState
	PricingStrategy pricing.Strategy
	DriverID        string
	mu              sync.Mutex
}

func (t *Trip) Lock()   { t.mu.Lock() }
func (t *Trip) Unlock() { t.mu.Unlock() }
