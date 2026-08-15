CREATE TABLE IF NOT EXISTS query_retrievals (
    query_id UUID NOT NULL REFERENCES queries(id) ON DELETE CASCADE,
    chunk_id UUID NOT NULL REFERENCES chunks(id) ON DELETE CASCADE,
    rank INT NOT NULL,
    vector_score FLOAT8 NOT NULL,
    rerank_score FLOAT8,
    selected_for_context BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (query_id, rank),
    UNIQUE (query_id, chunk_id)
);