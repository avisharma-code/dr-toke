-- +goose Up

CREATE TYPE extract_type     AS ENUM ('full_spectrum', 'broad_spectrum', 'isolate', 'vijaya', 'unknown');
CREATE TYPE carrier_oil_type AS ENUM ('hemp_seed', 'mct', 'sesame', 'olive', 'coconut', 'other', 'unknown');
CREATE TYPE product_category AS ENUM ('smokable', 'vapeable', 'edible', 'tincture', 'topical', 'beverage', 'nutrition', 'pet', 'other');

CREATE TABLE product_clusters (
    id                uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    brand_id          uuid             NOT NULL REFERENCES brands(id),
    canonical_name    text             NOT NULL,
    slug              text             UNIQUE NOT NULL,
    category          product_category NOT NULL DEFAULT 'other',
    extract_type      extract_type     NOT NULL DEFAULT 'unknown',
    carrier_oil       carrier_oil_type NOT NULL DEFAULT 'unknown',
    concentration_mg  numeric,
    volume_ml         numeric,
    weight_g          numeric,
    description       text,
    image_url         text,
    coa_available     boolean          NOT NULL DEFAULT false,
    coa_url           text,
    best_price_inr    numeric,
    best_price_per_mg numeric,
    best_source_slug  text,
    in_stock          boolean          NOT NULL DEFAULT true,
    fingerprint       text             UNIQUE NOT NULL,
    first_seen_at     timestamptz      NOT NULL DEFAULT now(),
    last_seen_at      timestamptz      NOT NULL DEFAULT now(),
    created_at        timestamptz      NOT NULL DEFAULT now(),
    updated_at        timestamptz      NOT NULL DEFAULT now()
);

CREATE INDEX product_clusters_brand_idx    ON product_clusters(brand_id);
CREATE INDEX product_clusters_category_idx ON product_clusters(category);
CREATE INDEX product_clusters_extract_idx  ON product_clusters(extract_type);
CREATE INDEX product_clusters_stock_idx    ON product_clusters(in_stock)          WHERE in_stock = true;
CREATE INDEX product_clusters_price_idx    ON product_clusters(best_price_per_mg) WHERE best_price_per_mg IS NOT NULL;

-- +goose Down
DROP TABLE product_clusters;
DROP TYPE product_category;
DROP TYPE carrier_oil_type;
DROP TYPE extract_type;
