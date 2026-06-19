package jobs

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/catalog/dedup"
	"github.com/dr-toke/api/internal/catalog/normaliser"
)

type NormaliseArgs struct {
	RawProductID string `json:"raw_product_id"`
}

func (NormaliseArgs) Kind() string { return "normalise" }

type NormaliseWorker struct {
	river.WorkerDefaults[NormaliseArgs]
	Pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

func (w *NormaliseWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *NormaliseWorker) Work(ctx context.Context, job *river.Job[NormaliseArgs]) error {
	id := job.Args.RawProductID

	var rawName, rawBrand, rawPrice, rawDesc, rawCategory, rawImageURL string
	err := w.Pool.QueryRow(ctx, `
		SELECT
			COALESCE(raw_name,''), COALESCE(raw_brand,''),
			COALESCE(raw_price,''), COALESCE(raw_description,''),
			COALESCE(raw_category,''), COALESCE(raw_image_url,'')
		FROM raw_products WHERE id = $1`, id,
	).Scan(&rawName, &rawBrand, &rawPrice, &rawDesc, &rawCategory, &rawImageURL)
	if err != nil {
		return err
	}

	combined := rawName + " " + rawDesc

	// ── Cannabinoid extraction ─────────────────────────────────────────────────
	cb := normaliser.ExtractCannabinoids(rawName, rawDesc)

	// For ₹/mg on the cluster, use the most meaningful cannabinoid value
	priceINR := normaliser.ExtractPriceINR(rawPrice)
	var pricePMG *float64
	if priceINR > 0 && cb.BestMG() > 0 {
		v := priceINR / cb.BestMG()
		pricePMG = &v
	}

	// ── Category (multi-tag, name-first with confidence) ──────────────────────
	cats, catAmbiguous, catReason := normaliser.ClassifyWithConfidence(rawName, rawDesc, rawCategory)

	// ── Other fields ───────────────────────────────────────────────────────────
	volML := normaliser.ExtractML(combined)
	weightG := normaliser.ExtractWeightG(combined)
	carrier := normaliser.ClassifyCarrierOil(combined)
	brandSlug := normaliser.Slugify(rawBrand)
	fp := dedup.Fingerprint(brandSlug, rawName, volML, cb.BestMG())
	rxReq := normaliser.IsPrescriptionRequired(rawName, rawDesc)

	// Extract type: use existing function but also consider cannabinoid type
	extType := normaliser.ClassifyExtractType(combined)

	_, err = w.Pool.Exec(ctx, `
		UPDATE raw_products SET
			norm_brand_slug             = $2,
			norm_category               = $3,
			norm_categories             = $4,
			norm_extract_type           = $5,
			norm_carrier_oil            = $6,
			norm_concentration_mg       = NULLIF($7::numeric, 0),
			norm_volume_ml              = NULLIF($8::numeric, 0),
			norm_weight_g               = NULLIF($9::numeric, 0),
			norm_price_inr              = NULLIF($10::numeric, 0),
			norm_price_per_mg           = $11,
			norm_image_url              = NULLIF($12, ''),
			norm_fingerprint            = NULLIF($13, ''),
			norm_prescription_required  = $14,
			norm_cbd_mg                 = NULLIF($15::numeric, 0),
			norm_thc_mg                 = NULLIF($16::numeric, 0),
			norm_total_cannabinoids_mg  = NULLIF($17::numeric, 0),
			norm_concentration_type     = $18,
			normalised                  = true
		WHERE id = $1`,
		id,
		brandSlug, normaliser.PrimaryCategory(cats), cats, extType, carrier,
		cb.BestMG(), volML, weightG, priceINR, pricePMG,
		rawImageURL, fp, rxReq,
		cb.CBDMG, cb.THCMG, cb.TotalCannabinoidsMG, cb.ConcentrationType,
	)
	if err != nil {
		return err
	}

	// Low-confidence consumption form → flag for human review (idempotent, so a
	// reprocess doesn't pile up duplicates). The product still flows through with
	// its best-guess category.
	if catAmbiguous {
		_, _ = w.Pool.Exec(ctx, `
			INSERT INTO review_queue (raw_product_id, reason, reason_detail)
			SELECT $1, 'category_uncertain', $2
			WHERE NOT EXISTS (
				SELECT 1 FROM review_queue
				WHERE raw_product_id = $1 AND reason = 'category_uncertain' AND status = 'pending'
			)`, id, catReason)
	} else {
		// Self-correct: the classifier is now confident about this product, so
		// close any stale pending category flag from an earlier run.
		_, _ = w.Pool.Exec(ctx, `
			UPDATE review_queue
			SET status='approved', reviewed_by='auto:classifier', reviewed_at=now()
			WHERE raw_product_id=$1 AND reason='category_uncertain' AND status='pending'`, id)
	}

	// Contradictory cannabinoid label (ratio printed, single cannabinoid
	// extracted) → human review rather than shipping a wrong split.
	if normaliser.RatioConflict(cb, rawName, rawDesc) {
		_, _ = w.Pool.Exec(ctx, `
			INSERT INTO review_queue (raw_product_id, reason, reason_detail)
			SELECT $1, 'cannabinoid_conflict', 'text shows a THC:CBD ratio but extraction resolved to a single cannabinoid'
			WHERE NOT EXISTS (
				SELECT 1 FROM review_queue
				WHERE raw_product_id = $1 AND reason = 'cannabinoid_conflict' AND status = 'pending'
			)`, id)
	} else {
		_, _ = w.Pool.Exec(ctx, `
			UPDATE review_queue
			SET status='approved', reviewed_by='auto:extraction', reviewed_at=now()
			WHERE raw_product_id=$1 AND reason='cannabinoid_conflict' AND status='pending'`, id)
	}

	slog.Debug("normalised", "id", id, "brand", brandSlug,
		"cats", cats, "cbd_mg", cb.CBDMG, "thc_mg", cb.THCMG,
		"total_mg", cb.TotalCannabinoidsMG, "type", cb.ConcentrationType)

	_, err = w.client.Insert(ctx, ComplianceArgs{RawProductID: id}, nil)
	return err
}
