package jobs

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/catalog/normaliser"
)

type DedupArgs struct {
	RawProductID string `json:"raw_product_id"`
}

func (DedupArgs) Kind() string { return "dedup" }

type DedupWorker struct {
	river.WorkerDefaults[DedupArgs]
	Pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

func (w *DedupWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *DedupWorker) Work(ctx context.Context, job *river.Job[DedupArgs]) error {
	id := job.Args.RawProductID

	var (
		sourceSlug, sourceURL       string
		rawName, brandSlug          string
		category, extractType       string
		carrierOil, fingerprint     string
		imageURL, rawDescription    string
		concMG, volML, weightG      float64
		priceINR                    float64
		prescriptionRequired        bool
	)
	err := w.Pool.QueryRow(ctx, `
		SELECT
			source_slug, source_url,
			COALESCE(raw_name,''), COALESCE(norm_brand_slug,''),
			COALESCE(norm_category,'other'), COALESCE(norm_extract_type,'unknown'),
			COALESCE(norm_carrier_oil,'unknown'), COALESCE(norm_fingerprint,''),
			COALESCE(norm_image_url,''), COALESCE(raw_description,''),
			COALESCE(norm_concentration_mg,0), COALESCE(norm_volume_ml,0),
			COALESCE(norm_weight_g,0), COALESCE(norm_price_inr,0),
			COALESCE(norm_prescription_required, false)
		FROM raw_products WHERE id = $1`, id,
	).Scan(
		&sourceSlug, &sourceURL,
		&rawName, &brandSlug,
		&category, &extractType,
		&carrierOil, &fingerprint,
		&imageURL, &rawDescription,
		&concMG, &volML, &weightG, &priceINR,
		&prescriptionRequired,
	)
	if err != nil {
		return err
	}

	if fingerprint == "" || brandSlug == "" {
		slog.Warn("dedup: skipping — missing fingerprint or brand", "id", id)
		return nil
	}

	// Resolve brand_id
	var brandID string
	err = w.Pool.QueryRow(ctx,
		`SELECT id FROM brands WHERE slug=$1 AND approved=true`, brandSlug,
	).Scan(&brandID)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Warn("dedup: brand not found/approved", "slug", brandSlug, "id", id)
		return nil
	}
	if err != nil {
		return err
	}

	// Check for existing cluster by fingerprint
	var clusterID string
	err = w.Pool.QueryRow(ctx,
		`SELECT id FROM product_clusters WHERE fingerprint=$1`, fingerprint,
	).Scan(&clusterID)

	if errors.Is(err, pgx.ErrNoRows) {
		// New product — create cluster
		slug := normaliser.Slugify(brandSlug + " " + rawName)
		err = w.Pool.QueryRow(ctx, `
			INSERT INTO product_clusters
				(brand_id, canonical_name, slug, category, extract_type, carrier_oil,
				 concentration_mg, volume_ml, weight_g, description, image_url,
				 fingerprint, prescription_required)
			VALUES ($1,$2,$3,$4::product_category,$5::extract_type,$6::carrier_oil_type,
			        NULLIF($7::numeric,0), NULLIF($8::numeric,0), NULLIF($9::numeric,0),
			        NULLIF($10,''), NULLIF($11,''), $12, $13)
			ON CONFLICT (slug) DO UPDATE SET
				canonical_name         = EXCLUDED.canonical_name,
				prescription_required  = EXCLUDED.prescription_required,
				updated_at             = now(),
				last_seen_at           = now()
			RETURNING id`,
			brandID, rawName, slug,
			category, extractType, carrierOil,
			concMG, volML, weightG,
			rawDescription, imageURL, fingerprint,
			prescriptionRequired,
		).Scan(&clusterID)
		if err != nil {
			return err
		}
		slog.Info("dedup: new cluster", "cluster_id", clusterID, "name", rawName)
	} else if err != nil {
		return err
	} else {
		// Existing cluster — freshen timestamp
		_, _ = w.Pool.Exec(ctx,
			`UPDATE product_clusters SET last_seen_at=now() WHERE id=$1`, clusterID)
	}

	// Upsert listing
	_, err = w.Pool.Exec(ctx, `
		INSERT INTO product_listings (cluster_id, source_slug, source_url, price_inr)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (cluster_id, source_slug)
		DO UPDATE SET
			price_inr       = EXCLUDED.price_inr,
			source_url      = EXCLUDED.source_url,
			in_stock        = true,
			last_scraped_at = now()`,
		clusterID, sourceSlug, sourceURL, priceINR,
	)
	if err != nil {
		return err
	}

	// Price history snapshot
	_, _ = w.Pool.Exec(ctx, `
		INSERT INTO price_history (listing_id, price_inr, in_stock)
		SELECT id, $2, true FROM product_listings
		WHERE cluster_id=$1 AND source_slug=$3`,
		clusterID, priceINR, sourceSlug,
	)

	_, err = w.client.Insert(ctx, BestDealArgs{ClusterID: clusterID}, nil)
	return err
}
