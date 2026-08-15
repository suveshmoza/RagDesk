DROP INDEX IF EXISTS ingestion_jobs_stale_lease_idx;
DROP INDEX IF EXISTS ingestion_jobs_claim_idx;
DROP INDEX IF EXISTS query_retrievals_chunk_id_idx;
DROP INDEX IF EXISTS queries_org_id_origin_idx;
DROP INDEX IF EXISTS queries_org_id_created_at_idx;
DROP INDEX IF EXISTS chunks_org_id_document_id_idx;
DROP INDEX IF EXISTS documents_org_id_created_at_idx;
DROP INDEX IF EXISTS documents_org_id_status_idx;
