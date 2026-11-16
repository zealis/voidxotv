-- 通行密钥（WebAuthn / Passkey）：credential 是 go-webauthn 的完整凭证记录 JSON，
-- 认证时直接反序列化后交给库校验，避免自己解析 COSE 公钥。
CREATE TABLE IF NOT EXISTS user_passkeys (
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id  BYTEA NOT NULL UNIQUE,
    credential     JSONB NOT NULL,
    name           TEXT NOT NULL DEFAULT '通行密钥',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS user_passkeys_user_idx ON user_passkeys (user_id, created_at DESC);
