-- +goose Up

-- Maps each brand to every source it appears on, with priority.
-- priority 1 = brand's own direct site (canonical data, best affiliate terms)
-- priority 2 = aggregator/marketplace (price comparison signal)
CREATE TABLE brand_sources (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    brand_id      uuid        NOT NULL REFERENCES brands(id) ON DELETE CASCADE,
    source_slug   text        NOT NULL REFERENCES scrape_sources(slug),
    brand_url     text        NOT NULL, -- entry point for this brand on this source
    scrape_type   text        NOT NULL DEFAULT 'shopify', -- 'shopify' | 'woocommerce' | 'custom'
    priority      int         NOT NULL DEFAULT 2,
    active        boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (brand_id, source_slug)
);

CREATE INDEX brand_sources_source_idx   ON brand_sources(source_slug);
CREATE INDEX brand_sources_priority_idx ON brand_sources(priority, active) WHERE active = true;

-- Add remaining aggregator + direct brand sources to scrape_sources
INSERT INTO scrape_sources (slug, name, base_url, scrape_type, rate_limit_ms) VALUES
    ('boheco',              'BOHECO Direct',           'https://boheco.com',              'shopify',     2000),
    ('indie-extracts',      'Indie Extracts Direct',   'https://indieextracts.com',       'shopify',     2000),
    ('the-trost',           'The Trost Direct',        'https://thetrost.com',            'shopify',     2000),
    ('india-hemp-organics', 'India Hemp Organics',     'https://indiahemporganics.com',   'shopify',     2000),
    ('magiccann',           'Magiccann Direct',        'https://magiccann.in',            'woocommerce', 2000),
    ('cure-by-design',      'Cure By Design Direct',   'https://curebydesign.in',         'woocommerce', 2000),
    ('cannabryl',           'Cannabryl Direct',        'https://www.cannabryl.com',       'custom',      2000),
    ('cbdstore',            'CBDStore.in',             'https://cbdstore.in',             'shopify',     2000),
    ('cbdshopofindia',      'CBD Shop of India',       'https://cbdshopofindia.com',      'shopify',     2000)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
DROP TABLE brand_sources;
DELETE FROM scrape_sources WHERE slug IN (
    'boheco','indie-extracts','the-trost','india-hemp-organics',
    'magiccann','cure-by-design','cannabryl','cbdstore','cbdshopofindia'
);
