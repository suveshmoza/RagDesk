DROP INDEX IF EXISTS queries_org_id_embed_token_id_idx;

ALTER TABLE queries DROP CONSTRAINT IF EXISTS queries_actor_check;

ALTER TABLE queries DROP COLUMN IF EXISTS embed_token_id;

ALTER TABLE queries DROP CONSTRAINT IF EXISTS queries_origin_check;
ALTER TABLE queries ADD CONSTRAINT queries_origin_check CHECK (origin IN ('live', 'eval'));

-- Fail the down migration if embed rows still exist without a user.
DELETE FROM queries WHERE user_id IS NULL;
ALTER TABLE queries ALTER COLUMN user_id SET NOT NULL;

DROP INDEX IF EXISTS embed_tokens_org_id_created_at_idx;
DROP TABLE IF EXISTS embed_tokens;
