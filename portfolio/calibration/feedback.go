package calibration

// Feedback captures the difference between predicted and observed outcomes.
type Feedback struct {
	Predicted    float64
	Actual       float64
	HorizonYears float64
}
