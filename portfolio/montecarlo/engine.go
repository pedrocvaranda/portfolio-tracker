package montecarlo

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sort"
	"time"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
)

// Engine runs Monte Carlo simulations.
type Engine struct{}

func NewEngine() Engine { return Engine{} }

func (Engine) Run(params Params) (models.SimulationResult, error) {
	return (Engine{}).RunContext(context.Background(), params)
}

const MaxSimulationCells = 2_000_000

func (Engine) RunContext(ctx context.Context, params Params) (models.SimulationResult, error) {
	if params.Days < 0 || params.Paths < 0 {
		return models.SimulationResult{}, errors.New("days and paths cannot be negative")
	}
	params = params.WithDefaults()
	if params.StartPrice <= 0 || math.IsNaN(params.StartPrice) || math.IsInf(params.StartPrice, 0) {
		return models.SimulationResult{}, errors.New("start price must be positive")
	}
	if params.Volatility < 0 {
		return models.SimulationResult{}, errors.New("volatility cannot be negative")
	}
	if math.IsNaN(params.Drift) || math.IsInf(params.Drift, 0) || math.IsNaN(params.Volatility) || math.IsInf(params.Volatility, 0) {
		return models.SimulationResult{}, errors.New("drift and volatility must be finite")
	}
	if params.TradingDays <= 0 || math.IsNaN(params.TradingDays) || math.IsInf(params.TradingDays, 0) {
		return models.SimulationResult{}, errors.New("trading days per year must be finite and positive")
	}
	if params.Days > 10000 || params.Paths > 10000 || params.Days*params.Paths > MaxSimulationCells {
		return models.SimulationResult{}, errors.New("simulation exceeds the 2,000,000 path-step limit")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return models.SimulationResult{}, err
	}
	rng := rand.New(rand.NewSource(params.Seed))
	paths := make([]models.SimulationPath, params.Paths)
	ends := make([]float64, params.Paths)
	for i := 0; i < params.Paths; i += 2 {
		if err := ctx.Err(); err != nil {
			return models.SimulationResult{}, err
		}
		shocks := make([]float64, params.Days)
		for j := range shocks {
			shocks[j] = rng.NormFloat64()
		}
		prices := generatePathWithShocks(params, shocks)
		if err := validPrices(prices); err != nil {
			return models.SimulationResult{}, err
		}
		paths[i] = models.SimulationPath{Prices: prices}
		ends[i] = prices[len(prices)-1]
		if i+1 < params.Paths {
			for j := range shocks {
				shocks[j] = -shocks[j]
			}
			anti := generatePathWithShocks(params, shocks)
			if err := validPrices(anti); err != nil {
				return models.SimulationResult{}, err
			}
			paths[i+1] = models.SimulationPath{Prices: anti}
			ends[i+1] = anti[len(anti)-1]
		}
	}
	sort.Float64s(ends)
	expectedRaw := mean(ends)
	expectedControlled := expectedRaw
	if params.Volatility > 0 {
		meanLogReturn := 0.0
		for _, end := range ends {
			meanLogReturn += (math.Log(end) - math.Log(params.StartPrice)) / float64(params.Paths)
		}
		horizon := float64(params.Days) / params.TradingDays
		expectedLogReturn := (params.Drift - .5*params.Volatility*params.Volatility) * horizon
		controlMean := params.StartPrice * math.Exp(params.Drift*horizon)
		adjusted := expectedRaw - controlMean*(meanLogReturn-expectedLogReturn)
		if !math.IsNaN(adjusted) && !math.IsInf(adjusted, 0) {
			expectedControlled = adjusted
		}
	}
	return models.SimulationResult{
		Ticker:                    params.Ticker,
		StartPrice:                params.StartPrice,
		Paths:                     paths,
		GeneratedAt:               time.Now().UTC(),
		Confidence:                0.90,
		ExpectedEnd:               expectedRaw,
		ExpectedEndControlVariate: expectedControlled,
		Percentile05:              percentile(ends, 0.05),
		Percentile50:              percentile(ends, 0.50),
		Percentile95:              percentile(ends, 0.95),
	}, nil
}

func validPrices(prices []float64) error {
	for _, price := range prices {
		if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
			return errors.New("simulation produced a non-finite or non-positive price")
		}
	}
	return nil
}

func mean(values []float64) float64 {
	var total float64
	for _, value := range values {
		total += value / float64(len(values))
	}
	return total
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	position := p * float64(len(sorted)-1)
	lo := int(math.Floor(position))
	hi := int(math.Ceil(position))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(position-float64(lo))
}
