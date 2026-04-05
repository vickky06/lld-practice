package statemachine

import (
	"ridesharingapp/internal/trip"
)

type Transition struct {
	To     trip.TripState
	Guard  func(t *trip.Trip) error
	Action func(t *trip.Trip) error
}
