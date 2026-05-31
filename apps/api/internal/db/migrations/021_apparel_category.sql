-- +goose NO TRANSACTION

-- +goose Up
ALTER TYPE product_category ADD VALUE IF NOT EXISTS 'apparel' BEFORE 'other';

-- +goose Down
-- (enum values cannot be removed in Postgres)
SELECT 1;
