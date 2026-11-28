DO $$
DECLARE
    item record;
BEGIN
    FOR item IN
        SELECT name, min(id) AS keep_id
        FROM topics
        GROUP BY name
        HAVING count(*) > 1
    LOOP
        INSERT INTO content_topics (content_id, topic_id)
        SELECT DISTINCT ct.content_id, item.keep_id
        FROM content_topics ct
        JOIN topics t ON t.id = ct.topic_id
        WHERE t.name = item.name AND t.id <> item.keep_id
        ON CONFLICT DO NOTHING;

        DELETE FROM content_topics ct
        USING topics t
        WHERE ct.topic_id = t.id
          AND t.name = item.name
          AND t.id <> item.keep_id;

        DELETE FROM topics t
        WHERE t.name = item.name
          AND t.id <> item.keep_id;
    END LOOP;
END $$;

ALTER TABLE topics ADD CONSTRAINT topics_name_unique UNIQUE (name);
