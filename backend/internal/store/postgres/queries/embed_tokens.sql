-- name: CreateEmbedToken :one
INSERT INTO embed_tokens (
  org_id, name, token_hash, token_prefix, allowed_origins, rate_limit_per_minute, created_by_user_id
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListEmbedTokens :many
SELECT * FROM embed_tokens
WHERE org_id = $1
ORDER BY created_at DESC;

-- name: GetEmbedTokenByHash :one
SELECT * FROM embed_tokens
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: GetEmbedToken :one
SELECT * FROM embed_tokens
WHERE org_id = $1 AND id = $2;

-- name: RevokeEmbedToken :one
UPDATE embed_tokens
SET revoked_at = now()
WHERE org_id = $1 AND id = $2 AND revoked_at IS NULL
RETURNING *;
