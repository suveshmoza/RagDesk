-- name: DashboardLiveSummary :one
-- Live (non-eval) query aggregates for an org over [from, to).
SELECT
  count(*)::bigint AS query_total,
  count(*) FILTER (WHERE status = 'completed')::bigint AS query_completed,
  count(*) FILTER (WHERE status = 'failed')::bigint AS query_failed,
  count(*) FILTER (WHERE status = 'cancelled')::bigint AS query_cancelled,
  count(*) FILTER (WHERE status = 'streaming')::bigint AS query_streaming,
  count(*) FILTER (WHERE abstained)::bigint AS abstained_count,
  count(*) FILTER (WHERE status = 'completed' AND NOT abstained)::bigint AS answered_count,
  coalesce(sum(prompt_tokens), 0)::bigint AS prompt_tokens,
  coalesce(sum(completion_tokens), 0)::bigint AS completion_tokens,
  count(latency_ms)::bigint AS latency_sample_count,
  coalesce(percentile_cont(0.5) WITHIN GROUP (ORDER BY latency_ms), 0)::float8 AS latency_p50_ms,
  coalesce(percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms), 0)::float8 AS latency_p95_ms,
  coalesce(avg(latency_ms), 0)::float8 AS latency_avg_ms
FROM queries
WHERE org_id = sqlc.arg(org_id)
  AND origin = 'live'
  AND created_at >= sqlc.arg(from_ts)
  AND created_at < sqlc.arg(to_ts);

-- name: DashboardLiveFeedbackTotals :one
SELECT
  count(*)::bigint AS rated_count,
  count(*) FILTER (WHERE f.rating = 1)::bigint AS thumbs_up,
  count(*) FILTER (WHERE f.rating = -1)::bigint AS thumbs_down
FROM feedback f
INNER JOIN queries q ON q.id = f.query_id
WHERE q.org_id = sqlc.arg(org_id)
  AND q.origin = 'live'
  AND q.created_at >= sqlc.arg(from_ts)
  AND q.created_at < sqlc.arg(to_ts);

-- name: DashboardLiveFeedbackSeries :many
-- Daily buckets in the operator timezone (tz name passed as text).
SELECT
  (date_trunc('day', q.created_at AT TIME ZONE sqlc.arg(tz)::text) AT TIME ZONE sqlc.arg(tz)::text)::timestamptz AS bucket_start,
  count(*)::bigint AS rated_count,
  count(*) FILTER (WHERE f.rating = 1)::bigint AS thumbs_up,
  count(*) FILTER (WHERE f.rating = -1)::bigint AS thumbs_down
FROM feedback f
INNER JOIN queries q ON q.id = f.query_id
WHERE q.org_id = sqlc.arg(org_id)
  AND q.origin = 'live'
  AND q.created_at >= sqlc.arg(from_ts)
  AND q.created_at < sqlc.arg(to_ts)
GROUP BY 1
ORDER BY 1 ASC;

-- name: DashboardLiveKnowledgeGaps :many
-- Groups negative feedback on low-answerability or abstained live queries.
SELECT
  q.question_fingerprint AS fingerprint,
  count(*)::bigint AS query_count,
  count(*) FILTER (WHERE f.rating = -1)::bigint AS thumbs_down,
  count(*) FILTER (WHERE q.abstained)::bigint AS abstained_count,
  coalesce(avg(q.answerability_score), 0)::float8 AS avg_answerability,
  max(q.created_at)::timestamptz AS last_seen_at,
  (array_agg(q.question ORDER BY q.created_at DESC))[1]::text AS example_question
FROM queries q
INNER JOIN feedback f ON f.query_id = q.id AND f.rating = -1
WHERE q.org_id = sqlc.arg(org_id)
  AND q.origin = 'live'
  AND q.question_fingerprint <> ''
  AND q.created_at >= sqlc.arg(from_ts)
  AND q.created_at < sqlc.arg(to_ts)
  AND (
    q.abstained
    OR coalesce(q.answerability_score, 0) < sqlc.arg(low_answerability)::float8
  )
GROUP BY q.question_fingerprint
HAVING count(*) FILTER (WHERE f.rating = -1) >= 1
ORDER BY thumbs_down DESC, last_seen_at DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
