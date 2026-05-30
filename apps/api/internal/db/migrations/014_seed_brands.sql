-- +goose Up
-- Manually verified brands. Each one has been checked against:
--   Ayush: https://ayush.gov.in
--   FSSAI: https://foscos.fssai.gov.in
-- Do NOT add a brand here without verification. Unknown brands from the
-- scraper go through the review_queue (compliance_status = 'unknown_brand').
-- last_verified: date the compliance credentials were last manually confirmed.

INSERT INTO brands
    (slug, name, full_name, city, state, website_url, description,
     ayush, fssai, coa_available, highlight, approved, last_verified)
VALUES
    (
        'boheco', 'BOHECO', 'Bombay Hemp Company',
        'Mumbai', 'Maharashtra', 'https://boheco.com',
        'India''s pioneering hemp brand, founded 2013 and backed by Ratan Tata. '
        '39+ products across pain, sleep, stress, and nutrition. '
        'Ayush-approved by the Madhya Pradesh state department.',
        true, true, true, 'Ratan Tata invested', true, '2025-05-01'
    ),
    (
        'cannazo-india', 'Cannazo India', 'Cannazo India Pvt. Ltd.',
        'Mumbai', 'Maharashtra', 'https://cannazoindia.com',
        'First Indian medical cannabis company to appear on Shark Tank India. '
        'Nanotechnology for enhanced bioavailability. Prescription Vijaya products.',
        true, false, true, 'Shark Tank India', true, '2025-05-01'
    ),
    (
        'cure-by-design', 'Cure By Design', 'Cure By Design',
        'Bengaluru', 'Karnataka', 'https://curebydesign.in',
        'One of India''s most comprehensive hemp wellness portfolios: CBD oils, '
        'gummies, nutrition, Ayurvedic cannabis, and India''s most extensive pet CBD line. '
        'Ministry of Ayush licensed.',
        true, true, true, 'Largest pet CBD range', true, '2025-05-01'
    ),
    (
        'indie-extracts', 'Indie Extracts', 'Indie Extracts',
        'Mumbai', 'Maharashtra', 'https://indieextracts.com',
        'Built on 40+ years of aromatherapy heritage. Full-spectrum Vijaya leaf extract '
        'skincare and wellness products. GMP-certified, third-party tested.',
        true, false, true, 'Skincare-first approach', true, '2025-05-01'
    ),
    (
        'ananta-hemp-works', 'Ananta Hemp Works', 'Ananta Hemp Works',
        'Haridwar', 'Uttarakhand', 'https://itshemp.in/brand/ananta-hemp-works/',
        'Uttarakhand-based licensed hemp cultivator. Hemp seeds, protein, hearts, '
        'and seed oil. One of India''s largest licensed hemp growers.',
        false, true, true, 'Licensed farm, Uttarakhand', true, '2025-05-01'
    ),
    (
        'awshad', 'Awshad', 'Awshad',
        'Mumbai', 'Maharashtra', 'https://itshemp.in/brand/awshad/',
        'Ayurvedic cannabis formulations with clinical backing. '
        'CBD oils, topicals, and wellness products. Doctor consultation available.',
        true, false, true, 'Doctor consultation available', true, '2025-05-01'
    ),
    (
        'health-horizons', 'Health Horizons', 'Health Horizons',
        'Delhi', 'Delhi', 'https://itshemp.in/brand/health-horizons/',
        'Hemp-based nutrition and wellness. Seed oil, protein powder, and pain relief balms. '
        'One of the older FSSAI-compliant hemp nutrition brands.',
        false, true, false, 'Wide e-commerce availability', true, '2025-05-01'
    ),
    (
        'the-trost', 'The Trost', 'The Trost',
        'Delhi', 'Delhi', 'https://thetrost.com',
        'Cannabis-based Ayurvedic formulations. Strong editorial content covering '
        'legal guides and harm reduction. Prescription Vijaya products available.',
        true, false, true, 'Strong educational content', true, '2025-05-01'
    ),
    (
        'hemp-tribe', 'Hemp Tribe', 'Hemp Tribe',
        'Dharamsala', 'Himachal Pradesh', 'https://itshemp.in/brand/hemp-tribe/',
        'Himachal Pradesh-sourced hemp nutrition. Community-driven brand working '
        'directly with mountain farming communities. Transparent farm-to-product sourcing.',
        false, true, true, 'Direct farmer sourcing', true, '2025-05-01'
    ),
    (
        'noigra', 'Noigra', 'Noigra',
        'Bengaluru', 'Karnataka', 'https://itshemp.in/brand/noigra/',
        'Hemp-derived CBD and wellness products. Tinctures, topicals, and gummies. '
        'Third-party lab tested. Ayush-registered formulations.',
        true, false, true, 'COA on request', true, '2025-05-01'
    ),
    (
        'wholeleaf', 'Wholeleaf', 'Wholeleaf',
        'Delhi', 'Delhi', 'https://itshemp.in/brand/wholeleaf/',
        'Full-spectrum and broad-spectrum Vijaya formulations. '
        'Doctor-guided protocols. One of the few brands offering high-potency Vijaya extracts.',
        true, false, true, 'Doctor-guided protocols', true, '2025-05-01'
    ),
    (
        'hempbuti', 'Hempbuti', 'Hempbuti',
        'Dehradun', 'Uttarakhand', 'https://itshemp.in/brand/hempbuti/',
        'Uttarakhand hemp nutrition brand. Affordable hemp seeds, seed oil, '
        'and protein powder. Good entry-level choice. FSSAI compliant.',
        false, true, false, 'Budget-accessible', true, '2025-05-01'
    )
ON CONFLICT (slug) DO UPDATE SET
    name         = EXCLUDED.name,
    ayush        = EXCLUDED.ayush,
    fssai        = EXCLUDED.fssai,
    coa_available = EXCLUDED.coa_available,
    approved     = EXCLUDED.approved,
    last_verified = EXCLUDED.last_verified;

-- +goose Down
DELETE FROM brands WHERE slug IN (
    'boheco','cannazo-india','cure-by-design','indie-extracts',
    'ananta-hemp-works','awshad','health-horizons','the-trost',
    'hemp-tribe','noigra','wholeleaf','hempbuti'
);
