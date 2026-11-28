CREATE TABLE IF NOT EXISTS topic_merge_backup (
    name           TEXT NOT NULL,
    keep_id        BIGINT NOT NULL,
    removed_id     BIGINT PRIMARY KEY,
    removed_slug   TEXT NOT NULL,
    removed_status TEXT NOT NULL,
    creator_id     BIGINT,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS topic_merge_content_backup (
    content_id       BIGINT NOT NULL,
    removed_topic_id BIGINT NOT NULL,
    keep_topic_id    BIGINT NOT NULL,
    added            BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (content_id, removed_topic_id)
);

CREATE TABLE IF NOT EXISTS topic_merge_placement_backup (
    placement_id   BIGINT PRIMARY KEY,
    removed_topic_id BIGINT NOT NULL,
    keep_topic_id  BIGINT NOT NULL,
    placement      TEXT NOT NULL,
    effective_at   TIMESTAMPTZ NOT NULL,
    created_by     BIGINT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    added          BOOLEAN NOT NULL DEFAULT false,
    new_id         BIGINT
);

DO $$
DECLARE
    item record;
    keep_id BIGINT;
BEGIN
    FOR item IN
        SELECT name
        FROM topics
        GROUP BY name
        HAVING count(*) > 1
    LOOP
        SELECT id INTO keep_id
        FROM topics
        WHERE name = item.name
        ORDER BY CASE status WHEN 'available' THEN 0 WHEN 'pending' THEN 1 ELSE 2 END, id
        LIMIT 1;

        INSERT INTO topic_merge_backup
        SELECT item.name, keep_id, id, slug, status, creator_id, created_at, updated_at
        FROM topics
        WHERE name = item.name AND id <> keep_id;

        INSERT INTO topic_merge_content_backup
        SELECT ct.content_id, ct.topic_id, keep_id
        FROM content_topics ct
        JOIN topics t ON t.id = ct.topic_id
        WHERE t.name = item.name;

        UPDATE topic_merge_content_backup b
        SET added = true
        WHERE b.keep_topic_id = keep_id
          AND b.removed_topic_id <> keep_id
          AND NOT EXISTS (
              SELECT 1 FROM topic_merge_content_backup original
              WHERE original.content_id = b.content_id
                AND original.keep_topic_id = keep_id
                AND original.removed_topic_id = keep_id
          );

        INSERT INTO content_topics (content_id, topic_id)
        SELECT DISTINCT ct.content_id, keep_id
        FROM content_topics ct
        JOIN topics t ON t.id = ct.topic_id
        WHERE t.name = item.name AND t.id <> keep_id
        ON CONFLICT DO NOTHING;

        INSERT INTO topic_merge_placement_backup
        SELECT tp.id, tp.topic_id, keep_id, tp.placement, tp.effective_at, tp.created_by, tp.created_at
        FROM topic_placements tp
        JOIN topics t ON t.id = tp.topic_id
        WHERE t.name = item.name;

        UPDATE topic_merge_placement_backup b
        SET added = true
        WHERE b.keep_topic_id = keep_id
          AND b.removed_topic_id <> keep_id
          AND NOT EXISTS (
              SELECT 1 FROM topic_merge_placement_backup original
              WHERE original.keep_topic_id = keep_id
                AND original.placement = b.placement
                AND original.removed_topic_id = keep_id
          );

        WITH migrated AS (
            INSERT INTO topic_placements (topic_id, placement, effective_at, created_by, created_at)
            SELECT b.keep_topic_id, b.placement, b.effective_at, b.created_by, b.created_at
            FROM topic_merge_placement_backup b
            JOIN topics t ON t.id = b.removed_topic_id
            WHERE t.name = item.name
              AND b.added
            ON CONFLICT DO NOTHING
            RETURNING id, topic_id, placement
        )
        UPDATE topic_merge_placement_backup b
        SET new_id = migrated.id
        FROM migrated
        WHERE b.added
          AND b.keep_topic_id = migrated.topic_id
          AND b.placement = migrated.placement;

        DELETE FROM content_topics ct
        USING topics t
        WHERE ct.topic_id = t.id
          AND t.name = item.name
          AND t.id <> keep_id;

        DELETE FROM topic_placements tp
        USING topics t
        WHERE tp.topic_id = t.id
          AND t.name = item.name
          AND t.id <> keep_id;

        DELETE FROM topics t
        WHERE t.name = item.name
          AND t.id <> keep_id;
    END LOOP;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'topics_name_unique'
          AND conrelid = 'topics'::regclass
    ) THEN
        ALTER TABLE topics ADD CONSTRAINT topics_name_unique UNIQUE (name);
    END IF;
END $$;
