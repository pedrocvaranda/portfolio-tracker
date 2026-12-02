package calibration

import (
	"math"
	"testing"
	"time"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/montecarlo"
)

func TestHistoricalCalibrate(t *testing.T) {
	now := time.Now()
	candles := []models.OHLCV{
		{Ticker: "AAPL", Timestamp: now, Open: 100, High: 101, Low: 99, Close: 100},
		{Ticker: "AAPL", Timestamp: now.AddDate(0, 0, 1), Open: 102, High: 103, Low: 101, Close: 102},
		{Ticker: "AAPL", Timestamp: now.AddDate(0, 0, 2), Open: 101, High: 102, Low: 100, Close: 101},
	}
	params, err := Historical{}.Calibrate(candles)
	if err != nil {
		t.Fatal(err)
	}
	if params.StartPrice != 101 || params.Ticker != "AAPL" {
		t.Fatalf("unexpected params: %+v", params)
	}
}

func TestAdjustmentApply(t *testing.T) {
	initial := montecarlo.Params{Drift: 0.01, Volatility: 0.20}
	high := Adjustment{}.Apply(initial, Feedback{Predicted: 100, Actual: 110, HorizonYears: 21.0 / 252})
	if high.Drift != initial.Drift || high.Volatility <= initial.Volatility {
		t.Fatalf("unexpected upward volatility update: %+v", high)
	}
	low := Adjustment{}.Apply(initial, Feedback{Predicted: 100, Actual: 100.1, HorizonYears: 21.0 / 252})
	if low.Drift != initial.Drift || low.Volatility >= initial.Volatility {
		t.Fatalf("unexpected downward volatility update: %+v", low)
	}
}

func TestHistoricalUsesObservedSessionSpacing(t *testing.T) {
	friday := time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)
	if got := tradingSessionSteps(friday, friday.AddDate(0, 0, 7)); got != 5 {
		t.Fatalf("weekly candle spacing = %v sessions, want 5", got)
	}
}

func TestHistoricalVolatilityResistsOneBadCandle(t *testing.T) {
	date := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	price := 100.0
	candles := make([]models.OHLCV, 31)
	for i := range candles {
		if i > 0 {
			ret := .001
			if i%2 == 0 {
				ret = -.001
			}
			if i == 16 {
				ret = .70
			}
			price *= math.Exp(ret)
		}
		day := date
		for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			day = day.AddDate(0, 0, 1)
		}
		candles[i] = models.OHLCV{Ticker: "TEST", Timestamp: day, Open: price, High: price, Low: price, Close: price}
		date = day.AddDate(0, 0, 1)
	}
	params, err := Historical{}.Calibrate(candles)
	if err != nil {
		t.Fatal(err)
	}
	if params.Volatility > .20 {
		t.Fatalf("single extreme return inflated robust volatility to %.3f", params.Volatility)
	}
}
