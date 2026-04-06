package orchestrator

import (
	"fmt"
	"ridesharingapp/internal/eventbus"
	"ridesharingapp/internal/models"
	"ridesharingapp/internal/pricing"
	"ridesharingapp/internal/statemachine"
	"ridesharingapp/internal/trip"
	"sync"
	"sync/atomic"
	"time"
)

type RideRequest struct {
	RiderID         string
	PickupLocation  string
	DropLocation    string
	PricingType     string
	SurgeMultiplier float64
}

type TripService struct {
	sm         *statemachine.StateMachine
	bus        *eventbus.TripEventBus
	pricingCfg pricing.FactoryConfig
	trips      map[string]*trip.Trip
	mu         sync.RWMutex
	idCounter  atomic.Int64
}

func NewTripService(pricingCfg pricing.FactoryConfig) *TripService {
	return &TripService{
		sm:         statemachine.NewStateMachine(),
		bus:        &eventbus.TripEventBus{},
		pricingCfg: pricingCfg,
		trips:      make(map[string]*trip.Trip),
	}
}

func (s *TripService) Subscribe(o eventbus.TripObserver) {
	s.bus.Subscribe(o)
}

func (s *TripService) RequestRide(req RideRequest) (*trip.Trip, error) {
	cfg := s.pricingCfg
	cfg.SurgeMultiplier = req.SurgeMultiplier

	strategy, err := pricing.NewStrategy(req.PricingType, cfg)
	if err != nil {
		return nil, fmt.Errorf("pricing setup failed: %w", err)
	}

	id := s.idCounter.Add(1)
	t := &trip.Trip{
		ID:              fmt.Sprintf("TRIP-%03d", id),
		State:           models.Requested,
		PricingStrategy: strategy,
		RiderID:         req.RiderID,
		PickupLocation:  req.PickupLocation,
		DropLocation:    req.DropLocation,
	}

	s.mu.Lock()
	s.trips[t.ID] = t
	s.mu.Unlock()

	return t, nil
}

func (s *TripService) AssignDriver(tripID, driverID string) error {
	t, err := s.getTrip(tripID)
	if err != nil {
		return err
	}
	t.Lock()
	t.DriverID = driverID
	t.Unlock()
	return nil
}

func (s *TripService) Transition(tripID string, to models.TripState) error {
	t, err := s.getTrip(tripID)
	if err != nil {
		return err
	}

	from := t.State
	if err := s.sm.Apply(t, to); err != nil {
		return err
	}

	s.bus.Publish(models.TripEvent{
		TripID: t.ID,
		From:   from,
		To:     to,
		Time:   time.Now(),
	})

	return nil
}

func (s *TripService) CalculateFare(tripID string, distanceKm, durationMin float64) (float64, error) {
	t, err := s.getTrip(tripID)
	if err != nil {
		return 0, err
	}
	return t.PricingStrategy.CalculateFare(distanceKm, durationMin), nil
}

func (s *TripService) GetTrip(tripID string) (*trip.Trip, error) {
	return s.getTrip(tripID)
}

func (s *TripService) getTrip(tripID string) (*trip.Trip, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.trips[tripID]
	if !ok {
		return nil, fmt.Errorf("trip not found: %s", tripID)
	}
	return t, nil
}
