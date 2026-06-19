package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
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
func New(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config, minioClient *minio.Client) (*river.Client[pgx.Tx], error) {
	scrapeW := &ScrapeWorker{Pool: pool, Cfg: cfg}
	normaliseW := &NormaliseWorker{Pool: pool}
	complianceW := &ComplianceWorker{Pool: pool}
	dedupW := &DedupWorker{Pool: pool}
	bestDealW := &BestDealWorker{Pool: pool}
	imageW := &ImageWorker{Pool: pool, Minio: minioClient, Cfg: cfg}
	refHealthW := &ReferenceHealthWorker{Pool: pool, Cfg: cfg}

	workers := river.NewWorkers()
	river.AddWorker(workers, scrapeW)
	river.AddWorker(workers, normaliseW)
	river.AddWorker(workers, complianceW)
	river.AddWorker(workers, dedupW)
	river.AddWorker(workers, bestDealW)
	river.AddWorker(workers, imageW)
	river.AddWorker(workers, refHealthW)

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
			"scrape":           {MaxWorkers: 3},
		},
		Workers: workers,
		// Self-correction: re-check every external URL we publish and re-derive
		// aggregator counts twice a day (and once on startup, so a fresh deploy
		// heals immediately).
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(12*time.Hour),
				func() (river.JobArgs, *river.InsertOpts) {
					return ReferenceHealthArgs{}, nil
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	// Inject client into workers that need to enqueue downstream jobs
	for _, w := range []clientSetter{scrapeW, normaliseW, complianceW, dedupW, bestDealW, imageW, refHealthW} {
		w.SetClient(client)
	}

	return client, nil
}
