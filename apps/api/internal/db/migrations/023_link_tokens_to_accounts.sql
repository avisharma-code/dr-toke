-- +goose Up

-- Link a claimed purchase token to the account that claimed it.
-- This is what makes a comment a "Verified Purchase".
ALTER TABLE purchase_tokens ADD COLUMN claimed_account_id uuid REFERENCES accounts(id) ON DELETE SET NULL;

CREATE INDEX purchase_tokens_claimed_account_idx
    ON purchase_tokens(claimed_account_id, cluster_id)
    WHERE claimed_account_id IS NOT NULL;

-- +goose Down
ALTER TABLE purchase_tokens DROP COLUMN claimed_account_id;
