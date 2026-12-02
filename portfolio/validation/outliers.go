package validation

import (
	"math"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
)

// OutlierDetector flags unusually large log returns.
type OutlierDetector struct {
	ZScore float64
	Window int
}

func (o OutlierDetector) Validate(candles []models.OHLCV) []Issue {
	if len(candles) < 5 {
		return nil
	}
	threshold := o.ZScore
	if threshold <= 0 {
		threshold = 4
	}
	returns := make([]float64, 0, len(candles)-1)
	indexes := make([]int, 0, len(candles)-1)
	for i := 1; i < len(candles); i++ {
		prev, current := candles[i-1].Price(), candles[i].Price()
		if prev > 0 && current > 0 {
			returns = append(returns, math.Log(current/prev))
			indexes = append(indexes, i)
		}
	}
	var issues []Issue
	window := o.Window
	if window < 3 {
		window = 21
	}
	for i, ret := range returns {
		start := i - window
		if start < 0 {
			start = 0
		}
		prior := append([]float64(nil), returns[start:i]...)
		if len(prior) < 3 {
			continue
		}
		center := median(prior)
		deviations := make([]float64, len(prior))
		for j, v := range prior {
			deviations[j] = math.Abs(v - center)
		}
		scale := 1.4826 * median(deviations)
		if scale < 1e-12 {
			// A flat history still has a useful outlier signal: use a small
			// numerical floor instead of suppressing every subsequent shock.
			scale = 1e-8
		}
		z := math.Abs((ret - center) / scale)
		if z > threshold {
			issues = append(issues, Issue{Code: "outlier", Message: "return exceeds configured z-score threshold", Index: indexes[i]})
		}
	}
	return issues
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	v := append([]float64(nil), values...)
	for i := 1; i < len(v); i++ {
		x, j := v[i], i-1
		for j >= 0 && v[j] > x {
			v[j+1] = v[j]
			j--
		}
		v[j+1] = x
	}
	m := len(v) / 2
	if len(v)%2 == 1 {
		return v[m]
	}
	return (v[m-1] + v[m]) / 2
}
