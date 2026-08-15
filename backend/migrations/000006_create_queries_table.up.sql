CREATE TABLE IF NOT EXISTS queries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    user_id UUID NOT NULL REFERENCES users(id),
    origin TEXT NOT NULL DEFAULT 'live' CHECK (origin IN ('live', 'eval')),
    question TEXT NOT NULL,
    answer TEXT,
    status TEXT NOT NULL CHECK (status IN ('streaming', 'completed', 'failed', 'cancelled')),
    llm_provider TEXT NOT NULL,
    llm_model TEXT NOT NULL,
    prompt_version TEXT NOT NULL,
    prompt_tokens INT NOT NULL DEFAULT 0,
    completion_tokens INT NOT NULL DEFAULT 0,
    latency_ms INT,
    answerability_score FLOAT8,          
    error_code TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);