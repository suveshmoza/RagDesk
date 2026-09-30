ALTER TABLE eval_datasets
    ADD COLUMN IF NOT EXISTS content_hash TEXT;

UPDATE eval_datasets
SET content_hash = ''
WHERE content_hash IS NULL;

ALTER TABLE eval_datasets
    ALTER COLUMN content_hash SET NOT NULL;

ALTER TABLE eval_cases
    ADD COLUMN IF NOT EXISTS case_key TEXT,
    ADD COLUMN IF NOT EXISTS expected_sources JSONB,
    ADD COLUMN IF NOT EXISTS expect_abstain BOOLEAN;

UPDATE eval_cases SET case_key = '' WHERE case_key IS NULL;
UPDATE eval_cases SET expected_sources = '[]'::jsonb WHERE expected_sources IS NULL;
UPDATE eval_cases SET expect_abstain = false WHERE expect_abstain IS NULL;

ALTER TABLE eval_cases
    ALTER COLUMN case_key SET NOT NULL,
    ALTER COLUMN expected_sources SET NOT NULL,
    ALTER COLUMN expect_abstain SET NOT NULL;

ALTER TABLE eval_cases
    ADD CONSTRAINT eval_cases_dataset_case_key_unique UNIQUE (dataset_id, case_key);

ALTER TABLE eval_results
    ADD COLUMN IF NOT EXISTS ndcg FLOAT8,
    ADD COLUMN IF NOT EXISTS abstention_correct BOOLEAN,
    ADD COLUMN IF NOT EXISTS prompt_tokens INT,
    ADD COLUMN IF NOT EXISTS completion_tokens INT,
    ADD COLUMN IF NOT EXISTS estimated_cost_usd FLOAT8,
    ADD COLUMN IF NOT EXISTS failed BOOLEAN,
    ADD COLUMN IF NOT EXISTS failure_kind TEXT;

UPDATE eval_results SET failed = false WHERE failed IS NULL;

ALTER TABLE eval_results
    ALTER COLUMN failed SET NOT NULL;

ALTER TABLE eval_results
    ADD CONSTRAINT eval_results_failure_kind_check
    CHECK (failure_kind IS NULL OR failure_kind IN ('timeout', 'unavailable', 'error', 'judge_parse'));
