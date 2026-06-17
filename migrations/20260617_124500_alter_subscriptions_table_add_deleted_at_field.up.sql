ALTER TABLE subscriptions ADD COLUMN deleted_at TIMESTAMP;
CREATE INDEX idx_users_deleted_at ON subscriptions(deleted_at);