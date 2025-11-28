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

type ConversationSession struct {
	ID              string            `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID          string            `gorm:"not null;index" json:"user_id"` // Phone number
	State           ConversationState `gorm:"not null;index" json:"state"`
	OrderData       string            `gorm:"type:jsonb" json:"order_data"` // JSON with collected data
	CreatedAt       time.Time         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time         `gorm:"autoUpdateTime" json:"updated_at"`
	ExpiresAt       time.Time         `json:"expires_at"`
	DeletedAt       gorm.DeletedAt    `gorm:"index" json:"-"`
	OrderDataStruct *OrderData        `gorm:"-" json:"-"` // Helper field for easier manipulation, not persisted
}

type OrderData struct {
	ProductID    string     `json:"product_id"`
	ProductName  string     `json:"product_name"`
	Price        float64    `json:"price"`
	SellerID     string     `json:"seller_id"`
	Quantity     int        `json:"quantity"`
	Phone        string     `json:"phone"`
	Address      string     `json:"address"`
	BuyerID      string     `json:"buyer_id"`
	PlatformID   string     `json:"platform_id"`
	CurrencyCode string     `json:"currency_code"`
	Cart         []CartItem `json:"cart"`
}

type CartItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
}

type MessageLog struct {
	ID          string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	SessionID   string    `gorm:"not null;index" json:"session_id"`
	UserID      string    `gorm:"not null;index" json:"user_id"`
	Direction   string    `gorm:"not null" json:"direction"` // INBOUND, OUTBOUND
	Message     string    `gorm:"type:text;not null" json:"message"`
	MessageType string    `json:"message_type"` // TEXT, IMAGE, etc.
	Timestamp   time.Time `gorm:"autoCreateTime" json:"timestamp"`
}
