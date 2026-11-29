DROP TABLE IF EXISTS upload_sources;
DROP INDEX IF EXISTS upload_jobs_checksum_idx;
ALTER TABLE upload_jobs DROP COLUMN IF EXISTS checksum;
