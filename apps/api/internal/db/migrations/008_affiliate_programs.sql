-- +goose Up

CREATE TABLE affiliate_programs (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    source_slug     text        UNIQUE NOT NULL,
    program_name    text        NOT NULL,
    network         text        NOT NULL DEFAULT 'direct',
    tracking_param  text,
    tracking_value  text,
    url_template    text,
    commission_pct  numeric,
    active          boolean     NOT NULL DEFAULT false,
    added_at        timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE product_listings
    ADD CONSTRAINT product_listings_affiliate_program_fk
    FOREIGN KEY (affiliate_program_id) REFERENCES affiliate_programs(id);

-- +goose Down
ALTER TABLE product_listings DROP CONSTRAINT product_listings_affiliate_program_fk;
DROP TABLE affiliate_programs;
