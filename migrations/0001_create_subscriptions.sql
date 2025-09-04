-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name TEXT NOT NULL CHECK (length(trim(service_name)) > 0),
    price INTEGER NOT NULL CHECK (price >= 0),
    user_id UUID NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (char_length(service_name) <= 100),
    CHECK (date_trunc('month', start_date) = start_date),
    CHECK (end_date IS NULL OR date_trunc('month', end_date) = end_date),
    CHECK (end_date IS NULL OR end_date >= start_date)
);
-- +goose Down
DROP TABLE IF EXISTS subscriptions;