package models

import (
	"time"

	"gorm.io/gorm"
)

// WalletStatus represents the status of a wallet.
type WalletStatus string

const (
	WalletActive   WalletStatus = "ACTIVE"
	WalletInactive WalletStatus = "INACTIVE"
	WalletBlocked  WalletStatus = "BLOCKED"
)

// Wallet represents the funds available to a user.
type Wallet struct {
	ID           uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	UserID       string       `gorm:"unique;not null" json:"user_id"`
	Balance      string       `gorm:"type:numeric(19,4);default:0" json:"balance"`     // decimal-string
	Reserved     string       `gorm:"type:numeric(19,4);default:0" json:"reserved"`    // decimal-string
	Status       WalletStatus `gorm:"default:'ACTIVE'" json:"status"`
}

// TransactionStatus represents the status of a transaction.
type TransactionStatus string

const (
	TransactionPending   TransactionStatus = "PENDING"
	TransactionReserved  TransactionStatus = "RESERVED"
	TransactionCompleted TransactionStatus = "COMPLETED"
	TransactionFailed    TransactionStatus = "FAILED"
	TransactionCancelled TransactionStatus = "CANCELLED"
)

// TransactionType represents money movement semantics.
type TransactionType string

const (
	TxReserve   TransactionType = "RESERVE"
	TxRelease   TransactionType = "RELEASE"
	TxRefund    TransactionType = "REFUND"
	TxCancel    TransactionType = "CANCEL"
)

// Transaction represents an immutable escrow movement.
type Transaction struct {
	ID             uint64            `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"-"`
	OrderID        string            `gorm:"not null;index" json:"order_id"`
	UserID         string            `gorm:"not null;index" json:"user_id"` // the wallet being debited (buyer)
	SellerID       string            `gorm:"index" json:"seller_id"`        // the wallet being credited on release
	Amount         string            `gorm:"type:numeric(19,4);not null" json:"amount"`
	TransactionFee string            `gorm:"type:numeric(19,4);default:0" json:"transaction_fee"`
	TotalAmount    string            `gorm:"type:numeric(19,4);not null" json:"total_amount"`
	Type           TransactionType   `gorm:"not null" json:"type"`
	Status         TransactionStatus `gorm:"default:'PENDING';index" json:"status"`
}
