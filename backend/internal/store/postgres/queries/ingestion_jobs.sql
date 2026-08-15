-- name: EnqueueIngestionJob :one
INSERT INTO ingestion_jobs (org_id, document_id, operation, status)
VALUES ($1, $2, $3, 'queued')
RETURNING *;

-- name: GetIngestionJob :one
SELECT * FROM ingestion_jobs WHERE org_id = $1 AND id = $2;