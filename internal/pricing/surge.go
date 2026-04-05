package pricing

import "fmt"

type SurgePricing struct {
	Base       FlatPricing
	Multiplier float64
}

func (sp *SurgePricing) CalculateFare(distanceKm float64, durationMin float64) float64 {
	baseFare := sp.Base.CalculateFare(distanceKm, durationMin)
	return sp.Multiplier * baseFare
}

func (sp *SurgePricing) Name() string {
	return fmt.Sprintf("%s %.1fx", Surge, sp.Multiplier)
}
