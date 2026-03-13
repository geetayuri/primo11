-- Migration: 001_create_products2_table
-- Description: Creates the products2 table

CREATE TABLE IF NOT EXISTS products2 (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255)   NOT NULL,
    description TEXT,
    sale_price  DECIMAL(10, 2),
    price       DECIMAL(10, 2) NOT NULL,
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);
