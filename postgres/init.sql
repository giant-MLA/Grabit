-- Bootstrap databases for the Grabit/Milkshake platform.
-- Loaded once by the postgres container on first boot, or by the
-- k8s init-script ConfigMap in production deployments.
CREATE DATABASE order_service_db;
CREATE DATABASE payment_service_db;
CREATE DATABASE qr_code_service_db;
CREATE DATABASE notification_service_db;
CREATE DATABASE chat_service_db;

-- The order_management schema is created by Flyway inside order_service_db at application startup.
-- Other services use AutoMigrate against their respective DBs.
