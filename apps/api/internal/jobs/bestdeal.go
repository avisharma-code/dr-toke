package jobs

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

type BestDealArgs struct {
	ClusterID string `json:"cluster_id"`
}

func (BestDealArgs) Kind() string { return "best_deal" }

type BestDealWorker struct {
	river.WorkerDefaults[BestDealArgs]
	Pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

func (w *BestDealWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *BestDealWorker) Work(ctx context.Context, job *river.Job[BestDealArgs]) error {
	clusterID := job.Args.ClusterID

	// Recompute best price and best ₹/mg across all in-stock listings for this cluster.
	// Also update in_stock on the cluster itself.
	_, err := w.Pool.Exec(ctx, `
		UPDATE product_clusters pc
		SET
			best_price_inr    = sub.best_price,
			best_price_per_mg = sub.best_price_per_mg,
			best_source_slug  = sub.best_source,
			in_stock          = (sub.best_price IS NOT NULL)
		FROM (
			SELECT
				pl.cluster_id,
				MIN(pl.price_inr)                                          AS best_price,
				MIN(pl.price_inr / NULLIF(pc2.concentration_mg, 0))       AS best_price_per_mg,
				(ARRAY_AGG(pl.source_slug ORDER BY pl.price_inr ASC))[1]  AS best_source
			FROM product_listings pl
			JOIN product_clusters pc2 ON pc2.id = pl.cluster_id
			WHERE pl.cluster_id = $1
			  AND pl.in_stock   = true
			GROUP BY pl.cluster_id
		) sub
		WHERE pc.id = sub.cluster_id
	`, clusterID)
	if err != nil {
		return err
	}

	// Read back the new values for logging
	var bestPrice, bestPMG *float64
	var bestSource *string
	_ = w.Pool.QueryRow(ctx,
		`SELECT best_price_inr, best_price_per_mg, best_source_slug
		 FROM product_clusters WHERE id=$1`, clusterID,
	).Scan(&bestPrice, &bestPMG, &bestSource)

	slog.Debug("best deal updated",
		"cluster_id", clusterID,
		"best_price_inr", bestPrice,
		"best_price_per_mg", bestPMG,
		"source", bestSource,
	)
	return nil
}
