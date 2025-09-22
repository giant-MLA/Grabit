package models

import "gorm.io/gorm"

// WalletStatus represents the status of a wallet
type WalletStatus string

const (
	WalletActive   WalletStatus = "ACTIVE"
	WalletInactive WalletStatus = "INACTIVE"
	WalletBlocked  WalletStatus = "BLOCKED"
)

type Wallet struct {
	gorm.Model
	UserID    string      `gorm:"unique;not null"`
	Balance   float64     `gorm:"default:0.0"`
	Reserved  float64     `gorm:"default:0.0"`
	Status    WalletStatus `gorm:"default:'ACTIVE'"`
}
