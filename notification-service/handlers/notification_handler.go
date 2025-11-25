package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/services"
)

type NotificationHandler struct {
	notificationService *services.NotificationService
}

func NewNotificationHandler(notificationService *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
	}
}

type SendNotificationRequest struct {
	RecipientID   string                     `json:"recipient_id" binding:"required"`
	RecipientType string                     `json:"recipient_type" binding:"required"`
	Channel       models.NotificationChannel `json:"channel" binding:"required"`
	Subject       string                     `json:"subject"`
	Message       string                     `json:"message" binding:"required"`
	Recipient     string                     `json:"recipient" binding:"required"`
	Priority      int                        `json:"priority"`
	OrderID       string                     `json:"order_id"`
}

func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var req SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	notification := &models.Notification{
		RecipientID:   req.RecipientID,
		RecipientType: req.RecipientType,
		Channel:       req.Channel,
		Subject:       req.Subject,
		Message:       req.Message,
		Recipient:     req.Recipient,
		Status:        models.StatusPending,
		Priority:      req.Priority,
		MaxRetries:    3,
	}

	if req.OrderID != "" {
		notification.OrderID = &req.OrderID
	}

	if err := h.notificationService.SendNotification(notification); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notification)
}

func (h *NotificationHandler) GetNotification(c *gin.Context) {
	id := c.Param("id")

	notification, err := h.notificationService.GetNotification(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notification not found"})
		return
	}

	c.JSON(http.StatusOK, notification)
}

func (h *NotificationHandler) GetDeliveryStatus(c *gin.Context) {
	id := c.Param("id")

	statuses, err := h.notificationService.GetDeliveryStatus(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, statuses)
}

type CreateTemplateRequest struct {
	Name        string                     `json:"name" binding:"required"`
	Channel     models.NotificationChannel `json:"channel" binding:"required"`
	Subject     string                     `json:"subject"`
	Template    string                     `json:"template" binding:"required"`
	Variables   string                     `json:"variables"`
	Description string                     `json:"description"`
}

func (h *NotificationHandler) CreateTemplate(c *gin.Context) {
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	template := &models.NotificationTemplate{
		Name:        req.Name,
		Channel:     req.Channel,
		Subject:     req.Subject,
		Template:    req.Template,
		Variables:   req.Variables,
		Description: req.Description,
		Active:      true,
	}

	if err := h.notificationService.TemplateService.CreateTemplate(template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, template)
}

func (h *NotificationHandler) GetTemplate(c *gin.Context) {
	name := c.Param("id")

	template, err := h.notificationService.TemplateService.GetTemplate(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	c.JSON(http.StatusOK, template)
}

func (h *NotificationHandler) UpdateTemplate(c *gin.Context) {
	id := c.Param("id")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.notificationService.TemplateService.UpdateTemplate(id, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Template updated successfully"})
}
