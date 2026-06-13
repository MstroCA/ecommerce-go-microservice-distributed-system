CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS inventory (
    id                 UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id         UUID        NOT NULL UNIQUE,
    sku                VARCHAR(100) NOT NULL UNIQUE,
    quantity_on_hand   INT         NOT NULL DEFAULT 0 CHECK (quantity_on_hand >= 0),
    quantity_reserved  INT         NOT NULL DEFAULT 0 CHECK (quantity_reserved >= 0),
    reorder_point      INT         NOT NULL DEFAULT 10,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS inventory_transactions (
    id           UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    inventory_id UUID        NOT NULL REFERENCES inventory(id),
    type         VARCHAR(50) NOT NULL,
    quantity     INT         NOT NULL,
    reference_id UUID,
    note         TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inventory_product_id ON inventory(product_id);
CREATE INDEX IF NOT EXISTS idx_inv_tx_inventory_id  ON inventory_transactions(inventory_id);
