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

// OrderEventNotifier subscribes to order-events and pushes a notification to
// the relevant recipient for each transition.
func OrderEventNotifier(brokers []string, topic, group string, svc *NotificationService, logger *utils.Logger) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        group,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})
	go func() {
		ctx := context.Background()
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				logger.Errorf("order-events read err: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}
			var e map[string]any
			if err := json.Unmarshal(msg.Value, &e); err != nil {
				continue
			}
			status, _ := e["status"].(string)
			orderID, _ := e["orderId"].(string)
			if orderID == "" {
				continue
			}
			recipient := "BUYER"
			recipientID, _ := e["buyerId"].(string)
			if status == "DELIVERED" || status == "REFUNDED" {
				recipient = "SELLER"
				recipientID, _ = e["sellerId"].(string)
			}

			message := fmt.Sprintf("Order %s moved to status %s", orderID, status)
			notif := &models.Notification{
				RecipientID:   recipientID,
				RecipientType: recipient,
				Channel:       models.ChannelEmail,
				Subject:       fmt.Sprintf("Order %s update", orderID),
				Message:       message,
				Status:        models.StatusPending,
				MaxRetries:    3,
			}
			oid := orderID
			notif.OrderID = &oid
			if err := svc.SendNotification(notif); err != nil {
				logger.Errorf("notify order-event failed: %v", err)
			}
		}
	}()
	return nil
}
