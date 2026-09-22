-- name: InsertChunks :copyfrom
INSERT INTO chunks (
  id, org_id, document_id, vector_id, content, content_hash,
  token_count, heading_path, chunk_index, chunker_version,
  embedding_provider, embedding_model
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
);

-- name: ListChunksByDocument :many
SELECT * FROM chunks
WHERE org_id = $1 AND document_id = $2
ORDER BY chunk_index;

-- name: GetChunksByIDs :many
SELECT * FROM chunks
WHERE org_id = @org_id AND id = ANY(@ids::uuid[]);

-- name: DeleteChunksByDocument :exec
DELETE FROM chunks
WHERE org_id = $1 AND document_id = $2;

-- name: MarkChunksIndexedByDocument :execrows
UPDATE chunks
SET indexed_at = now()
WHERE org_id = $1 AND document_id = $2 AND indexed_at IS NULL;