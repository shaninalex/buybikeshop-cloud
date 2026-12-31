CREATE TABLE orders.payments (
    id           BIGSERIAL PRIMARY KEY,
    order_id     BIGINT      NOT NULL REFERENCES orders.orders(id) ON DELETE CASCADE,
    provider     TEXT        NOT NULL,
    provider_ref TEXT        NOT NULL UNIQUE, -- Stripe Checkout Session id
    status       TEXT        NOT NULL,        -- pending, succeeded, expired
    amount_minor BIGINT      NOT NULL CHECK (amount_minor > 0),
    currency     CHAR(3)     NOT NULL,
    checkout_url TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_payments_order_id ON orders.payments (order_id);

-- Processed webhook events: providers deliver the same event more than once.
CREATE TABLE orders.provider_events (
    provider    TEXT        NOT NULL,
    event_id    TEXT        NOT NULL,
    event_type  TEXT        NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, event_id)
);
