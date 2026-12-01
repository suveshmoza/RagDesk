-- name: CreateQuery :one
INSERT INTO queries (
  org_id, user_id, embed_token_id, origin, question, status,
  llm_provider, llm_model, prompt_version, question_fingerprint
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetQuery :one
SELECT * FROM queries
WHERE org_id = $1 AND id = $2;

-- name: FinishQuery :execrows
UPDATE queries SET
  status = $3,
  answer = $4,
  prompt_tokens = $5,
  completion_tokens = $6,
  latency_ms = $7,
  answerability_score = $8,
  error_code = $9,
  abstained = $10
WHERE org_id = $1 AND id = $2 AND status = 'streaming';
