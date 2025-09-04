-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

ALTER TABLE subscriptions
    ALTER COLUMN id TYPE uuid USING id::uuid;

ALTER TABLE subscriptions
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE subscriptions
    ALTER COLUMN id SET NOT NULL;

-- +goose Down
ALTER TABLE subscriptions
    ALTER COLUMN id DROP DEFAULT;

ALTER TABLE subscriptions
    ALTER COLUMN id TYPE text USING id::text;