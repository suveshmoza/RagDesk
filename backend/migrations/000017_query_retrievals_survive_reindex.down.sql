ALTER TABLE query_retrievals
  DROP COLUMN IF EXISTS chunk_content_hash,
  DROP COLUMN IF EXISTS chunk_ordinal,
  DROP COLUMN IF EXISTS document_title,
  DROP COLUMN IF EXISTS document_id;

-- Rows with NULL chunk_id cannot be restored to NOT NULL; delete them first.
DELETE FROM query_retrievals WHERE chunk_id IS NULL;

ALTER TABLE query_retrievals
  DROP CONSTRAINT IF EXISTS query_retrievals_chunk_id_fkey;

ALTER TABLE query_retrievals
  ALTER COLUMN chunk_id SET NOT NULL;

ALTER TABLE query_retrievals
  ADD CONSTRAINT query_retrievals_chunk_id_fkey
  FOREIGN KEY (chunk_id) REFERENCES chunks(id) ON DELETE CASCADE;
