package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/paymentplatform/payment-gateway-service/utils"
)

type DeliveryHandler struct {
	calculator  *services.DeliveryCostCalculator
	transaction *services.TransactionService
}

func NewDeliveryHandler(calc *services.DeliveryCostCalculator, tx *services.TransactionService) *DeliveryHandler {
	return &DeliveryHandler{calculator: calc, transaction: tx}
}

type DeliveryQuoteAPIResponse struct {
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	Data      any       `json:"data,omitempty"`
	Error     any       `json:"error,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// QuoteDelivery — POST /api/delivery/quote
// Public-ish: returns the price a sender will pay for sending a package.
// The dash_ride client calls this from the "Send a Package" form before
// committing payment.
func (h *DeliveryHandler) QuoteDelivery(c *gin.Context) {
	var req services.DeliveryQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quote, err := h.calculator.Quote(req)
	if err != nil {
		resp := utils.NewError(utils.ErrInvalidRequest, err.Error())
		c.JSON(resp.HTTPStatusCode(), gin.H{"error": resp})
		return
	}

	c.JSON(http.StatusOK, DeliveryQuoteAPIResponse{
		Success:   true,
		Message:   "Delivery cost quoted",
		Data:      gin.H{"quote": quote},
		Timestamp: time.Now(),
	})
}

type ReserveDeliveryPaymentRequest struct {
	OrderID         string  `json:"orderId" binding:"required"`
	DriverUserID    string  `json:"driverUserId"`
	MerchantSellerID string `json:"merchantSellerId"`
	DeclaredValue   string  `json:"declaredValue" binding:"required"`
	DeliveryCost    string  `json:"deliveryCost" binding:"required"`
	TransactionFee  string  `json:"transactionFee"`
	Currency        string  `json:"currency"`
}

// ReserveDeliveryPayment — POST /api/delivery/reserve
// Called by the order-management-service when a sender creates a package.
// Reserves (declaredValue + deliveryCost + fee) in the sender's wallet.
//
// In a real K8s deployment this is an internal-cluster endpoint — the
// order-management-service calls it. We expose it under the same auth group
// as the rest of the wallet endpoints so existing JWT middleware applies.
func (h *DeliveryHandler) ReserveDeliveryPayment(c *gin.Context) {
	var req ReserveDeliveryPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	senderUserID := c.Param("userId")
	if senderUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sender userId required"})
		return
	}

	txID, err := h.transaction.ReserveDeliveryPayment(
		senderUserID,
		req.DriverUserID,
		req.MerchantSellerID,
		req.OrderID,
		req.DeclaredValue,
		req.DeliveryCost,
		req.TransactionFee,
		req.Currency,
	)
	if err != nil {
		if terr, ok := err.(*services.TransactionError); ok {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": terr.Message, "code": terr.Code})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Delivery payment reserved",
		"orderId":      req.OrderID,
		"transactionId": txID,
	})
}

// AssignDeliveryDriver — POST /api/delivery/:orderId/assign-driver
// Updates the DriverID on an existing reserved delivery transaction so the
// split-release at QR_SCANNED knows which wallet to credit the delivery_cost
// to. Called by the order-management-service when a driver accepts the
// package (PACKAGE_DRIVER_ASSIGNED).
func (h *DeliveryHandler) AssignDeliveryDriver(c *gin.Context) {
	orderID := c.Param("orderId")
	var req struct {
		DriverUserID string `json:"driverUserId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.transaction.AssignDriver(orderID, req.DriverUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Driver assigned", "orderId": orderID})
}