-- +goose Up
-- Per-cannabinoid ₹/mg. best_price_per_mg is the dominant basis (kept for
-- back-compat); these two let the catalogue compare like-with-like — cheapest
-- per mg of CBD vs cheapest per mg of THC — instead of mixing bases in one sort.
ALTER TABLE product_clusters
    ADD COLUMN cbd_price_per_mg numeric,
    ADD COLUMN thc_price_per_mg numeric;

CREATE INDEX product_clusters_cbd_pmg_idx
    ON product_clusters(cbd_price_per_mg) WHERE cbd_price_per_mg IS NOT NULL;
CREATE INDEX product_clusters_thc_pmg_idx
    ON product_clusters(thc_price_per_mg) WHERE thc_price_per_mg IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS product_clusters_thc_pmg_idx;
DROP INDEX IF EXISTS product_clusters_cbd_pmg_idx;
ALTER TABLE product_clusters
    DROP COLUMN cbd_price_per_mg,
    DROP COLUMN thc_price_per_mg;
