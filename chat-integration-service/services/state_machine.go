package services

import (
	"fmt"

	"github.com/paymentplatform/chat-integration-service/models"
)

type StateMachine struct{}

func NewStateMachine() *StateMachine {
	return &StateMachine{}
}

func (sm *StateMachine) GetNextState(current models.ConversationState, hasData bool) models.ConversationState {
	switch current {
	case models.StateIdle:
		return models.StateAwaitingProduct
	case models.StateAwaitingProduct:
		if hasData {
			return models.StateAwaitingQuantity
		}
		return models.StateAwaitingProduct
	case models.StateAwaitingQuantity:
		if hasData {
			return models.StateAwaitingPhone
		}
		return models.StateAwaitingQuantity
	case models.StateAwaitingPhone:
		if hasData {
			return models.StateAwaitingAddress
		}
		return models.StateAwaitingPhone
	case models.StateAwaitingAddress:
		if hasData {
			return models.StateConfirming
		}
		return models.StateAwaitingAddress
	case models.StateConfirming:
		return models.StateProcessing
	case models.StateProcessing:
		return models.StateCompleted
	default:
		return models.StateIdle
	}
}

func (sm *StateMachine) GetPrompt(state models.ConversationState, orderData *models.OrderData) string {
	switch state {
	case models.StateIdle:
		return "👋 Welcome! I can help you place an order.\n\nPlease tell me the product name you'd like to order."

	case models.StateAwaitingProduct:
		return "🛍️ What product would you like to order?\n\nYou can search by product name."

	case models.StateAwaitingQuantity:
		if orderData != nil && orderData.ProductName != "" {
			return fmt.Sprintf("✅ Product: %s\n💰 Price: %.2f %s\n\nHow many would you like to order?",
				orderData.ProductName, orderData.Price, orderData.CurrencyCode)
		}
		return "How many would you like to order?"

	case models.StateAwaitingPhone:
		return "📱 Please provide your phone number for order updates.\n\nFormat: +254712345678"

	case models.StateAwaitingAddress:
		return "📍 Where should we deliver your order?\n\nPlease provide your delivery address."

	case models.StateConfirming:
		if orderData != nil {
			total := orderData.Price * float64(orderData.Quantity)
			return fmt.Sprintf("📋 *Order Summary*\n\n"+
				"Product: %s\n"+
				"Quantity: %d\n"+
				"Unit Price: %.2f %s\n"+
				"Total: %.2f %s\n"+
				"Phone: %s\n"+
				"Address: %s\n\n"+
				"Reply 'YES' to confirm or 'NO' to cancel.",
				orderData.ProductName,
				orderData.Quantity,
				orderData.Price,
				orderData.CurrencyCode,
				total,
				orderData.CurrencyCode,
				orderData.Phone,
				orderData.Address)
		}
		return "Reply 'YES' to confirm or 'NO' to cancel."

	case models.StateProcessing:
		return "⏳ Processing your order..."

	case models.StateCompleted:
		return "✅ Order created successfully! You'll receive a payment QR code shortly."

	case models.StateError:
		return "❌ Sorry, something went wrong. Please try again by typing 'START'."

	default:
		return "Type 'START' to begin a new order."
	}
}

func (sm *StateMachine) IsValidTransition(from, to models.ConversationState) bool {
	validTransitions := map[models.ConversationState][]models.ConversationState{
		models.StateIdle:             {models.StateAwaitingProduct},
		models.StateAwaitingProduct:  {models.StateAwaitingQuantity, models.StateError},
		models.StateAwaitingQuantity: {models.StateAwaitingPhone, models.StateError},
		models.StateAwaitingPhone:    {models.StateAwaitingAddress, models.StateError},
		models.StateAwaitingAddress:  {models.StateConfirming, models.StateError},
		models.StateConfirming:       {models.StateProcessing, models.StateIdle, models.StateError},
		models.StateProcessing:       {models.StateCompleted, models.StateError},
		models.StateCompleted:        {models.StateIdle},
		models.StateError:            {models.StateIdle},
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, state := range allowed {
		if state == to {
			return true
		}
	}
	return false
}
