package pricing

type FlatPricing struct {
	BaseFare float64
	PerKm    float64
	PerMin   float64
}

func (f *FlatPricing) CalculateFare(distanceKm, durationMin float64) float64 {
	return f.BaseFare + (f.PerKm * distanceKm) + (f.PerMin * durationMin)
}

func (f *FlatPricing) Name() string {
	return Flat
}
