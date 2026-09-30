# Dead job

The worker stopped retrying. `ingestion_jobs.status` is `dead`. The document is often `failed`.

## Check

```bash
docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT id, document_id, operation, attempt_count, left(coalesce(last_error, ''), 200) AS last_error FROM ingestion_jobs WHERE status = 'dead' ORDER BY updated_at DESC LIMIT 20;"
```

`last_error` is already sanitized and truncated. Do not join `documents.raw_content` or `chunks.content` into this query.

In Jaeger, search the job's `traceparent` only if you stored it out of band. The trace shows stage spans (`ingest.normalize`, `ingest.embed`, `ingest.upsert`) and a low-cardinality error status.

## Recover

1. Fix the cause (provider credentials, empty file, missing document).
2. Sign in as an admin and retry the document from the documents screen, or `POST /api/v1/admin/documents/{id}/retry` with the session cookie and CSRF header.
3. Confirm a new job row is `queued`, then `succeeded`, and the document status is `ready`.
4. Do not flip a `dead` row back to `queued` in SQL. Retry creates a new job.
