-- +goose Up

-- Add normalised columns so workers can read/write without JSONB parsing
ALTER TABLE raw_products
    ADD COLUMN norm_brand_slug       text,
    ADD COLUMN norm_category         text,
    ADD COLUMN norm_extract_type     text,
    ADD COLUMN norm_carrier_oil      text,
    ADD COLUMN norm_concentration_mg numeric,
    ADD COLUMN norm_volume_ml        numeric,
    ADD COLUMN norm_weight_g         numeric,
    ADD COLUMN norm_price_inr        numeric,
    ADD COLUMN norm_price_per_mg     numeric,
    ADD COLUMN norm_image_url        text,
    ADD COLUMN norm_coa_url          text,
    ADD COLUMN norm_fingerprint      text,
    ADD COLUMN compliance_status     text NOT NULL DEFAULT 'pending';

CREATE INDEX raw_products_compliance_pending_idx
    ON raw_products(compliance_status)
    WHERE compliance_status = 'pending' AND normalised = true;

CREATE INDEX raw_products_fingerprint_idx ON raw_products(norm_fingerprint)
    WHERE norm_fingerprint IS NOT NULL;

-- +goose Down
ALTER TABLE raw_products
    DROP COLUMN norm_brand_slug,
    DROP COLUMN norm_category,
    DROP COLUMN norm_extract_type,
    DROP COLUMN norm_carrier_oil,
    DROP COLUMN norm_concentration_mg,
    DROP COLUMN norm_volume_ml,
    DROP COLUMN norm_weight_g,
    DROP COLUMN norm_price_inr,
    DROP COLUMN norm_price_per_mg,
    DROP COLUMN norm_image_url,
    DROP COLUMN norm_coa_url,
    DROP COLUMN norm_fingerprint,
    DROP COLUMN compliance_status;
