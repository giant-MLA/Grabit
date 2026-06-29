-- Idempotency key tracking (Redis is the hot store; this table is the durable
-- log so we can detect duplicate writes across cache evictions).
CREATE TABLE IF NOT EXISTS order_management.idempotency_keys (
    idempotency_key VARCHAR(80) PRIMARY KEY,
    response_body   TEXT         NOT NULL,
    order_id        VARCHAR(36),
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP + INTERVAL '7 days'
);
CREATE INDEX IF NOT EXISTS idx_idempotency_keys_expires_at
    ON order_management.idempotency_keys (expires_at);

-- Daily purge of expired entries (kept tiny — only used as audit/backstop).
