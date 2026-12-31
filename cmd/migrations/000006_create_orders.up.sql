CREATE TABLE IF NOT EXISTS orders (
    order_id BIGSERIAL PRIMARY KEY,
    table_id BIGINT NOT NULL REFERENCES tables(table_id),
    order_status VARCHAR(20) NOT NULL DEFAULT 'OPEN'
        CHECK (order_status IN ('OPEN', 'COMPLETED', 'CANCELLED')),
    order_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Only one OPEN order per table at a time
CREATE UNIQUE INDEX idx_orders_one_open_per_table
ON orders(table_id)
WHERE order_status = 'OPEN';