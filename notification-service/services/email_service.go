package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type EmailService struct {
	apiKey    string
	fromEmail string
	apiURL    string
	client    *http.Client
}

func NewEmailService(apiKey, fromEmail string) *EmailService {
	return &EmailService{
		apiKey:    apiKey,
		fromEmail: fromEmail,
		apiURL:    "https://api.sendgrid.com/v3/mail/send",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type SendGridEmail struct {
	Personalizations []Personalization `json:"personalizations"`
	From             EmailAddress      `json:"from"`
	Subject          string            `json:"subject"`
	Content          []Content         `json:"content"`
}

type Personalization struct {
	To []EmailAddress `json:"to"`
}

type EmailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type Content struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type SendGridResponse struct {
	Errors []struct {
		Message string `json:"message"`
		Field   string `json:"field"`
	} `json:"errors,omitempty"`
}

func (s *EmailService) SendEmail(toEmail, subject, body string) (string, error) {
	// If API key is empty, return mock success for development
	if s.apiKey == "" {
		return fmt.Sprintf("mock-email-%d", time.Now().Unix()), nil
	}

	email := SendGridEmail{
		Personalizations: []Personalization{
			{
				To: []EmailAddress{
					{Email: toEmail},
				},
			},
		},
		From: EmailAddress{
			Email: s.fromEmail,
			Name:  "Payment Platform",
		},
		Subject: subject,
		Content: []Content{
			{
				Type:  "text/plain",
				Value: body,
			},
		},
	}

	jsonData, err := json.Marshal(email)
	if err != nil {
		return "", fmt.Errorf("failed to marshal email: %w", err)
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

	if resp.StatusCode >= 400 {
		var sgResp SendGridResponse
		if err := json.NewDecoder(resp.Body).Decode(&sgResp); err == nil && len(sgResp.Errors) > 0 {
			return "", fmt.Errorf("SendGrid error: %s", sgResp.Errors[0].Message)
		}
		return "", fmt.Errorf("SendGrid returned status %d", resp.StatusCode)
	}

	// SendGrid returns message ID in X-Message-Id header
	messageID := resp.Header.Get("X-Message-Id")
	if messageID == "" {
		messageID = fmt.Sprintf("email-%d", time.Now().Unix())
	}

	return messageID, nil
}

func (s *EmailService) SendHTMLEmail(toEmail, subject, htmlBody string) (string, error) {
	// If API key is empty, return mock success for development
	if s.apiKey == "" {
		return fmt.Sprintf("mock-email-html-%d", time.Now().Unix()), nil
	}

	email := SendGridEmail{
		Personalizations: []Personalization{
			{
				To: []EmailAddress{
					{Email: toEmail},
				},
			},
		},
		From: EmailAddress{
			Email: s.fromEmail,
			Name:  "Payment Platform",
		},
		Subject: subject,
		Content: []Content{
			{
				Type:  "text/html",
				Value: htmlBody,
			},
		},
	}

	jsonData, err := json.Marshal(email)
	if err != nil {
		return "", fmt.Errorf("failed to marshal email: %w", err)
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

	if resp.StatusCode >= 400 {
		var sgResp SendGridResponse
		if err := json.NewDecoder(resp.Body).Decode(&sgResp); err == nil && len(sgResp.Errors) > 0 {
			return "", fmt.Errorf("SendGrid error: %s", sgResp.Errors[0].Message)
		}
		return "", fmt.Errorf("SendGrid returned status %d", resp.StatusCode)
	}

	messageID := resp.Header.Get("X-Message-Id")
	if messageID == "" {
		messageID = fmt.Sprintf("email-html-%d", time.Now().Unix())
	}

	return messageID, nil
}
