package models

import "time"

type TripState string

const (
	Requested  TripState = "REQUESTED"
	Accepted   TripState = "ACCEPTED"
	InProgress TripState = "IN_PROGRESS"
	Completed  TripState = "COMPLETED"
	Cancelled  TripState = "CANCELLED"
)

type TripEvent struct {
	TripID string
	From   TripState
	To     TripState
	Time   time.Time
}
