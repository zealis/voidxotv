-- 个人主页背景图：预设 1–5 指向前端静态资源 /backgrounds/bj-N.webp，
-- 自定义上传写 background_key（对象存储键）。两者都在时自定义优先。
ALTER TABLE users ADD COLUMN background_preset smallint NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN background_key text NOT NULL DEFAULT '';

-- 存量用户同样随机分配一张预设：否则老账号（含种子数据）主页永远是默认渐变，
-- 与「注册时随机一张」的体验不一致。
UPDATE users SET background_preset = 1 + floor(random() * 5)::int WHERE background_preset = 0;
