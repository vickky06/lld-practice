package eventbus

import (
	"fmt"
	"ridesharingapp/internal/models"
	"sync"
	"time"
)

type TripObserver interface {
	OnTripEvent(event models.TripEvent)
}

type TripEventBus struct {
	observers []TripObserver
	mu        sync.RWMutex
}

func (bus *TripEventBus) Subscribe(o TripObserver) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	bus.observers = append(bus.observers, o)
}

func (bus *TripEventBus) Publish(event models.TripEvent) {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	for _, o := range bus.observers {
		go o.OnTripEvent(event)
	}
}

// LoggingObserver prints state transitions to stdout.
type LoggingObserver struct{}

func (l *LoggingObserver) OnTripEvent(e models.TripEvent) {
	fmt.Printf("[EVENT] Trip %s: %s → %s at %s\n", e.TripID, e.From, e.To, e.Time.Format(time.Kitchen))
}
