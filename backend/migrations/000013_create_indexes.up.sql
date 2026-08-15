CREATE INDEX documents_org_id_status_idx
    ON documents (org_id, status);

CREATE INDEX documents_org_id_created_at_idx
    ON documents (org_id, created_at DESC);

CREATE INDEX chunks_org_id_document_id_idx
    ON chunks (org_id, document_id);

CREATE INDEX queries_org_id_created_at_idx
    ON queries (org_id, created_at DESC);

CREATE INDEX queries_org_id_origin_idx
    ON queries (org_id, origin);

CREATE INDEX query_retrievals_chunk_id_idx
    ON query_retrievals (chunk_id);

CREATE INDEX ingestion_jobs_claim_idx
    ON ingestion_jobs (available_at)
    WHERE status IN ('queued', 'retrying');

CREATE INDEX ingestion_jobs_stale_lease_idx
    ON ingestion_jobs (lease_expires_at)
    WHERE status = 'running';
