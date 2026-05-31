-- +goose NO TRANSACTION
-- (ALTER TYPE ... ADD VALUE cannot run inside a transaction block in Postgres)

-- +goose Up

-- ── 1. Multi-category support ────────────────────────────────────────────────
ALTER TYPE product_category ADD VALUE IF NOT EXISTS 'extract' BEFORE 'other';

ALTER TABLE product_clusters ADD COLUMN IF NOT EXISTS categories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE raw_products     ADD COLUMN IF NOT EXISTS norm_categories TEXT[] NOT NULL DEFAULT '{}';

-- ── 2. Cannabinoid-specific mg fields ────────────────────────────────────────
-- concentration_mg was ambiguous (mg of what?). Now we track explicitly.
ALTER TABLE product_clusters
    ADD COLUMN IF NOT EXISTS cbd_mg               numeric,
    ADD COLUMN IF NOT EXISTS thc_mg               numeric,
    ADD COLUMN IF NOT EXISTS total_cannabinoids_mg numeric,
    ADD COLUMN IF NOT EXISTS concentration_type    text NOT NULL DEFAULT 'unknown';
    -- 'cbd' | 'thc' | 'total' | 'hemp_seed' | 'unknown'

ALTER TABLE raw_products
    ADD COLUMN IF NOT EXISTS norm_cbd_mg               numeric,
    ADD COLUMN IF NOT EXISTS norm_thc_mg               numeric,
    ADD COLUMN IF NOT EXISTS norm_total_cannabinoids_mg numeric,
    ADD COLUMN IF NOT EXISTS norm_concentration_type    text NOT NULL DEFAULT 'unknown';

-- ── 3. Trusted aggregator flag ───────────────────────────────────────────────
-- Products from trusted aggregators auto-pass compliance with brand.verified=false
-- instead of being fully blocked on unknown_brand.
ALTER TABLE scrape_sources ADD COLUMN IF NOT EXISTS trusted BOOLEAN NOT NULL DEFAULT false;

UPDATE scrape_sources SET trusted = true
WHERE slug IN ('cbdstore', 'cbdshopofindia', 'itshemp');

-- ── 4. Brand verification state ──────────────────────────────────────────────
ALTER TABLE brands
    ADD COLUMN IF NOT EXISTS verified    BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS auto_created BOOLEAN NOT NULL DEFAULT false;

-- Existing approved brands are all manually verified
UPDATE brands SET verified = true WHERE approved = true AND auto_created = false;

-- ── 5. Surface verified on product_clusters ──────────────────────────────────
ALTER TABLE product_clusters ADD COLUMN IF NOT EXISTS brand_verified BOOLEAN NOT NULL DEFAULT false;

-- Backfill for existing clusters
UPDATE product_clusters pc
SET brand_verified = b.verified
FROM brands b WHERE b.id = pc.brand_id;

CREATE INDEX IF NOT EXISTS product_clusters_verified_idx ON product_clusters(brand_verified);

-- +goose Down
-- Intentionally not reversing enum additions (Postgres limitation)
ALTER TABLE product_clusters
    DROP COLUMN IF EXISTS categories,
    DROP COLUMN IF EXISTS cbd_mg,
    DROP COLUMN IF EXISTS thc_mg,
    DROP COLUMN IF EXISTS total_cannabinoids_mg,
    DROP COLUMN IF EXISTS concentration_type,
    DROP COLUMN IF EXISTS brand_verified;
ALTER TABLE raw_products
    DROP COLUMN IF EXISTS norm_categories,
    DROP COLUMN IF EXISTS norm_cbd_mg,
    DROP COLUMN IF EXISTS norm_thc_mg,
    DROP COLUMN IF EXISTS norm_total_cannabinoids_mg,
    DROP COLUMN IF EXISTS norm_concentration_type;
ALTER TABLE scrape_sources DROP COLUMN IF EXISTS trusted;
ALTER TABLE brands DROP COLUMN IF EXISTS verified, DROP COLUMN IF EXISTS auto_created;
