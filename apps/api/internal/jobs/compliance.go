package jobs

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/catalog/compliance"
)

type ComplianceArgs struct {
	RawProductID string `json:"raw_product_id"`
}

func (ComplianceArgs) Kind() string { return "compliance" }

type ComplianceWorker struct {
	river.WorkerDefaults[ComplianceArgs]
	Pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

func (w *ComplianceWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *ComplianceWorker) Work(ctx context.Context, job *river.Job[ComplianceArgs]) error {
	id := job.Args.RawProductID

	var rawName, rawDesc, brandSlug string
	var priceINR, pricePMG float64
	err := w.Pool.QueryRow(ctx, `
		SELECT
			COALESCE(raw_name,''), COALESCE(raw_description,''),
			COALESCE(norm_brand_slug,''),
			COALESCE(norm_price_inr,0), COALESCE(norm_price_per_mg,0)
		FROM raw_products WHERE id = $1`, id,
	).Scan(&rawName, &rawDesc, &brandSlug, &priceINR, &pricePMG)
	if err != nil {
		return err
	}

	// Load approved brand slugs from DB for this check
	approved, err := w.loadApprovedBrands(ctx)
	if err != nil {
		return err
	}

	filter := compliance.New(approved)
	result := filter.Check(brandSlug, rawName, rawDesc, priceINR, pricePMG)

	switch {
	case result.Pass:
		_, err = w.Pool.Exec(ctx,
			`UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, id)
		if err != nil {
			return err
		}
		slog.Debug("compliance passed", "id", id, "brand", brandSlug)
		_, err = w.client.Insert(ctx, DedupArgs{RawProductID: id}, nil)
		return err

	case result.Queue:
		_, err = w.Pool.Exec(ctx,
			`UPDATE raw_products SET compliance_status='queued' WHERE id=$1`, id)
		if err != nil {
			return err
		}
		_, err = w.Pool.Exec(ctx, `
			INSERT INTO review_queue (raw_product_id, reason, reason_detail)
			VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`,
			id, result.Reason, result.Detail,
		)
		slog.Info("compliance queued for review", "id", id, "reason", result.Reason, "detail", result.Detail)
		return err

	default: // blocked
		_, err = w.Pool.Exec(ctx,
			`UPDATE raw_products SET compliance_status='blocked' WHERE id=$1`, id)
		slog.Info("compliance blocked", "id", id, "reason", result.Reason, "detail", result.Detail)
		return err
	}
}

func (w *ComplianceWorker) loadApprovedBrands(ctx context.Context) ([]string, error) {
	rows, err := w.Pool.Query(ctx, `SELECT slug FROM brands WHERE approved=true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slugs []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err == nil {
			slugs = append(slugs, s)
		}
	}
	return slugs, rows.Err()
}
