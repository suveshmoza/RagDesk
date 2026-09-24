-- name: CreateQuery :one
INSERT INTO queries (
  org_id, user_id, origin, question, status,
  llm_provider, llm_model, prompt_version
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetQuery :one
SELECT * FROM queries
WHERE org_id = $1 AND id = $2;
