package models

import (
	"math"
	"time"
)

// OHLCV stores one market candle.
type OHLCV struct {
	Ticker    string
	Timestamp time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	AdjClose  float64
	Volume    int64
}

func (o OHLCV) Price() float64 {
	if o.AdjClose > 0 {
		return o.AdjClose
	}
	return o.Close
}

func (o OHLCV) Valid() bool {
	prices := []float64{o.Open, o.High, o.Low, o.Close}
	for _, price := range prices {
		if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
			return false
		}
	}
	if o.AdjClose > 0 && (math.IsNaN(o.AdjClose) || math.IsInf(o.AdjClose, 0)) {
		return false
	}
	return o.Ticker != "" && !o.Timestamp.IsZero() && o.Volume >= 0 && o.Low <= o.High && o.Low <= o.Open && o.Low <= o.Close && o.High >= o.Open && o.High >= o.Close
}
