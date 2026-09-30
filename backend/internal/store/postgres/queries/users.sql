-- name: CreateUser :one
INSERT INTO users (org_id, email, role, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE org_id = $1 AND id = $2;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE org_id = $1 AND email = $2;

-- name: GetAnyUserByOrg :one
SELECT * FROM users WHERE org_id = $1 ORDER BY created_at ASC LIMIT 1;

-- name: CountUsersByRole :one
SELECT count(*)::bigint FROM users WHERE role = $1;