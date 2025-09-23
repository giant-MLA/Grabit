-- +goose Up
-- +goose StatementBegin
-- Insert sample wallets
INSERT INTO wallets (user_id, balance, reserved, status, created_at, updated_at)
VALUES 
    ('buyer1', 1000.00, 0.00, 'ACTIVE', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('seller1', 0.00, 0.00, 'ACTIVE', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('admin1', 0.00, 0.00, 'ACTIVE', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (user_id) DO NOTHING;

-- Insert sample transactions
INSERT INTO transactions (order_id, user_id, amount, transaction_fee, total_amount, status, created_at, updated_at)
VALUES 
    ('order1', 'buyer1', 100.00, 2.50, 102.50, 'PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('order2', 'buyer1', 250.00, 5.00, 255.00, 'PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM transactions WHERE order_id IN ('order1', 'order2');
DELETE FROM wallets WHERE user_id IN ('buyer1', 'seller1', 'admin1');
-- +goose StatementEnd