package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/dr-toke/api/internal/config"
)

func NewClient(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &ScrapeWorker{})
	river.AddWorker(workers, &NormaliseWorker{})
	river.AddWorker(workers, &ComplianceWorker{})
	river.AddWorker(workers, &DedupWorker{})
	river.AddWorker(workers, &BestDealWorker{})

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
			"scrape":           {MaxWorkers: 3},
			"images":           {MaxWorkers: 2},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	slog.Info("job worker initialised")
	return client, nil
}
