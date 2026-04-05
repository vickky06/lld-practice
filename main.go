package main

import (
	"fmt"
	"ridesharingapp/internal/eventbus"
	"ridesharingapp/internal/models"
	"ridesharingapp/internal/orchestrator"
	"ridesharingapp/internal/pricing"
	"time"
)

func main() {
	svc := orchestrator.NewTripService(pricing.FactoryConfig{
		BaseFare: 50,
		PerKm:    12,
		PerMin:   2,
	})
	svc.Subscribe(&eventbus.LoggingObserver{})

	fmt.Println("=== Ride Sharing App — LLD Demo ===")

	t, err := svc.RequestRide(orchestrator.RideRequest{
		RiderID:        "RIDER-1",
		PickupLocation: "Koramangala",
		DropLocation:   "Whitefield",
		PricingType:    pricing.Flat,
	})
	if err != nil {
		fmt.Printf("ERROR: %v\n", err)
		return
	}
	fmt.Printf("Ride requested: %s [%s → %s, pricing: %s]\n", t.ID, t.PickupLocation, t.DropLocation, t.PricingStrategy.Name())

	svc.AssignDriver(t.ID, "DRIVER-42")

	for _, next := range []models.TripState{models.Accepted, models.InProgress, models.Completed} {
		if err := svc.Transition(t.ID, next); err != nil {
			fmt.Printf("ERROR: %v\n", err)
		} else {
			fmt.Printf("  → %s\n", next)
		}
	}

	time.Sleep(50 * time.Millisecond)

	fare, _ := svc.CalculateFare(t.ID, 8.5, 22)
	fmt.Printf("\nFare: ₹%.2f\n", fare)

	// Surge ride
	fmt.Println("\n--- Surge ride ---")
	t2, _ := svc.RequestRide(orchestrator.RideRequest{
		RiderID:         "RIDER-2",
		PickupLocation:  "Indiranagar",
		DropLocation:    "Airport",
		PricingType:     pricing.Surge,
		SurgeMultiplier: 1.8,
	})
	fmt.Printf("Ride requested: %s [%s → %s, pricing: %s]\n", t2.ID, t2.PickupLocation, t2.DropLocation, t2.PricingStrategy.Name())

	svc.AssignDriver(t2.ID, "DRIVER-07")
	svc.Transition(t2.ID, models.Accepted)
	svc.Transition(t2.ID, models.InProgress)
	svc.Transition(t2.ID, models.Completed)

	time.Sleep(50 * time.Millisecond)

	surgeFare, _ := svc.CalculateFare(t2.ID, 25, 45)
	fmt.Printf("\nSurge fare: ₹%.2f\n", surgeFare)

	// Invalid transition on terminal state
	fmt.Println()
	if err := svc.Transition(t2.ID, models.Requested); err != nil {
		fmt.Printf("Expected error: %v\n", err)
	}
}
