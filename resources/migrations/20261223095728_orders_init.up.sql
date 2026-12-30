CREATE SCHEMA IF NOT EXISTS orders;

CREATE SEQUENCE orders.order_number_seq START 1;

CREATE TABLE orders.orders (
    id              BIGSERIAL PRIMARY KEY,
    number          TEXT        NOT NULL UNIQUE, -- e.g. BBS-2026-000123
    public_token    TEXT        NOT NULL UNIQUE, -- 32 bytes crypto/rand (base64url)
    status          TEXT        NOT NULL,
    email           TEXT        NOT NULL,
    full_name       TEXT        NOT NULL,
    phone           TEXT        NOT NULL DEFAULT '',
    ship_country    CHAR(2)     NOT NULL,        -- ISO 3166-1 alpha-2
    ship_city       TEXT        NOT NULL,
    ship_postcode   TEXT        NOT NULL,
    ship_line1      TEXT        NOT NULL,
    ship_line2      TEXT        NOT NULL DEFAULT '',
    currency        CHAR(3)     NOT NULL,        -- EUR
    subtotal_minor  BIGINT      NOT NULL CHECK (subtotal_minor >= 0),
    shipping_minor  BIGINT      NOT NULL DEFAULT 0 CHECK (shipping_minor >= 0),
    total_minor     BIGINT      NOT NULL CHECK (total_minor >= 0),
    version         INT         NOT NULL DEFAULT 1, -- optimistic locking
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL            -- created_at + 30m for auto-cancel
);

CREATE INDEX idx_orders_status_expires_at
    ON orders.orders (expires_at)
    WHERE status = 'pending_payment';

CREATE TABLE orders.order_items (
    id               BIGSERIAL PRIMARY KEY,
    order_id         BIGINT NOT NULL REFERENCES orders.orders(id) ON DELETE CASCADE,
    variant_id       BIGINT NOT NULL, -- logical ref into catalog, no cross-schema FK
    product_id       BIGINT NOT NULL,
    product_title    TEXT   NOT NULL, -- snapshot at purchase time
    variant_title    TEXT   NOT NULL,
    sku              TEXT   NOT NULL DEFAULT '',
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor >= 0),
    qty              INT    NOT NULL CHECK (qty > 0),
    line_total_minor BIGINT NOT NULL CHECK (line_total_minor >= 0)
);

CREATE INDEX idx_order_items_order_id ON orders.order_items (order_id);

CREATE TABLE orders.order_status_history (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT      NOT NULL REFERENCES orders.orders(id) ON DELETE CASCADE,
    from_status TEXT        NULL,
    to_status   TEXT        NOT NULL,
    reason      TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_order_status_history_order_id ON orders.order_status_history (order_id);

CREATE TABLE orders.idempotency_keys (
    key          TEXT        PRIMARY KEY,
    request_hash TEXT        NOT NULL, -- SHA-256 of canonical request body
    order_id     BIGINT      NOT NULL REFERENCES orders.orders(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL  -- TTL, e.g. 24h
);

CREATE INDEX idx_idempotency_keys_expires_at ON orders.idempotency_keys (expires_at);
