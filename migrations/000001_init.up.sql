CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE order_status AS ENUM ('created', 'paid', 'cancelled');

CREATE TABLE sellers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id uuid NOT NULL REFERENCES sellers(id),
    sku text NOT NULL,
    name text NOT NULL,
    price_cents bigint NOT NULL CHECK (price_cents >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (seller_id, sku),
    UNIQUE (id, seller_id)
);

CREATE TABLE warehouses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id uuid PRIMARY KEY,
    seller_id uuid NOT NULL REFERENCES sellers(id),
    status order_status NOT NULL DEFAULT 'created',
    total_cents bigint NOT NULL CHECK (total_cents >= 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE INDEX idx_orders_seller_created ON orders (seller_id, created_at DESC);

CREATE TABLE order_items (
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id uuid NOT NULL,
    seller_id uuid NOT NULL,
    quantity integer NOT NULL CHECK (quantity > 0),
    price_cents bigint NOT NULL CHECK (price_cents >= 0),
    PRIMARY KEY (order_id, product_id),
    FOREIGN KEY (product_id, seller_id) REFERENCES products(id, seller_id)
);

CREATE TABLE stocks (
    seller_id uuid NOT NULL REFERENCES sellers(id),
    product_id uuid NOT NULL,
    warehouse_id uuid NOT NULL REFERENCES warehouses(id),
    quantity bigint NOT NULL CHECK (quantity >= 0),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (product_id, warehouse_id),
    FOREIGN KEY (product_id, seller_id) REFERENCES products(id, seller_id)
);
CREATE INDEX idx_stocks_seller ON stocks (seller_id, updated_at DESC);

CREATE TABLE stock_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id uuid NOT NULL UNIQUE,
    seller_id uuid NOT NULL,
    product_id uuid NOT NULL,
    warehouse_id uuid NOT NULL,
    old_quantity bigint NOT NULL,
    new_quantity bigint NOT NULL,
    changed_at timestamptz NOT NULL
);
CREATE INDEX idx_stock_history_seller_changed ON stock_history (seller_id, changed_at DESC);

CREATE TABLE seller_daily_stats (
    seller_id uuid NOT NULL REFERENCES sellers(id),
    day date NOT NULL,
    orders_count bigint NOT NULL DEFAULT 0,
    sold_items bigint NOT NULL DEFAULT 0,
    revenue_cents bigint NOT NULL DEFAULT 0,
    cancelled_orders bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (seller_id, day)
);

CREATE TABLE processed_events (
    consumer text NOT NULL,
    event_id uuid NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);
