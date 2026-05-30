-- +goose Up

CREATE TABLE price_history (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id  uuid        NOT NULL REFERENCES product_listings(id) ON DELETE CASCADE,
    price_inr   numeric     NOT NULL,
    in_stock    boolean     NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX price_history_listing_idx  ON price_history(listing_id);
CREATE INDEX price_history_time_idx     ON price_history(recorded_at DESC);

-- +goose Down
DROP TABLE price_history;
