package pricing

import "fmt"

type FactoryConfig struct {
	BaseFare        float64
	PerKm           float64
	PerMin          float64
	SurgeMultiplier float64
}

func NewStrategy(pricingType string, cfg FactoryConfig) (Strategy, error) {
	base := &FlatPricing{
		BaseFare: cfg.BaseFare,
		PerKm:    cfg.PerKm,
		PerMin:   cfg.PerMin,
	}

	switch pricingType {
	case Flat:
		return base, nil
	case Surge:
		return &SurgePricing{
			Base:       base,
			Multiplier: cfg.SurgeMultiplier,
		}, nil
	default:
		return nil, fmt.Errorf("unknown pricing type: %s", pricingType)
	}
}
