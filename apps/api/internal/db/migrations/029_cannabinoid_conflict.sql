-- +goose NO TRANSACTION

-- +goose Up
-- cannabinoid_conflict: the text shows a THC:CBD ratio (both cannabinoids in
-- play) but extraction resolved to a single cannabinoid — contradictory label,
-- needs a human to set the true split rather than shipping a wrong number.
ALTER TYPE review_reason ADD VALUE IF NOT EXISTS 'cannabinoid_conflict';

-- +goose Down
-- (enum values cannot be removed in Postgres)
SELECT 1;
