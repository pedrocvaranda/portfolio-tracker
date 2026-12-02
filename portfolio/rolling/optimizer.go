package rolling

import (
	"errors"
	"math"
)

// Candidate is one possible configuration for a rolling optimization run.
type Candidate[T any] struct {
	Name         string
	Value        T
	Score        float64
	Window       int
	Dispersion   float64
	WindowScores []float64
}

// Objective scores a candidate for a specific window. Lower is better.
type Objective[T any] func(Window, T) (float64, error)

func Optimize[T any](windows []Window, candidates []Candidate[T], objective Objective[T]) (Candidate[T], error) {
	if len(windows) == 0 || len(candidates) == 0 || objective == nil {
		return Candidate[T]{}, errors.New("windows, candidates, and objective are required")
	}
	best := Candidate[T]{Score: math.Inf(1), Window: -1}
	means := make([]float64, len(candidates))
	secondMoments := make([]float64, len(candidates))
	counts := make([]int, len(candidates))
	scores := make([][]float64, len(candidates))
	for _, window := range windows {
		for ci, candidate := range candidates {
			score, err := objective(window, candidate.Value)
			if err != nil {
				return best, err
			}
			if math.IsNaN(score) || math.IsInf(score, 0) {
				return best, errors.New("objective returned a non-finite score")
			}
			counts[ci]++
			delta := score - means[ci]
			means[ci] += delta / float64(counts[ci])
			secondMoments[ci] += delta * (score - means[ci])
			scores[ci] = append(scores[ci], score)
		}
	}
	for ci, c := range candidates {
		if counts[ci] != len(windows) {
			return best, errors.New("candidate scores are incomplete")
		}
		avg := means[ci]
		variance := math.Max(0, secondMoments[ci]/float64(counts[ci]))
		if avg < best.Score {
			best = c
			best.Score = avg
			best.Dispersion = math.Sqrt(variance)
			best.Window = -1
			best.WindowScores = append([]float64(nil), scores[ci]...)
		}
	}
	return best, nil
}
