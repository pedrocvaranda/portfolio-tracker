# Architecture

**The project is organized as small, focused packages under `portfolio/`, each owning one stage of the portfolio tracking workflow.**

---

## Data Flow

```mermaid
flowchart LR
 Web[Web UI] --> MonteCarlo[Monte Carlo]
 CLI[CLI backtest] --> Scraper[Yahoo scraper]
 Scraper --> Rolling[Walk-forward windows]
 Rolling --> Calibration[Train-only calibration]
 Calibration --> MonteCarlo[Monte Carlo]
 MonteCarlo --> Backtesting[Probabilistic scoring]
 Models[Models] --> Scraper
 Models --> Backtesting
```

---

## Packages

| Package | Responsibility |
| --- | --- |
| `models` | Shared domain types: assets, candles, portfolios, simulation results |
| `scraper` | Market data interfaces and Yahoo Finance implementation |
| `validation` | Quality checks before calibration |
| `calibration` | Timestamp-aware historical estimates with prior shrinkage and standardized feedback |
| `montecarlo` | Single-asset and correlated multi-asset GBM simulation, including portfolio tail-risk summaries |
| `rolling` | Walk-forward window splitting and optimization |
| `backtesting` | Quantile scores, CRPS, PIT, and coverage diagnostics |
| `storage` | Optional persistence interface and in-memory implementation; not used by the CLI pipeline |
| `web` | Embedded web interface and JSON API |

---

## Entry Point

The CLI in `cmd/` wires these packages into four flows:

- **`demo`** runs a Monte Carlo simulation directly in the terminal
- **`fetch`** pulls Yahoo Finance data, validates, and calibrates parameters
- **`backtest`** splits fetched candles into rolling windows, calibrates on each training slice, simulates the test horizon, and aggregates probabilistic metrics
- **`web`** starts the embedded HTTP server with the simulation UI

The backtest reports one terminal observation per test window. It requires
non-overlapping test windows before reporting Kupiec and Christoffersen tests;
these tests still need many windows and rely on hit-independence assumptions.
Market regimes can keep outcomes correlated even when test intervals do not overlap.
