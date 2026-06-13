CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE product_status AS ENUM ('active', 'inactive', 'deleted');

CREATE TABLE IF NOT EXISTS categories (
    id          UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    parent_id   UUID         REFERENCES categories(id),
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    image_url   TEXT,
    sort_order  INT          NOT NULL DEFAULT 0,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id          UUID           PRIMARY KEY DEFAULT uuid_generate_v4(),
    seller_id   UUID           NOT NULL,
    category_id UUID           NOT NULL REFERENCES categories(id),
    name        VARCHAR(255)   NOT NULL,
    description TEXT,
    sku         VARCHAR(100)   NOT NULL UNIQUE,
    price       NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    currency    CHAR(3)        NOT NULL DEFAULT 'USD',
    stock       INT            NOT NULL DEFAULT 0 CHECK (stock >= 0),
    image_urls  TEXT[]         NOT NULL DEFAULT '{}',
    tags        TEXT[]         NOT NULL DEFAULT '{}',
    status      product_status NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_products_seller_id   ON products(seller_id)   WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_category_id ON products(category_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_status      ON products(status)      WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_price       ON products(price)       WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_created_at  ON products(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_products_sku         ON products(sku)         WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_search      ON products USING gin(to_tsvector('english', name || ' ' || COALESCE(description, '')));

-- Seed default categories
INSERT INTO categories (name, slug, description, sort_order)
VALUES
    ('Electronics',    'electronics',    'Electronic devices and gadgets',    1),
    ('Clothing',       'clothing',       'Fashion and apparel',               2),
    ('Books',          'books',          'Books and publications',            3),
    ('Home & Garden',  'home-garden',    'Home decor and garden supplies',    4),
    ('Sports',         'sports',         'Sports and outdoor equipment',      5),
    ('Toys & Games',   'toys-games',     'Children and adult entertainment',  6),
    ('Beauty',         'beauty',         'Beauty and personal care',          7),
    ('Food & Grocery', 'food-grocery',   'Food and grocery items',            8)
ON CONFLICT (slug) DO NOTHING;
