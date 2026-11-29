DROP INDEX IF EXISTS contents_unpublish_idx;
ALTER TABLE contents
    DROP COLUMN IF EXISTS unpublish_admin_id,
    DROP COLUMN IF EXISTS unpublish_reason,
    DROP COLUMN IF EXISTS unpublish_at;
