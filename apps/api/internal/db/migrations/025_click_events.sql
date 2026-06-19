-- +goose Up

-- Affiliate click tracking. Privacy-preserving: no IP, no user agent, no account.
-- Recorded when a purchase token is issued (= clear purchase intent).
CREATE TABLE click_events (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id      uuid        NOT NULL REFERENCES product_listings(id) ON DELETE CASCADE,
    cluster_id      uuid        NOT NULL REFERENCES product_clusters(id) ON DELETE CASCADE,
    brand_slug      text        NOT NULL,
    source_slug     text        NOT NULL,
    page_path       text,
    filter_context  text,
    token_issued    boolean     NOT NULL DEFAULT false,
    clicked_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX click_events_cluster_idx ON click_events(cluster_id);
CREATE INDEX click_events_brand_idx   ON click_events(brand_slug);
CREATE INDEX click_events_source_idx  ON click_events(source_slug);
CREATE INDEX click_events_date_idx    ON click_events(clicked_at);

-- +goose Down
DROP TABLE click_events;
