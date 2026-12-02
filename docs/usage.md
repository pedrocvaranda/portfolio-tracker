# Usage

**All entry points go through `cmd/`. Choose a mode depending on what you need.**

---

## Run Tests

```bash
go test ./...
```

---

## Monte Carlo Demo

Run a local simulation and print results to the terminal:

```bash
go run ./cmd --mode demo --ticker AAPL --price 100 --days 30 --paths 500
```

---

## Web Interface

Start the embedded server:

```bash
go run ./cmd --mode web --addr :8080
```

Then open:

```text
http://localhost:8080
```

---

## Fetch and Calibrate

Pull Yahoo Finance history and calibrate GBM parameters:

```bash
go run ./cmd --mode fetch --ticker AAPL --range 1mo --interval 1d
```

## Walk-forward Backtest

Use a history long enough for the training, test, and rolling windows:

```bash
go run ./cmd --mode backtest --ticker AAPL --range 10y --interval 1wk --train 156 --test 4 --step 4 --paths 1000
```

The simulation horizon is derived from the actual timestamps, so a weekly test
window is simulated over its elapsed trading sessions. Test windows must not
overlap for coverage diagnostics. The experiment record in the README compares
training lengths and path counts; changing the training length also changes the
historical test periods, so those scores are not directly comparable.

---

## Programmatic Usage

Use the packages directly in your own Go code:

```go
engine := montecarlo.NewEngine()
result, err := engine.Run(montecarlo.Params{
 Ticker: "AAPL",
 StartPrice: 100,
 Drift: 0.08,
 Volatility: 0.22,
 Days: 30,
 Paths: 1000,
})
```

For a correlated portfolio, pass synchronized return rows to
`montecarlo.EstimateCorrelation` and the resulting matrix with weighted assets
to `montecarlo.RunPortfolio`. The result includes terminal VaR/expected
shortfall, maximum drawdown, and optional goal/ruin probabilities.

---

## Notes

- Yahoo Finance requests depend on network availability and the public endpoint behavior.
- Monte Carlo seed `0` is deterministic; choose and record a different seed when a new reproducible run is needed.
- For production usage, wrap the scraper with retries, rate limiting, and persistent caching.
