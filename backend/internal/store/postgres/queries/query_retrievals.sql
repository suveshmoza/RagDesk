-- name: InsertQueryRetrievals :copyfrom
INSERT INTO query_retrievals (
  query_id, chunk_id, rank, vector_score, rerank_score, selected_for_context,
  document_id, document_title, chunk_ordinal, chunk_content_hash
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: DeleteQueryRetrievalsByQuery :exec
DELETE FROM query_retrievals WHERE query_id = $1;

-- name: ListQueryRetrievalsByQuery :many
SELECT * FROM query_retrievals
WHERE query_id = $1
ORDER BY rank;
