CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE payment_method AS ENUM ('card', 'bank_transfer', 'wallet');
CREATE TYPE payment_status AS ENUM ('pending', 'completed', 'failed', 'refunded');

CREATE TABLE IF NOT EXISTS payments (
    id              UUID           PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id        UUID           NOT NULL UNIQUE,
    user_id         UUID           NOT NULL,
    amount          NUMERIC(12, 2) NOT NULL CHECK (amount > 0),
    currency        CHAR(3)        NOT NULL DEFAULT 'USD',
    method          payment_method NOT NULL,
    status          payment_status NOT NULL DEFAULT 'pending',
    transaction_id  VARCHAR(255),
    failure_reason  TEXT,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payments_order_id    ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_user_id     ON payments(user_id);
CREATE INDEX IF NOT EXISTS idx_payments_status      ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_created_at  ON payments(created_at DESC);
