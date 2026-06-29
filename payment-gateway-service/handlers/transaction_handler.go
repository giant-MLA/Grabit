package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/services"
)

type ReservePaymentRequest struct {
	Amount         string `json:"amount" binding:"required"`
	TransactionFee string `json:"transactionFee" binding:"required"`
	SellerID       string `json:"sellerId" binding:"required"`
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

	buyerID := c.Param("userId")
	qrCode, err := h.service.ReservePayment(buyerID, req.SellerID, c.Query("orderId"), req.Amount, req.TransactionFee)
	if err != nil {
		if terr, ok := err.(*services.TransactionError); ok {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": terr.Message, "code": terr.Code})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Payment reserved", "qrCode": qrCode})
}

func (h *TransactionHandler) ReleaseFunds(c *gin.Context) {
	orderID := c.Param("orderId")
	if err := h.service.ReleaseFunds(orderID); err != nil {
		if terr, ok := err.(*services.TransactionError); ok && terr.Code == "TRANSACTION_NOT_FOUND" {
			c.JSON(http.StatusNotFound, gin.H{"error": terr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Funds released", "orderId": orderID})
}

func (h *TransactionHandler) CancelTransaction(c *gin.Context) {
	orderID := c.Param("orderId")
	if err := h.service.CancelTransaction(orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Transaction cancelled", "orderId": orderID})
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
	c.JSON(http.StatusOK, transaction)
}
