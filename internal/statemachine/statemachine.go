package statemachine

import (
	"fmt"
	"ridesharingapp/internal/eventbus"
	"ridesharingapp/internal/trip"
	"time"
)

type EventPublisher interface {
	Publish(event eventbus.TripEvent)
}

type StateMachine struct {
	transitions map[trip.TripState][]Transition
	publisher   EventPublisher
}

func NewStateMachine(publisher EventPublisher) *StateMachine {
	return &StateMachine{
		publisher: publisher,
		transitions: map[trip.TripState][]Transition{
			trip.Requested: {
				{
					To: trip.Accepted,
					Guard: func(t *trip.Trip) error {
						if t.DriverID == "" {
							return fmt.Errorf("no driver assigned")
						}
						return nil
					},
					Action: func(t *trip.Trip) error {
						// notify driver, start ETA calc
						return nil
					},
				},
				{
					To: trip.Cancelled,
					Guard: func(t *trip.Trip) error {
						// can always cancel from requested
						return nil
					},
					Action: func(t *trip.Trip) error {
						// release driver pool hold
						return nil
					},
				},
			},
			trip.Accepted: {
				{
					To: trip.InProgress,
					Action: func(t *trip.Trip) error {
						// start billing, begin GPS tracking
						return nil
					},
				},
				{
					To: trip.Cancelled,
					Guard: func(t *trip.Trip) error {
						// maybe charge cancellation fee after threshold
						return nil
					},
					Action: func(t *trip.Trip) error {
						// notify rider, free driver
						return nil
					},
				},
			},
			trip.InProgress: {
				{To: trip.Completed, Action: func(t *trip.Trip) error {
					// stop billing, calculate fare, trigger payment
					return nil
				}},
				{To: trip.Cancelled, Action: func(t *trip.Trip) error {
					// emergency cancel — partial fare
					return nil
				}},
			},
			// Completed and Cancelled — terminal, no transitions
		},
	}
}

func (sm *StateMachine) Apply(t *trip.Trip, to trip.TripState) error {
	t.Lock()
	defer t.Unlock()

	transitions := sm.transitions[t.State]
	for _, tr := range transitions {
		if tr.To == to {
			if tr.Guard != nil {
				if err := tr.Guard(t); err != nil {
					return fmt.Errorf("transition %s→%s blocked: %w", t.State, to, err)
				}
			}

			from := t.State
			t.State = to

			if tr.Action != nil {
				if err := tr.Action(t); err != nil {
					t.State = from // rollback on failure
					return fmt.Errorf("action failed, rolled back: %w", err)
				}
			}

			if sm.publisher != nil {
				sm.publisher.Publish(eventbus.TripEvent{
					TripID: t.ID,
					From:   from,
					To:     to,
					Time:   time.Now(),
				})
			}

			return nil
		}
	}
	return fmt.Errorf("no transition defined: %s → %s", t.State, to)
}
