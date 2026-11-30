CREATE TABLE content_pricing (
    content_id   BIGINT PRIMARY KEY REFERENCES contents(id) ON DELETE CASCADE,
    access_mode  TEXT NOT NULL DEFAULT 'free' CHECK (access_mode IN ('free', 'cash', 'coins')),
    price_amount BIGINT NOT NULL DEFAULT 0 CHECK (price_amount >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((access_mode = 'free' AND price_amount = 0)
        OR (access_mode IN ('cash', 'coins') AND price_amount > 0))
);

CREATE TABLE purchase_orders (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content_id      BIGINT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    currency        TEXT NOT NULL CHECK (currency IN ('cash', 'coins')),
    amount          BIGINT NOT NULL CHECK (amount > 0),
    status          TEXT NOT NULL DEFAULT 'paid' CHECK (status IN ('paid', 'refunded')),
    idempotency_key TEXT NOT NULL UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX purchase_orders_paid_user_content_idx
    ON purchase_orders (user_id, content_id) WHERE status = 'paid';

CREATE TABLE content_entitlements (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content_id BIGINT NOT NULL REFERENCES contents(id) ON DELETE CASCADE,
    order_id   BIGINT NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, content_id)
);

CREATE TABLE creator_earnings (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    creator_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id   BIGINT NOT NULL UNIQUE REFERENCES purchase_orders(id) ON DELETE CASCADE,
    currency   TEXT NOT NULL CHECK (currency IN ('cash', 'coins')),
    amount     BIGINT NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
