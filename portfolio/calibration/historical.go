package calibration

import (
	"errors"
	"math"
	"sort"
	"time"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/montecarlo"
)

// Historical estimates annualized GBM parameters from timestamped log returns.
// Drift is the arithmetic price drift μ used by GBM; empirical drift is shrunk
// toward PriorDrift because long-run drift is poorly identified from short samples.
type Historical struct {
	TradingDays     float64
	PriorDrift      float64
	DriftPriorYears float64
}

func (h Historical) Calibrate(candles []models.OHLCV) (montecarlo.Params, error) {
	if len(candles) < 2 {
		return montecarlo.Params{}, errors.New("at least two candles are required")
	}
	if math.IsNaN(h.TradingDays) || math.IsInf(h.TradingDays, 0) || math.IsNaN(h.PriorDrift) || math.IsInf(h.PriorDrift, 0) || math.IsNaN(h.DriftPriorYears) || math.IsInf(h.DriftPriorYears, 0) {
		return montecarlo.Params{}, errors.New("calibration settings must be finite")
	}
	if h.TradingDays < 0 || h.DriftPriorYears < 0 {
		return montecarlo.Params{}, errors.New("trading days and drift prior strength cannot be negative")
	}
	tradingDays := h.TradingDays
	if tradingDays == 0 {
		tradingDays = 252
	}
	// Estimate the cadence in trading sessions, then use each observed interval.
	// This preserves weekly spacing and prevents a return across a missing candle
	// from being annualized as a one-session return.
	priceIndex := make([]int, 0, len(candles))
	for i := range candles {
		price := candles[i].Price()
		if price > 0 && !math.IsNaN(price) && !math.IsInf(price, 0) && !candles[i].Timestamp.IsZero() {
			priceIndex = append(priceIndex, i)
		}
	}
	if len(priceIndex) < 2 {
		return montecarlo.Params{}, errors.New("at least two timestamped positive prices are required")
	}
	steps := make([]float64, 0, len(priceIndex)-1)
	for j := 1; j < len(priceIndex); j++ {
		steps = append(steps, tradingSessionSteps(candles[priceIndex[j-1]].Timestamp, candles[priceIndex[j]].Timestamp))
	}
	sorted := append([]float64(nil), steps...)
	sort.Float64s(sorted)
	cadence := sorted[len(sorted)/2]
	if cadence <= 0 {
		return montecarlo.Params{}, errors.New("timestamps must be strictly increasing")
	}
	var totalYears float64
	returns, durations := make([]float64, 0, len(steps)), make([]float64, 0, len(steps))
	for j, step := range steps {
		if step <= 0 {
			return montecarlo.Params{}, errors.New("timestamps must be strictly increasing")
		}
		// A long interruption is a data gap, not one continuous observed return.
		if step > math.Max(3, cadence*1.75) {
			continue
		}
		a, b := candles[priceIndex[j]], candles[priceIndex[j+1]]
		dt := step / tradingDays
		r := math.Log(b.Price()) - math.Log(a.Price())
		if math.IsNaN(r) || math.IsInf(r, 0) {
			return montecarlo.Params{}, errors.New("prices produce a non-finite log return")
		}
		returns, durations = append(returns, r), append(durations, dt)
		totalYears += dt
	}
	if len(returns) == 0 || totalYears <= 0 {
		return montecarlo.Params{}, errors.New("no valid returns available")
	}
	// Normalize each observation to one trading session before estimating its
	// center and scale. Median/MAD prevents a single bad candle dominating σ.
	rates, shocks := make([]float64, len(returns)), make([]float64, len(returns))
	for i, r := range returns {
		steps := durations[i] * tradingDays
		rates[i] = r / steps
		shocks[i] = r / math.Sqrt(steps)
	}
	logDrift := median(rates) * tradingDays
	center := median(shocks)
	deviations := make([]float64, len(shocks))
	for i, value := range shocks {
		deviations[i] = math.Abs(value - center)
	}
	sessionSigma := 1.4826 * median(deviations)
	sigma := sessionSigma * math.Sqrt(tradingDays)
	if math.IsNaN(sigma) || math.IsInf(sigma, 0) {
		return montecarlo.Params{}, errors.New("calibrated volatility is non-finite")
	}
	// Shrink the noisy drift estimate toward an explicit prior (zero by default).
	priorYears := h.DriftPriorYears
	if priorYears <= 0 {
		priorYears = 5
	}
	logDrift = (totalYears*logDrift + priorYears*(h.PriorDrift-0.5*sigma*sigma)) / (totalYears + priorYears)
	if math.IsNaN(logDrift) || math.IsInf(logDrift, 0) {
		return montecarlo.Params{}, errors.New("calibrated drift is non-finite")
	}
	last := candles[priceIndex[len(priceIndex)-1]]
	return montecarlo.Params{
		Ticker:      last.Ticker,
		StartPrice:  last.Price(),
		Drift:       logDrift + 0.5*sigma*sigma,
		Volatility:  sigma,
		TradingDays: tradingDays,
	}, nil
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	x := append([]float64(nil), values...)
	sort.Float64s(x)
	mid := len(x) / 2
	if len(x)%2 == 1 {
		return x[mid]
	}
	return (x[mid-1] + x[mid]) / 2
}

func tradingSessionSteps(a, b time.Time) float64 {
	if !b.After(a) {
		return 0
	}
	// Count weekdays between session dates. This treats weekends as closed time,
	// while retaining larger intervals caused by missing business-day candles.
	start, end := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC), time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	steps := 0.0
	for d := start.AddDate(0, 0, 1); !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			steps++
		}
	}
	if steps == 0 {
		return 1
	}
	return steps
}

// TradingSessionSteps counts weekdays between two observations. It is useful
// when translating observed candle spacing into GBM one-session steps.
func TradingSessionSteps(a, b time.Time) int {
	return int(tradingSessionSteps(a, b))
}
