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
		sourceSlug, sourceURL   string
		rawName, brandSlug      string
		primaryCat, extractType string
		carrierOil, fingerprint string
		imageURL, rawDesc       string
		concMG, volML, weightG  float64
		priceINR                float64
		prescriptionRequired    bool
		cbdMG, thcMG, totalMG   float64
		concType                string
		categories              []string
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
			COALESCE(norm_prescription_required, false),
			COALESCE(norm_cbd_mg,0), COALESCE(norm_thc_mg,0),
			COALESCE(norm_total_cannabinoids_mg,0),
			COALESCE(norm_concentration_type,'unknown'),
			COALESCE(norm_categories, '{}')
		FROM raw_products WHERE id = $1`, id,
	).Scan(
		&sourceSlug, &sourceURL,
		&rawName, &brandSlug,
		&primaryCat, &extractType,
		&carrierOil, &fingerprint,
		&imageURL, &rawDesc,
		&concMG, &volML, &weightG, &priceINR,
		&prescriptionRequired,
		&cbdMG, &thcMG, &totalMG, &concType,
		&categories,
	)
	if err != nil {
		return err
	}

	if fingerprint == "" || brandSlug == "" {
		slog.Warn("dedup: skipping — missing fingerprint or brand", "id", id)
		return nil
	}

	// Resolve brand_id (approved=true includes auto-created brands from trusted aggregators)
	var brandID string
	var brandVerified bool
	err = w.Pool.QueryRow(ctx,
		`SELECT id, verified FROM brands WHERE slug=$1 AND approved=true`, brandSlug,
	).Scan(&brandID, &brandVerified)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Warn("dedup: brand not found", "slug", brandSlug)
		return nil
	}
	if err != nil {
		return err
	}

	// Best mg for ₹/mg: CBD first, then THC, then total
	bestMG := cbdMG
	if bestMG == 0 {
		bestMG = thcMG
	}
	if bestMG == 0 {
		bestMG = totalMG
	}
	if bestMG == 0 {
		bestMG = concMG
	}

	// Check existing cluster by fingerprint
	var clusterID string
	err = w.Pool.QueryRow(ctx,
		`SELECT id FROM product_clusters WHERE fingerprint=$1`, fingerprint,
	).Scan(&clusterID)

	if errors.Is(err, pgx.ErrNoRows) {
		slug := normaliser.Slugify(brandSlug + " " + rawName)
		err = w.Pool.QueryRow(ctx, `
			INSERT INTO product_clusters
				(brand_id, canonical_name, slug, category, categories, extract_type,
				 carrier_oil, concentration_mg, volume_ml, weight_g,
				 cbd_mg, thc_mg, total_cannabinoids_mg, concentration_type,
				 description, image_url, fingerprint,
				 prescription_required, brand_verified)
			VALUES
				($1,$2,$3,
				 $4::product_category, $5, $6::extract_type, $7::carrier_oil_type,
				 NULLIF($8::numeric,0), NULLIF($9::numeric,0), NULLIF($10::numeric,0),
				 NULLIF($11::numeric,0), NULLIF($12::numeric,0), NULLIF($13::numeric,0), $14,
				 NULLIF($15,''), NULLIF($16,''), $17,
				 $18, $19)
			ON CONFLICT (slug) DO UPDATE SET
				canonical_name        = EXCLUDED.canonical_name,
				-- CRITICAL: refresh the fingerprint. Fingerprints include the
				-- extracted mg, so any extraction change alters them; without
				-- this, the cluster keeps the stale fingerprint forever, every
				-- future lookup misses, and stale "orphan" clusters accumulate
				-- with outdated categories still visible in the catalogue.
				fingerprint           = EXCLUDED.fingerprint,
				category              = EXCLUDED.category,
				categories            = EXCLUDED.categories,
				extract_type          = EXCLUDED.extract_type,
				carrier_oil           = EXCLUDED.carrier_oil,
				concentration_mg      = EXCLUDED.concentration_mg,
				cbd_mg                = EXCLUDED.cbd_mg,
				thc_mg                = EXCLUDED.thc_mg,
				total_cannabinoids_mg = EXCLUDED.total_cannabinoids_mg,
				concentration_type    = EXCLUDED.concentration_type,
				image_url             = COALESCE(EXCLUDED.image_url, product_clusters.image_url),
				prescription_required = EXCLUDED.prescription_required,
				brand_verified        = EXCLUDED.brand_verified,
				updated_at            = now(),
				last_seen_at          = now()
			RETURNING id`,
			brandID, rawName, slug,
			primaryCat, categories, extractType, carrierOil,
			concMG, volML, weightG,
			cbdMG, thcMG, totalMG, concType,
			rawDesc, imageURL, fingerprint,
			prescriptionRequired, brandVerified,
		).Scan(&clusterID)
		if err != nil {
			return err
		}
		slog.Info("dedup: new cluster", "id", clusterID, "name", rawName, "brand", brandSlug)
	} else if err != nil {
		return err
	} else {
		// Existing cluster (fingerprint match). Refresh ALL derived fields so
		// re-running normalisation (e.g. after a classifier fix) actually takes
		// effect — previously this only bumped last_seen_at, so reprocessing
		// never corrected stale categories/cannabinoids.
		_, err = w.Pool.Exec(ctx, `
			UPDATE product_clusters SET
				canonical_name        = $2,
				category              = $3::product_category,
				categories            = $4,
				extract_type          = $5::extract_type,
				carrier_oil           = $6::carrier_oil_type,
				concentration_mg      = NULLIF($7::numeric,0),
				volume_ml             = NULLIF($8::numeric,0),
				weight_g              = NULLIF($9::numeric,0),
				cbd_mg                = NULLIF($10::numeric,0),
				thc_mg                = NULLIF($11::numeric,0),
				total_cannabinoids_mg = NULLIF($12::numeric,0),
				concentration_type    = $13,
				image_url             = COALESCE(NULLIF($14,''), image_url),
				prescription_required = $15,
				brand_verified        = $16,
				updated_at            = now(),
				last_seen_at          = now()
			WHERE id=$1`,
			clusterID, rawName, primaryCat, categories, extractType, carrierOil,
			concMG, volML, weightG, cbdMG, thcMG, totalMG, concType,
			imageURL, prescriptionRequired, brandVerified,
		)
		if err != nil {
			return err
		}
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

	// Price history
	_, _ = w.Pool.Exec(ctx, `
		INSERT INTO price_history (listing_id, price_inr, in_stock)
		SELECT id, $2, true FROM product_listings
		WHERE cluster_id=$1 AND source_slug=$3`,
		clusterID, priceINR, sourceSlug,
	)

	// Enqueue best deal + image download
	_, _ = w.client.Insert(ctx, BestDealArgs{ClusterID: clusterID}, nil)
	if imageURL != "" {
		_, _ = w.client.Insert(ctx, ImageArgs{ClusterID: clusterID, SourceURL: imageURL}, nil)
	}

	return nil
}
