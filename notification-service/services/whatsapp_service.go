package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WhatsAppService struct {
	apiKey  string
	phoneID string
	apiURL  string
	client  *http.Client
}

func NewWhatsAppService(apiKey, phoneID string) *WhatsAppService {
	return &WhatsAppService{
		apiKey:  apiKey,
		phoneID: phoneID,
		apiURL:  fmt.Sprintf("https://graph.facebook.com/v18.0/%s/messages", phoneID),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type WhatsAppMessage struct {
	MessagingProduct string            `json:"messaging_product"`
	To               string            `json:"to"`
	Type             string            `json:"type"`
	Text             map[string]string `json:"text,omitempty"`
	Template         *WhatsAppTemplate `json:"template,omitempty"`
}

type WhatsAppTemplate struct {
	Name       string                   `json:"name"`
	Language   map[string]string        `json:"language"`
	Components []map[string]interface{} `json:"components,omitempty"`
}

type WhatsAppResponse struct {
	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

func (s *WhatsAppService) SendMessage(phoneNumber, message string) (string, error) {
	// If API key is empty, return mock success for development
	if s.apiKey == "" {
		return fmt.Sprintf("mock-whatsapp-%d", time.Now().Unix()), nil
	}

	// Format phone number (remove + if present)
	if phoneNumber[0] == '+' {
		phoneNumber = phoneNumber[1:]
	}

	msg := WhatsAppMessage{
		MessagingProduct: "whatsapp",
		To:               phoneNumber,
		Type:             "text",
		Text: map[string]string{
			"body": message,
		},
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var whatsappResp WhatsAppResponse
	if err := json.NewDecoder(resp.Body).Decode(&whatsappResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if whatsappResp.Error != nil {
		return "", fmt.Errorf("WhatsApp API error: %s (code: %d)", whatsappResp.Error.Message, whatsappResp.Error.Code)
	}

	if len(whatsappResp.Messages) == 0 {
		return "", fmt.Errorf("no message ID returned")
	}

	return whatsappResp.Messages[0].ID, nil
}

func (s *WhatsAppService) SendTemplate(phoneNumber, templateName string, variables map[string]interface{}) (string, error) {
	// If API key is empty, return mock success for development
	if s.apiKey == "" {
		return fmt.Sprintf("mock-whatsapp-template-%d", time.Now().Unix()), nil
	}

	// Format phone number
	if phoneNumber[0] == '+' {
		phoneNumber = phoneNumber[1:]
	}

	msg := WhatsAppMessage{
		MessagingProduct: "whatsapp",
		To:               phoneNumber,
		Type:             "template",
		Template: &WhatsAppTemplate{
			Name: templateName,
			Language: map[string]string{
				"code": "en",
			},
		},
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var whatsappResp WhatsAppResponse
	if err := json.NewDecoder(resp.Body).Decode(&whatsappResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if whatsappResp.Error != nil {
		return "", fmt.Errorf("WhatsApp API error: %s", whatsappResp.Error.Message)
	}

	if len(whatsappResp.Messages) == 0 {
		return "", fmt.Errorf("no message ID returned")
	}

	return whatsappResp.Messages[0].ID, nil
}
