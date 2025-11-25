package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SMSService struct {
	accountSID  string
	authToken   string
	phoneNumber string
	apiURL      string
	client      *http.Client
}

func NewSMSService(accountSID, authToken, phoneNumber string) *SMSService {
	return &SMSService{
		accountSID:  accountSID,
		authToken:   authToken,
		phoneNumber: phoneNumber,
		apiURL:      fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", accountSID),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type TwilioResponse struct {
	SID          string  `json:"sid"`
	Status       string  `json:"status"`
	ErrorCode    *int    `json:"error_code,omitempty"`
	ErrorMessage *string `json:"error_message,omitempty"`
}

func (s *SMSService) SendSMS(phoneNumber, message string) (string, error) {
	// If account SID is empty, return mock success for development
	if s.accountSID == "" {
		return fmt.Sprintf("mock-sms-%d", time.Now().Unix()), nil
	}

	// Prepare form data
	data := url.Values{}
	data.Set("To", phoneNumber)
	data.Set("From", s.phoneNumber)
	data.Set("Body", message)

	req, err := http.NewRequest("POST", s.apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(s.accountSID, s.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var twilioResp TwilioResponse
	if err := json.NewDecoder(resp.Body).Decode(&twilioResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if twilioResp.ErrorCode != nil {
		return "", fmt.Errorf("Twilio error %d: %s", *twilioResp.ErrorCode, *twilioResp.ErrorMessage)
	}

	return twilioResp.SID, nil
}

func (s *SMSService) GetMessageStatus(messageSID string) (string, error) {
	// If account SID is empty, return mock status
	if s.accountSID == "" {
		return "delivered", nil
	}

	statusURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages/%s.json", s.accountSID, messageSID)

	req, err := http.NewRequest("GET", statusURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(s.accountSID, s.authToken)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var twilioResp TwilioResponse
	if err := json.NewDecoder(resp.Body).Decode(&twilioResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return twilioResp.Status, nil
}
