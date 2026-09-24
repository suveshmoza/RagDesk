-- Persist abstention and privacy-conscious question fingerprints for live dashboard aggregates.
ALTER TABLE queries
    ADD COLUMN IF NOT EXISTS abstained BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE queries
    ADD COLUMN IF NOT EXISTS question_fingerprint TEXT NOT NULL DEFAULT '';

-- Backfill abstained from the stable abstention copy used by generation.AbstentionMessage.
UPDATE queries
SET abstained = true
WHERE answer = 'I do not have enough information in the knowledge base to answer that.';

-- Composite range scan for org-scoped live aggregates (excludes eval via origin predicate).
CREATE INDEX IF NOT EXISTS queries_org_origin_created_at_idx
    ON queries (org_id, origin, created_at DESC);

-- Knowledge-gap grouping by fingerprint within an org's live traffic.
CREATE INDEX IF NOT EXISTS queries_org_origin_fingerprint_idx
    ON queries (org_id, origin, question_fingerprint)
    WHERE origin = 'live' AND question_fingerprint <> '';

-- Feedback join support when filtering by query id set from a time window.
CREATE INDEX IF NOT EXISTS feedback_query_id_rating_idx
    ON feedback (query_id, rating);
