# Vector drift

A document is `ready` but retrieval misses it, or chunk rows and pgvector rows disagree. With the default pgvector store, embeddings live in Postgres in `chunk_embeddings_pgvector`, not in a second database.

## Check

```bash
docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT (SELECT count(*) FROM chunks) AS chunks, (SELECT count(*) FROM chunk_embeddings_pgvector) AS embeddings;"
docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT d.id, d.status FROM documents d WHERE d.status = 'ready' AND NOT EXISTS (SELECT 1 FROM chunks c WHERE c.document_id = d.id AND c.org_id = d.org_id) LIMIT 20;"
```

Do not select `chunks.content`, `documents.raw_content`, or the `embedding` column.

A ready document with chunks and a lower embedding count is drift. A failed or indexing document is a job problem, not drift ([Stuck queue](stuck-queue.md), [Dead job](dead-job.md)).

## Recover

1. Retry the document from the admin documents screen, or `POST /api/v1/admin/documents/{id}/retry`.
2. Watch the new job reach `succeeded` and the counts move together.
3. Restart the worker if it is not claiming: `docker compose restart worker`.

Deleting vectors by hand leaves chunk rows behind. Use the product delete path so the worker removes both.
