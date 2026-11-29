DROP INDEX IF EXISTS contents_pin_idx;
ALTER TABLE contents DROP COLUMN IF EXISTS pinned_at;
