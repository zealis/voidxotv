ALTER TABLE contents ADD COLUMN pinned_at TIMESTAMPTZ;

CREATE INDEX contents_pin_idx
    ON contents (author_id, pinned_at DESC)
    WHERE pinned_at IS NOT NULL;
