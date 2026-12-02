package backtesting

import (
	"math"
	"sort"
)

// Metrics combines point-error diagnostics with proper probabilistic scores.
// Coverage diagnostics use one terminal observation per rolling window.
type Metrics struct {
	RMSE, MAE, Bias, Coverage              float64
	Pinball05, Pinball50, Pinball95, CRPS  float64
	PITHistogram                           [10]int
	KupiecLR, KupiecPValue                 float64
	ChristoffersenLR, ChristoffersenPValue float64
	Observations                           int
}

func CalculateMetrics(forecasts []Forecast, actuals []float64) Metrics {
	if len(forecasts) == 0 || len(forecasts) != len(actuals) {
		return Metrics{}
	}
	m := Metrics{Observations: len(actuals)}
	covered := make([]bool, len(actuals))
	var sq, ab, bias, p05, p50, p95, crps float64
	crpsCount := 0
	for i, f := range forecasts {
		e := f.Expected - actuals[i]
		sq += e * e
		ab += math.Abs(e)
		bias += e
		lo, med, hi := quantiles(f)
		covered[i] = actuals[i] >= lo && actuals[i] <= hi
		if covered[i] {
			m.Coverage++
		}
		p05 += pinball(.05, actuals[i], lo)
		p50 += pinball(.5, actuals[i], med)
		p95 += pinball(.95, actuals[i], hi)
		if len(f.Samples) > 0 {
			crps += ensembleCRPS(f.Samples, actuals[i])
			crpsCount++
			pit := 0
			for _, v := range f.Samples {
				if v <= actuals[i] {
					pit++
				}
			}
			bin := int(10 * float64(pit) / float64(len(f.Samples)))
			if bin > 9 {
				bin = 9
			}
			m.PITHistogram[bin]++
		}
	}
	n := float64(len(actuals))
	m.RMSE = math.Sqrt(sq / n)
	m.MAE = ab / n
	m.Bias = bias / n
	m.Coverage /= n
	m.Pinball05 = p05 / n
	m.Pinball50 = p50 / n
	m.Pinball95 = p95 / n
	if crpsCount > 0 {
		m.CRPS = crps / float64(crpsCount)
	}
	m.KupiecLR, m.KupiecPValue = kupiec(covered, .90)
	independenceLR, _ := christoffersen(covered)
	// Christoffersen conditional coverage combines unconditional coverage and
	// independence; its likelihood-ratio statistic has two degrees of freedom.
	m.ChristoffersenLR = m.KupiecLR + independenceLR
	m.ChristoffersenPValue = math.Exp(-m.ChristoffersenLR / 2)
	return m
}

func quantiles(f Forecast) (float64, float64, float64) {
	lo, med, hi := f.Lower, f.Expected, f.Upper
	if f.P05 != 0 || f.P50 != 0 || f.P95 != 0 {
		lo, med, hi = f.P05, f.P50, f.P95
	}
	return lo, med, hi
}
func pinball(q, y, p float64) float64 {
	d := y - p
	if d >= 0 {
		return q * d
	}
	return (q - 1) * d
}
func ensembleCRPS(samples []float64, y float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	x := append([]float64(nil), samples...)
	sort.Float64s(x)
	a := 0.0
	for _, v := range x {
		a += math.Abs(v - y)
	}
	b := 0.0
	for i, v := range x {
		b += float64(2*i-len(x)+1) * v
	}
	n := float64(len(x))
	return a/n - b/(n*n)
}
func clampProb(p float64) float64 {
	if math.IsNaN(p) || math.IsInf(p, 0) {
		return .5
	}
	if p < 1e-12 {
		return 1e-12
	}
	if p > 1-1e-12 {
		return 1 - 1e-12
	}
	return p
}
func kupiec(covered []bool, nominal float64) (float64, float64) {
	n := float64(len(covered))
	if n == 0 {
		return 0, 1
	}
	hits := 0.0
	for _, v := range covered {
		if v {
			hits++
		}
	}
	p := clampProb(hits / n)
	q := clampProb(nominal)
	lr := -2 * (hits*math.Log(q) + (n-hits)*math.Log(1-q) - hits*math.Log(p) - (n-hits)*math.Log(1-p))
	return lr, math.Erfc(math.Sqrt(lr / 2))
}
func christoffersen(c []bool) (float64, float64) {
	if len(c) < 2 {
		return 0, 1
	}
	var n00, n01, n10, n11 float64
	for i := 1; i < len(c); i++ {
		switch {
		case !c[i-1] && !c[i]:
			n00++
		case !c[i-1] && c[i]:
			n01++
		case c[i-1] && !c[i]:
			n10++
		default:
			n11++
		}
	}
	p01 := clampProb(n01 / (n00 + n01))
	p11 := clampProb(n11 / (n10 + n11))
	p := clampProb((n01 + n11) / (n00 + n01 + n10 + n11))
	ll0 := (n00+n10)*math.Log(1-p) + (n01+n11)*math.Log(p)
	ll1 := n00*math.Log(1-p01) + n01*math.Log(p01) + n10*math.Log(1-p11) + n11*math.Log(p11)
	lr := math.Max(0, -2*(ll0-ll1))
	return lr, math.Erfc(math.Sqrt(lr / 2))
}
