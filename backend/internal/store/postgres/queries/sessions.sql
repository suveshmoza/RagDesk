-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetSessionByTokenHash :one
SELECT * FROM sessions
WHERE token_hash = $1 AND expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = $1;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: GetSessionWithUser :one
SELECT sqlc.embed(s), sqlc.embed(u), sqlc.embed(o)
FROM sessions s
JOIN users u ON u.id = s.user_id
JOIN organizations o ON o.id = u.org_id
WHERE s.token_hash = $1 AND s.expires_at > now();
