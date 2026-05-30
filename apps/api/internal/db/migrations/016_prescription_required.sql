-- +goose Up

-- prescription_required: true for THC-dominant / Vijaya products that require
-- a doctor's prescription under state Ayush licensing. These are displayed
-- differently in the catalogue (no affiliate link, "consult doctor" CTA).
ALTER TABLE product_clusters
    ADD COLUMN prescription_required boolean NOT NULL DEFAULT false;

-- Also flag on raw_products so the normaliser can set it
ALTER TABLE raw_products
    ADD COLUMN norm_prescription_required boolean NOT NULL DEFAULT false;

CREATE INDEX product_clusters_rx_idx ON product_clusters(prescription_required)
    WHERE prescription_required = true;

-- +goose Down
ALTER TABLE product_clusters      DROP COLUMN prescription_required;
ALTER TABLE raw_products          DROP COLUMN norm_prescription_required;
