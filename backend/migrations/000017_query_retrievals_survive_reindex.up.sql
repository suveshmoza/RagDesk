-- Keep query provenance when chunks are replaced on re-index.
ALTER TABLE query_retrievals
  ALTER COLUMN chunk_id DROP NOT NULL;

ALTER TABLE query_retrievals
  DROP CONSTRAINT IF EXISTS query_retrievals_chunk_id_fkey;

ALTER TABLE query_retrievals
  ADD CONSTRAINT query_retrievals_chunk_id_fkey
  FOREIGN KEY (chunk_id) REFERENCES chunks(id) ON DELETE SET NULL;

ALTER TABLE query_retrievals
  ADD COLUMN IF NOT EXISTS document_id UUID,
  ADD COLUMN IF NOT EXISTS document_title TEXT,
  ADD COLUMN IF NOT EXISTS chunk_ordinal INT,
  ADD COLUMN IF NOT EXISTS chunk_content_hash TEXT;
