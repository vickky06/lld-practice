package statemachine

import (
	"ridesharingapp/internal/models"
	"ridesharingapp/internal/trip"
)

type Transition struct {
	To     models.TripState
	Guard  func(t *trip.Trip) error
	Action func(t *trip.Trip) error
}
