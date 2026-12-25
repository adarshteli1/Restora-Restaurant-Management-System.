CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    level BIGINT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO roles (name, level, description)
VALUES
    ('admin',  100, 'Full system access'),
    ('manager', 50, 'Restaurant management access'),
    ('staff',  10, 'Standard staff access'),
    ('user',1,'User Functionalities')
ON CONFLICT (name) DO NOTHING;