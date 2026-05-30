-- +goose Up

CREATE TABLE scrape_sources (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text        UNIQUE NOT NULL,
    name           text        NOT NULL,
    base_url       text        NOT NULL,
    active         boolean     NOT NULL DEFAULT true,
    scrape_type    text        NOT NULL DEFAULT 'colly',
    rate_limit_ms  int         NOT NULL DEFAULT 2000,
    created_at     timestamptz NOT NULL DEFAULT now()
);

INSERT INTO scrape_sources (slug, name, base_url, scrape_type, rate_limit_ms) VALUES
    ('itshemp',   'ItsHemp',         'https://itshemp.in',   'colly', 2000),
    ('cbdstore',  'CBD Store India',  'https://cbdstore.in',  'colly', 2000),
    ('cannameds', 'CannaMeds India',  'https://cannameds.in', 'colly', 2000);

-- +goose Down
DROP TABLE scrape_sources;
