package montecarlo

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sort"
)

// WeightedAsset describes one long-only asset allocation in the portfolio.
type WeightedAsset struct {
	Ticker     string
	Weight     float64
	StartPrice float64
	Drift      float64
	Volatility float64
}

// PortfolioParams configures a correlated multi-asset GBM simulation. Weights
// are fractions of initial wealth and must sum to one.
type PortfolioParams struct {
	Assets        []WeightedAsset
	Correlation   [][]float64
	Days, Paths   int
	TradingDays   float64
	Seed          int64
	InitialWealth float64
	Goal          float64
	RuinThreshold float64
}

// PortfolioRisk summarizes terminal risk and path-dependent outcomes.
type PortfolioRisk struct {
	ExpectedTerminal, MedianTerminal           float64
	VaR95, ExpectedShortfall95                 float64
	MeanMaximumDrawdown, MedianMaximumDrawdown float64
	GoalProbability, RuinProbability           float64
	Observations                               int
}

// RunPortfolio simulates correlated asset prices without retaining every path.
// Antithetic pairs reduce Monte Carlo variance while keeping Seed=0 reproducible.
func RunPortfolio(p PortfolioParams) (PortfolioRisk, error) {
	return RunPortfolioContext(context.Background(), p)
}

// RunPortfolioContext allows long simulations to stop when their caller cancels.
func RunPortfolioContext(ctx context.Context, p PortfolioParams) (PortfolioRisk, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if len(p.Assets) == 0 {
		return PortfolioRisk{}, errors.New("at least one asset is required")
	}
	if len(p.Assets) > 500 {
		return PortfolioRisk{}, errors.New("portfolio simulation is limited to 500 assets")
	}
	if p.Days <= 0 || p.Paths <= 0 {
		return PortfolioRisk{}, errors.New("days and paths must be positive")
	}
	if p.Days > 10000 || p.Paths > 10000 || p.Days*p.Paths > MaxSimulationCells {
		return PortfolioRisk{}, errors.New("simulation exceeds the 2,000,000 path-step limit")
	}
	if p.TradingDays == 0 {
		p.TradingDays = 252
	}
	if p.TradingDays < 0 || !finite(p.TradingDays) {
		return PortfolioRisk{}, errors.New("trading days per year must be finite and positive")
	}
	if p.InitialWealth == 0 {
		p.InitialWealth = 1
	}
	if p.InitialWealth < 0 || math.IsNaN(p.InitialWealth) || math.IsInf(p.InitialWealth, 0) {
		return PortfolioRisk{}, errors.New("initial wealth must be finite and positive")
	}
	if !finite(p.Goal) || !finite(p.RuinThreshold) || p.Goal < 0 || p.RuinThreshold < 0 {
		return PortfolioRisk{}, errors.New("goal and ruin threshold must be finite and non-negative")
	}
	weightTotal := 0.0
	for _, a := range p.Assets {
		if a.StartPrice <= 0 || a.Weight < 0 || a.Volatility < 0 || !finite(a.StartPrice) || !finite(a.Weight) || !finite(a.Drift) || !finite(a.Volatility) {
			return PortfolioRisk{}, errors.New("asset prices and parameters must be finite; prices positive, weights and volatility non-negative")
		}
		weightTotal += a.Weight
	}
	if math.Abs(weightTotal-1) > 1e-8 {
		return PortfolioRisk{}, errors.New("asset weights must sum to one")
	}
	n := len(p.Assets)
	corr := p.Correlation
	if len(corr) == 0 {
		corr = identity(n)
	}
	lower, err := cholesky(corr, n)
	if err != nil {
		return PortfolioRisk{}, err
	}
	for i := 0; i < n; i++ {
		if math.Abs(corr[i][i]-1) > 1e-8 {
			return PortfolioRisk{}, errors.New("correlation diagonal must be one")
		}
		for j := 0; j < n; j++ {
			if !finite(corr[i][j]) || math.Abs(corr[i][j]-corr[j][i]) > 1e-8 {
				return PortfolioRisk{}, errors.New("correlation matrix must be finite and symmetric")
			}
		}
	}
	rng := rand.New(rand.NewSource(p.Seed))
	wealths := make([]float64, p.Paths)
	drawdowns := make([]float64, p.Paths)
	terminalPrices := make([]float64, n)
	z := make([]float64, n)
	correlated := make([]float64, n)
	dt := 1 / p.TradingDays
	goals, ruins := 0, 0
	for path := 0; path < p.Paths; path++ {
		if err := ctx.Err(); err != nil {
			return PortfolioRisk{}, err
		}
		anti := path%2 == 1
		wealth := p.InitialWealth
		peak := wealth
		maxDD := 0.0
		reachedGoal := p.Goal > 0 && wealth >= p.Goal
		ruined := p.RuinThreshold > 0 && wealth <= p.RuinThreshold
		for i, a := range p.Assets {
			terminalPrices[i] = a.StartPrice
		}
		for day := 0; day < p.Days; day++ {
			if day%256 == 0 {
				if err := ctx.Err(); err != nil {
					return PortfolioRisk{}, err
				}
			}
			for i := range z {
				if !anti {
					z[i] = rng.NormFloat64()
				} else {
					z[i] = -z[i]
				}
			}
			for i := range correlated {
				correlated[i] = 0
				for j := 0; j <= i; j++ {
					correlated[i] += lower[i][j] * z[j]
				}
			}
			for i, a := range p.Assets {
				terminalPrices[i] *= math.Exp((a.Drift-.5*a.Volatility*a.Volatility)*dt + a.Volatility*math.Sqrt(dt)*correlated[i])
				if terminalPrices[i] <= 0 || !finite(terminalPrices[i]) {
					return PortfolioRisk{}, errors.New("portfolio simulation produced a non-finite or non-positive asset price")
				}
			}
			fraction := 0.0
			for i, a := range p.Assets {
				fraction += a.Weight * terminalPrices[i] / a.StartPrice
			}
			wealth = p.InitialWealth * fraction
			if wealth < 0 || !finite(wealth) {
				return PortfolioRisk{}, errors.New("portfolio simulation produced non-finite wealth")
			}
			if wealth > peak {
				peak = wealth
			}
			if p.Goal > 0 && wealth >= p.Goal {
				reachedGoal = true
			}
			if p.RuinThreshold > 0 && wealth <= p.RuinThreshold {
				ruined = true
			}
			if peak > 0 {
				dd := 1 - wealth/peak
				if dd > maxDD {
					maxDD = dd
				}
			}
		}
		wealths[path] = wealth
		drawdowns[path] = maxDD
		if reachedGoal {
			goals++
		}
		if ruined {
			ruins++
		}
	}
	sort.Float64s(wealths)
	sort.Float64s(drawdowns)
	meanWealth := 0.0
	meanDD := 0.0
	for i, w := range wealths {
		meanWealth += w / float64(p.Paths)
		meanDD += drawdowns[i] / float64(p.Paths)
	}
	losses := make([]float64, len(wealths))
	for i, w := range wealths {
		losses[i] = p.InitialWealth - w
	}
	sort.Float64s(losses)
	tail := int(math.Ceil(.05 * float64(len(losses))))
	if tail < 1 {
		tail = 1
	}
	es := 0.0
	for i := len(losses) - tail; i < len(losses); i++ {
		es += losses[i] / float64(tail)
	}
	risk := PortfolioRisk{ExpectedTerminal: meanWealth, MedianTerminal: percentile(wealths, .5), VaR95: percentile(losses, .95), ExpectedShortfall95: es, MeanMaximumDrawdown: meanDD, MedianMaximumDrawdown: percentile(drawdowns, .5), Observations: p.Paths}
	if p.Goal > 0 {
		risk.GoalProbability = float64(goals) / float64(p.Paths)
	}
	if p.RuinThreshold > 0 {
		risk.RuinProbability = float64(ruins) / float64(p.Paths)
	}
	return risk, nil
}

// EstimateCorrelation estimates a correlation matrix and shrinks noisy
// off-diagonal sample correlations toward zero using a Ledoit-Wolf intensity.
// Each row is one synchronized observation and each column is an asset return.
func EstimateCorrelation(observations [][]float64) ([][]float64, error) {
	n := len(observations)
	if n < 2 {
		return nil, errors.New("at least two synchronized observations are required")
	}
	m := len(observations[0])
	if m == 0 {
		return nil, errors.New("observations must contain assets")
	}
	if m > 500 {
		return nil, errors.New("correlation estimation is limited to 500 assets")
	}
	means := make([]float64, m)
	for _, row := range observations {
		if len(row) != m {
			return nil, errors.New("observation rows must have equal lengths")
		}
		for j, x := range row {
			if !finite(x) {
				return nil, errors.New("returns must be finite")
			}
			means[j] += x / float64(n)
		}
	}
	cov := make([][]float64, m)
	for i := range cov {
		cov[i] = make([]float64, m)
	}
	for _, row := range observations {
		for i := 0; i < m; i++ {
			xi := row[i] - means[i]
			for j := 0; j < m; j++ {
				cov[i][j] += xi * (row[j] - means[j]) / float64(n)
			}
		}
	}
	denom, numer := 0.0, 0.0
	for i := 0; i < m; i++ {
		if cov[i][i] <= 0 {
			return nil, errors.New("each asset must have positive return variance")
		}
		for j := 0; j < m; j++ {
			if i == j {
				continue
			}
			denom += cov[i][j] * cov[i][j]
			phi := 0.0
			for _, row := range observations {
				v := (row[i]-means[i])*(row[j]-means[j]) - cov[i][j]
				phi += v * v / float64(n)
			}
			numer += phi / float64(n)
		}
	}
	shrink := 1.0
	if denom > 0 {
		shrink = math.Min(1, math.Max(0, numer/denom))
	}
	corr := make([][]float64, m)
	for i := range corr {
		corr[i] = make([]float64, m)
		corr[i][i] = 1
		for j := 0; j < i; j++ {
			v := (1 - shrink) * cov[i][j] / math.Sqrt(cov[i][i]*cov[j][j])
			corr[i][j] = v
			corr[j][i] = v
		}
	}
	return corr, nil
}

func cholesky(a [][]float64, n int) ([][]float64, error) {
	if len(a) != n {
		return nil, errors.New("correlation matrix dimensions must match the asset count")
	}
	l := make([][]float64, n)
	for i := 0; i < n; i++ {
		if len(a[i]) != n {
			return nil, errors.New("correlation matrix must be square")
		}
		l[i] = make([]float64, n)
		for j := 0; j <= i; j++ {
			sum := a[i][j]
			for k := 0; k < j; k++ {
				sum -= l[i][k] * l[j][k]
			}
			if i == j {
				if sum < -1e-10 {
					return nil, errors.New("correlation matrix must be positive semidefinite")
				}
				l[i][j] = math.Sqrt(math.Max(0, sum))
			} else if l[j][j] > 1e-14 {
				l[i][j] = sum / l[j][j]
			} else if math.Abs(sum) > 1e-10 {
				return nil, errors.New("correlation matrix must be positive semidefinite")
			}
		}
	}
	return l, nil
}
func identity(n int) [][]float64 {
	m := make([][]float64, n)
	for i := range m {
		m[i] = make([]float64, n)
		m[i][i] = 1
	}
	return m
}
func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
