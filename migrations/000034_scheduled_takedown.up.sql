ALTER TABLE contents
    ADD COLUMN unpublish_at TIMESTAMPTZ,
    ADD COLUMN unpublish_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN unpublish_admin_id BIGINT REFERENCES admin_users(id);

CREATE INDEX contents_unpublish_idx
    ON contents (unpublish_at)
    WHERE publish_state = 'published' AND unpublish_at IS NOT NULL;
