CREATE SCHEMA IF NOT EXISTS order_management;

-- Create orders table
CREATE TABLE IF NOT EXISTS order_management.orders (
    order_id VARCHAR(36) PRIMARY KEY,
    buyer_id VARCHAR(36) NOT NULL,
    seller_id VARCHAR(36) NOT NULL,
    platform_id VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'CREATED',
    amount DECIMAL(15,2) NOT NULL,
    transaction_fee DECIMAL(15,2) DEFAULT 0.0,
    currency_code VARCHAR(3) DEFAULT 'USD',
    delivery_address VARCHAR(255),
    delivery_city VARCHAR(100),
    delivery_state VARCHAR(100),
    delivery_postal_code VARCHAR(20),
    delivery_country VARCHAR(2) DEFAULT 'US',
    contact_info VARCHAR(100),
    contact_phone VARCHAR(20),
    contact_email VARCHAR(255),
    delivery_window_start TIMESTAMP WITH TIME ZONE,
    delivery_window_end TIMESTAMP WITH TIME ZONE,
    delivery_cost DECIMAL(15,2) DEFAULT 0.0,
    delivery_instructions TEXT,
    delivery_method VARCHAR(50) DEFAULT 'STANDARD',
    transaction_id VARCHAR(36),
    payment_status VARCHAR(50) DEFAULT 'PENDING',
    payment_method VARCHAR(50),
    payment_gateway VARCHAR(50),
    escrow_account_id VARCHAR(36),
    escrow_released_at TIMESTAMP WITH TIME ZONE,
    refund_id VARCHAR(36),
    refund_amount DECIMAL(15,2),
    refund_reason TEXT,
    qr_code_data TEXT,
    qr_code_generated_at TIMESTAMP WITH TIME ZONE,
    qr_code_expires_at TIMESTAMP WITH TIME ZONE,
    tracking_number VARCHAR(100),
    delivery_provider VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    confirmed_at TIMESTAMP WITH TIME ZONE,
    shipped_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    version BIGINT DEFAULT 0
);

-- Create payment_transactions table
CREATE TABLE IF NOT EXISTS order_management.payment_transactions (
    transaction_id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL, -- RESERVE, CAPTURE, RELEASE, REFUND, CANCEL
    amount DECIMAL(15,2) NOT NULL,
    currency_code VARCHAR(3) NOT NULL DEFAULT 'USD',
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    gateway_transaction_id VARCHAR(100),
    gateway_response JSONB,
    processing_fee DECIMAL(15,2) DEFAULT 0.0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP WITH TIME ZONE,
    failed_at TIMESTAMP WITH TIME ZONE,
    failure_reason TEXT,
    retry_count INTEGER DEFAULT 0
);

-- Create qr_codes table
CREATE TABLE IF NOT EXISTS order_management.qr_codes (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    qr_code_data TEXT NOT NULL UNIQUE,
    qr_code_image BYTEA,
    generated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    scanned_at TIMESTAMP WITH TIME ZONE,
    scanned_by VARCHAR(36),
    is_active BOOLEAN DEFAULT true,
    scan_count INTEGER DEFAULT 0
);

-- Create order_status_history table
CREATE TABLE IF NOT EXISTS order_management.order_status_history (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    previous_status VARCHAR(50),
    new_status VARCHAR(50) NOT NULL,
    changed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    changed_by VARCHAR(36),
    reason TEXT,
    metadata JSONB
);

-- Create order_events table
CREATE TABLE IF NOT EXISTS order_management.order_events (
    event_id SERIAL PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    event_data JSONB NOT NULL,
    event_version INTEGER NOT NULL DEFAULT 1,
    aggregate_version BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(36),
    correlation_id VARCHAR(36),
    causation_id VARCHAR(36)
);

-- Create order_notifications table
CREATE TABLE IF NOT EXISTS order_management.order_notifications (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    notification_type VARCHAR(50) NOT NULL,
    recipient_type VARCHAR(20) NOT NULL, -- BUYER, SELLER, PLATFORM, ADMIN
    recipient_id VARCHAR(36) NOT NULL,
    channel VARCHAR(20) NOT NULL, -- EMAIL, SMS, PUSH, WHATSAPP, WEBHOOK
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    subject VARCHAR(255),
    message TEXT NOT NULL,
    template_id VARCHAR(50),
    scheduled_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    failed_at TIMESTAMP WITH TIME ZONE,
    failure_reason TEXT,
    retry_count INTEGER DEFAULT 0,
    metadata JSONB
);