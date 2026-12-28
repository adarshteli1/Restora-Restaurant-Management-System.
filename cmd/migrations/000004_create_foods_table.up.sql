CREATE TABLE foods (
    food_id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price NUMERIC(10,2) NOT NULL,
    food_image TEXT NOT NULL,
    menu_id BIGINT NOT NULL REFERENCES menus(menu_id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);