package calibration

import (
	"math"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/montecarlo"
)

// Adjustment updates volatility from standardized forecast errors.
type Adjustment struct {
	VolatilityLearningRate float64
}

func (a Adjustment) Apply(params montecarlo.Params, feedback Feedback) montecarlo.Params {
	volRate := a.VolatilityLearningRate
	if volRate == 0 {
		volRate = 0.05
	}
	// Update scale from a standardized log forecast error. This update can move
	// volatility either up or down and does not mix price errors with annual rates.
	if feedback.Predicted <= 0 || feedback.Actual <= 0 || params.Volatility <= 0 || math.IsNaN(params.Volatility) || math.IsInf(params.Volatility, 0) || math.IsNaN(feedback.HorizonYears) || math.IsInf(feedback.HorizonYears, 0) {
		return params
	}
	horizon := feedback.HorizonYears
	if horizon <= 0 {
		td := params.TradingDays
		if td <= 0 {
			td = 252
		}
		horizon = 21 / td
	}
	z := math.Log(feedback.Actual/feedback.Predicted) / (params.Volatility * math.Sqrt(horizon))
	if math.IsNaN(z) || math.IsInf(z, 0) {
		return params
	}
	if math.IsNaN(volRate) || math.IsInf(volRate, 0) {
		return params
	}
	if volRate < 0 {
		volRate = 0
	}
	if volRate > 1 {
		volRate = 1
	}
	varianceScale := 1 + volRate*(z*z-1)
	if math.IsNaN(varianceScale) || math.IsInf(varianceScale, 0) {
		return params
	}
	params.Volatility *= math.Sqrt(math.Max(0, varianceScale))
	return params
}
