-- Package Delivery schema (dash_ride "Send a Package" feature)
-- ---------------------------------------------------------------------------
-- A package is a delivery job created by a sender, with payment held in
-- escrow by the platform. The lifecycle is:
--   CREATED → AWAITING_DRIVER → DRIVER_ASSIGNED → PICKED_UP → IN_TRANSIT →
--   OUT_FOR_DELIVERY → DELIVERED → QR_SCANNED  (escrow released)
-- Any state (before DELIVERED) can transition to CANCELLED or FAILED.
--
-- Each package shares its id with the underlying `orders` row so the existing
-- escrow / refund machinery in the payment-gateway-service applies without
-- any special-casing for delivery jobs.

CREATE TABLE IF NOT EXISTS order_management.packages (
    package_id           VARCHAR(36) PRIMARY KEY,
    order_id             VARCHAR(36) NOT NULL UNIQUE,
    tracking_number      VARCHAR(32) NOT NULL UNIQUE,

    -- Sender
    sender_user_id       VARCHAR(50) NOT NULL,
    sender_name          VARCHAR(100),
    sender_phone         VARCHAR(32),
    pickup_address       VARCHAR(500),
    pickup_city          VARCHAR(100),
    pickup_state         VARCHAR(100),
    pickup_postal_code   VARCHAR(20),
    pickup_country       VARCHAR(8) DEFAULT 'US',
    pickup_latitude      DOUBLE PRECISION,
    pickup_longitude     DOUBLE PRECISION,

    -- Recipient
    recipient_name       VARCHAR(100) NOT NULL,
    recipient_phone      VARCHAR(32) NOT NULL,
    recipient_email      VARCHAR(150),
    recipient_address    VARCHAR(500) NOT NULL,
    recipient_city       VARCHAR(100),
    recipient_state      VARCHAR(100),
    recipient_postal_code VARCHAR(20),
    recipient_country    VARCHAR(8) DEFAULT 'US',
    recipient_latitude   DOUBLE PRECISION,
    recipient_longitude  DOUBLE PRECISION,
    recipient_notes      VARCHAR(500),

    -- Package properties
    size                 VARCHAR(16) NOT NULL DEFAULT 'MEDIUM',
    category             VARCHAR(32) NOT NULL DEFAULT 'OTHER',
    weight_kg            NUMERIC(10,3) NOT NULL,
    length_cm            NUMERIC(10,2),
    width_cm             NUMERIC(10,2),
    height_cm            NUMERIC(10,2),

    -- Money
    declared_value       NUMERIC(19,4) NOT NULL DEFAULT 0,
    delivery_cost        NUMERIC(19,4) NOT NULL DEFAULT 0,
    transaction_fee      NUMERIC(19,4) NOT NULL DEFAULT 0,
    total_amount         NUMERIC(19,4) NOT NULL DEFAULT 0,
    currency_code        VARCHAR(8) DEFAULT 'TZS',

    -- Options
    requires_signature   BOOLEAN DEFAULT FALSE,
    is_fragile           BOOLEAN DEFAULT FALSE,
    special_instructions VARCHAR(1000),
    scheduled_pickup_at  TIMESTAMP WITH TIME ZONE,

    -- Driver
    driver_user_id       VARCHAR(50),
    driver_name          VARCHAR(100),
    driver_phone         VARCHAR(32),
    vehicle_plate        VARCHAR(32),
    driver_latitude      DOUBLE PRECISION,
    driver_longitude     DOUBLE PRECISION,
    pickup_eta_minutes   INTEGER,
    delivery_eta_minutes INTEGER,

    -- Lifecycle
    status               VARCHAR(32) NOT NULL DEFAULT 'CREATED',
    payment_status       VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    transaction_id       VARCHAR(36),

    -- QR
    qr_code_data         VARCHAR(255),
    qr_code_image        BYTEA,
    qr_code_generated_at TIMESTAMP WITH TIME ZONE,
    qr_code_expires_at   TIMESTAMP WITH TIME ZONE,
    scanned_at           TIMESTAMP WITH TIME ZONE,
    scanned_by_user_id   VARCHAR(50),

    -- Audit
    created_at           TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    picked_up_at         TIMESTAMP WITH TIME ZONE,
    delivered_at         TIMESTAMP WITH TIME ZONE,
    cancelled_at         TIMESTAMP WITH TIME ZONE,
    version              BIGINT NOT NULL DEFAULT 0,

    CONSTRAINT fk_packages_order FOREIGN KEY (order_id)
        REFERENCES order_management.orders(order_id)
);

CREATE INDEX IF NOT EXISTS idx_packages_sender ON order_management.packages (sender_user_id);
CREATE INDEX IF NOT EXISTS idx_packages_driver ON order_management.packages (driver_user_id);
CREATE INDEX IF NOT EXISTS idx_packages_status ON order_management.packages (status);
CREATE INDEX IF NOT EXISTS idx_packages_tracking ON order_management.packages (tracking_number);

-- Status history (audit trail for the dash_ride tracking timeline)
CREATE TABLE IF NOT EXISTS order_management.package_status_history (
    id              BIGSERIAL PRIMARY KEY,
    package_id      VARCHAR(36) NOT NULL,
    previous_status VARCHAR(32),
    new_status      VARCHAR(32) NOT NULL,
    changed_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    changed_by      VARCHAR(50),
    reason          VARCHAR(500),
    latitude        DOUBLE PRECISION,
    longitude       DOUBLE PRECISION,

    CONSTRAINT fk_package_status_history_pkg FOREIGN KEY (package_id)
        REFERENCES order_management.packages(package_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_pkg_status_history_pkg
    ON order_management.package_status_history (package_id, changed_at DESC);