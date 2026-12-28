CREATE TABLE foods (
    food_item_id BIGSERIAL PRIMARY KEY,
    food_item_name VARCHAR(100) NOT NULL,
    food_item_price NUMERIC(10,2) NOT NULL,
    food_item_image TEXT NOT NULL,
    menu_id BIGINT NOT NULL REFERENCES menus(menu_id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_foods_menu_id ON foods(menu_id);