package scraper

import "context"

// Scraper fetches historical market candles from a provider.
type Scraper interface {
	Fetch(ctx context.Context, req Request) (Response, error)
}

// HistoryProvider is an alias kept for callers that prefer domain wording.
type HistoryProvider = Scraper
