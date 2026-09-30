-- name: GetEvalDatasetByKey :one
SELECT * FROM eval_datasets
WHERE org_id = $1 AND name = $2 AND version = $3;

-- name: InsertEvalDataset :one
INSERT INTO eval_datasets (org_id, name, version, content_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: InsertEvalCase :one
INSERT INTO eval_cases (
    dataset_id, case_key, question, expected_answer,
    expected_sources, expect_abstain, tags
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: SetEvalCaseChunkIDs :exec
UPDATE eval_cases
SET expected_chunk_ids = $3
WHERE dataset_id = $1 AND case_key = $2;

-- name: ListEvalCasesByDataset :many
SELECT * FROM eval_cases
WHERE dataset_id = $1
ORDER BY case_key;

-- name: InsertEvalRun :one
INSERT INTO eval_runs (dataset_id, config_snapshot, git_sha, status)
VALUES ($1, $2, $3, 'running')
RETURNING *;

-- name: FinishEvalRun :one
UPDATE eval_runs
SET status = $2,
    completed_at = now()
WHERE id = $1
  AND status = 'running'
RETURNING *;

-- name: InsertEvalResult :one
INSERT INTO eval_results (
    run_id, case_id, query_id,
    retrieval_precision, retrieval_recall, reciprocal_rank, ndcg,
    answer_relevance, groundedness, citation_correctness,
    abstention_correct, latency_ms, prompt_tokens, completion_tokens,
    estimated_cost_usd, failed, failure_kind, judge_reason
) VALUES (
    $1, $2, $3,
    $4, $5, $6, $7,
    $8, $9, $10,
    $11, $12, $13, $14,
    $15, $16, $17, $18
)
RETURNING *;

-- name: ListEvalResultsByRun :many
SELECT * FROM eval_results
WHERE run_id = $1
ORDER BY case_id;
