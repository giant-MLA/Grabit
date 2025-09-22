package utils

import (
	"net/http"
)

// ErrorCode represents a specific error type
type ErrorCode string

// Standard error codes
const (
	// General errors
	ErrInternal         ErrorCode = "INTERNAL_ERROR"
	ErrInvalidRequest   ErrorCode = "INVALID_REQUEST"
	ErrNotFound         ErrorCode = "NOT_FOUND"
	ErrUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrForbidden        ErrorCode = "FORBIDDEN"
	
	// Payment specific errors
	ErrInsufficientFunds    ErrorCode = "INSUFFICIENT_FUNDS"
	ErrTransactionNotFound  ErrorCode = "TRANSACTION_NOT_FOUND"
	ErrWalletNotFound       ErrorCode = "WALLET_NOT_FOUND"
	ErrInvalidAmount        ErrorCode = "INVALID_AMOUNT"
	ErrTransactionFailed    ErrorCode = "TRANSACTION_FAILED"
)

// Error represents a standardized error structure
type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
}

// Error implements the error interface
func (e *Error) Error() string {
	return e.Message
}

// HTTPStatusCode returns the appropriate HTTP status code for an error
func (e *Error) HTTPStatusCode() int {
	switch e.Code {
	case ErrInvalidRequest:
		return http.StatusBadRequest
	case ErrNotFound, ErrTransactionNotFound, ErrWalletNotFound:
		return http.StatusNotFound
	case ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrInsufficientFunds, ErrInvalidAmount:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// NewError creates a new Error with the specified code and message
func NewError(code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// NewErrorWithDetails creates a new Error with code, message, and details
func NewErrorWithDetails(code ErrorCode, message, details string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Details: details,
	}
}