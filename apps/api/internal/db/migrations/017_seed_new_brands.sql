-- +goose Up
-- New brands confirmed by deep research (May 2025).
-- Compliance credentials marked as claimed (on-site claim) vs verified (portal-checked).
-- All THC-dominant brands flagged — their products will have prescription_required=true.

INSERT INTO brands
    (slug, name, full_name, city, state, website_url, description,
     ayush, fssai, coa_available, highlight, approved, last_verified)
VALUES
    (
        'magiccann', 'Magiccann', 'Magiccann',
        'Madhya Pradesh', 'Madhya Pradesh', 'https://magiccann.in',
        'Full-spectrum cannabis extracts, RSO paste, broad-spectrum CBD oils, and THC/CBD '
        'gummies. Claims Ayush manufacturing licenses (MP state). THC products require '
        'prescription. Active WooCommerce store.',
        true, false, false,
        'RSO + THC gummies, Ayush-claimed', true, '2025-05-01'
    ),
    (
        'cannabryl', 'Cannabryl', 'Indogenix Biosciences LLP',
        'Madhya Pradesh', 'Madhya Pradesh', 'https://www.cannabryl.com',
        'THC-dominant and CBD/CBN formulations from Indogenix Biosciences LLP. '
        'High-potency Vijaya extract products including 1667mg THC tinctures. '
        'Requires doctor prescription. WhatsApp-first ordering model.',
        true, false, false,
        'High-potency THC/CBD, prescription model', true, '2025-05-01'
    ),
    (
        'india-hemp-organics', 'India Hemp Organics', 'India Hemp Organics',
        'Bengaluru', 'Karnataka', 'https://indiahemporganics.com',
        'Sells under CannaBliss sub-brand. CBD oils for stress/sleep/pain/balance, '
        'topicals, and hemp nutrition (hemp hearts, protein, seed oil, protein bars). '
        '₹2.4Cr FY24 revenue. Doctor-backed claims, Ayurvedic positioning.',
        true, false, true,
        'CannaBliss sub-brand, doctor-backed', true, '2025-05-01'
    ),
    (
        'qurist', 'Qurist', 'Qurist',
        NULL, NULL, 'https://qurist.in',
        'Precision-dosed CBD oils and wellness products. Stocked by CBDStore.in '
        'and CBD Shop of India. Clinical-grade positioning.',
        true, false, false,
        'Precision dosing', true, '2025-05-01'
    ),
    (
        'medicann', 'Medicann', 'Medicann',
        NULL, NULL, 'https://medicann.in',
        'Medical cannabis capsules and extracts. Found across ItsHemp, CBDStore.in, '
        'and CBD Shop of India. Cannabis leaf extract focus.',
        true, false, false,
        'Medical cannabis capsules', true, '2025-05-01'
    ),
    (
        'monks-hemp', 'Monks Hemp', 'Monks Hemp',
        NULL, NULL, NULL,
        'CBD oils and wellness products stocked by CBDStore.in and CBD Shop of India.',
        true, false, false,
        'Multi-aggregator presence', true, '2025-05-01'
    ),
    (
        'calmosis', 'Calmosis', 'Calmosis',
        NULL, NULL, NULL,
        'Pet CBD and human CBD tinctures. Dog Mantra CBD Oil (2000mg) and sleep '
        'formulations. Found on CBD Shop of India. Ayush licensing claimed.',
        true, false, false,
        'Pet CBD specialist', true, '2025-05-01'
    )
ON CONFLICT (slug) DO UPDATE SET
    name          = EXCLUDED.name,
    description   = EXCLUDED.description,
    ayush         = EXCLUDED.ayush,
    fssai         = EXCLUDED.fssai,
    approved      = EXCLUDED.approved,
    last_verified = EXCLUDED.last_verified;

-- +goose Down
DELETE FROM brands WHERE slug IN (
    'magiccann','cannabryl','india-hemp-organics',
    'qurist','medicann','monks-hemp','calmosis'
);
