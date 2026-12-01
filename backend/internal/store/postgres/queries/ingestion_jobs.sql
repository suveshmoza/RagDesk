-- name: EnqueueIngestionJob :one
INSERT INTO ingestion_jobs (org_id, document_id, operation, status, traceparent)
VALUES ($1, $2, $3, 'queued', $4)
RETURNING *;

-- name: GetIngestionJob :one
SELECT * FROM ingestion_jobs WHERE org_id = $1 AND id = $2;

-- name: ClaimIngestionJob :one
UPDATE ingestion_jobs
SET 
    status = 'running',
    locked_by = $1,
    lease_expires_at = $2,
    attempt_count = attempt_count + 1,
    updated_at = now()
WHERE id = (
    SELECT id FROM ingestion_jobs
    WHERE status IN ('queued', 'retrying') 
        AND available_at<=now() 
    ORDER BY created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: RenewLease :execrows
UPDATE ingestion_jobs
SET lease_expires_at = $3,updated_at = now()
WHERE id =$1 
AND locked_by = $2 
AND status='running';

-- name: CompleteIngestionJob :execrows
UPDATE ingestion_jobs
SET
  status = 'succeeded',
  locked_by = NULL,
  lease_expires_at = NULL,
  last_error = NULL,
  updated_at = now()
WHERE id = $1
  AND locked_by = $2
  AND status = 'running';

-- name: FailIngestionJobRetry :execrows
UPDATE ingestion_jobs
SET
  status = 'retrying',
  available_at = $3,
  last_error = $4,
  locked_by = NULL,
  lease_expires_at = NULL,
  updated_at = now()
WHERE id = $1
  AND locked_by = $2
  AND status = 'running';

-- name: DeadLetterIngestionJob :execrows
UPDATE ingestion_jobs
SET
  status = 'dead',
  last_error = $3,
  locked_by = NULL,
  lease_expires_at = NULL,
  updated_at = now()
WHERE id = $1
  AND locked_by = $2
  AND status = 'running';

-- name: ReleaseIngestionJob :execrows
-- Undo a claim without burning an attempt (shutdown or lost lease).
UPDATE ingestion_jobs
SET
  status = 'retrying',
  available_at = now(),
  locked_by = NULL,
  lease_expires_at = NULL,
  attempt_count = GREATEST(attempt_count - 1, 0),
  updated_at = now()
WHERE id = $1
  AND locked_by = $2
  AND status = 'running';

-- name: RecoverStaleIngestionJobs :execrows
UPDATE ingestion_jobs
SET
  status = CASE
    WHEN attempt_count >= max_attempts THEN 'dead'
    ELSE 'retrying'
  END,
  available_at = now(),
  locked_by = NULL,
  lease_expires_at = NULL,
  last_error = CASE
    WHEN attempt_count >= max_attempts THEN COALESCE(last_error, 'stale lease: max attempts exceeded')
    ELSE last_error
  END,
  updated_at = now()
WHERE status = 'running'
  AND lease_expires_at < now();

-- name: UpdateIngestionJobMaxAttempts :execrows
UPDATE ingestion_jobs
SET max_attempts = $2, updated_at = now()
WHERE id = $1;

-- name: GetLatestIngestionJobByDocument :one
SELECT * FROM ingestion_jobs
WHERE org_id = $1 AND document_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: CountActiveIngestionJobs :one
SELECT count(*)::bigint FROM ingestion_jobs
WHERE org_id = $1
  AND document_id = $2
  AND operation = $3
  AND status IN ('queued', 'retrying', 'running');

-- name: IngestionQueueDepth :many
SELECT status, count(*)::bigint AS depth
FROM ingestion_jobs
GROUP BY status;

-- name: OldestQueuedJobAgeSeconds :one
SELECT COALESCE(EXTRACT(EPOCH FROM (now() - MIN(created_at))), 0)::float8 AS age_seconds
FROM ingestion_jobs
WHERE status IN ('queued', 'retrying');
