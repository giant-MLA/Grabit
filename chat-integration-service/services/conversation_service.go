package services

import (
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

func NewConversationService(db *gorm.DB, sm *StateMachine, parser *MessageParser, oc *OrderClient, platformID string) *ConversationService {
	return &ConversationService{
		db:           db,
		stateMachine: sm,
		parser:       parser,
		orderClient:  oc,
		platformID:   platformID,
	}
}

// ProcessMessage is the single entry point used by webhook + WebSocket.
func (cs *ConversationService) ProcessMessage(userID, message string) (string, error) {
	session, err := cs.getOrCreateSession(userID)
	if err != nil {
		return "", fmt.Errorf("getOrCreateSession: %w", err)
	}

	cs.logMessage(session.ID, userID, "INBOUND", message)

	// Rehydrate items from the normalised table.
	var items []models.ConversationCartItem
	if err := cs.db.Where("session_id = ?", session.ID).Find(&items).Error; err != nil {
		return "", err
	}

	ctx := &ConvContext{Session: session, Cart: items}
	response, err := cs.HandleMessage(ctx, message)
	if err != nil {
		session.State = models.StateError
		if saveErr := cs.db.Save(session).Error; saveErr != nil {
			return "", saveErr
		}
		return cs.stateMachine.GetPrompt(models.StateError, nil), nil
	}

	// Persist session + items.
	if err := cs.db.Save(session).Error; err != nil {
		return "", fmt.Errorf("save session: %w", err)
	}
	// Replace cart items.
	if err := cs.db.Where("session_id = ?", session.ID).Delete(&models.ConversationCartItem{}).Error; err != nil {
		return "", err
	}
	for _, item := range ctx.Cart {
		item.SessionID = session.ID
		if item.ID == "" {
			if err := cs.db.Create(&item).Error; err != nil {
				return "", err
			}
		} else {
			if err := cs.db.Save(&item).Error; err != nil {
				return "", err
			}
		}
	}

	cs.logMessage(session.ID, userID, "OUTBOUND", response)
	return response, nil
}

// ConvContext carries the working state for one user message.
type ConvContext struct {
	Session *models.ConversationSession
	Cart    []models.ConversationCartItem
}

func (cs *ConversationService) HandleMessage(ctx *ConvContext, text string) (string, error) {
	command, content := cs.parser.ParseCommand(text)

	switch command {
	case "START":
		ctx.Session.State = models.StateIdle
		ctx.Cart = nil
		return cs.stateMachine.GetPrompt(models.StateIdle, nil), nil

	case "TRACK":
		orderResp, err := cs.orderClient.GetOrder(content)
		if err != nil {
			return fmt.Sprintf("❌ Could not find order %s. Please check the ID and try again.", content), nil
		}
		emoji := "📦"
		switch orderResp.Status {
		case "DELIVERED":
			emoji = "✅"
		case "CANCELLED":
			emoji = "🚫"
		}
		return fmt.Sprintf("%s Order Status: *%s*\n\nPayment: %s\nDelivery: %s",
			emoji, orderResp.Status, orderResp.PaymentStatus, orderResp.DeliveryDetails), nil

	case "CHECKOUT":
		if len(ctx.Cart) == 0 {
			return "🛒 Your cart is empty. Please add items first.", nil
		}
		ctx.Session.State = models.StateAwaitingPhone
		return cs.stateMachine.GetPrompt(models.StateAwaitingPhone, ctx), nil
	}

	// State-specific branches
	switch ctx.Session.State {
	case models.StateIdle:
		ctx.Session.State = models.StateAwaitingProduct
		return cs.handleProductSelection(ctx, text)
	case models.StateAwaitingProduct:
		return cs.handleProductSelection(ctx, text)
	case models.StateAwaitingQuantity:
		return cs.handleQuantityInput(ctx, text)
	case models.StateAwaitingPhone:
		return cs.handlePhoneInput(ctx, text)
	case models.StateAwaitingAddress:
		return cs.handleAddressInput(ctx, text)
	case models.StateConfirming:
		return cs.handleConfirmation(ctx, text)
	}

	return cs.stateMachine.GetPrompt(ctx.Session.State, ctx), nil
}

func (cs *ConversationService) handleProductSelection(ctx *ConvContext, text string) (string, error) {
	products, err := cs.orderClient.SearchProducts(text)
	if err != nil {
		return "❌ Error searching for products. Please try again.", nil
	}
	if len(products) == 0 {
		return "🔍 No products found. Please try another name.", nil
	}
	product := products[0]
	// Save into ctx.Cart for next state.
	ctx.Cart = append(ctx.Cart, models.ConversationCartItem{
		ProductID:   product.ProductID,
		ProductName: product.Name,
		Price:       fmt.Sprintf("%.4f", product.Price),
		Currency:    product.CurrencyCode,
		SellerID:    product.SellerID,
		Quantity:    1,
	})
	ctx.Session.State = models.StateAwaitingQuantity
	return cs.stateMachine.GetPrompt(models.StateAwaitingQuantity, ctx), nil
}

func (cs *ConversationService) handleQuantityInput(ctx *ConvContext, text string) (string, error) {
	qty, err := cs.parser.ParseQuantity(text)
	if err != nil || qty <= 0 {
		return "Please enter a valid number.", nil
	}
	if len(ctx.Cart) == 0 {
		return "Please search for a product first.", nil
	}
	last := &ctx.Cart[len(ctx.Cart)-1]
	last.Quantity = qty

	ctx.Session.State = models.StateAwaitingProduct
	return fmt.Sprintf("✅ Added %d x %s to cart.\n\n%s",
		qty, last.ProductName,
		cs.stateMachine.GetPrompt(models.StateAwaitingProduct, ctx)), nil
}

func (cs *ConversationService) handlePhoneInput(ctx *ConvContext, text string) (string, error) {
	phone, err := cs.parser.ParsePhone(text)
	if err != nil || phone == "" {
		return "Please enter a valid phone number (e.g., 0712345678).", nil
	}
	ctx.Session.Phone = phone
	ctx.Session.State = models.StateAwaitingAddress
	return cs.stateMachine.GetPrompt(models.StateAwaitingAddress, ctx), nil
}

func (cs *ConversationService) handleAddressInput(ctx *ConvContext, text string) (string, error) {
	address := cs.parser.ParseAddress(text)
	if address == "" {
		return "Please enter a delivery address.", nil
	}
	ctx.Session.Address = address
	ctx.Session.State = models.StateConfirming
	return cs.stateMachine.GetPrompt(models.StateConfirming, ctx), nil
}

func (cs *ConversationService) handleConfirmation(ctx *ConvContext, text string) (string, error) {
	if cs.parser.IsConfirmation(text) {
		ctx.Session.State = models.StateProcessing

		// Use real buyerId from JWT-sub if available; otherwise a deterministic placeholder.
		buyerID := ctx.Session.BuyerID
		if buyerID == "" {
			buyerID = ctx.Session.UserID
		}

		orderItems := make([]map[string]interface{}, 0, len(ctx.Cart))
		for _, it := range ctx.Cart {
			orderItems = append(orderItems, map[string]interface{}{
				"productId": it.ProductID,
				"quantity":  it.Quantity,
			})
		}

		cartReq := map[string]interface{}{
			"buyerId":         buyerID,
			"platformId":      cs.platformID,
			"contactPhone":    ctx.Session.Phone,
			"deliveryAddress": ctx.Session.Address,
			"items":           orderItems,
		}

		resp, err := cs.orderClient.CreateOrderFromCart(cartReq)
		if err != nil {
			ctx.Session.State = models.StateError
			return fmt.Sprintf("❌ Failed to create order: %v", err), nil
		}
		ctx.Session.State = models.StateCompleted
		return fmt.Sprintf("%s\n\n🆔 Order ID: %s",
			cs.stateMachine.GetPrompt(models.StateCompleted, ctx),
			resp.OrderID), nil
	}

	if cs.parser.IsCancellation(text) {
		ctx.Session.State = models.StateIdle
		ctx.Cart = nil
		return "🚫 Order cancelled. Type 'START' to begin again.", nil
	}
	return "Please reply 'YES' to confirm or 'NO' to cancel.", nil
}

func (cs *ConversationService) getOrCreateSession(userID string) (*models.ConversationSession, error) {
	var session models.ConversationSession
	err := cs.db.Where("user_id = ? AND state NOT IN ? AND expires_at > ?",
		userID,
		[]models.ConversationState{models.StateCompleted, models.StateError, models.StateProcessing},
		time.Now(),
	).First(&session).Error
	if err == gorm.ErrRecordNotFound {
		session = models.ConversationSession{
			UserID:    userID,
			State:     models.StateIdle,
			ExpiresAt: time.Now().Add(30 * time.Minute),
		}
		if err := cs.db.Create(&session).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	// Refresh expiry.
	session.ExpiresAt = time.Now().Add(30 * time.Minute)
	return &session, nil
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
