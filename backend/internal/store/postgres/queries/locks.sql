-- name: AcquireAdvisoryXactLock :exec
SELECT pg_advisory_xact_lock(sqlc.arg('key')::bigint);
