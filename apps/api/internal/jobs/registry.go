package jobs

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/dr-toke/api/internal/config"
)

// clientSetter is implemented by workers that need to enqueue downstream jobs.
type clientSetter interface {
	SetClient(*river.Client[pgx.Tx])
}

// New creates the River client with all workers wired up.
// Workers that enqueue downstream jobs receive the client via SetClient after
// the client is created (breaking the otherwise-circular dependency).
func New(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) (*river.Client[pgx.Tx], error) {
	scrapeW := &ScrapeWorker{Pool: pool, Cfg: cfg}
	normaliseW := &NormaliseWorker{Pool: pool}
	complianceW := &ComplianceWorker{Pool: pool}
	dedupW := &DedupWorker{Pool: pool}
	bestDealW := &BestDealWorker{Pool: pool}

	workers := river.NewWorkers()
	river.AddWorker(workers, scrapeW)
	river.AddWorker(workers, normaliseW)
	river.AddWorker(workers, complianceW)
	river.AddWorker(workers, dedupW)
	river.AddWorker(workers, bestDealW)

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
			"scrape":           {MaxWorkers: 3},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	// Inject client into workers that need to enqueue downstream jobs
	for _, w := range []clientSetter{scrapeW, normaliseW, complianceW, dedupW, bestDealW} {
		w.SetClient(client)
	}

	return client, nil
}
