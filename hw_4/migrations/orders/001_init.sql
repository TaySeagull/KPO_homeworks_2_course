CREATE TABLE IF NOT EXISTS orders (
 id TEXT PRIMARY KEY, user_id TEXT NOT NULL, account_id TEXT NOT NULL,
 amount BIGINT NOT NULL CHECK(amount > 0),
 status TEXT NOT NULL CHECK(status IN ('PENDING','PAID','FAILED')),
 receipt JSONB, created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_orders_user_created ON orders(user_id,created_at DESC);
CREATE TABLE IF NOT EXISTS outbox (
 id TEXT PRIMARY KEY, topic TEXT NOT NULL, payload JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL, published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_orders_outbox_pending ON outbox(created_at) WHERE published_at IS NULL;