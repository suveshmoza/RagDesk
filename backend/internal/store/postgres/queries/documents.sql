-- name: CreateDocument :one
INSERT INTO documents (
  org_id, source_type, source_uri, title, raw_content,
  content_hash, status, version, metadata
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetDocument :one
SELECT * FROM documents WHERE org_id = $1 AND id = $2;

-- name: UpdateDocumentStatus :execrows
UPDATE documents
SET status = $3, updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: ListDocumentsByOrg :many
SELECT * FROM documents
WHERE org_id = $1
ORDER BY created_at DESC;