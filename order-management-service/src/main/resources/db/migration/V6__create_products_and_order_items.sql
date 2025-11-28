-- Create products table
CREATE TABLE IF NOT EXISTS order_management.products (
    product_id VARCHAR(36) PRIMARY KEY,
    seller_id VARCHAR(36) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(19, 2) NOT NULL,
    currency_code VARCHAR(3) DEFAULT 'TZS',
    category VARCHAR(100),
    stock_quantity INTEGER DEFAULT 0,
    sku VARCHAR(100),
    image_url VARCHAR(500),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    version BIGINT DEFAULT 0
);

-- Create order_items table
CREATE TABLE IF NOT EXISTS order_management.order_items (
    order_item_id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price DECIMAL(19, 2) NOT NULL,
    total_price DECIMAL(19, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version BIGINT DEFAULT 0,
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES order_management.orders(order_id),
    CONSTRAINT fk_order_items_product FOREIGN KEY (product_id) REFERENCES order_management.products(product_id)
);

-- Create indexes for better query performance
CREATE INDEX idx_products_seller_id ON order_management.products(seller_id);
CREATE INDEX idx_products_name ON order_management.products(name);
CREATE INDEX idx_products_category ON order_management.products(category);
CREATE INDEX idx_products_is_active ON order_management.products(is_active);
CREATE INDEX idx_order_items_order_id ON order_management.order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_management.order_items(product_id);
