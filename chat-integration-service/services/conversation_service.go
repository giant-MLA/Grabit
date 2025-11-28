package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/paymentplatform/chat-integration-service/models"
	"gorm.io/gorm"
)

type ConversationService struct {
	db           *gorm.DB
	stateMachine *StateMachine
	parser       *MessageParser
	orderClient  *OrderClient
	platformID   string
}

func NewConversationService(
	db *gorm.DB,
	stateMachine *StateMachine,
	parser *MessageParser,
	orderClient *OrderClient,
	platformID string,
) *ConversationService {
	return &ConversationService{
		db:           db,
		stateMachine: stateMachine,
		parser:       parser,
		orderClient:  orderClient,
		platformID:   platformID,
	}
}

func (cs *ConversationService) ProcessMessage(userID, message string) (string, error) {
	// Get or create session
	session, err := cs.getOrCreateSession(userID)
	if err != nil {
		return "", fmt.Errorf("failed to get session: %w", err)
	}

	// Log incoming message
	cs.logMessage(session.ID, userID, "INBOUND", message)

	// Parse order data
	var orderData models.OrderData
	if session.OrderData != "" {
		if err := json.Unmarshal([]byte(session.OrderData), &orderData); err != nil {
			// If parsing fails, reset order data
			orderData = models.OrderData{Cart: []models.CartItem{}}
		}
	}
	session.OrderDataStruct = &orderData // Helper to link struct

	// Handle Message Logic
	response, err := cs.HandleMessage(session, message)
	if err != nil {
		session.State = models.StateError
		cs.saveSession(session)
		return cs.stateMachine.GetPrompt(models.StateError, nil), nil
	}

	// Save session state and data
	if err := cs.saveSession(session); err != nil {
		return "", fmt.Errorf("failed to save session: %w", err)
	}

	// Log outbound message
	cs.logMessage(session.ID, userID, "OUTBOUND", response)

	return response, nil
}

func (cs *ConversationService) HandleMessage(session *models.ConversationSession, text string) (string, error) {
	command, content := cs.parser.ParseCommand(text)

	// Handle global commands
	if command == "START" {
		session.State = models.StateIdle
		session.OrderDataStruct = &models.OrderData{
			Cart: []models.CartItem{},
		}
		return cs.stateMachine.GetPrompt(models.StateIdle, nil), nil
	}

	if command == "TRACK" {
		// Call Order Service to get status
		orderResp, err := cs.orderClient.GetOrder(content)
		if err != nil {
			return fmt.Sprintf("❌ Could not find order %s. Please check the ID and try again.", content), nil
		}

		statusEmoji := "📦"
		if orderResp.Status == "DELIVERED" {
			statusEmoji = "✅"
		} else if orderResp.Status == "CANCELLED" {
			statusEmoji = "🚫"
		}

		return fmt.Sprintf("%s Order Status: *%s*\n\nPayment: %s\nDelivery: %s",
			statusEmoji, orderResp.Status, orderResp.PaymentStatus, orderResp.DeliveryDetails), nil
	}

	if command == "CHECKOUT" {
		if len(session.OrderDataStruct.Cart) == 0 {
			return "🛒 Your cart is empty. Please add items first.", nil
		}
		session.State = models.StateAwaitingPhone
		return cs.stateMachine.GetPrompt(models.StateAwaitingPhone, session.OrderDataStruct), nil
	}

	// State-specific logic
	switch session.State {
	case models.StateIdle:
		// Transition to AwaitingProduct is automatic on any text input if not a command
		session.State = models.StateAwaitingProduct
		// Fallthrough to handle the text as product search immediately
		return cs.handleProductSelection(session, text)

	case models.StateAwaitingProduct:
		return cs.handleProductSelection(session, text)

	case models.StateAwaitingQuantity:
		return cs.handleQuantityInput(session, text)

	case models.StateAwaitingPhone:
		return cs.handlePhoneInput(session, text)

	case models.StateAwaitingAddress:
		return cs.handleAddressInput(session, text)

	case models.StateConfirming:
		return cs.handleConfirmation(session, text)
	}

	return cs.stateMachine.GetPrompt(session.State, session.OrderDataStruct), nil
}

func (cs *ConversationService) handleProductSelection(session *models.ConversationSession, text string) (string, error) {
	products, err := cs.orderClient.SearchProducts(text)
	if err != nil {
		return "❌ Error searching for products. Please try again.", nil
	}
	if len(products) == 0 {
		return "🔍 No products found. Please try another name.", nil
	}

	// For simplicity, pick the first one. In a real app, we'd list options.
	product := products[0]
	session.OrderDataStruct.ProductID = product.ProductID
	session.OrderDataStruct.ProductName = product.Name
	session.OrderDataStruct.Price = product.Price
	session.OrderDataStruct.CurrencyCode = product.CurrencyCode
	session.OrderDataStruct.SellerID = product.SellerID
	session.OrderDataStruct.PlatformID = "PLATFORM_WEB" // Default

	session.State = models.StateAwaitingQuantity
	return cs.stateMachine.GetPrompt(models.StateAwaitingQuantity, session.OrderDataStruct), nil
}

func (cs *ConversationService) handleQuantityInput(session *models.ConversationSession, text string) (string, error) {
	qty, err := cs.parser.ParseQuantity(text)
	if err != nil || qty <= 0 {
		return "Please enter a valid number.", nil
	}
	session.OrderDataStruct.Quantity = qty

	// Add to Cart
	cartItem := models.CartItem{
		ProductID:   session.OrderDataStruct.ProductID,
		ProductName: session.OrderDataStruct.ProductName,
		Price:       session.OrderDataStruct.Price,
		Quantity:    qty,
	}
	session.OrderDataStruct.Cart = append(session.OrderDataStruct.Cart, cartItem)

	// Ask if they want to add more or checkout
	session.State = models.StateAwaitingProduct // Loop back
	return fmt.Sprintf("✅ Added %d x %s to cart.\n\n%s",
		qty, session.OrderDataStruct.ProductName,
		cs.stateMachine.GetPrompt(models.StateAwaitingProduct, session.OrderDataStruct)), nil
}

func (cs *ConversationService) handlePhoneInput(session *models.ConversationSession, text string) (string, error) {
	phone, err := cs.parser.ParsePhone(text)
	if err != nil {
		return "Please enter a valid phone number (e.g., 0712345678).", nil
	}
	session.OrderDataStruct.Phone = phone
	session.State = models.StateAwaitingAddress
	return cs.stateMachine.GetPrompt(models.StateAwaitingAddress, session.OrderDataStruct), nil
}

func (cs *ConversationService) handleAddressInput(session *models.ConversationSession, text string) (string, error) {
	address := cs.parser.ParseAddress(text)
	session.OrderDataStruct.Address = address
	session.State = models.StateConfirming
	return cs.stateMachine.GetPrompt(models.StateConfirming, session.OrderDataStruct), nil
}

func (cs *ConversationService) handleConfirmation(session *models.ConversationSession, text string) (string, error) {
	if cs.parser.IsConfirmation(text) {
		session.State = models.StateProcessing

		// Create Order from Cart
		cartReq := map[string]interface{}{
			"buyerId":         session.OrderDataStruct.BuyerID, // Assuming this is set from session context elsewhere
			"platformId":      session.OrderDataStruct.PlatformID,
			"contactPhone":    session.OrderDataStruct.Phone,
			"deliveryAddress": session.OrderDataStruct.Address,
			"items":           session.OrderDataStruct.Cart,
		}

		// If BuyerID is missing (e.g. anonymous chat), we might need to handle it.
		// For now assuming it's passed or we use a placeholder.
		if cartReq["buyerId"] == "" {
			cartReq["buyerId"] = "user-123" // Mock ID for testing
		}

		resp, err := cs.orderClient.CreateOrderFromCart(cartReq)
		if err != nil {
			session.State = models.StateError
			return fmt.Sprintf("❌ Failed to create order: %v", err), nil
		}

		session.State = models.StateCompleted
		return fmt.Sprintf("%s\n\n🆔 Order ID: %s",
			cs.stateMachine.GetPrompt(models.StateCompleted, session.OrderDataStruct),
			resp.OrderID), nil
	} else if cs.parser.IsCancellation(text) {
		session.State = models.StateIdle
		session.OrderDataStruct = &models.OrderData{Cart: []models.CartItem{}}
		return "🚫 Order cancelled. Type 'START' to begin again.", nil
	}
	return "Please reply 'YES' to confirm or 'NO' to cancel.", nil
}

func (cs *ConversationService) getOrCreateSession(userID string) (*models.ConversationSession, error) {
	var session models.ConversationSession

	// Try to find active session
	err := cs.db.Where("user_id = ? AND state NOT IN ?", userID, []models.ConversationState{
		models.StateCompleted,
		models.StateError,
	}).Where("expires_at > ?", time.Now()).First(&session).Error

	if err == gorm.ErrRecordNotFound {
		// Create new session
		session = models.ConversationSession{
			UserID:    userID,
			State:     models.StateIdle,
			OrderData: "",
			ExpiresAt: time.Now().Add(30 * time.Minute),
		}
		if err := cs.db.Create(&session).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	return &session, nil
}

func (cs *ConversationService) startNewConversation(session *models.ConversationSession) (string, error) {
	session.State = models.StateAwaitingProduct
	session.OrderData = ""
	session.ExpiresAt = time.Now().Add(30 * time.Minute)

	if err := cs.db.Save(session).Error; err != nil {
		return "", err
	}

	return cs.stateMachine.GetPrompt(session.State, nil), nil
}

func (cs *ConversationService) saveSession(session *models.ConversationSession) error {
	if session.OrderDataStruct != nil {
		jsonData, err := json.Marshal(session.OrderDataStruct)
		if err != nil {
			return fmt.Errorf("failed to marshal order data: %w", err)
		}
		session.OrderData = string(jsonData)
	}
	return cs.db.Save(session).Error
}

func (cs *ConversationService) logMessage(sessionID, userID, direction, message string) {
	log := models.MessageLog{
		SessionID:   sessionID,
		UserID:      userID,
		Direction:   direction,
		Message:     message,
		MessageType: "TEXT",
	}
	cs.db.Create(&log)
}
