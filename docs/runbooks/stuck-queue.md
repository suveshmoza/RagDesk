# Stuck queue

Documents stay `pending` or `indexing`, and ingestion jobs stay `queued` or `retrying` longer than a few minutes.

## Check

1. Prometheus gauge `ragdesk_ingestion_queue_oldest_age_seconds`. Alert `OldestQueuedJobHigh` fires above 300 seconds for 5 minutes.
2. Depth by status: `ragdesk_ingestion_queue_depth`.
3. Database, without document text:

   ```bash
   docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
     "SELECT status, count(*) FROM ingestion_jobs GROUP BY status ORDER BY status;"
   docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
     "SELECT id, document_id, operation, status, attempt_count, available_at FROM ingestion_jobs WHERE status IN ('queued', 'retrying', 'running') ORDER BY created_at LIMIT 20;"
   ```

   Load `POSTGRES_USER` and `POSTGRES_DB` from `.env` in your shell first. Do not echo `DATABASE_URL`.

4. Worker process:

   ```bash
   docker compose ps worker
   docker compose logs --since 15m worker
   ```

   A healthy worker logs `worker loop running` and `claimed job`.

## Recover

- If the worker container is down: `docker compose up -d worker`.
- If it is up but not claiming, restart it: `docker compose restart worker`. The worker releases expired leases and requeues stale `running` jobs on its reconcile loop.
- If `available_at` is in the future, the job is in backoff. Wait, or fix the provider first ([Provider outage](provider-outage.md)).
- If status is `dead`, use [Dead job](dead-job.md). Do not delete rows from `ingestion_jobs` to "unstick" a document.
