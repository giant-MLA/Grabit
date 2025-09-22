package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/paymentplatform/payment-gateway-service/utils"
)

type WalletAPIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type WalletHandler struct {
	service *services.WalletService
}

func NewWalletHandler(service *services.WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

// GetWallet godoc
// @Summary Get wallet details
// @Description Get wallet details for a user
// @Tags wallets
// @Accept json
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /wallets/{userId} [get]
func (h *WalletHandler) GetWallet(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "User ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	wallet, err := h.service.GetWallet(userID)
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
	
	response := WalletAPIResponse{
		Success:   true,
		Data:      gin.H{"wallet": wallet},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}

// CreateWallet godoc
// @Summary Create a new wallet
// @Description Create a new wallet for a user
// @Tags wallets
// @Accept json
// @Produce json
// @Param userId path string true "User ID"
// @Success 201 {object} APIResponse
// @Failure 400 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /wallets/{userId} [post]
func (h *WalletHandler) CreateWallet(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		errResp := utils.NewError(utils.ErrInvalidRequest, "User ID is required")
		c.JSON(errResp.HTTPStatusCode(), gin.H{"error": errResp})
		return
	}

	wallet, err := h.service.CreateWallet(userID)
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
	
	response := WalletAPIResponse{
		Success:   true,
		Message:   "Wallet created successfully",
		Data:      gin.H{"wallet": wallet},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusCreated, response)
}