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
//
// For package-delivery events (status starts with PACKAGE_) it dispatches
// to the right party:
//   - PACKAGE_CREATED          → sender ("your package is booked")
//                                + recipient phone/email ("you have a package on the way")
//   - PACKAGE_DRIVER_ASSIGNED  → sender ("driver X is picking up your package")
//   - PACKAGE_PICKED_UP        → recipient ("your package is on its way")
//   - PACKAGE_IN_TRANSIT       → recipient
//   - PACKAGE_OUT_FOR_DELIVERY → recipient ("arriving soon")
//   - PACKAGE_DELIVERED        → recipient ("scan QR to release payment")
//   - PACKAGE_QR_SCANNED       → sender ("payment released") + driver ("payout sent")
//   - PACKAGE_CANCELLED        → sender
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

			if isPackageStatus(status) {
				dispatchPackageNotifications(e, status, orderID, svc, logger)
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

func isPackageStatus(status string) bool {
	return len(status) >= 7 && status[:7] == "PACKAGE"
}

// dispatchPackageNotifications fans a package event out to the relevant
// people. Recipient phone numbers come from the event payload (set by
// the order-management-service). UserIDs are stored as the RecipientID —
// the notification service doesn't have its own user directory, callers
// are expected to resolve them in the consumer.
func dispatchPackageNotifications(
	e map[string]any,
	status, orderID string,
	svc *NotificationService,
	logger *utils.Logger,
) {
	trackingNumber, _ := e["trackingNumber"].(string)
	senderUserID, _ := e["senderUserId"].(string)
	if senderUserID == "" {
		senderUserID, _ = e["buyerId"].(string)
	}
	senderPhone, _ := e["senderPhone"].(string)
	recipientPhone, _ := e["recipientPhone"].(string)
	recipientName, _ := e["recipientName"].(string)
	driverUserID, _ := e["driverId"].(string)
	driverPhone, _ := e["driverPhone"].(string)
	driverName, _ := e["driverName"].(string)
	deliveryCost, _ := e["deliveryCost"].(string)
	declaredValue, _ := e["declaredValue"].(string)
	currency, _ := e["currency"].(string)
	if currency == "" {
		currency = "TZS"
	}

	oid := orderID

	// Template-driven notifications (registered at startup). Falls back to
	// plain text if template is missing.
	send := func(recipientID, recipientType, channel, recipient, subject, body string) {
		notif := &models.Notification{
			RecipientID:   recipientID,
			RecipientType: recipientType,
			Channel:       models.NotificationChannel(channel),
			Subject:       subject,
			Message:       body,
			Recipient:     recipient,
			Status:        models.StatusPending,
			Priority:      7,
			MaxRetries:    3,
		}
		notif.OrderID = &oid
		if err := svc.SendNotification(notif); err != nil {
			logger.Errorf("notify %s failed: %v", recipientType, err)
		}
	}

	switch status {
	case "PACKAGE_CREATED":
		// Confirm to sender.
		send(senderUserID, "SENDER", "WHATSAPP", senderPhone,
			"Package booked",
			fmt.Sprintf("Your package %s is booked. We'll let you know once a driver picks it up.",
				trackingNumber))
		// Tell the recipient something is coming.
		if recipientPhone != "" {
			send("RECIPIENT:"+recipientPhone, "RECIPIENT", "SMS", recipientPhone,
				"You have a package coming",
				fmt.Sprintf("Hi %s, a package is on its way to you (tracking %s). The driver will message you on arrival.",
					recipientName, trackingNumber))
		}

	case "PACKAGE_DRIVER_ASSIGNED":
		if driverName != "" {
			send(senderUserID, "SENDER", "WHATSAPP", senderPhone,
				"Driver assigned",
				fmt.Sprintf("Driver %s is on the way to pick up your package %s.",
					driverName, trackingNumber))
		}
		if driverPhone != "" && recipientPhone != "" {
			send("DRIVER:"+driverUserID, "DRIVER", "SMS", driverPhone,
				"New delivery assigned",
				fmt.Sprintf("Pickup for %s. Recipient: %s, %s.",
					trackingNumber, recipientName, recipientPhone))
		}

	case "PACKAGE_PICKED_UP":
		send(senderUserID, "SENDER", "WHATSAPP", senderPhone,
			"Package picked up",
			fmt.Sprintf("Driver has picked up your package %s.", trackingNumber))
		if recipientPhone != "" {
			send("RECIPIENT:"+recipientPhone, "RECIPIENT", "SMS", recipientPhone,
				"Your package is on its way",
				fmt.Sprintf("Your package %s is on the way to you.", trackingNumber))
		}

	case "PACKAGE_IN_TRANSIT", "PACKAGE_OUT_FOR_DELIVERY":
		if recipientPhone != "" {
			subject := "Your package is on its way"
			if status == "PACKAGE_OUT_FOR_DELIVERY" {
				subject = "Arriving soon"
			}
			send("RECIPIENT:"+recipientPhone, "RECIPIENT", "SMS", recipientPhone, subject,
				fmt.Sprintf("Tracking %s update: %s.",
					trackingNumber,
					map[string]string{
						"PACKAGE_IN_TRANSIT":       "in transit",
						"PACKAGE_OUT_FOR_DELIVERY": "out for delivery",
					}[status]))
		}

	case "PACKAGE_DELIVERED":
		if recipientPhone != "" {
			send("RECIPIENT:"+recipientPhone, "RECIPIENT", "WHATSAPP", recipientPhone,
				"Package delivered — please scan QR",
				fmt.Sprintf("Your package %s has been delivered. Please scan the QR code on the package to release payment to the driver.",
					trackingNumber))
		}

	case "PACKAGE_QR_SCANNED":
		// Sender gets a payment-released confirmation.
		send(senderUserID, "SENDER", "WHATSAPP", senderPhone,
			"Payment released",
			fmt.Sprintf("Package %s delivered and verified. Delivery cost (%s %s) sent to driver.",
				trackingNumber, currency, deliveryCost))
		// Driver gets a payout notification.
		if driverPhone != "" {
			send("DRIVER:"+driverUserID, "DRIVER", "WHATSAPP", driverPhone,
				"Payout sent",
				fmt.Sprintf("You received %s %s for package %s.", currency, deliveryCost, trackingNumber))
		}

	case "PACKAGE_CANCELLED":
		send(senderUserID, "SENDER", "WHATSAPP", senderPhone,
			"Package cancelled",
			fmt.Sprintf("Your package %s has been cancelled. Refund of %s %s is on its way to your wallet.",
				trackingNumber, currency, declaredValue))

	case "PACKAGE_FAILED":
		if recipientPhone != "" {
			send("RECIPIENT:"+recipientPhone, "RECIPIENT", "SMS", recipientPhone,
				"Delivery attempt failed",
				fmt.Sprintf("We couldn't deliver your package %s. The driver will retry or contact you.",
					trackingNumber))
		}
	}
}
