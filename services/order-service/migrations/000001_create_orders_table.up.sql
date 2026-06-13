CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE order_status   AS ENUM ('pending', 'confirmed', 'processing', 'shipped', 'delivered', 'cancelled', 'refunded');
CREATE TYPE payment_status AS ENUM ('pending', 'paid', 'failed', 'refunded');

CREATE TABLE IF NOT EXISTS orders (
    id               UUID           PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id          UUID           NOT NULL,
    status           order_status   NOT NULL DEFAULT 'pending',
    payment_status   payment_status NOT NULL DEFAULT 'pending',
    subtotal         NUMERIC(12, 2) NOT NULL,
    shipping_fee     NUMERIC(12, 2) NOT NULL DEFAULT 0,
    discount_amount  NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total_amount     NUMERIC(12, 2) NOT NULL,
    currency         CHAR(3)        NOT NULL DEFAULT 'USD',
    shipping_address JSONB          NOT NULL,
    notes            TEXT,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_items (
    id         UUID           PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id   UUID           NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID           NOT NULL,
    name       VARCHAR(255)   NOT NULL,
    sku        VARCHAR(100)   NOT NULL,
    price      NUMERIC(12, 2) NOT NULL,
    quantity   INT            NOT NULL CHECK (quantity > 0),
    subtotal   NUMERIC(12, 2) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id    ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status     ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);
