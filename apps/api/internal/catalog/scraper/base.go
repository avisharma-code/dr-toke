package scraper

import "context"

// RawProduct is the unprocessed output of any scraper.
// All fields are raw strings — normalisation happens in the next pipeline stage.
type RawProduct struct {
	SourceSlug  string
	SourceURL   string
	SourceSKU   string
	Name        string
	Brand       string
	Price       string
	Description string
	ImageURL    string
	Category    string
	RawData     map[string]any
}

// Scraper is the interface every source scraper must implement.
type Scraper interface {
	Source() string
	ScrapeAll(ctx context.Context, onProduct func(RawProduct) error) error
	ScrapeOne(ctx context.Context, url string) (RawProduct, error)
}
