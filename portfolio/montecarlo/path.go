package montecarlo

import "math/rand"

func GeneratePath(params Params, rng *rand.Rand) []float64 {
	params = params.WithDefaults()
	shocks := make([]float64, params.Days)
	for i := range shocks {
		shocks[i] = rng.NormFloat64()
	}
	return generatePathWithShocks(params, shocks)
}

func generatePathWithShocks(params Params, shocks []float64) []float64 {
	params = params.WithDefaults()
	prices := make([]float64, params.Days+1)
	prices[0] = params.StartPrice
	dt := 1.0 / params.TradingDays
	for i := 1; i <= params.Days; i++ {
		shock := 0.0
		if i-1 < len(shocks) {
			shock = shocks[i-1]
		}
		prices[i] = gbmWithShock(prices[i-1], params.Drift, params.Volatility, dt, shock)
	}
	return prices
}
