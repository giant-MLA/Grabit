package constants

// Transaction statuses
const (
	TransactionStatusPending   = "PENDING"
	TransactionStatusReserved  = "RESERVED"
	TransactionStatusCompleted = "COMPLETED"
	TransactionStatusFailed    = "FAILED"
	TransactionStatusCancelled = "CANCELLED"
)

// Wallet statuses
const (
	WalletStatusActive   = "ACTIVE"
	WalletStatusInactive = "INACTIVE"
	WalletStatusBlocked  = "BLOCKED"
)

// Kafka topics — single source of truth for the whole platform.
const (
	KafkaTopicOrderEvents      = "order-events"
	KafkaTopicPaymentEvents    = "payment-events"
	KafkaTopicNotificationEvents = "notification-events"
	KafkaTopicQrValidated      = "qr-validated"
)

// Service configuration
const (
	DefaultRequestTimeout = 30 // seconds
	DefaultRateLimitRPS   = 100
	DefaultRateLimitBurst = 200
)
