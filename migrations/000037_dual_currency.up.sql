CREATE TABLE wallets (
    user_id      BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    cash_balance BIGINT NOT NULL DEFAULT 0 CHECK (cash_balance >= 0),
    coin_balance BIGINT NOT NULL DEFAULT 0 CHECK (coin_balance >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE wallet_transactions (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    currency         TEXT NOT NULL CHECK (currency IN ('cash', 'coins')),
    amount           BIGINT NOT NULL CHECK (amount <> 0),
    balance_after    BIGINT NOT NULL CHECK (balance_after >= 0),
    kind             TEXT NOT NULL,
    reference_type   TEXT NOT NULL DEFAULT '',
    reference_id     TEXT NOT NULL DEFAULT '',
    idempotency_key  TEXT NOT NULL UNIQUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX wallet_transactions_user_idx
    ON wallet_transactions (user_id, id DESC);

INSERT INTO wallets (user_id, coin_balance)
SELECT id, 100 FROM users
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO wallet_transactions
    (user_id, currency, amount, balance_after, kind, reference_type, reference_id, idempotency_key)
SELECT u.id, 'coins', 100, 100, 'signup_grant', 'user', u.id::text, 'signup-grant:' || u.id::text
FROM users u
JOIN wallets w ON w.user_id = u.id
ON CONFLICT (idempotency_key) DO NOTHING;
