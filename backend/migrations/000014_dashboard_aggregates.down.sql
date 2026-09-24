DROP INDEX IF EXISTS feedback_query_id_rating_idx;
DROP INDEX IF EXISTS queries_org_origin_fingerprint_idx;
DROP INDEX IF EXISTS queries_org_origin_created_at_idx;

ALTER TABLE queries DROP COLUMN IF EXISTS question_fingerprint;
ALTER TABLE queries DROP COLUMN IF EXISTS abstained;
