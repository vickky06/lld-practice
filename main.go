package main

import (
	"fmt"
	"ridesharingapp/internal/eventbus"
	"ridesharingapp/internal/orchestrator"
	"ridesharingapp/internal/pricing"
	"ridesharingapp/internal/trip"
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
	fmt.Printf("Ride requested: %s [pricing: %s]\n", t.ID, t.PricingStrategy.Name())

	svc.AssignDriver(t.ID, "DRIVER-42")

	for _, next := range []trip.TripState{trip.Accepted, trip.InProgress, trip.Completed} {
		if err := svc.Transition(t.ID, next); err != nil {
			fmt.Printf("ERROR: %v\n", err)
		} else {
			fmt.Printf("  → %s\n", next)
		}
	}

	time.Sleep(50 * time.Millisecond)

	// 4. Calculate fare
	fare, _ := svc.CalculateFare(t.ID, 8.5, 22)
	fmt.Printf("\nFare: ₹%.2f\n", fare)

	// 5. Request another ride with surge pricing
	fmt.Println("\n--- Surge ride ---")
	t2, _ := svc.RequestRide(orchestrator.RideRequest{
		RiderID:         "RIDER-2",
		PickupLocation:  "Indiranagar",
		DropLocation:    "Airport",
		PricingType:     pricing.Surge,
		SurgeMultiplier: 1.8,
	})
	fmt.Printf("Ride requested: %s [pricing: %s]\n", t2.ID, t2.PricingStrategy.Name())

	svc.AssignDriver(t2.ID, "DRIVER-07")
	svc.Transition(t2.ID, trip.Accepted)
	svc.Transition(t2.ID, trip.InProgress)
	svc.Transition(t2.ID, trip.Completed)

	time.Sleep(50 * time.Millisecond)

	surgeFare, _ := svc.CalculateFare(t2.ID, 25, 45)
	fmt.Printf("\nSurge fare: ₹%.2f\n", surgeFare)

	// 6. Demonstrate invalid transition
	fmt.Println()
	if err := svc.Transition(t2.ID, trip.Requested); err != nil {
		fmt.Printf("Expected error: %v\n", err)
	}
}
