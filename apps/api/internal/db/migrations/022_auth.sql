-- +goose Up

-- Pseudonymous accounts. NO email, NO phone, NO name, NO IP — ever.
CREATE TABLE accounts (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    handle        text        UNIQUE NOT NULL,
    handle_lower  text        UNIQUE NOT NULL GENERATED ALWAYS AS (lower(handle)) STORED,
    password_hash text        NOT NULL,         -- argon2id encoded string
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now(),
    banned        boolean     NOT NULL DEFAULT false,
    ban_reason    text
);

CREATE TABLE refresh_tokens (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id   uuid        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    token_hash   text        UNIQUE NOT NULL,   -- sha256 of the opaque token
    expires_at   timestamptz NOT NULL DEFAULT now() + interval '30 days',
    created_at   timestamptz NOT NULL DEFAULT now(),
    revoked      boolean     NOT NULL DEFAULT false
);

CREATE INDEX refresh_tokens_account_idx ON refresh_tokens(account_id);
CREATE INDEX refresh_tokens_expiry_idx  ON refresh_tokens(expires_at) WHERE revoked = false;

-- +goose Down
DROP TABLE refresh_tokens;
DROP TABLE accounts;
