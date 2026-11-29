DROP INDEX IF EXISTS contents_unpublish_idx;

ALTER TABLE contents
    DROP COLUMN IF EXISTS unpublish_admin_id,
    DROP COLUMN IF EXISTS unpublish_reason,
    DROP COLUMN IF EXISTS unpublish_at;

ALTER TABLE contents ADD COLUMN deleted_at TIMESTAMPTZ;
UPDATE contents SET deleted_at = updated_at WHERE publish_state = 'deleted';

CREATE INDEX contents_purge_idx
    ON contents (deleted_at)
    WHERE publish_state = 'deleted';
