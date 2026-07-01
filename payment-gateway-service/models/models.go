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
	TxDelivery  TransactionType = "DELIVERY" // marks a row as a package-delivery escrow
)

// Transaction represents an immutable escrow movement.
type Transaction struct {
	ID             uint64            `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"-"`
	OrderID        string            `gorm:"not null;index" json:"order_id"`
	UserID         string            `gorm:"not null;index" json:"user_id"` // the wallet being debited (buyer/sender)
	SellerID       string            `gorm:"index" json:"seller_id"`        // merchant wallet on release (when applicable)

	// Package-delivery specific fields. For non-delivery orders these stay
	// zero; for delivery orders (Type=TxDelivery) they carry the split that
	// happens on QR_SCANNED release.
	DriverID            string `gorm:"index" json:"driver_id,omitempty"`            // wallet credited the delivery_cost
	DeclaredValue       string `gorm:"type:numeric(19,4);default:0" json:"declared_value"` // merchant payout portion
	DeliveryCost        string `gorm:"type:numeric(19,4);default:0" json:"delivery_cost"`  // driver payout portion
	Currency            string `gorm:"type:varchar(8);default:'USD'" json:"currency"`

	Amount         string            `gorm:"type:numeric(19,4);not null" json:"amount"`
	TransactionFee string            `gorm:"type:numeric(19,4);default:0" json:"transaction_fee"`
	TotalAmount    string            `gorm:"type:numeric(19,4);not null" json:"total_amount"`
	Type           TransactionType   `gorm:"not null" json:"type"`
	Status         TransactionStatus `gorm:"default:'PENDING';index" json:"status"`
}
