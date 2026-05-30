package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/catalog/scraper"
)

// ScrapeArgs is the job payload for a scrape run.
type ScrapeArgs struct {
	Source string `json:"source"`
	Type   string `json:"type"` // "full" | "single"
	URL    string `json:"url,omitempty"`
}

func (ScrapeArgs) Kind() string { return "scrape" }

type ScrapeWorker struct {
	river.WorkerDefaults[ScrapeArgs]
}

func (w *ScrapeWorker) Work(ctx context.Context, job *river.Job[ScrapeArgs]) error {
	slog.Info("scrape job started", "source", job.Args.Source, "type", job.Args.Type)

	s, err := scraperForSource(job.Args.Source)
	if err != nil {
		return err
	}

	count := 0
	err = s.ScrapeAll(ctx, func(p scraper.RawProduct) error {
		count++
		// TODO: upsert into raw_products, enqueue NormaliseJob
		slog.Debug("scraped product", "name", p.Name, "source", p.SourceSlug)
		return nil
	})
	if err != nil {
		return fmt.Errorf("scrape %s: %w", job.Args.Source, err)
	}

	slog.Info("scrape job complete", "source", job.Args.Source, "count", count)
	return nil
}

func scraperForSource(source string) (scraper.Scraper, error) {
	switch source {
	case "itshemp":
		return scraper.NewItsHemp("DrToke/1.0 (+https://drtoke.in/about)", 2000), nil
	default:
		return nil, fmt.Errorf("unknown scraper source: %s", source)
	}
}

// Stub workers for remaining pipeline stages

type NormaliseArgs struct{ RawProductID string `json:"raw_product_id"` }

func (NormaliseArgs) Kind() string { return "normalise" }

type NormaliseWorker struct{ river.WorkerDefaults[NormaliseArgs] }

func (w *NormaliseWorker) Work(ctx context.Context, job *river.Job[NormaliseArgs]) error {
	// TODO: load raw_product, run normaliser, enqueue ComplianceJob
	return nil
}

type ComplianceArgs struct{ RawProductID string `json:"raw_product_id"` }

func (ComplianceArgs) Kind() string { return "compliance" }

type ComplianceWorker struct{ river.WorkerDefaults[ComplianceArgs] }

func (w *ComplianceWorker) Work(ctx context.Context, job *river.Job[ComplianceArgs]) error {
	// TODO: run compliance filter, auto-block/pass/queue
	return nil
}

type DedupArgs struct{ RawProductID string `json:"raw_product_id"` }

func (DedupArgs) Kind() string { return "dedup" }

type DedupWorker struct{ river.WorkerDefaults[DedupArgs] }

func (w *DedupWorker) Work(ctx context.Context, job *river.Job[DedupArgs]) error {
	// TODO: fingerprint + fuzzy match, upsert product_clusters
	return nil
}

type BestDealArgs struct{ ClusterID string `json:"cluster_id"` }

func (BestDealArgs) Kind() string { return "best_deal" }

type BestDealWorker struct{ river.WorkerDefaults[BestDealArgs] }

func (w *BestDealWorker) Work(ctx context.Context, job *river.Job[BestDealArgs]) error {
	// TODO: recompute best_price_inr, best_price_per_mg for cluster
	return nil
}
