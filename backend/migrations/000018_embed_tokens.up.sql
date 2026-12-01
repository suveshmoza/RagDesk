CREATE TABLE IF NOT EXISTS embed_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    token_prefix TEXT NOT NULL,
    allowed_origins TEXT[] NOT NULL DEFAULT '{}',
    rate_limit_per_minute INT NOT NULL DEFAULT 30 CHECK (rate_limit_per_minute > 0),
    created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT embed_tokens_name_not_blank CHECK (length(trim(name)) > 0),
    CONSTRAINT embed_tokens_prefix_not_blank CHECK (length(trim(token_prefix)) > 0)
);

CREATE INDEX IF NOT EXISTS embed_tokens_org_id_created_at_idx
    ON embed_tokens (org_id, created_at DESC);

ALTER TABLE queries
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE queries
    DROP CONSTRAINT IF EXISTS queries_origin_check;

ALTER TABLE queries
    ADD CONSTRAINT queries_origin_check CHECK (origin IN ('live', 'eval', 'embed'));

ALTER TABLE queries
    ADD COLUMN IF NOT EXISTS embed_token_id UUID REFERENCES embed_tokens(id) ON DELETE SET NULL;

ALTER TABLE queries
    DROP CONSTRAINT IF EXISTS queries_actor_check;

ALTER TABLE queries
    ADD CONSTRAINT queries_actor_check CHECK (
        (origin = 'embed' AND user_id IS NULL AND embed_token_id IS NOT NULL)
        OR (origin IN ('live', 'eval') AND user_id IS NOT NULL)
    );

CREATE INDEX IF NOT EXISTS queries_org_id_embed_token_id_idx
    ON queries (org_id, embed_token_id)
    WHERE embed_token_id IS NOT NULL;
