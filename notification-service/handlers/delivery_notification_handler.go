package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/services"
)

// DeliveryNotificationRequest lets the order-management-service (or any
// internal caller) push a package-delivery notification directly without
// going through Kafka. Useful for direct API-driven flows where the
// caller already has all the context and doesn't want to publish first.
type DeliveryNotificationRequest struct {
	OrderID         string `json:"orderId"`
	TrackingNumber  string `json:"trackingNumber"`
	RecipientUserID string `json:"recipientUserId"`
	RecipientPhone  string `json:"recipientPhone"`
	RecipientEmail  string `json:"recipientEmail"`
	RecipientType   string `json:"recipientType"` // SENDER | RECIPIENT | DRIVER | MERCHANT
	Channel         string `json:"channel"`        // WHATSAPP | SMS | EMAIL
	TemplateName    string `json:"templateName"`
	Subject         string `json:"subject"`
	Message         string `json:"message"`
	Variables       map[string]interface{} `json:"variables"`
}

type DeliveryNotificationHandler struct {
	notificationService *services.NotificationService
}

func NewDeliveryNotificationHandler(s *services.NotificationService) *DeliveryNotificationHandler {
	return &DeliveryNotificationHandler{notificationService: s}
}

// Send — POST /api/delivery/notifications
// Lets the order-management-service call this directly when it wants to
// trigger a notification without waiting for the Kafka round-trip.
func (h *DeliveryNotificationHandler) Send(c *gin.Context) {
	var req DeliveryNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.RecipientType == "" {
		req.RecipientType = "RECIPIENT"
	}
	channel := models.NotificationChannel(req.Channel)
	if channel == "" {
		channel = models.ChannelWhatsApp
	}
	recipient := req.RecipientPhone
	if recipient == "" {
		recipient = req.RecipientEmail
	}

	message := req.Message
	if req.TemplateName != "" && h.notificationService.TemplateService != nil {
		rendered, err := h.notificationService.TemplateService.RenderTemplate(req.TemplateName, req.Variables)
		if err == nil {
			message = rendered
		}
	}

	notif := &models.Notification{
		RecipientID:   req.RecipientUserID,
		RecipientType: req.RecipientType,
		Channel:       channel,
		Subject:       req.Subject,
		Message:       message,
		Recipient:     recipient,
		Status:        models.StatusPending,
		Priority:      7,
		MaxRetries:    3,
	}
	if req.OrderID != "" {
		oid := req.OrderID
		notif.OrderID = &oid
	}

	if err := h.notificationService.SendNotification(notif); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, notif)
}