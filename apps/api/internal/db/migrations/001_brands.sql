-- +goose Up

CREATE TABLE brands (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             text        UNIQUE NOT NULL,
    name             text        NOT NULL,
    full_name        text,
    city             text,
    state            text,
    website_url      text,
    description      text,
    ayush            boolean     NOT NULL DEFAULT false,
    fssai            boolean     NOT NULL DEFAULT false,
    ayush_reg_number text,
    fssai_license    text,
    coa_available    boolean     NOT NULL DEFAULT false,
    highlight        text,
    approved         boolean     NOT NULL DEFAULT false,
    last_verified    date,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX brands_approved_idx ON brands(approved) WHERE approved = true;

-- +goose Down
DROP TABLE brands;
