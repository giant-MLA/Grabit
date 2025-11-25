package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/utils"
	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader              *kafka.Reader
	notificationService *NotificationService
	logger              *utils.Logger
	ctx                 context.Context
	cancel              context.CancelFunc
}

type NotificationEvent struct {
	RecipientID   string                     `json:"recipient_id"`
	RecipientType string                     `json:"recipient_type"`
	Channel       models.NotificationChannel `json:"channel"`
	TemplateName  string                     `json:"template_name,omitempty"`
	Subject       string                     `json:"subject,omitempty"`
	Message       string                     `json:"message"`
	Recipient     string                     `json:"recipient"` // phone/email
	Priority      int                        `json:"priority"`
	OrderID       string                     `json:"order_id,omitempty"`
	Variables     map[string]interface{}     `json:"variables,omitempty"`
}

func NewKafkaConsumer(
	brokers []string,
	topic string,
	groupID string,
	notificationService *NotificationService,
	logger *utils.Logger,
) (*KafkaConsumer, error) {
	ctx, cancel := context.WithCancel(context.Background())

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})

	return &KafkaConsumer{
		reader:              reader,
		notificationService: notificationService,
		logger:              logger,
		ctx:                 ctx,
		cancel:              cancel,
	}, nil
}

func (kc *KafkaConsumer) Start() {
	kc.logger.Info("Kafka consumer started")

	for {
		select {
		case <-kc.ctx.Done():
			kc.logger.Info("Kafka consumer stopped")
			return
		default:
			msg, err := kc.reader.ReadMessage(kc.ctx)
			if err != nil {
				if err == context.Canceled {
					return
				}
				kc.logger.Errorf("Error reading message: %v", err)
				continue
			}

			kc.logger.Debugf("Received message: %s", string(msg.Value))

			if err := kc.processMessage(msg.Value); err != nil {
				kc.logger.Errorf("Error processing message: %v", err)
			}
		}
	}
}

func (kc *KafkaConsumer) processMessage(data []byte) error {
	var event NotificationEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	kc.logger.Infof("Processing notification event for recipient %s via %s", event.RecipientID, event.Channel)

	// Create notification from event
	notification := &models.Notification{
		RecipientID:   event.RecipientID,
		RecipientType: event.RecipientType,
		Channel:       event.Channel,
		Subject:       event.Subject,
		Message:       event.Message,
		Recipient:     event.Recipient,
		Status:        models.StatusPending,
		Priority:      event.Priority,
		MaxRetries:    3,
	}

	if event.OrderID != "" {
		notification.OrderID = &event.OrderID
	}

	// If template name is provided, render it
	if event.TemplateName != "" {
		renderedMessage, err := kc.notificationService.TemplateService.RenderTemplate(event.TemplateName, event.Variables)
		if err != nil {
			kc.logger.Warnf("Failed to render template %s: %v, using raw message", event.TemplateName, err)
		} else {
			notification.Message = renderedMessage
			notification.TemplateID = &event.TemplateName
		}
	}

	// Send notification
	if err := kc.notificationService.SendNotification(notification); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	kc.logger.Infof("Notification sent successfully: ID=%s", notification.ID)
	return nil
}

func (kc *KafkaConsumer) Close() error {
	kc.cancel()
	return kc.reader.Close()
}
