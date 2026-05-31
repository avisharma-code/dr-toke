-- +goose Up
-- Additional brands from research. Vedi Herbals confirmed AYUSH certified,
-- 300+ products on their Shopify store. India Hemp and Co is nutrition-focused.
-- ZenonCo is integrative oncology cannabis platform. Hempstrol is Ayush-licensed.

INSERT INTO brands (slug, name, full_name, city, state, website_url, description, ayush, fssai, coa_available, highlight, approved, verified, last_verified)
VALUES
    (
        'vedi-herbals', 'Vedi Herbals', 'Vedi Herbals',
        NULL, NULL, 'https://vediherbals.com',
        'AYUSH-certified Ayurvedic cannabis medicines and hemp supplements. '
        '300+ products covering pain, sleep, anxiety, and general wellness. '
        'One of the larger Ayush-licensed manufacturers in India.',
        true, false, false, 'AYUSH certified, 300+ products', true, true, '2025-05-01'
    ),
    (
        'india-hemp-and-co', 'India Hemp and Co', 'India Hemp and Co',
        NULL, NULL, 'https://indiahempandco.com',
        'Hemp nutrition and wellness brand. Hemp protein powder, seeds, '
        'hemp hearts, pet products. Shopify direct-to-consumer store.',
        false, true, false, 'Hemp nutrition specialist', true, true, '2025-05-01'
    ),
    (
        'hempstrol', 'Hempstrol', 'Hempstrol',
        NULL, NULL, 'https://hempstrol.com',
        'Ayush-licensed cannabis/hemp wellness products. CBD oils, '
        'capsules and topicals for medical wellness applications.',
        true, false, false, 'Ayush licensed', true, true, '2025-05-01'
    ),
    (
        'zenonco', 'ZenonCo', 'ZenonCo',
        NULL, NULL, 'https://zenonco.io',
        'Integrative oncology platform with cannabis-based supportive care products. '
        'Works with cancer patients alongside conventional treatment.',
        true, false, false, 'Oncology-focused', true, true, '2025-05-01'
    ),
    (
        'cannazo', 'Cannazo', 'Cannazo',
        NULL, NULL, 'https://cannazo.com',
        'Cannabis wellness products. Found on CBDStore.in and aggregators.',
        true, false, false, NULL, true, false, '2025-05-01'
    ),
    (
        'hempstreet', 'HempStreet', 'HempStreet',
        NULL, NULL, 'https://hempstreet.in',
        'Ayurvedic cannabis formulations sold through doctor/clinic network. '
        'Products include Trailokya Vijaya Vati, Kameshwar Modaka. '
        'Not a DTC e-commerce store — requires doctor prescription.',
        true, false, false, 'Doctor-network distribution', true, true, '2025-05-01'
    )
ON CONFLICT (slug) DO UPDATE SET
    name = EXCLUDED.name, description = EXCLUDED.description,
    ayush = EXCLUDED.ayush, fssai = EXCLUDED.fssai,
    approved = EXCLUDED.approved, verified = EXCLUDED.verified,
    last_verified = EXCLUDED.last_verified;

-- Add direct scraper sources for new brands
INSERT INTO scrape_sources (slug, name, base_url, scrape_type, rate_limit_ms, trusted)
VALUES
    ('vedi-herbals',       'Vedi Herbals Direct',    'https://vediherbals.com',    'shopify',     2000, false),
    ('india-hemp-and-co',  'India Hemp and Co',      'https://indiahempandco.com', 'shopify',     2000, false),
    ('hempstrol',          'Hempstrol Direct',       'https://hempstrol.com',      'shopify',     2000, false),
    ('cannameds',          'CannaMeds India',        'https://cannameds.in',       'shopify',     2000, true)
ON CONFLICT (slug) DO UPDATE SET trusted = EXCLUDED.trusted;

-- Wire new brands to their sources
INSERT INTO brand_sources (brand_id, source_slug, brand_url, scrape_type, priority)
SELECT b.id, ss.slug, v.brand_url, ss.scrape_type, v.priority
FROM (VALUES
    ('vedi-herbals',      'vedi-herbals',      'https://vediherbals.com/collections/all',         'shopify', 1),
    ('vedi-herbals',      'cbdstore',          'https://cbdstore.in/collections/vendors?q=Vedi',  'shopify', 2),
    ('india-hemp-and-co', 'india-hemp-and-co', 'https://indiahempandco.com/collections/all',      'shopify', 1),
    ('hempstrol',         'hempstrol',         'https://hempstrol.com/collections/all',           'shopify', 1),
    ('hempstrol',         'cbdstore',          'https://cbdstore.in/collections/vendors?q=Hemp',  'shopify', 2),
    ('cannazo',           'cbdstore',          'https://cbdstore.in/collections/vendors?q=Cannaz','shopify', 2),
    ('cannazo',           'cbdshopofindia',    'https://cbdshopofindia.com/collections/vendors?q=Cannaz','shopify',2)
) AS v(brand_slug, source_slug, brand_url, scrape_type, priority)
JOIN brands b ON b.slug = v.brand_slug AND b.approved = true
JOIN scrape_sources ss ON ss.slug = v.source_slug
ON CONFLICT (brand_id, source_slug) DO UPDATE SET brand_url = EXCLUDED.brand_url, active = true;

-- +goose Down
DELETE FROM brand_sources WHERE brand_id IN (SELECT id FROM brands WHERE slug IN ('vedi-herbals','india-hemp-and-co','hempstrol','zenonco','cannazo','hempstreet'));
DELETE FROM brands WHERE slug IN ('vedi-herbals','india-hemp-and-co','hempstrol','zenonco','cannazo','hempstreet');
DELETE FROM scrape_sources WHERE slug IN ('vedi-herbals','india-hemp-and-co','hempstrol','cannameds');
