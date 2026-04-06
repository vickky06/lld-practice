package pricing

const (
	Flat  string = "FLAT"
	Surge string = "SURGE"
)

type Strategy interface {
	CalculateFare(distanceKms, duration float64) float64
	Name() string
}
