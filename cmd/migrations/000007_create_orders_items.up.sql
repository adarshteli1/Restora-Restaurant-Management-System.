CREATE TABLE IF NOT EXISTS order_items (
    order_item_id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(order_id) ON DELETE CASCADE,
    food_item_id BIGINT NOT NULL REFERENCES foods(food_item_id),
    quantity VARCHAR(1) NOT NULL
        CHECK (quantity IN ('S', 'M', 'L')),
    unit_price NUMERIC(10,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_order_items_order_id
ON order_items(order_id);