package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/chat-integration-service/services"
)

// WebhookHandler wraps the conversation service and validates WhatsApp webhook payloads.
type WebhookHandler struct {
	conversationService *services.ConversationService
	webhookToken        string
	appSecret           string // optional HMAC-SHA256 for X-Hub-Signature-256
}

func NewWebhookHandler(cs *services.ConversationService, webhookToken, appSecret string) *WebhookHandler {
	return &WebhookHandler{
		conversationService: cs,
		webhookToken:        webhookToken,
		appSecret:           appSecret,
	}
}

// VerifyWebhook handles Meta's webhook verification handshake.
func (wh *WebhookHandler) VerifyWebhook(c *gin.Context) {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token != "" && token == wh.webhookToken {
		c.String(http.StatusOK, challenge)
		return
	}
	c.JSON(http.StatusForbidden, gin.H{"error": "Verification failed"})
}

// whatsappMessage is the subset of Meta's payload we care about.
type whatsappMessage struct {
	From string `json:"from"`
	Type string `json:"type"`
	Text struct {
		Body string `json:"body"`
	} `json:"text"`
}

// HandleWebhook parses the incoming payload safely (no unchecked type assertions).
func (wh *WebhookHandler) HandleWebhook(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read body"})
		return
	}

	if wh.appSecret != "" {
		sig := c.GetHeader("X-Hub-Signature-256")
		if !verifyWhatsAppSignature(wh.appSecret, sig, body) {
			c.JSON(http.StatusForbidden, gin.H{"error": "bad signature"})
			return
		}
	}

	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []whatsappMessage `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload: " + err.Error()})
		return
	}

	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			for _, msg := range change.Value.Messages {
				if msg.From == "" {
					continue
				}
				response, err := wh.conversationService.ProcessMessage(msg.From, msg.Text.Body)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, gin.H{"status": "processed", "response": response})
				return
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "no_messages"})
}

// MockMessage accepts arbitrary user-id + text input for testing without WhatsApp.
func (wh *WebhookHandler) MockMessage(c *gin.Context) {
	var req struct {
		UserID  string `json:"user_id" binding:"required"`
		Message string `json:"message" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := wh.conversationService.ProcessMessage(req.UserID, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": req.UserID, "response": resp})
}

// verifyWhatsAppSignature validates X-Hub-Signature-256 = hex(HMAC-SHA256(appSecret, body)).
func verifyWhatsAppSignature(appSecret, headerSig string, body []byte) bool {
	if len(headerSig) < 8 || headerSig[:7] != "sha256=" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	expected := mac.Sum(nil)
	provided, err := hex.DecodeString(headerSig[7:])
	if err != nil {
		return false
	}
	return hmac.Equal(expected, provided)
}

type rawBody struct{ b []byte }

func (r *rawBody) Read(p []byte) (int, error) {
	n := copy(p, r.b)
	if n < len(r.b) {
		r.b = r.b[n:]
		return n, nil
	}
	return n, errors.New("EOF")
}
func (r *rawBody) Close() error { return nil }

func wrapBody(b []byte) *rawBody { return &rawBody{b: b} }
