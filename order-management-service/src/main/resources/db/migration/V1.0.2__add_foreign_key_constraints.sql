-- Add foreign key constraints only if they don't already exist
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_orders_buyer_id' 
        AND table_schema = 'order_management'
        AND table_name = 'orders'
    ) THEN
        ALTER TABLE order_management.orders
            ADD CONSTRAINT fk_orders_buyer_id FOREIGN KEY (buyer_id) REFERENCES order_management.users(user_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_orders_seller_id' 
        AND table_schema = 'order_management'
        AND table_name = 'orders'
    ) THEN
        ALTER TABLE order_management.orders
            ADD CONSTRAINT fk_orders_seller_id FOREIGN KEY (seller_id) REFERENCES order_management.users(user_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_notifications_recipient_id' 
        AND table_schema = 'order_management'
        AND table_name = 'order_notifications'
    ) THEN
        ALTER TABLE order_management.order_notifications
            ADD CONSTRAINT fk_notifications_recipient_id FOREIGN KEY (recipient_id) REFERENCES order_management.users(user_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_transactions_order_id' 
        AND table_schema = 'order_management'
        AND table_name = 'payment_transactions'
    ) THEN
        ALTER TABLE order_management.payment_transactions
            ADD CONSTRAINT fk_transactions_order_id FOREIGN KEY (order_id) REFERENCES order_management.orders(order_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_qr_codes_order_id' 
        AND table_schema = 'order_management'
        AND table_name = 'qr_codes'
    ) THEN
        ALTER TABLE order_management.qr_codes
            ADD CONSTRAINT fk_qr_codes_order_id FOREIGN KEY (order_id) REFERENCES order_management.orders(order_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_status_history_order_id' 
        AND table_schema = 'order_management'
        AND table_name = 'order_status_history'
    ) THEN
        ALTER TABLE order_management.order_status_history
            ADD CONSTRAINT fk_status_history_order_id FOREIGN KEY (order_id) REFERENCES order_management.orders(order_id) ON DELETE CASCADE;
    END IF;
    
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_name = 'fk_events_order_id' 
        AND table_schema = 'order_management'
        AND table_name = 'order_events'
    ) THEN
        ALTER TABLE order_management.order_events
            ADD CONSTRAINT fk_events_order_id FOREIGN KEY (order_id) REFERENCES order_management.orders(order_id) ON DELETE CASCADE;
    END IF;
END $$;