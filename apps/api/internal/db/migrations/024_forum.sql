-- +goose Up

-- Forum posts: written by the editorial team (admin-only write). Anyone reads/comments.
CREATE TABLE forum_posts (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug         text        UNIQUE NOT NULL,
    title        text        NOT NULL,
    body         text        NOT NULL,   -- markdown
    author_note  text,                   -- e.g. "Dr Toke Editorial"
    published    boolean     NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    meta_desc    text,
    tags         text[]      NOT NULL DEFAULT '{}'
);

CREATE INDEX forum_posts_published_idx ON forum_posts(published, created_at DESC) WHERE published = true;

-- Comments: on either a forum_post OR a product_cluster. Exactly one target.
CREATE TABLE comments (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id          uuid        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    post_id             uuid        REFERENCES forum_posts(id) ON DELETE CASCADE,
    cluster_id          uuid        REFERENCES product_clusters(id) ON DELETE CASCADE,
    body                text        NOT NULL CHECK (char_length(body) BETWEEN 10 AND 1000),
    verified_purchase   boolean     NOT NULL DEFAULT false,
    purchase_token_id   uuid        REFERENCES purchase_tokens(id) ON DELETE SET NULL,
    deleted             boolean     NOT NULL DEFAULT false,
    deleted_by_admin    boolean     NOT NULL DEFAULT false,
    created_at          timestamptz NOT NULL DEFAULT now(),
    rating              smallint    CHECK (rating BETWEEN 1 AND 5),
    CONSTRAINT comment_has_one_target CHECK (
        (post_id IS NOT NULL AND cluster_id IS NULL) OR
        (post_id IS NULL AND cluster_id IS NOT NULL)
    )
);

CREATE INDEX comments_post_idx     ON comments(post_id, created_at DESC)    WHERE post_id IS NOT NULL    AND deleted = false;
CREATE INDEX comments_cluster_idx  ON comments(cluster_id, created_at DESC) WHERE cluster_id IS NOT NULL AND deleted = false;
CREATE INDEX comments_account_idx  ON comments(account_id);

-- +goose Down
DROP TABLE comments;
DROP TABLE forum_posts;
