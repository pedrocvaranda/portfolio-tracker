# Changelog

## v1.1.0

### Added

- Walk-forward `backtest` CLI with probabilistic scores, PIT counts, coverage tests, and validation issue types.
- Correlated long-only portfolio simulation with shrinkage-estimated correlations, VaR/expected shortfall, drawdown, and goal/ruin probabilities.
- Closed-form GBM terminal quantiles, antithetic paths, and a control-variate mean estimate.

### Fixed

- Corrected the duplicate annualization of historical volatility.
- Made calibration timestamp-aware and robust to isolated extreme returns.
- Ranked rolling candidates by mean score across windows and returned score dispersion.
- Corrected feedback units, weekly gap validation, percentile interpolation, and API simulation limits/cancellation.

### Validation

- `go test ./...` and `go build ./...` pass.
- AAPL 10-year weekly walk-forward experiments used 104, 156, and 208 training candles. The 156-candle setting produced 89.1% coverage across 92 windows; repeating those windows with 5,000 paths produced 88.0% coverage.
- These results are an experiment record, not a universal parameter recommendation. The test periods differ when the training length changes, and 92 windows remain a limited sample.
