-- Events waiting to be published to RabbitMQ, see pkg/outbox.
CREATE TABLE orders.outbox (
    id              UUID        PRIMARY KEY,
    event_type      TEXT        NOT NULL,
    payload         JSONB       NOT NULL, -- the whole event envelope
    headers         JSONB       NOT NULL, -- trace context
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    attempts        INT         NOT NULL DEFAULT 0, -- failed ones
    last_error      TEXT        NOT NULL DEFAULT '',
    published_at    TIMESTAMPTZ NULL
);

CREATE INDEX idx_outbox_unpublished
    ON orders.outbox (next_attempt_at, id)
    WHERE published_at IS NULL;
