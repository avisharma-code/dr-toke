-- +goose Up
-- Seed brand_sources: maps each approved brand to every source it appears on.
-- Priority 1 = brand's own direct site | Priority 2 = aggregator

INSERT INTO brand_sources (brand_id, source_slug, brand_url, scrape_type, priority)
SELECT b.id, ss.slug, url_map.brand_url, ss.scrape_type, url_map.priority
FROM (VALUES
    -- BOHECO
    ('boheco', 'boheco',         'https://boheco.com/collections/all',                          'shopify',     1),
    ('boheco', 'itshemp',        'https://itshemp.in/brand/boheco/',                            'woocommerce', 2),
    ('boheco', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=BOHECO',            'shopify',     2),
    ('boheco', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/vendors?q=Boheco',     'shopify',     2),
    -- Cannazo India
    ('cannazo-india', 'itshemp',        'https://itshemp.in/brand/cannazo-india/',              'woocommerce', 2),
    ('cannazo-india', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=Cannazo',    'shopify',     2),
    -- Cure By Design
    ('cure-by-design', 'cure-by-design', 'https://curebydesign.in/shop/',                      'woocommerce', 1),
    ('cure-by-design', 'itshemp',        'https://itshemp.in/brand/cure-by-design/',            'woocommerce', 2),
    ('cure-by-design', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=Cure+By+Design', 'shopify', 2),
    -- Indie Extracts
    ('indie-extracts', 'indie-extracts', 'https://indieextracts.com/collections/all',           'shopify',     1),
    ('indie-extracts', 'itshemp',        'https://itshemp.in/brand/indie-extracts/',            'woocommerce', 2),
    ('indie-extracts', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=Indie',     'shopify',     2),
    ('indie-extracts', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/all',          'shopify',     2),
    -- The Trost
    ('the-trost', 'the-trost',   'https://thetrost.com/collections/all',                       'shopify',     1),
    ('the-trost', 'cbdstore',    'https://cbdstore.in/collections/vendors?q=The+Trost',        'shopify',     2),
    -- Magiccann
    ('magiccann', 'magiccann',   'https://magiccann.in/shop/',                                 'woocommerce', 1),
    ('magiccann', 'itshemp',     'https://itshemp.in/brand/magiccann/',                        'woocommerce', 2),
    ('magiccann', 'cbdstore',    'https://cbdstore.in/collections/vendors?q=Magiccann',        'shopify',     2),
    -- Cannabryl
    ('cannabryl', 'cannabryl',   'https://www.cannabryl.com/products/',                        'custom',      1),
    ('cannabryl', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/vendors?q=Cannabryl', 'shopify', 2),
    -- India Hemp Organics
    ('india-hemp-organics', 'india-hemp-organics', 'https://indiahemporganics.com/collections/all', 'shopify', 1),
    -- Awshad
    ('awshad', 'itshemp',        'https://itshemp.in/brand/awshad/',                           'woocommerce', 2),
    ('awshad', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=Awshad',           'shopify',     2),
    -- Ananta Hemp Works
    ('ananta-hemp-works', 'itshemp', 'https://itshemp.in/brand/ananta-hemp-works/',            'woocommerce', 2),
    -- Health Horizons
    ('health-horizons', 'itshemp', 'https://itshemp.in/brand/health-horizons/',               'woocommerce', 2),
    -- Hemp Tribe
    ('hemp-tribe', 'itshemp',    'https://itshemp.in/brand/hemp-tribe/',                       'woocommerce', 2),
    -- Noigra
    ('noigra', 'itshemp',        'https://itshemp.in/brand/noigra/',                           'woocommerce', 2),
    -- Wholeleaf
    ('wholeleaf', 'itshemp',     'https://itshemp.in/brand/wholeleaf/',                        'woocommerce', 2),
    -- Hempbuti
    ('hempbuti', 'itshemp',      'https://itshemp.in/brand/hempbuti/',                         'woocommerce', 2),
    -- Qurist
    ('qurist', 'cbdstore',       'https://cbdstore.in/collections/vendors?q=Qurist',           'shopify',     2),
    ('qurist', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/vendors?q=Qurist',    'shopify',     2),
    -- Medicann
    ('medicann', 'itshemp',      'https://itshemp.in/brand/medicann/',                         'woocommerce', 2),
    ('medicann', 'cbdstore',     'https://cbdstore.in/collections/vendors?q=Medicann',         'shopify',     2),
    -- Monks Hemp
    ('monks-hemp', 'cbdstore',   'https://cbdstore.in/collections/vendors?q=Monks',            'shopify',     2),
    ('monks-hemp', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/vendors?q=Monks', 'shopify',    2),
    -- Calmosis
    ('calmosis', 'cbdshopofindia', 'https://cbdshopofindia.com/collections/vendors?q=Calmosis', 'shopify',   2)
) AS url_map(brand_slug, source_slug, brand_url, scrape_type, priority)
JOIN brands b       ON b.slug  = url_map.brand_slug  AND b.approved = true
JOIN scrape_sources ss ON ss.slug = url_map.source_slug
ON CONFLICT (brand_id, source_slug) DO UPDATE SET
    brand_url  = EXCLUDED.brand_url,
    priority   = EXCLUDED.priority,
    active     = true;

-- +goose Down
DELETE FROM brand_sources;
