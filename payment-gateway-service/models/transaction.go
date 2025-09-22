package models

import "gorm.io/gorm"

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionPending   TransactionStatus = "PENDING"
	TransactionReserved  TransactionStatus = "RESERVED"
	TransactionCompleted TransactionStatus = "COMPLETED"
	TransactionFailed    TransactionStatus = "FAILED"
	TransactionCancelled TransactionStatus = "CANCELLED"
)

type Transaction struct {
	gorm.Model
	OrderID        string            `gorm:"not null"`
	UserID         string            `gorm:"not null"`
	Amount         float64           `gorm:"not null"`
	TransactionFee float64           `gorm:"default:0.0"`
	TotalAmount    float64           `gorm:"not null"`
	Status         TransactionStatus `gorm:"default:'PENDING'"`
}