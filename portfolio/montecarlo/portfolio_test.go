package montecarlo

import "testing"

func TestEstimateCorrelationShrinksAndPortfolioRisk(t *testing.T) {
	observations := make([][]float64, 40)
	for i := range observations {
		x := float64(i-20) / 100
		observations[i] = []float64{x, 2*x + float64((i%3)-1)/1000}
	}
	corr, err := EstimateCorrelation(observations)
	if err != nil {
		t.Fatal(err)
	}
	if corr[0][0] != 1 || corr[1][1] != 1 || corr[0][1] != corr[1][0] || corr[0][1] <= 0 || corr[0][1] >= 1 {
		t.Fatalf("unexpected shrunk correlation: %v", corr)
	}
	risk, err := RunPortfolio(PortfolioParams{
		Assets:      []WeightedAsset{{Ticker: "A", Weight: .5, StartPrice: 100}, {Ticker: "B", Weight: .5, StartPrice: 100}},
		Correlation: corr, Days: 10, Paths: 100, Seed: 0, InitialWealth: 100, Goal: 99, RuinThreshold: 101,
	})
	if err != nil {
		t.Fatal(err)
	}
	if risk.Observations != 100 || risk.ExpectedTerminal <= 0 || risk.VaR95 < 0 || risk.ExpectedShortfall95 < risk.VaR95 || risk.MedianMaximumDrawdown < 0 || risk.GoalProbability != 1 || risk.RuinProbability != 1 {
		t.Fatalf("unexpected portfolio risk summary: %+v", risk)
	}
}
