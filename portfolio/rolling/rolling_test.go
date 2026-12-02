package rolling

import (
	"testing"
	"time"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
)

func TestSplit(t *testing.T) {
	candles := make([]models.OHLCV, 10)
	for i := range candles {
		candles[i] = models.OHLCV{Ticker: "AAPL", Timestamp: time.Now().AddDate(0, 0, i), Open: 1, High: 1, Low: 1, Close: 1}
	}
	windows, err := Split(candles, 5, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(windows) != 4 {
		t.Fatalf("len(windows) = %d, want 4", len(windows))
	}
}

func TestOptimize(t *testing.T) {
	windows := []Window{{Index: 0}, {Index: 1}}
	candidates := []Candidate[int]{{Name: "a", Value: 3}, {Name: "b", Value: 1}}
	best, err := Optimize(windows, candidates, func(_ Window, value int) (float64, error) {
		return float64(value), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if best.Name != "b" || best.Score != 1 {
		t.Fatalf("unexpected best: %+v", best)
	}
}

func TestOptimizeRanksMeanAcrossWindows(t *testing.T) {
	windows := []Window{{Index: 0}, {Index: 1}, {Index: 2}, {Index: 3}}
	candidates := []Candidate[string]{{Name: "spiky", Value: "spiky"}, {Name: "steady", Value: "steady"}}
	scores := map[int]map[string]float64{
		0: {"spiky": 0, "steady": 4}, 1: {"spiky": 10, "steady": 4},
		2: {"spiky": 10, "steady": 4}, 3: {"spiky": 10, "steady": 4},
	}
	best, err := Optimize(windows, candidates, func(w Window, c string) (float64, error) { return scores[w.Index][c], nil })
	if err != nil {
		t.Fatal(err)
	}
	if best.Name != "steady" || best.Score != 4 || best.Window != -1 || best.Dispersion != 0 {
		t.Fatalf("winner was not selected by mean window score: %+v", best)
	}
}
