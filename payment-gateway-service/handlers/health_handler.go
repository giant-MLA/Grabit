package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthAPIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// HealthCheck godoc
// @Summary Health check endpoint
// @Description Check if the service is running
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} APIResponse
// @Router /health [get]
func HealthCheck(c *gin.Context) {
	response := HealthAPIResponse{
		Success:   true,
		Message:   "Service is healthy",
		Data:      gin.H{"status": "healthy"},
		Timestamp: time.Now(),
	}
	
	c.JSON(http.StatusOK, response)
}