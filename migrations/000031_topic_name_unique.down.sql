ALTER TABLE topics DROP CONSTRAINT IF EXISTS topics_name_unique;

DO $$
BEGIN
    IF to_regclass('topic_merge_placement_backup') IS NOT NULL THEN
        DELETE FROM topic_placements tp
        USING topic_merge_placement_backup b
        WHERE tp.id = b.new_id AND b.added;
    END IF;

    IF to_regclass('topic_merge_content_backup') IS NOT NULL THEN
        DELETE FROM content_topics ct
        USING topic_merge_content_backup b
        WHERE ct.content_id = b.content_id
          AND ct.topic_id = b.keep_topic_id
          AND b.added;
    END IF;

    IF to_regclass('topic_merge_backup') IS NOT NULL THEN
        INSERT INTO topics (id, slug, name, status, creator_id, created_at, updated_at) OVERRIDING SYSTEM VALUE
        SELECT removed_id, removed_slug, name, removed_status, creator_id, created_at, updated_at
        FROM topic_merge_backup;
    END IF;

    IF to_regclass('topic_merge_placement_backup') IS NOT NULL THEN
        INSERT INTO topic_placements (id, topic_id, placement, effective_at, created_by, created_at) OVERRIDING SYSTEM VALUE
        SELECT placement_id, removed_topic_id, placement, effective_at, created_by, created_at
        FROM topic_merge_placement_backup
        WHERE removed_topic_id <> keep_topic_id;
    END IF;

    IF to_regclass('topic_merge_content_backup') IS NOT NULL THEN
        INSERT INTO content_topics (content_id, topic_id)
        SELECT content_id, removed_topic_id
        FROM topic_merge_content_backup
        WHERE removed_topic_id <> keep_topic_id;
    END IF;
END $$;

DROP TABLE IF EXISTS topic_merge_placement_backup;
DROP TABLE IF EXISTS topic_merge_content_backup;
DROP TABLE IF EXISTS topic_merge_backup;
