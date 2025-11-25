package models

import (
	"time"

	"gorm.io/gorm"
)

type NotificationChannel string

const (
	ChannelWhatsApp NotificationChannel = "WHATSAPP"
	ChannelSMS      NotificationChannel = "SMS"
	ChannelEmail    NotificationChannel = "EMAIL"
)

type NotificationStatus string

const (
	StatusPending   NotificationStatus = "PENDING"
	StatusSent      NotificationStatus = "SENT"
	StatusDelivered NotificationStatus = "DELIVERED"
	StatusFailed    NotificationStatus = "FAILED"
	StatusRetrying  NotificationStatus = "RETRYING"
)

type Notification struct {
	ID            string              `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	RecipientID   string              `gorm:"not null;index" json:"recipient_id"`
	RecipientType string              `gorm:"not null" json:"recipient_type"` // BUYER, SELLER, PLATFORM
	Channel       NotificationChannel `gorm:"not null;index" json:"channel"`
	TemplateID    *string             `gorm:"index" json:"template_id,omitempty"`
	Subject       string              `json:"subject,omitempty"`
	Message       string              `gorm:"type:text;not null" json:"message"`
	Recipient     string              `gorm:"not null" json:"recipient"` // phone/email
	Status        NotificationStatus  `gorm:"not null;index" json:"status"`
	Priority      int                 `gorm:"default:5" json:"priority"` // 1-10, 10 is highest
	Metadata      string              `gorm:"type:jsonb" json:"metadata,omitempty"`
	OrderID       *string             `gorm:"index" json:"order_id,omitempty"`
	RetryCount    int                 `gorm:"default:0" json:"retry_count"`
	MaxRetries    int                 `gorm:"default:3" json:"max_retries"`
	ScheduledAt   *time.Time          `json:"scheduled_at,omitempty"`
	SentAt        *time.Time          `json:"sent_at,omitempty"`
	DeliveredAt   *time.Time          `json:"delivered_at,omitempty"`
	FailedAt      *time.Time          `json:"failed_at,omitempty"`
	ErrorMessage  string              `gorm:"type:text" json:"error_message,omitempty"`
	ExternalID    string              `gorm:"index" json:"external_id,omitempty"` // Provider's message ID
	CreatedAt     time.Time           `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time           `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     gorm.DeletedAt      `gorm:"index" json:"-"`
}

type NotificationTemplate struct {
	ID          string              `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name        string              `gorm:"uniqueIndex;not null" json:"name"`
	Channel     NotificationChannel `gorm:"not null" json:"channel"`
	Subject     string              `json:"subject,omitempty"` // For email
	Template    string              `gorm:"type:text;not null" json:"template"`
	Variables   string              `gorm:"type:jsonb" json:"variables,omitempty"` // Expected variables
	Description string              `gorm:"type:text" json:"description,omitempty"`
	Active      bool                `gorm:"default:true" json:"active"`
	CreatedAt   time.Time           `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time           `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt      `gorm:"index" json:"-"`
}

type DeliveryStatus struct {
	ID             string             `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	NotificationID string             `gorm:"not null;index" json:"notification_id"`
	Status         NotificationStatus `gorm:"not null" json:"status"`
	StatusMessage  string             `gorm:"type:text" json:"status_message,omitempty"`
	ProviderStatus string             `json:"provider_status,omitempty"`
	Timestamp      time.Time          `gorm:"autoCreateTime" json:"timestamp"`
	Metadata       string             `gorm:"type:jsonb" json:"metadata,omitempty"`
}
