-- +goose Up
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id        ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name   ON subscriptions(service_name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_start_date     ON subscriptions(start_date);
CREATE INDEX IF NOT EXISTS idx_subscriptions_end_date       ON subscriptions(end_date);
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_service   ON subscriptions(user_id, service_name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_created_at     ON subscriptions(created_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trg_subscriptions_updated_at ON subscriptions;
CREATE TRIGGER trg_subscriptions_updated_at
BEFORE UPDATE ON subscriptions
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_subscriptions_updated_at ON subscriptions;
DROP FUNCTION IF EXISTS set_updated_at();

DROP INDEX IF EXISTS idx_subscriptions_created_at;
DROP INDEX IF EXISTS idx_subscriptions_user_service;
DROP INDEX IF EXISTS idx_subscriptions_end_date;
DROP INDEX IF EXISTS idx_subscriptions_start_date;
DROP INDEX IF EXISTS idx_subscriptions_service_name;
DROP INDEX IF EXISTS idx_subscriptions_user_id;
