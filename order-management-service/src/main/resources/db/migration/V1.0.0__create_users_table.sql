CREATE SCHEMA IF NOT EXISTS order_management;

-- Create tables for order-management-service
CREATE TABLE IF NOT EXISTS order_management.users (
    user_id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone_number VARCHAR(15) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_management.user_roles (
    user_id VARCHAR(36) NOT NULL,
    role VARCHAR(50) NOT NULL,
    PRIMARY KEY (user_id, role),
    CONSTRAINT fk_user_roles_user_id FOREIGN KEY (user_id) REFERENCES order_management.users(user_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_users_email ON order_management.users(email);
CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON order_management.user_roles(user_id);

-- Insert test users if they don't exist
INSERT INTO order_management.users (user_id, username, email, phone_number, created_at, updated_at)
VALUES
    ('buyer1', 'buyer_user', 'buyer1@example.com', '+1234567890', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO order_management.users (user_id, username, email, phone_number, created_at, updated_at)
VALUES
    ('seller1', 'seller_user', 'seller1@example.com', '+1987654321', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO order_management.users (user_id, username, email, phone_number, created_at, updated_at)
VALUES
    ('admin1', 'admin_user', 'admin1@example.com', '+1123456789', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO order_management.user_roles (user_id, role)
VALUES
    ('buyer1', 'BUYER')
ON CONFLICT (user_id, role) DO NOTHING;

INSERT INTO order_management.user_roles (user_id, role)
VALUES
    ('seller1', 'SELLER')
ON CONFLICT (user_id, role) DO NOTHING;

INSERT INTO order_management.user_roles (user_id, role)
VALUES
    ('admin1', 'ADMIN')
ON CONFLICT (user_id, role) DO NOTHING;