-- +goose Up
--
-- Reference content that used to live as hardcoded TypeScript in packages/data
-- (STATES, ROA_METHODS, AGGREGATORS) now lives here so it can SELF-CORRECT:
--
--   * link_status / link_checked_at / link_failures — a periodic job HTTP-checks
--     every external URL we publish (state excise portals, aggregator sites).
--     Dead links drop off the public API automatically instead of 404-ing users.
--   * last_verified + verify_interval_days — rows announce when they go STALE so
--     an analyst knows the legal/compliance data needs re-checking. Computed at
--     query time; the frontend shows a "needs re-verification" indicator.
--   * derived_*_count — aggregator brand/product counts are recomputed from our
--     own catalogue (where we scrape that source) instead of a frozen "3500+".
--
-- Resolution mirrors the catalogue's review_queue flow: admin /admin/reference
-- endpoints re-verify a row (bump last_verified, fix the URL), clearing the flag.

-- ── States ───────────────────────────────────────────────────────────────────
CREATE TABLE states (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                text        UNIQUE NOT NULL,
    name                text        NOT NULL,
    status              text        NOT NULL
                          CHECK (status IN ('legal','tolerated','grey','limited','illegal')),
    bhang_shops         text        NOT NULL DEFAULT '0',
    detail              text        NOT NULL,
    excise_url          text,
    notes               text,
    featured            boolean     NOT NULL DEFAULT false,
    display_order       int         NOT NULL DEFAULT 100,
    last_verified       date        NOT NULL DEFAULT CURRENT_DATE,
    verify_interval_days int        NOT NULL DEFAULT 180,
    -- self-correction: link health of excise_url
    link_status         text        NOT NULL DEFAULT 'unknown'
                          CHECK (link_status IN ('unknown','ok','redirect','broken','no_url')),
    link_checked_at     timestamptz,
    link_failures       int         NOT NULL DEFAULT 0,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

INSERT INTO states
    (slug, name, status, bhang_shops, detail, excise_url, notes, featured, display_order, last_verified)
VALUES
    ('delhi-ncr', 'Delhi NCR', 'legal', 'Limited',
     'Bhang licensed under Delhi Excise. Government-authorized shops in older neighborhoods near major temples. Year-round availability. Hemp wellness products sold separately via Ayush brand stockists.',
     'https://excise.delhi.gov.in', NULL, true, 0, DATE '2025-05-01'),
    ('uttar-pradesh', 'Uttar Pradesh', 'legal', '100+',
     'Government bhang shops across Varanasi, Lucknow, Allahabad, and all major pilgrimage towns. Highest density of legal bhang retail in India. Excise-licensed vendors source from government godowns only.',
     'https://excise.up.gov.in', NULL, false, 10, DATE '2025-05-01'),
    ('rajasthan', 'Rajasthan', 'legal', '80+',
     'Widely available in Jaipur, Jaisalmer, Pushkar, and Jodhpur. Government-licensed bhang lassi shops integrated with tourism culture. Holi season sees peak availability and consumption.',
     NULL, NULL, false, 20, DATE '2025-05-01'),
    ('madhya-pradesh', 'Madhya Pradesh', 'legal', '50+',
     'Legal under government regulation. Licensed bhang shops in multiple cities. Also the state that approved BOHECO''s Ayush registration — most advanced state for hemp Ayush licensing.',
     NULL, NULL, false, 30, DATE '2025-05-01'),
    ('uttarakhand', 'Uttarakhand', 'legal', 'Pilot',
     'First state to license industrial hemp cultivation commercially (2017). Below 0.3% THC threshold. Most progressive state for hemp innovation — multiple brands grow and manufacture here. Growing wellness retail.',
     NULL, NULL, false, 40, DATE '2025-05-01'),
    ('odisha', 'Odisha', 'legal', '30+',
     'Long tradition of legal cannabis consumption including bhang. Government-regulated shops across multiple cities. State excise licenses both production and sale.',
     NULL, NULL, false, 50, DATE '2025-05-01'),
    ('himachal-pradesh', 'Himachal Pradesh', 'tolerated', 'Traditional',
     'Traditional consumption tolerated in mountain communities with deep cultural heritage. Hemp cultivation being explored for industrial and medicinal use. Not formally regulated like UP or Rajasthan.',
     NULL, NULL, false, 60, DATE '2025-05-01'),
    ('maharashtra', 'Maharashtra', 'grey', '0',
     'Hemp CBD products in regulatory grey zone. No licensed bhang retail. Industrial hemp import allowed. CBD wellness brands operate via Ayush framework. NDPS enforcement varies significantly by district.',
     NULL,
     'Several major brands (BOHECO, Cannazo, Cure By Design, Indie Extracts) are headquartered here despite the grey zone.',
     false, 70, DATE '2025-05-01'),
    ('karnataka', 'Karnataka', 'grey', '0',
     'Growing wellness retail presence in Bengaluru via Ayush-registered brands. No bhang licensing. Enforcement inconsistent. Multiple hemp brands headquartered in Bengaluru.',
     NULL, NULL, false, 80, DATE '2025-05-01'),
    ('punjab', 'Punjab', 'limited', 'Festival only',
     'Bhang thandai sold in some licensed stores during Holi and Maha Shivaratri only. Not available year-round. Stricter NDPS enforcement outside festival periods.',
     NULL, NULL, false, 90, DATE '2025-05-01');

-- states with no excise_url start as 'no_url' so the health job skips them
UPDATE states SET link_status = 'no_url' WHERE excise_url IS NULL;

CREATE INDEX states_order_idx ON states(display_order, name);

-- ── Routes of administration ────────────────────────────────────────────────
CREATE TABLE roa_methods (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text        UNIQUE NOT NULL,
    method          text        NOT NULL,
    onset           text        NOT NULL,
    duration        text        NOT NULL,
    bioavailability text        NOT NULL,
    pros            text[]      NOT NULL DEFAULT '{}',
    cons            text[]      NOT NULL DEFAULT '{}',
    best_for        text[]      NOT NULL DEFAULT '{}',
    warning_note    text,
    display_order   int         NOT NULL DEFAULT 100,
    last_verified   date        NOT NULL DEFAULT CURRENT_DATE,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

INSERT INTO roa_methods
    (slug, method, onset, duration, bioavailability, pros, cons, best_for, warning_note, display_order)
VALUES
    ('smoking-vaping', 'Smoking / Vaping', '1–5 min', '1–3 hrs', '~30%',
     ARRAY['Fastest onset of any method','Real-time dose titration','Immediate relief assessment'],
     ARRAY['Lung irritation over time','Short duration requires redosing','Social stigma in India','Smell'],
     ARRAY['Acute pain episodes','Experienced users','Situations needing rapid onset'],
     'Combustion creates byproducts. Vaping is lower harm than smoking but not zero harm.', 10),
    ('edibles-capsules', 'Edibles / Capsules', '30–120 min', '4–8 hrs', '~6–20%',
     ARRAY['Longest duration of any method','Discreet, no smell','No lung involvement','Precise dosing with capsules'],
     ARRAY['Very slow onset — #1 cause of accidental overconsumption','Variable absorption affected by food intake','Liver-processed, producing 11-OH-THC (stronger effect)','Hard to reverse if too much taken'],
     ARRAY['Chronic pain management','Sleep disorders','Long-duration sustained relief','Daytime microdosing'],
     'GOLDEN RULE: Start at 2.5–5mg. Wait 2 full hours before considering more. Never double-dose because ''nothing happened''.', 20),
    ('sublingual-oil', 'Sublingual Oil / Tincture', '15–45 min', '2–6 hrs', '~20–35%',
     ARRAY['Faster than edibles','Drop-by-drop dose control','No combustion','Consistent absorption'],
     ARRAY['Taste can be unpleasant (carrier oil dependent)','Requires 60–90 seconds held under tongue','Dose adjustment takes 30+ minutes to assess'],
     ARRAY['Daily wellness regimen','Anxiety management','Pain management','Clinical use with physician oversight'],
     NULL, 30),
    ('topical', 'Topical (Balm / Cream)', '15–60 min', '2–4 hrs', 'Local only',
     ARRAY['Zero psychoactive effect','Targeted local relief','Completely beginner-safe','No systemic risk'],
     ARRAY['Does not enter bloodstream','Limited to application site only','Ineffective for systemic conditions'],
     ARRAY['Joint and muscle pain','Post-workout recovery','Skin conditions','Arthritis','Anyone wanting zero psychoactivity'],
     NULL, 40),
    ('beverages', 'Beverages (Bhang / Thandai)', '45–120 min', '4–10 hrs', '~6–20%',
     ARRAY['Deeply embedded in Indian cultural tradition','Social consumption context','Accessible at legal government shops','Often fat-infused (higher absorption)'],
     ARRAY['Hardest to dose accurately of all methods','Potency varies wildly between vendors and batches','Festival context encourages overconsumption','Very long duration can catch people off-guard'],
     ARRAY['Cultural and festival context','Experienced users in social settings'],
     'Half a glass maximum for beginners. Bhang potency varies enormously — government shop bhang is typically weaker than private preparations. Always eat beforehand.', 50);

CREATE INDEX roa_methods_order_idx ON roa_methods(display_order);

-- ── Aggregators / marketplaces ──────────────────────────────────────────────
-- source_slug links an aggregator to scrape_sources; when set, brand/product
-- counts are recomputed live from our catalogue by the reference-health job.
CREATE TABLE aggregators (
    id                   uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                 text        UNIQUE NOT NULL,
    name                 text        NOT NULL,
    url                  text        NOT NULL,
    description          text        NOT NULL,
    source_slug          text        REFERENCES scrape_sources(slug),
    brand_count_label    text,       -- fallback when no live source
    product_count_label  text,
    derived_brand_count   int,       -- recomputed from our DB when source_slug set
    derived_product_count int,
    featured             boolean     NOT NULL DEFAULT false,
    display_order        int         NOT NULL DEFAULT 100,
    active               boolean     NOT NULL DEFAULT true,
    last_verified        date        NOT NULL DEFAULT CURRENT_DATE,
    verify_interval_days int         NOT NULL DEFAULT 180,
    link_status          text        NOT NULL DEFAULT 'unknown'
                          CHECK (link_status IN ('unknown','ok','redirect','broken','no_url')),
    link_checked_at      timestamptz,
    link_failures        int         NOT NULL DEFAULT 0,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

INSERT INTO aggregators
    (slug, name, url, description, source_slug, brand_count_label, product_count_label, display_order)
VALUES
    ('itshemp', 'ItsHemp', 'https://itshemp.in',
     'India''s largest hemp and cannabis marketplace, spanning oils, edibles, topicals, and wellness.',
     'itshemp', '80+', '3500+', 10),
    ('cbdstore-india', 'CBD Store India', 'https://cbdstore.in',
     'Medical cannabis focus. Prescription-based product sales. Wide brand selection including Cannabryl, Magiccann, Cannazo.',
     'cbdstore', NULL, NULL, 20),
    ('cannameds-india', 'CannaMeds India', 'https://cannameds.in',
     'Medical cannabis products with doctor consultation services integrated.',
     'cannameds', NULL, NULL, 30);

CREATE INDEX aggregators_order_idx ON aggregators(display_order) WHERE active = true;

-- +goose Down
DROP TABLE aggregators;
DROP TABLE roa_methods;
DROP TABLE states;
