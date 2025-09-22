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

// Kafka topics
const (
	KafkaTopicPaymentEvents = "payment-events"
)

// Service configuration
const (
	DefaultRequestTimeout = 30 // seconds
	DefaultRateLimitRPS   = 100 // requests per second
	DefaultRateLimitBurst = 200 // burst limit
)