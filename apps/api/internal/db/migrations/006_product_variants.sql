-- +goose Up

-- Variants = same product, different sizes (30ml/10ml, 500mg/1000mg)
CREATE TABLE product_variants (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    cluster_id        uuid        NOT NULL REFERENCES product_clusters(id) ON DELETE CASCADE,
    concentration_mg  numeric,
    volume_ml         numeric,
    weight_g          numeric,
    best_price_inr    numeric,
    best_price_per_mg numeric,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_variants_cluster_idx ON product_variants(cluster_id);

-- +goose Down
DROP TABLE product_variants;
