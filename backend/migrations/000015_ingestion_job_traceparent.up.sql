ALTER TABLE ingestion_jobs
    ADD COLUMN IF NOT EXISTS traceparent TEXT;
