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

	// ₹/mg is computed against the cluster's "best" cannabinoid mg:
	// CBD if present, else THC, else total cannabinoids, else generic concentration_mg.
	// Hemp-seed / nutrition products have no cannabinoid mg → price_per_mg stays NULL
	// (₹/mg is meaningless for them, and the API surfaces that honestly).
	_, err := w.Pool.Exec(ctx, `
		UPDATE product_clusters pc
		SET
			best_price_inr    = sub.best_price,
			best_price_per_mg = CASE
				-- Only compute ₹/mg when we actually know the cannabinoid content.
				-- unknown/hemp_seed types have no meaningful cannabinoid mg.
				WHEN pc.concentration_type IN ('cbd','thc','total')
				 AND COALESCE(pc.cbd_mg, pc.thc_mg, pc.total_cannabinoids_mg) > 0
				THEN sub.best_price / COALESCE(pc.cbd_mg, pc.thc_mg, pc.total_cannabinoids_mg)
				ELSE NULL
			END,
			best_source_slug  = sub.best_source,
			in_stock          = (sub.best_price IS NOT NULL)
		FROM (
			SELECT
				cluster_id,
				MIN(price_inr)                                          AS best_price,
				(ARRAY_AGG(source_slug ORDER BY price_inr ASC))[1]     AS best_source
			FROM product_listings
			WHERE cluster_id = $1 AND in_stock = true AND price_inr > 0
			GROUP BY cluster_id
		) sub
		WHERE pc.id = sub.cluster_id
	`, clusterID)
	if err != nil {
		return err
	}

	var bestPrice, bestPMG *float64
	var bestSource *string
	_ = w.Pool.QueryRow(ctx,
		`SELECT best_price_inr, best_price_per_mg, best_source_slug
		 FROM product_clusters WHERE id=$1`, clusterID,
	).Scan(&bestPrice, &bestPMG, &bestSource)

	slog.Debug("best deal", "cluster", clusterID, "price", bestPrice, "per_mg", bestPMG, "src", bestSource)
	return nil
}
