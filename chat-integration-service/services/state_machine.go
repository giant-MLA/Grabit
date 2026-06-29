package services

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/paymentplatform/chat-integration-service/models"
)

type StateMachine struct{}

func NewStateMachine() *StateMachine { return &StateMachine{} }

func (sm *StateMachine) GetPrompt(state models.ConversationState, ctx *ConvContext) string {
	switch state {
	case models.StateIdle:
		return "👋 Welcome! I can help you place an order.\n\n" +
			"• Type a product name to start ordering\n" +
			"• Type 'TRACK <OrderID>' to check status"
	case models.StateAwaitingProduct:
		msg := "🛍️ What product would you like to order?\n\nYou can search by product name."
		if ctx != nil && len(ctx.Cart) > 0 {
			msg += fmt.Sprintf("\n\n🛒 Cart: %d items. Type 'CHECKOUT' to finish.", len(ctx.Cart))
		}
		return msg
	case models.StateAwaitingQuantity:
		if ctx != nil && len(ctx.Cart) > 0 {
			last := ctx.Cart[len(ctx.Cart)-1]
			return fmt.Sprintf("✅ Product: %s\n💰 Price: %s %s\n\nHow many would you like to order?",
				last.ProductName, last.Price, last.Currency)
		}
		return "How many would you like to order?"
	case models.StateAwaitingPhone:
		return "📱 Please provide your phone number for order updates.\n\nFormat: +254712345678"
	case models.StateAwaitingAddress:
		return "📍 Where should we deliver your order?\n\nPlease provide your delivery address."
	case models.StateConfirming:
		if ctx != nil {
			var summary strings.Builder
			total := big.NewRat(0, 1)
			for _, item := range ctx.Cart {
				price, _ := new(big.Rat).SetString(item.Price)
				if price == nil {
					price = big.NewRat(0, 1)
				}
				qty := big.NewRat(int64(item.Quantity), 1)
				line := new(big.Rat).Mul(price, qty)
				total.Add(total, line)
				summary.WriteString(fmt.Sprintf("- %s x%d (%s)\n", item.ProductName, item.Quantity, line.FloatString(4)))
			}
			currency := "USD"
			if len(ctx.Cart) > 0 {
				currency = ctx.Cart[0].Currency
			}
			return fmt.Sprintf("📋 *Order Summary*\n\n%s\nTotal: %s %s\nPhone: %s\nAddress: %s\n\nReply 'YES' to confirm or 'NO' to cancel.",
				summary.String(),
				total.FloatString(4),
				currency,
				ctx.Session.Phone,
				ctx.Session.Address,
			)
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
