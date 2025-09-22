package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/paymentplatform/payment-gateway-service/utils"
)

type ReservePaymentRequest struct {
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	TransactionFee float64 `json:"transactionFee" binding:"required,gte=0"`
	OrderID       string  `json:"orderId" binding:"required"`
}

type ReleaseFundsRequest struct {
	OrderID string `json:"orderId" binding:"required"`
}

type APIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type TransactionHandler struct {
	service *services.TransactionService
}

func NewTransactionHandler(service *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

// ReservePayment godoc
// @Summary Reserve payment funds
// @Description Reserve funds for a payment transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param userId path string true "User ID"
// @Param request body ReservePaymentRequest true "Reserve payment request"
// @Success 200 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 422 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /wallets/{userId}/reserve [post]
func (h *TransactionHandler) ReservePayment(c *gin.Context) {
	var req ReservePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Handle validation errors
		errResp := utils.NewErrorWithDetails(utils.ErrInvalidRequest, "Invalid request payload", err.Error())
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	userID := c.Param("userId")
	if userID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "User ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	if err := h.service.ReservePayment(userID, req.Amount, req.TransactionFee, req.OrderID); err != nil {
		// Handle service errors
		if svcErr, ok := err.(*utils.Error); ok {
			c.JSON(svcErr.HTTPStatusCode(), gin.H{"error": svcErr})
		} else {
			// Handle unexpected errors
			errResp := utils.NewErrorWithDetails(utils.ErrInternal, "Internal server error", err.Error())
			c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		}
		return
	}
	
	response := APIResponse{
		Success:   true,
		Message:   "Payment reserved successfully",
		Data:      gin.H{"orderId": req.OrderID},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}

// ReleaseFunds godoc
// @Summary Release reserved funds
// @Description Release previously reserved funds for a transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /transactions/{orderId}/release [post]
func (h *TransactionHandler) ReleaseFunds(c *gin.Context) {
	orderID := c.Param("orderId")
	if orderID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "Order ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	if err := h.service.ReleaseFunds(orderID); err != nil {
		// Handle service errors
		if svcErr, ok := err.(*utils.Error); ok {
			c.JSON(svcErr.HTTPStatusCode(), gin.H{"error": svcErr})
		} else {
			// Handle unexpected errors
			errResp := utils.NewErrorWithDetails(utils.ErrInternal, "Internal server error", err.Error())
			c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		}
		return
	}
	
	response := APIResponse{
		Success:   true,
		Message:   "Funds released successfully",
		Data:      gin.H{"orderId": orderID},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}

// CancelTransaction godoc
// @Summary Cancel a reserved transaction
// @Description Cancel a previously reserved transaction and return funds to wallet
// @Tags transactions
// @Accept json
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /transactions/{orderId}/cancel [post]
func (h *TransactionHandler) CancelTransaction(c *gin.Context) {
	orderID := c.Param("orderId")
	if orderID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "Order ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	if err := h.service.CancelTransaction(orderID); err != nil {
		// Handle service errors
		if svcErr, ok := err.(*utils.Error); ok {
			c.JSON(svcErr.HTTPStatusCode(), gin.H{"error": svcErr})
		} else {
			// Handle unexpected errors
			errResp := utils.NewErrorWithDetails(utils.ErrInternal, "Internal server error", err.Error())
			c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		}
		return
	}
	
	response := APIResponse{
		Success:   true,
		Message:   "Transaction cancelled successfully",
		Data:      gin.H{"orderId": orderID},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}

// GetTransaction godoc
// @Summary Get transaction details
// @Description Get details of a specific transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /transactions/{orderId} [get]
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	orderID := c.Param("orderId")
	if orderID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "Order ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	transaction, err := h.service.GetTransaction(orderID)
	if err != nil {
		// Handle service errors
		if svcErr, ok := err.(*utils.Error); ok {
			c.JSON(svcErr.HTTPStatusCode(), gin.H{"error": svcErr})
		} else {
			// Handle unexpected errors
			errResp := utils.NewErrorWithDetails(utils.ErrInternal, "Internal server error", err.Error())
			c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		}
		return
	}
	
	response := APIResponse{
		Success:   true,
		Data:      gin.H{"transaction": transaction},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}