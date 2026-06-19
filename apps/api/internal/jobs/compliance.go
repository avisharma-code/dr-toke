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

	var rawName, rawDesc, brandSlug, sourceSlug string
	var priceINR, pricePMG float64
	var sourceTrusted bool

	err := w.Pool.QueryRow(ctx, `
		SELECT
			COALESCE(rp.raw_name,''),
			COALESCE(rp.raw_description,''),
			COALESCE(rp.norm_brand_slug,''),
			COALESCE(rp.norm_price_inr,0),
			COALESCE(rp.norm_price_per_mg,0),
			rp.source_slug,
			COALESCE(ss.trusted, false)
		FROM raw_products rp
		LEFT JOIN scrape_sources ss ON ss.slug = rp.source_slug
		WHERE rp.id = $1`, id,
	).Scan(&rawName, &rawDesc, &brandSlug, &priceINR, &pricePMG, &sourceSlug, &sourceTrusted)
	if err != nil {
		return err
	}

	approved, err := w.loadApprovedBrands(ctx)
	if err != nil {
		return err
	}

	filter := compliance.New(approved)
	result := filter.Check(brandSlug, rawName, rawDesc, priceINR, pricePMG)

	switch {
	case result.Pass:
		_, err = w.Pool.Exec(ctx, `UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, id)
		if err != nil {
			return err
		}
		// Self-correct the queue: this product now passes every check, so any
		// pending compliance flags from earlier runs are stale — close them.
		_, _ = w.Pool.Exec(ctx, `
			UPDATE review_queue
			SET status='approved', reviewed_by='auto:compliance-pass', reviewed_at=now()
			WHERE raw_product_id=$1 AND status='pending'
			  AND reason IN ('price_anomaly','terminology_review','compliance_uncertain')`, id)
		slog.Debug("compliance passed", "id", id, "brand", brandSlug)
		_, err = w.client.Insert(ctx, DedupArgs{RawProductID: id}, nil)
		return err

	case result.Queue && result.Reason == "unknown_brand" && sourceTrusted:
		// Product from a curated trusted aggregator (CBDStore, CBD Shop, ItsHemp).
		// Auto-create the brand as unverified and pass through to dedup.
		// It will appear in the catalogue with brand_verified=false.
		if err := w.ensureBrand(ctx, brandSlug); err != nil {
			slog.Warn("compliance: could not auto-create brand", "slug", brandSlug, "err", err)
		}
		_, _ = w.Pool.Exec(ctx, `UPDATE raw_products SET compliance_status='passed' WHERE id=$1`, id)
		slog.Debug("compliance: trusted aggregator auto-pass", "brand", brandSlug, "source", sourceSlug)
		_, err = w.client.Insert(ctx, DedupArgs{RawProductID: id}, nil)
		return err

	case result.Queue:
		_, err = w.Pool.Exec(ctx, `UPDATE raw_products SET compliance_status='queued' WHERE id=$1`, id)
		if err != nil {
			return err
		}
		// NOTE: review_queue has no unique constraint on (raw_product_id, reason),
		// so a bare ON CONFLICT DO NOTHING never fires — every reprocess used to
		// insert a duplicate row. Dedupe explicitly against pending rows.
		_, err = w.Pool.Exec(ctx, `
			INSERT INTO review_queue (raw_product_id, reason, reason_detail)
			SELECT $1, $2, $3
			WHERE NOT EXISTS (
				SELECT 1 FROM review_queue
				WHERE raw_product_id = $1 AND reason = $2 AND status = 'pending'
			)`,
			id, result.Reason, result.Detail,
		)
		if err != nil {
			return err
		}
		// Categorisation is independent of the review verdict: a queued product
		// still appears in the catalogue, so run dedup to keep its cluster's
		// category/cannabinoids correct (this is what lets a reprocess actually
		// fix stale categories on review-gated products).
		_, err = w.client.Insert(ctx, DedupArgs{RawProductID: id}, nil)
		return err

	default: // blocked (prohibited keyword: charas/ganja/marijuana/medical claims)
		// Do NOT enqueue dedup — blocked items must never be (re)introduced.
		_, err = w.Pool.Exec(ctx, `UPDATE raw_products SET compliance_status='blocked' WHERE id=$1`, id)
		if err != nil {
			return err
		}
		slog.Debug("compliance blocked", "id", id, "reason", result.Reason)
		// Hide any stale cluster for this now-blocked product (no DELETE — keeps
		// FK refs intact and is reversible). The catalogue filters in_stock=true,
		// so this removes a blocked product showing a wrong/stale category.
		// Guard: only if no other listing for this cluster passed compliance.
		_, _ = w.Pool.Exec(ctx, `
			UPDATE product_clusters pc
			SET in_stock = false, updated_at = now()
			WHERE pc.fingerprint = (SELECT norm_fingerprint FROM raw_products WHERE id=$1)
			  AND NOT EXISTS (
			      SELECT 1 FROM raw_products rp
			      WHERE rp.norm_fingerprint = pc.fingerprint
			        AND rp.compliance_status = 'passed'
			  )`, id)
		return err
	}
}

// ensureBrand creates an unverified, auto-created brand entry if it doesn't exist.
func (w *ComplianceWorker) ensureBrand(ctx context.Context, slug string) error {
	if slug == "" {
		return nil
	}
	name := slug // will be updated when someone manually reviews
	_, err := w.Pool.Exec(ctx, `
		INSERT INTO brands (slug, name, approved, verified, auto_created)
		VALUES ($1, $2, true, false, true)
		ON CONFLICT (slug) DO NOTHING`,
		slug, titleCase(slug),
	)
	_ = name
	return err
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

func titleCase(s string) string {
	words := []string{}
	for _, w := range splitSlug(s) {
		if len(w) > 0 {
			words = append(words, string(w[0]-32)+w[1:])
		}
	}
	result := ""
	for i, w := range words {
		if i > 0 {
			result += " "
		}
		result += w
	}
	return result
}

func splitSlug(s string) []string {
	var words []string
	word := ""
	for _, c := range s {
		if c == '-' || c == '_' {
			if word != "" {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(c)
		}
	}
	if word != "" {
		words = append(words, word)
	}
	return words
}
