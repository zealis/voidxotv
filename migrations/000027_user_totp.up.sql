-- 前台账号两步验证：密钥只在启用成功后落库；恢复码仅存哈希，明文只在启用时展示一次。
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS totp_secret TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS totp_recovery JSONB NOT NULL DEFAULT '[]'::jsonb;
