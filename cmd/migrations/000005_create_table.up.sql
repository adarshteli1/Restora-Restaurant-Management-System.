CREATE TABLE tables(
    table_id BIGSERIAL PRIMARY KEY,
    guests_limit bigint not NULL,
    table_occupied boolean not null DEFAULT false
);
