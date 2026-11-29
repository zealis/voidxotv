DROP INDEX IF EXISTS contents_purge_idx;
ALTER TABLE contents DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE contents
    ADD COLUMN unpublish_at TIMESTAMPTZ,
    ADD COLUMN unpublish_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN unpublish_admin_id BIGINT REFERENCES admin_users(id);

CREATE INDEX contents_unpublish_idx
    ON contents (unpublish_at)
    WHERE publish_state = 'published' AND unpublish_at IS NOT NULL;
