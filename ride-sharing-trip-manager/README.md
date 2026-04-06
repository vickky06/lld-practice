# Ride Sharing App — Low-Level Design in Go

A clean, idiomatic Go implementation demonstrating core design patterns used in ride-sharing platforms like Uber/Ola. Built as an LLD exercise focusing on state management, pricing strategies, event-driven architecture, and service orchestration.

## Design Patterns

| Pattern | Package | Purpose |
|---------|---------|---------|
| **State Machine** | `internal/statemachine` | Manages trip lifecycle with guarded transitions and rollback |
| **Strategy** | `internal/pricing` | Pluggable fare calculation (Flat, Surge) |
| **Observer** | `internal/eventbus` | Pub/sub for trip state change notifications |
| **Factory** | `internal/pricing` | Creates pricing strategies from config |
| **Orchestrator** | `internal/orchestrator` | `TripService` wires everything together |

## Project Structure

```
.
├── main.go                          # Demo entry point
├── go.mod
└── internal/
    ├── trip/                        # Domain model
    │   └── trip.go                  # Trip, TripState, state constants
    ├── pricing/                     # Strategy pattern
    │   ├── strategy.go              # Strategy interface + type constants
    │   ├── factory.go               # Factory for creating strategies
    │   ├── flat.go                  # Flat fare: base + per-km + per-min
    │   └── surge.go                 # Surge fare: flat * multiplier
    ├── statemachine/                # State machine pattern
    │   ├── transition.go            # Transition struct (guard + action)
    │   └── statemachine.go          # StateMachine with Apply() + event publishing
    ├── eventbus/                    # Observer pattern
    │   └── eventbus.go             # TripEventBus, TripObserver, LoggingObserver
    └── orchestrator/                # Service layer
        └── trip_service.go          # TripService — the central orchestrator
```

## Trip State Machine

```
REQUESTED ──→ ACCEPTED ──→ IN_PROGRESS ──→ COMPLETED
    │             │              │
    └─────────────┴──────────────┘
                  ↓
              CANCELLED
```

- **Guards** validate pre-conditions before a transition (e.g., driver must be assigned before accepting)
- **Actions** execute side effects after a transition (e.g., start billing, notify driver)
- **Rollback** reverts state if an action fails

## Pricing Strategies

- **Flat**: `BaseFare + (PerKm * distance) + (PerMin * duration)`
- **Surge**: `FlatFare * Multiplier`

New strategies can be added by implementing the `pricing.Strategy` interface and registering them in the factory.

## How to Run

```bash
go run main.go
```

### Sample Output

```
=== Ride Sharing App — LLD Demo ===
Ride requested: TRIP-001 [pricing: FLAT]
  → ACCEPTED
  → IN_PROGRESS
  → COMPLETED
[EVENT] Trip TRIP-001: REQUESTED → ACCEPTED at 6:27PM
[EVENT] Trip TRIP-001: ACCEPTED → IN_PROGRESS at 6:27PM
[EVENT] Trip TRIP-001: IN_PROGRESS → COMPLETED at 6:27PM

Fare: ₹196.00

--- Surge ride ---
Ride requested: TRIP-002 [pricing: SURGE 1.8x]
[EVENT] Trip TRIP-002: REQUESTED → ACCEPTED at 6:27PM
[EVENT] Trip TRIP-002: ACCEPTED → IN_PROGRESS at 6:27PM
[EVENT] Trip TRIP-002: IN_PROGRESS → COMPLETED at 6:27PM

Surge fare: ₹792.00

Expected error: no transition defined: COMPLETED → REQUESTED
```

## Thread Safety

- `Trip.mu` protects individual trip state during transitions
- `TripEventBus.mu` (RWMutex) protects the observer list
- `TripService.mu` protects the in-memory trip store
- `TripService.idCounter` uses `atomic.Int64` for lock-free ID generation

## Requirements

- Go 1.24+
- No external dependencies (standard library only)
