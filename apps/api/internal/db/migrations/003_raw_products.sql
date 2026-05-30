-- +goose Up

CREATE TABLE raw_products (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    source_slug         text        NOT NULL,
    source_url          text        NOT NULL,
    source_sku          text,
    raw_name            text        NOT NULL,
    raw_brand           text,
    raw_price           text,
    raw_description     text,
    raw_image_url       text,
    raw_category        text,
    raw_data            jsonb,
    normalised          boolean     NOT NULL DEFAULT false,
    compliance_checked  boolean     NOT NULL DEFAULT false,
    scraped_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (source_slug, source_url)
);

CREATE INDEX raw_products_normalised_idx    ON raw_products(normalised)          WHERE normalised         = false;
CREATE INDEX raw_products_compliance_idx    ON raw_products(compliance_checked)  WHERE compliance_checked = false;
CREATE INDEX raw_products_source_idx        ON raw_products(source_slug);

-- +goose Down
DROP TABLE raw_products;
