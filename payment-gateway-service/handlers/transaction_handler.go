package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/services"
)

type ReservePaymentRequest struct {
	Amount         float64 `json:"amount" binding:"required,gt=0"`
	TransactionFee float64 `json:"transactionFee" binding:"required,gt=0"`
	OrderID        string  `json:"orderId" binding:"required"`
}

type TransactionHandler struct {
	service *services.TransactionService
}

func NewTransactionHandler(service *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

func (h *TransactionHandler) ReservePayment(c *gin.Context) {
	var req ReservePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.Param("userId")
	qrCode, err := h.service.ReservePayment(userID, req.OrderID, req.TransactionFee, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Payment reserved successfully", "orderId": req.OrderID, "qrCode": qrCode})
}

func (h *TransactionHandler) ReleaseFunds(c *gin.Context) {
	orderID := c.Param("orderId")

	if err := h.service.ReleaseFunds(orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Funds released successfully", "orderId": orderID})
}

func (h *TransactionHandler) CancelTransaction(c *gin.Context) {
	orderID := c.Param("orderId")

	if err := h.service.CancelTransaction(orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Transaction cancelled successfully", "orderId": orderID})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	orderID := c.Param("orderId")

	transaction, err := h.service.GetTransaction(orderID)
	if err != nil {
		if terr, ok := err.(*services.TransactionError); ok {
			c.JSON(http.StatusNotFound, gin.H{"error": terr.Message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orderId":        transaction.OrderID,
		"userId":         transaction.UserID,
		"amount":         transaction.Amount,
		"transactionFee": transaction.TransactionFee,
		"totalAmount":    transaction.TotalAmount,
		"status":         transaction.Status,
		"createdAt":      transaction.CreatedAt,
		"updatedAt":      transaction.UpdatedAt,
	})
}
