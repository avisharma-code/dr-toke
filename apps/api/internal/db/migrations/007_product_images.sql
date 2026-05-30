-- +goose Up

CREATE TABLE product_images (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    cluster_id     uuid        NOT NULL REFERENCES product_clusters(id) ON DELETE CASCADE,
    sha256         text        UNIQUE NOT NULL,
    phash          text,
    minio_key      text        NOT NULL,
    thumbnail_key  text,
    width          int,
    height         int,
    source_url     text,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_images_cluster_idx ON product_images(cluster_id);
CREATE INDEX product_images_phash_idx   ON product_images(phash) WHERE phash IS NOT NULL;

-- +goose Down
DROP TABLE product_images;
