CREATE TABLE content_label_definitions (
    slug       TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    status     TEXT NOT NULL DEFAULT 'active'
               CHECK (status IN ('active', 'hidden')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE content_labels (
    content_id BIGINT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    label_slug TEXT NOT NULL REFERENCES content_label_definitions(slug) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (content_id, label_slug)
);

CREATE INDEX content_labels_label_idx ON content_labels (label_slug, content_id DESC);

INSERT INTO content_label_definitions (slug, name, position, status) VALUES
    ('ai_generated',     '内容由AI生成',       10, 'active'),
    ('personal_opinion', '内容为个人观点或见解', 20, 'active'),
    ('repost',           '内容为转载信息',       30, 'active'),
    ('marketing',        '内容含营销推广信息',   40, 'active'),
    ('fictional',        '虚构演绎，仅供娱乐',   50, 'active')
ON CONFLICT (slug) DO UPDATE SET
    name = EXCLUDED.name,
    position = EXCLUDED.position,
    status = EXCLUDED.status;
