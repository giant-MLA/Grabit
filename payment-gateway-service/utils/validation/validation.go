package validation

import (
	"regexp"
	"github.com/paymentplatform/payment-gateway-service/utils"
)

// ValidateUserID validates a user ID
func ValidateUserID(userID string) error {
	if userID == "" {
		return utils.NewError(utils.ErrInvalidRequest, "User ID is required")
	}
	
	if len(userID) < 1 || len(userID) > 50 {
		return utils.NewError(utils.ErrInvalidRequest, "User ID must be between 1 and 50 characters")
	}
	
	return nil
}

// ValidateOrderID validates an order ID
func ValidateOrderID(orderID string) error {
	if orderID == "" {
		return utils.NewError(utils.ErrInvalidRequest, "Order ID is required")
	}
	
	if len(orderID) < 1 || len(orderID) > 36 {
		return utils.NewError(utils.ErrInvalidRequest, "Order ID must be between 1 and 36 characters")
	}
	
	// Check if it's a valid UUID format (optional)
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if len(orderID) == 36 && !uuidRegex.MatchString(orderID) {
		// It's not a UUID, but that's okay - just a warning
		// We'll allow any string format for order ID
	}
	
	return nil
}

// ValidateAmount validates a monetary amount
func ValidateAmount(amount float64) error {
	if amount <= 0 {
		return utils.NewError(utils.ErrInvalidAmount, "Amount must be greater than zero")
	}
	
	// Check for precision (no more than 2 decimal places)
	if amount*100 != float64(int64(amount*100)) {
		return utils.NewError(utils.ErrInvalidAmount, "Amount cannot have more than 2 decimal places")
	}
	
	// Check for reasonable limits
	if amount > 1000000 { // 1 million
		return utils.NewError(utils.ErrInvalidAmount, "Amount exceeds maximum allowed value")
	}
	
	return nil
}

// ValidateTransactionFee validates a transaction fee
func ValidateTransactionFee(fee float64) error {
	if fee < 0 {
		return utils.NewError(utils.ErrInvalidAmount, "Transaction fee cannot be negative")
	}
	
	// Check for precision (no more than 2 decimal places)
	if fee*100 != float64(int64(fee*100)) {
		return utils.NewError(utils.ErrInvalidAmount, "Transaction fee cannot have more than 2 decimal places")
	}
	
	// Check for reasonable limits
	if fee > 100000 { // 100 thousand
		return utils.NewError(utils.ErrInvalidAmount, "Transaction fee exceeds maximum allowed value")
	}
	
	return nil
}