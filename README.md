# Portfolio Tracker

**Monte Carlo simulation engine for market data collection, price validation, parameter calibration, and forecast backtesting**

---

## What is This?

Portfolio Tracker is a Go application that answers a practical question: **"How reliable are probabilistic price forecasts, and how can they be continuously improved?"**

**Key Features:**

- **Yahoo Finance scraper** — pulls OHLCV history via the public chart endpoint
- **Monte Carlo simulation** — Geometric Brownian Motion with configurable drift and volatility
- **Portfolio risk simulation** — correlated GBM paths with shrinkage-estimated correlation, VaR/ES, drawdown, goal, and ruin probabilities
- **Validation pipeline** — detects missing data, duplicate dates, gaps, and price outliers
- **Historical calibration** — timestamp-aware, MAD-robust volatility estimation and explicit drift shrinkage toward a prior
- **Rolling optimization** — walk-forward evaluation with candidates ranked by mean score across windows
- **Backtesting metrics** — CRPS, pinball loss, PIT histogram, interval coverage, and coverage diagnostics
- **Embedded web UI** — Canvas chart and JSON API, no external server required
- **In-memory storage** — zero-dependency persistence layer

---

## Quick Start

### Requirements

- Go 1.22 or newer

### Installation

```bash
git clone https://github.com/pedrocvaranda/portfolio-tracker.git
cd portfolio-tracker
```

### Run Tests

```bash
go test ./...
```

### Web Interface

```bash
go run ./cmd --mode web --addr :8080
```

Open:

```text
http://localhost:8080
```

### Monte Carlo Demo

```bash
go run ./cmd --mode demo --ticker AAPL --price 100 --days 30 --paths 500
```

### Fetch Market Data

```bash
go run ./cmd --mode fetch --ticker AAPL --range 1mo --interval 1d
```

### Walk-forward Backtest

Each window calibrates on the training slice, simulates the test horizon, and
scores the observed end price against the simulated terminal distribution.
The next window may use the previous window's standardized volatility feedback,
applied only after that test outcome is observed.
Coverage diagnostics use one endpoint per window rather than treating every
autocorrelated daily candle as independent. The CLI requires non-overlapping test
windows (`--step` at least `--test`) before reporting coverage tests.
Kupiec and Christoffersen p-values still rely on asymptotic hit assumptions;
non-overlapping test windows do not guarantee independent outcomes.

```bash
go run ./cmd --mode backtest --ticker AAPL --range 10y --interval 1wk --train 156 --test 4 --step 4 --paths 1000
```

In a repeatable AAPL experiment run on 2026-12-02, the 156-candle training
configuration produced 92 windows and 89.1% coverage (Kupiec p=0.784). With the
same windows and 5,000 paths, coverage was 88.0% (p=0.543), suggesting that
1,000 paths were already close for this run. Training lengths of 104 and 208
candles produced 85.7% and 93.7% coverage, respectively, but they also move
the test windows to different historical periods, so those scores are not a
like-for-like comparison. This is an experiment record, not a universal
recommended calibration.

The calibrator derives volatility from timestamp spacing and shrinks annualized
price drift toward a zero prior over five prior-years by default. This is a
physical-measure modeling choice. Set `PriorDrift` and `DriftPriorYears` on
`calibration.Historical` to use a different prior.

For multi-asset analysis, `montecarlo.EstimateCorrelation` estimates a
Ledoit-Wolf-shrunk correlation matrix from synchronized return rows, and
`montecarlo.RunPortfolio` simulates a long-only allocation with antithetic
paths. It reports terminal VaR/expected shortfall and path maximum drawdown,
plus probabilities of ever reaching a goal or crossing a ruin threshold when
those levels are supplied.

Single-asset simulations return both the raw Monte Carlo mean and a control
variate estimate based on the terminal log return, whose expectation is known
under GBM. They also use antithetic paths. Terminal quantiles can be calculated
directly with `montecarlo.TerminalQuantile` when path-dependent outputs are not needed.

---

## Build

```bash
go build -o portfolio-tracker ./cmd
```

On Windows:

```powershell
go build -o portfolio-tracker.exe ./cmd
.\portfolio-tracker.exe --mode web --addr :8080
```

---

## Model

### Simulation Engine

The core engine runs Geometric Brownian Motion paths from a given start price:

```json
{
 "ticker": "AAPL",
 "startPrice": 100,
 "drift": 0.08,
 "volatility": 0.22,
 "days": 90,
 "paths": 1000,
 "seed": 42
}
```

### Backtesting Metrics

| Metric | Description |
| --- | --- |
| CRPS | Proper score for the full terminal predictive distribution |
| Pinball loss | Proper quantile scores at 5%, 50%, and 95% |
| PIT histogram | Empirical calibration of forecast distributions |
| Coverage | 90% interval coverage across rolling-window endpoints |
| Kupiec / Christoffersen | Unconditional and conditional coverage diagnostics |
| RMSE / MAE / Bias | Point forecast diagnostics, not full-distribution scores |

### Rolling Optimization

Walk-forward validation splits historical data into repeated train/test windows. Each window calibrates on training data only, simulates its test horizon, and reports aggregate out-of-sample probabilistic scores. Rolling candidates are ranked by mean score across windows, with cross-window dispersion available in the result.

---

## Project Structure

```text
portfolio-tracker/
 cmd/ CLI and web server entry point
 docs/ Architecture and usage notes
 portfolio/ Core packages and embedded web interface
```

---

## API

The web server exposes:

- `GET /` — web interface
- `POST /api/simulate` — bounded Monte Carlo endpoint (2,000,000 path-step and 1 MiB request limits)

Example payload:

```json
{
 "ticker": "AAPL",
 "startPrice": 100,
 "drift": 0.08,
 "volatility": 0.22,
 "days": 90,
 "paths": 1000,
 "seed": 42
}
```

---

## Documentation

- [Architecture](docs/architecture.md)
- [Rolling Optimization](docs/rolling_optimization.md)
- [Usage](docs/usage.md)
- [Changelog](CHANGELOG.md)

---

## About the Author

**Pedro Coutinho Varanda**

- **#1 Brazil** — National Astronomy Olympiad (OBA 2025, Perfect Score)
- **#2 Brazil** — OBA 2023
- **#3 Brazil** — OBA 2024
- **3x Selected** — International Olympiad on Astronomy and Astrophysics (IOAA)
- **4x Gold** — Canguru Mathematics Competition (2022–2025)

ML/AI enthusiast | Rio de Janeiro, Brazil

[GitHub](https://github.com/pedrocvaranda) • [ORCID](https://orcid.org/0009-0004-5199-1745) • [Email](mailto:pedrocvaranda@gmail.com)

---

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup and guidelines.

---

## Related Projects

- [Cash Allocation Model](https://github.com/pedrocvaranda/modelo_alocacao_caixa) — ML-based capital allocation optimizer with Monte Carlo simulation
- [Varandian Optics Simulator](https://github.com/pedrocvaranda/varandian-optics-simulator) — Light propagation simulator in curved spaces

---

## License

MIT. See [LICENSE](LICENSE).

---

[![DOI](https://img.shields.io/badge/DOI-10.5281%2Fzenodo.24760617-blue?style=flat&logo=doi)](https://doi.org/10.5281/zenodo.24760617)
[![Go](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org) [![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE) [![Status](https://img.shields.io/badge/status-active-success.svg)]()
