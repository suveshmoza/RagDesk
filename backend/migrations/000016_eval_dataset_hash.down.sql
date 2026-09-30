ALTER TABLE eval_results DROP CONSTRAINT IF EXISTS eval_results_failure_kind_check;

ALTER TABLE eval_results
    DROP COLUMN IF EXISTS ndcg,
    DROP COLUMN IF EXISTS abstention_correct,
    DROP COLUMN IF EXISTS prompt_tokens,
    DROP COLUMN IF EXISTS completion_tokens,
    DROP COLUMN IF EXISTS estimated_cost_usd,
    DROP COLUMN IF EXISTS failed,
    DROP COLUMN IF EXISTS failure_kind;

ALTER TABLE eval_cases DROP CONSTRAINT IF EXISTS eval_cases_dataset_case_key_unique;

ALTER TABLE eval_cases
    DROP COLUMN IF EXISTS case_key,
    DROP COLUMN IF EXISTS expected_sources,
    DROP COLUMN IF EXISTS expect_abstain;

ALTER TABLE eval_datasets
    DROP COLUMN IF EXISTS content_hash;
