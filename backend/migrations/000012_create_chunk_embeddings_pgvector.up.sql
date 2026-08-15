CREATE TABLE IF NOT EXISTS chunk_embeddings_pgvector (
    chunk_id UUID PRIMARY KEY REFERENCES chunks(id) ON DELETE CASCADE,
    org_id UUID NOT NULL REFERENCES organizations(id),
    embedding vector(768) NOT NULL,
    embedding_model TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX chunk_embeddings_pgvector_org_id_idx
    ON chunk_embeddings_pgvector (org_id);
