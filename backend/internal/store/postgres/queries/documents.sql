-- name: CreateDocument :one
INSERT INTO documents (
  org_id, source_type, source_uri, title, raw_content,
  content_hash, status, version, metadata
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetDocument :one
SELECT * FROM documents WHERE org_id = $1 AND id = $2;

-- name: GetDocumentByContentHash :one
SELECT * FROM documents WHERE org_id = $1 AND content_hash = $2;

-- name: UpdateDocumentStatus :execrows
UPDATE documents
SET status = sqlc.arg('status'), updated_at = now()
WHERE org_id = sqlc.arg('org_id')
  AND id = sqlc.arg('id')
  AND (
    sqlc.narg('from_statuses')::text[] IS NULL
    OR status = ANY(sqlc.narg('from_statuses')::text[])
  );

-- name: ListDocumentsFiltered :many
SELECT * FROM documents
WHERE org_id = sqlc.arg('org_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (
    sqlc.narg('created_before')::timestamptz IS NULL
    OR (created_at, id) < (sqlc.narg('created_before')::timestamptz, sqlc.narg('id_before')::uuid)
  )
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('lim');

-- name: DeleteDocument :execrows
DELETE FROM documents
WHERE org_id = $1 AND id = $2;

-- name: ListDocumentsByOrg :many
SELECT * FROM documents
WHERE org_id = $1
ORDER BY created_at DESC;

-- name: ListReadyDocumentsMissingChunks :many
SELECT d.* FROM documents d
WHERE d.status = 'ready'
  AND NOT EXISTS (
    SELECT 1 FROM chunks c
    WHERE c.document_id = d.id AND c.org_id = d.org_id
  )
ORDER BY d.updated_at ASC
LIMIT $1;

-- name: ListStuckDeletingDocuments :many
SELECT d.* FROM documents d
WHERE d.status = 'deleting'
  AND d.updated_at < sqlc.arg('updated_before')
  AND NOT EXISTS (
    SELECT 1 FROM ingestion_jobs j
    WHERE j.document_id = d.id
      AND j.org_id = d.org_id
      AND j.operation = 'delete'
      AND j.status IN ('queued', 'retrying', 'running')
  )
ORDER BY d.updated_at ASC
LIMIT sqlc.arg('lim');
