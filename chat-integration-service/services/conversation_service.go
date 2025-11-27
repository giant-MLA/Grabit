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

	// Check for start command
	if cs.parser.IsStartCommand(message) {
		return cs.startNewConversation(session)
	}

	// Parse order data
	var orderData models.OrderData
	if session.OrderData != "" {
		if err := json.Unmarshal([]byte(session.OrderData), &orderData); err != nil {
			return "", fmt.Errorf("failed to parse order data: %w", err)
		}
	}

	// Process based on current state
	response, err := cs.processStateTransition(session, &orderData, message)
	if err != nil {
		session.State = models.StateError
		cs.db.Save(session)
		return cs.stateMachine.GetPrompt(models.StateError, nil), nil
	}

	// Log outbound message
	cs.logMessage(session.ID, userID, "OUTBOUND", response)

	return response, nil
}

func (cs *ConversationService) processStateTransition(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	switch session.State {
	case models.StateIdle, models.StateAwaitingProduct:
		return cs.handleProductSelection(session, orderData, message)

	case models.StateAwaitingQuantity:
		return cs.handleQuantityInput(session, orderData, message)

	case models.StateAwaitingPhone:
		return cs.handlePhoneInput(session, orderData, message)

	case models.StateAwaitingAddress:
		return cs.handleAddressInput(session, orderData, message)

	case models.StateConfirming:
		return cs.handleConfirmation(session, orderData, message)

	default:
		return cs.stateMachine.GetPrompt(session.State, orderData), nil
	}
}

func (cs *ConversationService) handleProductSelection(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	productName := cs.parser.ExtractProductName(message)

	// Search for products
	products, err := cs.orderClient.SearchProducts(productName)
	if err != nil {
		return "", fmt.Errorf("failed to search products: %w", err)
	}

	if len(products) == 0 {
		return "❌ No products found matching '" + productName + "'. Please try another search.", nil
	}

	// Use first match
	product := products[0]
	orderData.ProductID = product.ProductID
	orderData.ProductName = product.Name
	orderData.Price = product.Price
	orderData.SellerID = product.SellerID
	orderData.CurrencyCode = product.CurrencyCode
	orderData.BuyerID = session.UserID
	orderData.PlatformID = cs.platformID

	// Update session
	session.State = models.StateAwaitingQuantity
	if err := cs.saveOrderData(session, orderData); err != nil {
		return "", err
	}

	return cs.stateMachine.GetPrompt(session.State, orderData), nil
}

func (cs *ConversationService) handleQuantityInput(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	quantity, err := cs.parser.ParseQuantity(message)
	if err != nil || quantity <= 0 {
		return "❌ Invalid quantity. Please enter a valid number (e.g., 1, 2, 5).", nil
	}

	orderData.Quantity = quantity
	session.State = models.StateAwaitingPhone

	if err := cs.saveOrderData(session, orderData); err != nil {
		return "", err
	}

	return cs.stateMachine.GetPrompt(session.State, orderData), nil
}

func (cs *ConversationService) handlePhoneInput(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	phone, err := cs.parser.ParsePhone(message)
	if err != nil || phone == "" {
		return "❌ Invalid phone number. Please provide a valid phone number (e.g., +254712345678).", nil
	}

	orderData.Phone = phone
	session.State = models.StateAwaitingAddress

	if err := cs.saveOrderData(session, orderData); err != nil {
		return "", err
	}

	return cs.stateMachine.GetPrompt(session.State, orderData), nil
}

func (cs *ConversationService) handleAddressInput(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	address := cs.parser.ParseAddress(message)
	if address == "" {
		return "❌ Please provide a valid delivery address.", nil
	}

	orderData.Address = address
	session.State = models.StateConfirming

	if err := cs.saveOrderData(session, orderData); err != nil {
		return "", err
	}

	return cs.stateMachine.GetPrompt(session.State, orderData), nil
}

func (cs *ConversationService) handleConfirmation(session *models.ConversationSession, orderData *models.OrderData, message string) (string, error) {
	if cs.parser.IsCancellation(message) {
		session.State = models.StateIdle
		session.OrderData = ""
		cs.db.Save(session)
		return "❌ Order cancelled. Type 'START' to begin a new order.", nil
	}

	if !cs.parser.IsConfirmation(message) {
		return cs.stateMachine.GetPrompt(session.State, orderData), nil
	}

	// Create order
	session.State = models.StateProcessing
	cs.db.Save(session)

	orderReq := CreateOrderByProductRequest{
		BuyerID:         orderData.BuyerID,
		ProductID:       orderData.ProductID,
		Quantity:        orderData.Quantity,
		PlatformID:      orderData.PlatformID,
		ContactPhone:    orderData.Phone,
		DeliveryAddress: orderData.Address,
	}

	orderResp, err := cs.orderClient.CreateOrderByProduct(orderReq)
	if err != nil {
		session.State = models.StateError
		cs.db.Save(session)
		return "", fmt.Errorf("failed to create order: %w", err)
	}

	// Complete session
	session.State = models.StateCompleted
	cs.db.Save(session)

	response := fmt.Sprintf("✅ Order created successfully!\n\n"+
		"Order ID: %s\n"+
		"Total: %.2f %s\n\n"+
		"The seller will receive a payment QR code shortly.",
		orderResp.OrderID,
		orderResp.Amount,
		orderData.CurrencyCode)

	return response, nil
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

func (cs *ConversationService) saveOrderData(session *models.ConversationSession, orderData *models.OrderData) error {
	jsonData, err := json.Marshal(orderData)
	if err != nil {
		return fmt.Errorf("failed to marshal order data: %w", err)
	}

	session.OrderData = string(jsonData)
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
