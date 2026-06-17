ALTER TABLE subscriptions ADD COLUMN deleted_at TIMESTAMP;

CREATE INDEX idx_users_deleted_at ON subscriptions(deleted_at);
CREATE INDEX CONCURRENTLY idx_subscriptions_user_service_start ON subscriptions (user_uuid, service_name, start_date);