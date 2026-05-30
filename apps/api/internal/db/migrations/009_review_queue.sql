-- +goose Up

CREATE TYPE review_status AS ENUM ('pending', 'approved', 'rejected');
CREATE TYPE review_reason AS ENUM (
    'unknown_brand',
    'price_anomaly',
    'compliance_uncertain',
    'duplicate_candidate',
    'image_issue',
    'manual'
);

CREATE TABLE review_queue (
    id              uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    raw_product_id  uuid          REFERENCES raw_products(id),
    cluster_id      uuid          REFERENCES product_clusters(id),
    reason          review_reason NOT NULL,
    reason_detail   text,
    status          review_status NOT NULL DEFAULT 'pending',
    reviewed_by     text,
    reviewed_at     timestamptz,
    created_at      timestamptz   NOT NULL DEFAULT now()
);

CREATE INDEX review_queue_pending_idx ON review_queue(status) WHERE status = 'pending';

-- +goose Down
DROP TABLE review_queue;
DROP TYPE review_reason;
DROP TYPE review_status;
