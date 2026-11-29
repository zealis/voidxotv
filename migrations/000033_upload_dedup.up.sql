ALTER TABLE upload_jobs
    ADD COLUMN checksum TEXT NOT NULL DEFAULT '';

CREATE INDEX upload_jobs_checksum_idx
    ON upload_jobs (owner_id, checksum)
    WHERE checksum <> '';

CREATE TABLE upload_sources (
    owner_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    checksum     TEXT NOT NULL,
    object_key   TEXT NOT NULL,
    byte_size    BIGINT NOT NULL,
    content_type TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (owner_id, checksum)
);
