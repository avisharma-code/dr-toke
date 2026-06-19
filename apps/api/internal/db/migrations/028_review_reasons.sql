-- +goose NO TRANSACTION

-- +goose Up
-- terminology_review: product uses ordinary cannabis vocabulary (marijuana,
--   ganja, psychoactive) — shown but flagged, not hard-blocked.
-- category_uncertain: the classifier could not confidently pin the consumption
--   form (e.g. vape concentrate vs tincture) — needs a human to set it.
ALTER TYPE review_reason ADD VALUE IF NOT EXISTS 'terminology_review';
ALTER TYPE review_reason ADD VALUE IF NOT EXISTS 'category_uncertain';

-- +goose Down
-- (enum values cannot be removed in Postgres)
SELECT 1;
