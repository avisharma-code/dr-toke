-- +goose Up

CREATE TABLE product_listings (
    id                    uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    cluster_id            uuid        NOT NULL REFERENCES product_clusters(id) ON DELETE CASCADE,
    source_slug           text        NOT NULL,
    source_url            text        NOT NULL,
    affiliate_url         text,
    affiliate_program_id  uuid,
    price_inr             numeric     NOT NULL,
    in_stock              boolean     NOT NULL DEFAULT true,
    last_scraped_at       timestamptz NOT NULL DEFAULT now(),
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (cluster_id, source_slug)
);

CREATE INDEX product_listings_cluster_idx ON product_listings(cluster_id);
CREATE INDEX product_listings_source_idx  ON product_listings(source_slug);
CREATE INDEX product_listings_stock_idx   ON product_listings(in_stock) WHERE in_stock = true;

-- +goose Down
DROP TABLE product_listings;
