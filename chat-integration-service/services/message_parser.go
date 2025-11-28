package services

import (
	"regexp"
	"strconv"
	"strings"
)

type MessageParser struct{}

func NewMessageParser() *MessageParser {
	return &MessageParser{}
}

// ParseCommand identifies the command from the message
func (mp *MessageParser) ParseCommand(text string) (string, string) {
	text = strings.TrimSpace(text)
	upperText := strings.ToUpper(text)

	if upperText == "START" || upperText == "HI" || upperText == "HELLO" {
		return "START", ""
	}

	if upperText == "CHECKOUT" {
		return "CHECKOUT", ""
	}

	if strings.HasPrefix(upperText, "TRACK ") {
		return "TRACK", strings.TrimSpace(text[6:])
	}

	return "TEXT", text
}

// ParseQuantity extracts quantity from user message
func (mp *MessageParser) ParseQuantity(message string) (int, error) {
	// Remove non-numeric characters
	re := regexp.MustCompile(`\d+`)
	matches := re.FindString(message)

	if matches == "" {
		return 0, nil
	}

	quantity, err := strconv.Atoi(matches)
	if err != nil {
		return 0, err
	}

	if quantity <= 0 {
		return 0, nil
	}

	return quantity, nil
}

// ParsePhone extracts and validates phone number
func (mp *MessageParser) ParsePhone(message string) (string, error) {
	// Remove spaces and special characters
	phone := strings.ReplaceAll(message, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")

	// Check if it starts with +
	if !strings.HasPrefix(phone, "+") {
		// Assume Kenyan number if no country code
		if strings.HasPrefix(phone, "0") {
			phone = "+254" + phone[1:]
		} else if strings.HasPrefix(phone, "7") || strings.HasPrefix(phone, "1") {
			phone = "+254" + phone
		} else {
			phone = "+" + phone
		}
	}

	// Basic validation: should be at least 10 digits
	re := regexp.MustCompile(`\+\d{10,15}`)
	if !re.MatchString(phone) {
		return "", nil
	}

	return phone, nil
}

// ParseAddress extracts address from message
func (mp *MessageParser) ParseAddress(message string) string {
	// Trim and clean up the address
	address := strings.TrimSpace(message)

	// Remove common prefixes
	prefixes := []string{"address:", "deliver to:", "location:"}
	for _, prefix := range prefixes {
		if strings.HasPrefix(strings.ToLower(address), prefix) {
			address = strings.TrimSpace(address[len(prefix):])
		}
	}

	return address
}

// IsConfirmation checks if message is a confirmation
func (mp *MessageParser) IsConfirmation(message string) bool {
	msg := strings.ToLower(strings.TrimSpace(message))
	confirmations := []string{"yes", "y", "confirm", "ok", "okay", "sure", "proceed"}

	for _, conf := range confirmations {
		if msg == conf {
			return true
		}
	}

	return false
}

// IsCancellation checks if message is a cancellation
func (mp *MessageParser) IsCancellation(message string) bool {
	msg := strings.ToLower(strings.TrimSpace(message))
	cancellations := []string{"no", "n", "cancel", "stop", "abort"}

	for _, canc := range cancellations {
		if msg == canc {
			return true
		}
	}

	return false
}

// IsStartCommand checks if message is a start command
func (mp *MessageParser) IsStartCommand(message string) bool {
	msg := strings.ToLower(strings.TrimSpace(message))
	startCommands := []string{"start", "begin", "hi", "hello", "hey", "order"}

	for _, cmd := range startCommands {
		if msg == cmd {
			return true
		}
	}

	return false
}

// ExtractProductName cleans up product name from message
func (mp *MessageParser) ExtractProductName(message string) string {
	// Remove common prefixes
	msg := strings.TrimSpace(message)
	prefixes := []string{"i want", "i need", "buy", "order", "get me", "product:"}

	for _, prefix := range prefixes {
		if strings.HasPrefix(strings.ToLower(msg), prefix) {
			msg = strings.TrimSpace(msg[len(prefix):])
		}
	}

	return msg
}
