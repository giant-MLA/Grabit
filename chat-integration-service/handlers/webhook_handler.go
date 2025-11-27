package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/chat-integration-service/services"
)

type WebhookHandler struct {
	conversationService *services.ConversationService
	webhookToken        string
}

func NewWebhookHandler(conversationService *services.ConversationService, webhookToken string) *WebhookHandler {
	return &WebhookHandler{
		conversationService: conversationService,
		webhookToken:        webhookToken,
	}
}

// WhatsApp webhook verification
func (wh *WebhookHandler) VerifyWebhook(c *gin.Context) {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token == wh.webhookToken {
		c.String(http.StatusOK, challenge)
		return
	}

	c.JSON(http.StatusForbidden, gin.H{"error": "Verification failed"})
}

// WhatsApp webhook for incoming messages
func (wh *WebhookHandler) HandleWebhook(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	// Extract message from WhatsApp webhook payload
	// This is a simplified version - real WhatsApp API has more complex structure
	entry, ok := payload["entry"].([]interface{})
	if !ok || len(entry) == 0 {
		c.JSON(http.StatusOK, gin.H{"status": "no_entry"})
		return
	}

	firstEntry := entry[0].(map[string]interface{})
	changes, ok := firstEntry["changes"].([]interface{})
	if !ok || len(changes) == 0 {
		c.JSON(http.StatusOK, gin.H{"status": "no_changes"})
		return
	}

	change := changes[0].(map[string]interface{})
	value, ok := change["value"].(map[string]interface{})
	if !ok {
		c.JSON(http.StatusOK, gin.H{"status": "no_value"})
		return
	}

	messages, ok := value["messages"].([]interface{})
	if !ok || len(messages) == 0 {
		c.JSON(http.StatusOK, gin.H{"status": "no_messages"})
		return
	}

	message := messages[0].(map[string]interface{})
	from := message["from"].(string)

	var text string
	if textObj, ok := message["text"].(map[string]interface{}); ok {
		text = textObj["body"].(string)
	}

	// Process the message
	response, err := wh.conversationService.ProcessMessage(from, text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// In production, send response back via WhatsApp API
	// For now, just acknowledge receipt
	c.JSON(http.StatusOK, gin.H{
		"status":   "processed",
		"response": response,
	})
}

// Mock endpoint for testing without WhatsApp
func (wh *WebhookHandler) MockMessage(c *gin.Context) {
	var req struct {
		UserID  string `json:"user_id" binding:"required"`
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := wh.conversationService.ProcessMessage(req.UserID, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":  req.UserID,
		"message":  req.Message,
		"response": response,
	})
}
