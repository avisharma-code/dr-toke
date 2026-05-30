-- +goose Up

CREATE TABLE purchase_tokens (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash   text        UNIQUE NOT NULL,
    cluster_id   uuid        NOT NULL REFERENCES product_clusters(id),
    listing_id   uuid        REFERENCES product_listings(id),
    purchased    boolean     NOT NULL DEFAULT false,
    claimed      boolean     NOT NULL DEFAULT false,
    claimed_by   text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    purchased_at timestamptz,
    claimed_at   timestamptz,
    expires_at   timestamptz NOT NULL DEFAULT now() + interval '90 days'
);

CREATE INDEX purchase_tokens_hash_idx    ON purchase_tokens(token_hash);
CREATE INDEX purchase_tokens_expiry_idx  ON purchase_tokens(expires_at) WHERE claimed = false;

-- +goose Down
DROP TABLE purchase_tokens;
