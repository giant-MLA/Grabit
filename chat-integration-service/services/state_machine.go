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
			// Loop back to product selection (Cart flow) or proceed to checkout
			return models.StateAwaitingProduct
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
		return "👋 Welcome! I can help you place an order.\n\n" +
			"• Type a product name to start ordering\n" +
			"• Type 'TRACK <OrderID>' to check status"

	case models.StateAwaitingProduct:
		msg := "🛍️ What product would you like to order?\n\nYou can search by product name."
		if orderData != nil && len(orderData.Cart) > 0 {
			msg += fmt.Sprintf("\n\n🛒 Cart: %d items. Type 'CHECKOUT' to finish.", len(orderData.Cart))
		}
		return msg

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
			var cartSummary string
			var total float64
			for _, item := range orderData.Cart {
				itemTotal := item.Price * float64(item.Quantity)
				total += itemTotal
				cartSummary += fmt.Sprintf("- %s x%d (%.2f)\n", item.ProductName, item.Quantity, itemTotal)
			}

			// Fallback for single item flow if cart is empty (legacy support)
			if len(orderData.Cart) == 0 {
				total = orderData.Price * float64(orderData.Quantity)
				cartSummary = fmt.Sprintf("- %s x%d (%.2f)\n", orderData.ProductName, orderData.Quantity, total)
			}

			return fmt.Sprintf("📋 *Order Summary*\n\n"+
				"%s\n"+
				"Total: %.2f %s\n"+
				"Phone: %s\n"+
				"Address: %s\n\n"+
				"Reply 'YES' to confirm or 'NO' to cancel.",
				cartSummary,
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
		models.StateAwaitingProduct:  {models.StateAwaitingQuantity, models.StateAwaitingPhone, models.StateError}, // Phone is for checkout shortcut
		models.StateAwaitingQuantity: {models.StateAwaitingProduct, models.StateAwaitingPhone, models.StateError},  // Product for loop, Phone for checkout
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
