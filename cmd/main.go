package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/pedrocvaranda/portfolio-tracker/portfolio/backtesting"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/calibration"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/models"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/montecarlo"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/rolling"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/scraper"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/validation"
	"github.com/pedrocvaranda/portfolio-tracker/portfolio/web"
)

func main() {
	mode := flag.String("mode", "demo", "demo, fetch, backtest, or web")
	ticker := flag.String("ticker", "AAPL", "asset ticker")
	price := flag.Float64("price", 100, "starting price for demo simulation")
	days := flag.Int("days", 30, "number of simulated days")
	paths := flag.Int("paths", 500, "number of Monte Carlo paths")
	rangeValue := flag.String("range", "", "Yahoo Finance range (defaults depend on mode)")
	interval := flag.String("interval", "1d", "Yahoo Finance interval")
	addr := flag.String("addr", ":8080", "web server address")
	trainSize := flag.Int("train", 252, "backtest training candles")
	testSize := flag.Int("test", 21, "backtest test candles")
	step := flag.Int("step", 21, "backtest step candles")
	flag.Parse()

	switch *mode {
	case "demo":
		runDemo(*ticker, *price, *days, *paths)
	case "fetch":
		runFetch(*ticker, *rangeValue, *interval)
	case "backtest":
		runBacktest(*ticker, *rangeValue, *interval, *trainSize, *testSize, *step, *paths)
	case "web":
		runWeb(*addr)
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}

func runBacktest(ticker, rangeValue, interval string, trainSize, testSize, step, paths int) {
	if rangeValue == "" {
		rangeValue = "5y"
	}
	if interval == "" {
		interval = "1d"
	}
	if step < testSize {
		log.Fatal("backtest step must be at least the test horizon so coverage windows do not overlap")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := scraper.NewYahoo().Fetch(ctx, scraper.Request{Ticker: ticker, Range: rangeValue, Interval: interval})
	if err != nil {
		log.Fatal(err)
	}
	candles := resp.Candles
	sort.Slice(candles, func(i, j int) bool { return candles[i].Timestamp.Before(candles[j].Timestamp) })
	issues := (validation.Composite{Validators: []validation.Validator{validation.BasicChecks{MaxGap: maxGapForInterval(interval)}, validation.OutlierDetector{}}}).Validate(candles)
	usable := make([]models.OHLCV, 0, len(candles))
	for _, candle := range candles {
		if !candle.Valid() || candle.Price() <= 0 {
			continue
		}
		if len(usable) > 0 && !candle.Timestamp.After(usable[len(usable)-1].Timestamp) {
			continue
		}
		usable = append(usable, candle)
	}
	candles = usable
	windows, err := rolling.Split(candles, trainSize, testSize, step)
	if err != nil {
		log.Fatal(err)
	}
	forecasts := make([]backtesting.Forecast, 0, len(windows))
	actuals := make([]float64, 0, len(windows))
	var previousParams montecarlo.Params
	var previousFeedback calibration.Feedback
	hasPreviousFeedback := false
	for _, w := range windows {
		params, err := (calibration.Historical{}).Calibrate(w.Train)
		if err != nil {
			log.Fatalf("window %d calibration: %v", w.Index, err)
		}
		if hasPreviousFeedback && previousParams.Volatility > 0 {
			updated := (calibration.Adjustment{VolatilityLearningRate: 0.05}).Apply(previousParams, previousFeedback)
			params.Volatility *= updated.Volatility / previousParams.Volatility
		}
		params.StartPrice = w.Train[len(w.Train)-1].Price()
		params.Days = calibration.TradingSessionSteps(w.Train[len(w.Train)-1].Timestamp, w.Test[len(w.Test)-1].Timestamp)
		if params.Days <= 0 {
			log.Fatalf("window %d has no positive test horizon", w.Index)
		}
		params.Paths = paths
		params.Seed = int64(w.Index + 1)
		result, err := montecarlo.NewEngine().RunContext(ctx, params)
		if err != nil {
			log.Fatalf("window %d simulation: %v", w.Index, err)
		}
		terminal := make([]float64, len(result.Paths))
		for i, p := range result.Paths {
			terminal[i] = p.Prices[len(p.Prices)-1]
		}
		forecasts = append(forecasts, backtesting.Forecast{Expected: result.ExpectedEnd, Lower: result.Percentile05, Upper: result.Percentile95, P05: result.Percentile05, P50: result.Percentile50, P95: result.Percentile95, Samples: terminal})
		actual := w.Test[len(w.Test)-1].Price()
		actuals = append(actuals, actual)
		previousParams = params
		previousFeedback = calibration.Feedback{Predicted: result.Percentile50, Actual: actual, HorizonYears: float64(params.Days) / params.TradingDays}
		hasPreviousFeedback = true
	}
	metrics := backtesting.CalculateMetrics(forecasts, actuals)
	fmt.Printf("Walk-forward backtest %s: %d windows (%d train / %d test / step %d), %d paths/window\n", resp.Ticker, len(windows), trainSize, testSize, step, paths)
	fmt.Printf("Validation issues: %d\n", len(issues))
	if len(issues) > 0 {
		fmt.Printf("Issue types: %s\n", summarizeIssues(issues))
	}
	fmt.Printf("CRPS %.4f | pinball q05/q50/q95 %.4f / %.4f / %.4f | coverage %.1f%% | PIT %v\n", metrics.CRPS, metrics.Pinball05, metrics.Pinball50, metrics.Pinball95, 100*metrics.Coverage, metrics.PITHistogram)
	fmt.Printf("Kupiec LR %.3f (p=%.3f) | Christoffersen LR %.3f (p=%.3f)\n", metrics.KupiecLR, metrics.KupiecPValue, metrics.ChristoffersenLR, metrics.ChristoffersenPValue)
}

func summarizeIssues(issues []validation.Issue) string {
	counts := make(map[string]int)
	for _, issue := range issues {
		counts[issue.Code]++
	}
	codes := make([]string, 0, len(counts))
	for code := range counts {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	parts := make([]string, 0, len(codes))
	for _, code := range codes {
		parts = append(parts, fmt.Sprintf("%s=%d", code, counts[code]))
	}
	return strings.Join(parts, ", ")
}

func runDemo(ticker string, price float64, days int, paths int) {
	result, err := montecarlo.NewEngine().Run(montecarlo.Params{Ticker: ticker, StartPrice: price, Drift: 0.08, Volatility: 0.22, Days: days, Paths: paths, Seed: 42})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s Monte Carlo (%d paths, %d days)\n", ticker, paths, days)
	fmt.Printf("Expected end (raw / control variate): %.2f / %.2f\n", result.ExpectedEnd, result.ExpectedEndControlVariate)
	fmt.Printf("P05/P50/P95: %.2f / %.2f / %.2f\n", result.Percentile05, result.Percentile50, result.Percentile95)
}

func runFetch(ticker, rangeValue, interval string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	resp, err := scraper.NewYahoo().Fetch(ctx, scraper.Request{Ticker: ticker, Range: rangeValue, Interval: interval})
	if err != nil {
		log.Fatal(err)
	}
	issues := validation.Composite{Validators: []validation.Validator{validation.BasicChecks{MaxGap: maxGapForInterval(interval)}, validation.OutlierDetector{}}}.Validate(resp.Candles)
	params, err := calibration.Historical{}.Calibrate(resp.Candles)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fetched %d candles for %s from %s\n", len(resp.Candles), resp.Ticker, resp.Provider)
	fmt.Printf("Validation issues: %d\n", len(issues))
	fmt.Printf("Calibrated drift %.4f volatility %.4f start %.2f\n", params.Drift, params.Volatility, params.StartPrice)
}

func maxGapForInterval(interval string) time.Duration {
	switch interval {
	case "1wk":
		return 14 * 24 * time.Hour
	case "1mo", "3mo":
		return 45 * 24 * time.Hour
	case "1d":
		return 7 * 24 * time.Hour
	default:
		return 96 * time.Hour
	}
}

func runWeb(addr string) {
	server := web.MustNewServer()
	fmt.Printf("Portfolio Tracker web UI: http://localhost%s\n", addr)
	httpServer := &http.Server{Addr: addr, Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(httpServer.ListenAndServe())
}
