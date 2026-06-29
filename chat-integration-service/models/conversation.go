package models

import (
	"time"

	"gorm.io/gorm"
)

type ConversationState string

const (
	StateIdle             ConversationState = "IDLE"
	StateAwaitingProduct  ConversationState = "AWAITING_PRODUCT"
	StateAwaitingQuantity ConversationState = "AWAITING_QUANTITY"
	StateAwaitingPhone    ConversationState = "AWAITING_PHONE"
	StateAwaitingAddress  ConversationState = "AWAITING_ADDRESS"
	StateConfirming       ConversationState = "CONFIRMING"
	StateProcessing       ConversationState = "PROCESSING"
	StateCompleted        ConversationState = "COMPLETED"
	StateError            ConversationState = "ERROR"
)

// ConversationSession — the parent row.
type ConversationSession struct {
	ID          string            `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID      string            `gorm:"not null;index" json:"user_id"`
	State       ConversationState `gorm:"not null;index" json:"state"`
	PlatformID  string            `json:"platform_id"`
	BuyerID     string            `gorm:"index" json:"buyer_id"`
	Phone       string            `json:"phone"`
	Address     string            `json:"address"`
	ExpiresAt   time.Time         `json:"expires_at"`
	CreatedAt   time.Time         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time         `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt    `gorm:"index" json:"-"`

	Items []ConversationCartItem `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
}

// ConversationCartItem — normalised cart rows. Replaces the previous JSON-blob.
type ConversationCartItem struct {
	ID          string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	SessionID   string    `gorm:"not null;index" json:"session_id"`
	ProductID   string    `gorm:"not null" json:"product_id"`
	ProductName string    `json:"product_name"`
	Price       string    `gorm:"type:numeric(19,4)" json:"price"` // decimal-string
	Currency    string    `json:"currency"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	SellerID    string    `json:"seller_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// MessageLog — per-message audit history.
type MessageLog struct {
	ID          string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	SessionID   string    `gorm:"not null;index" json:"session_id"`
	UserID      string    `gorm:"not null;index" json:"user_id"`
	Direction   string    `gorm:"not null" json:"direction"`
	Message     string    `gorm:"type:text;not null" json:"message"`
	MessageType string    `json:"message_type"`
	Timestamp   time.Time `gorm:"autoCreateTime" json:"timestamp"`
}
