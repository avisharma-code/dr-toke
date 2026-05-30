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
	concMG := normaliser.ExtractMG(combined)
	volML := normaliser.ExtractML(combined)
	weightG := normaliser.ExtractWeightG(combined)
	priceINR := normaliser.ExtractPriceINR(rawPrice)
	category := normaliser.ClassifyCategory(rawName, rawCategory)
	extractType := normaliser.ClassifyExtractType(combined)
	carrierOil := normaliser.ClassifyCarrierOil(combined)
	brandSlug := normaliser.Slugify(rawBrand)

	var pricePMG *float64
	if priceINR > 0 && concMG > 0 {
		v := priceINR / concMG
		pricePMG = &v
	}

	fingerprint := dedup.Fingerprint(brandSlug, rawName, volML, concMG)
	prescriptionRequired := normaliser.IsPrescriptionRequired(rawName, rawDesc)

	_, err = w.Pool.Exec(ctx, `
		UPDATE raw_products SET
			norm_brand_slug              = $2,
			norm_category                = $3,
			norm_extract_type            = $4,
			norm_carrier_oil             = $5,
			norm_concentration_mg        = NULLIF($6::numeric, 0),
			norm_volume_ml               = NULLIF($7::numeric, 0),
			norm_weight_g                = NULLIF($8::numeric, 0),
			norm_price_inr               = NULLIF($9::numeric, 0),
			norm_price_per_mg            = $10,
			norm_image_url               = NULLIF($11, ''),
			norm_fingerprint             = NULLIF($12, ''),
			norm_prescription_required   = $13,
			normalised                   = true
		WHERE id = $1`,
		id,
		brandSlug, category, extractType, carrierOil,
		concMG, volML, weightG, priceINR, pricePMG,
		rawImageURL, fingerprint, prescriptionRequired,
	)
	if err != nil {
		return err
	}

	slog.Debug("normalised", "id", id, "brand", brandSlug, "cat", category,
		"mg", concMG, "ml", volML, "₹", priceINR, "₹/mg", pricePMG)

	_, err = w.client.Insert(ctx, ComplianceArgs{RawProductID: id}, nil)
	return err
}
