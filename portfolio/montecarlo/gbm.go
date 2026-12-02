package montecarlo

import (
	"math"
	"math/rand"
)

// GBM advances one price step under Geometric Brownian Motion.
func GBM(price, drift, volatility, dt float64, rng *rand.Rand) float64 {
	if price <= 0 {
		return 0
	}
	shock := rng.NormFloat64()
	return gbmWithShock(price, drift, volatility, dt, shock)
}

func gbmWithShock(price, drift, volatility, dt, shock float64) float64 {
	if price <= 0 {
		return 0
	}
	return price * math.Exp((drift-0.5*volatility*volatility)*dt+volatility*math.Sqrt(dt)*shock)
}

// TerminalQuantile returns the closed-form GBM terminal quantile at a horizon
// measured in years. It is useful when only the terminal distribution is needed.
func TerminalQuantile(startPrice, drift, volatility, horizonYears, probability float64) float64 {
	if startPrice <= 0 || volatility < 0 || horizonYears < 0 || probability <= 0 || probability >= 1 {
		return math.NaN()
	}
	z := math.Sqrt2 * math.Erfinv(2*probability-1)
	return startPrice * math.Exp((drift-0.5*volatility*volatility)*horizonYears+volatility*math.Sqrt(horizonYears)*z)
}
