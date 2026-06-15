CREATE TABLE subscriptions (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid() unique,
    service_name VARCHAR(100) NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0),
    user_uuid UUID NOT NULL,
    start_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_services_user_uuid ON subscriptions (user_uuid);