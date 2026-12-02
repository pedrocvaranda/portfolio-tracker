package montecarlo

import (
	"math"
	"testing"
)

func TestEngineRun(t *testing.T) {
	result, err := NewEngine().Run(Params{Ticker: "AAPL", StartPrice: 100, Drift: 0.05, Volatility: 0.2, Days: 10, Paths: 20, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.Count() != 20 {
		t.Fatalf("Count() = %d, want 20", result.Count())
	}
	if result.Percentile05 <= 0 || result.Percentile95 <= 0 {
		t.Fatal("percentiles should be positive")
	}
}

func TestGeneratePathLength(t *testing.T) {
	result, err := NewEngine().Run(Params{StartPrice: 50, Days: 3, Paths: 1, Seed: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Paths[0].Prices) != 4 {
		t.Fatalf("path length = %d, want 4", len(result.Paths[0].Prices))
	}
}

func TestTerminalQuantileMedianMatchesClosedForm(t *testing.T) {
	got := TerminalQuantile(100, .08, .3, 2, .5)
	want := 100 * math.Exp((.08-.5*.3*.3)*2)
	if math.Abs(got-want) > 1e-10 {
		t.Fatalf("median quantile = %.12f, want %.12f", got, want)
	}
}

func TestMonteCarloMeanWithinThreeStandardErrors(t *testing.T) {
	const start, drift, volatility, horizon, paths = 100.0, .05, .2, 1.0 / 252, 10000
	result, err := NewEngine().Run(Params{StartPrice: start, Drift: drift, Volatility: volatility, Days: 1, Paths: paths, Seed: 0})
	if err != nil {
		t.Fatal(err)
	}
	want := start * math.Exp(drift*horizon)
	standardError := want * math.Sqrt(math.Exp(volatility*volatility*horizon)-1) / math.Sqrt(paths)
	if math.Abs(result.ExpectedEnd-want) > 3*standardError {
		t.Fatalf("MC mean %.6f outside 3 SE of closed-form mean %.6f (SE %.6f)", result.ExpectedEnd, want, standardError)
	}
	if math.Abs(result.ExpectedEndControlVariate-want) > 3*standardError {
		t.Fatalf("control-variate mean %.6f outside 3 SE of closed-form mean %.6f (SE %.6f)", result.ExpectedEndControlVariate, want, standardError)
	}
}

func TestSeedZeroIsReproducible(t *testing.T) {
	p := Params{StartPrice: 50, Days: 4, Paths: 4, Seed: 0}
	a, err := NewEngine().Run(p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewEngine().Run(p)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Paths {
		for j := range a.Paths[i].Prices {
			if a.Paths[i].Prices[j] != b.Paths[i].Prices[j] {
				t.Fatalf("seed zero diverged at path %d, step %d", i, j)
			}
		}
	}
}
