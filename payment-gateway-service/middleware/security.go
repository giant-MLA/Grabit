package middleware

import (
	"net/http"
	"strings"
	"time"
	
	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/utils"
	"golang.org/x/time/rate"
)

// RateLimiter returns a middleware that implements rate limiting
func RateLimiter(rps float64, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(rps), burst)
	
	return func(c *gin.Context) {
		if !limiter.Allow() {
			errResp := utils.NewError(utils.ErrForbidden, "Rate limit exceeded")
			c.JSON(http.StatusTooManyRequests, gin.H{"error": errResp})
			c.Abort()
			return
		}
		c.Next()
	}
}

// Timeout returns a middleware that implements request timeout
func Timeout(duration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a done channel to signal when request is finished
		done := make(chan struct{})
		
		// Start a timer for the timeout duration
		timer := time.NewTimer(duration)
		defer timer.Stop()
		
		// Run the next handler in a goroutine
		go func() {
			c.Next()
			close(done)
		}()
		
		// Wait for either the request to finish or the timeout
		select {
		case <-done:
			// Request finished normally
		case <-timer.C:
			// Timeout occurred
			errResp := utils.NewError(utils.ErrInternal, "Request timeout")
			c.JSON(http.StatusRequestTimeout, gin.H{"error": errResp})
			c.Abort()
		}
	}
}

// CORSMiddleware returns a middleware that implements CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}

// AuthMiddleware returns a middleware that implements basic authentication
// In a production environment, this should be replaced with a proper authentication system
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			errResp := utils.NewError(utils.ErrUnauthorized, "Authorization header is required")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// Check if it's a Bearer token
		if !strings.HasPrefix(authHeader, "Bearer ") {
			errResp := utils.NewError(utils.ErrUnauthorized, "Invalid authorization header format")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// Extract the token (in a real implementation, you would validate it)
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			errResp := utils.NewError(utils.ErrUnauthorized, "Token is required")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// In a real implementation, you would validate the token here
		// For now, we'll just accept any non-empty token as valid
		// You would typically validate against a database or JWT library
		
		// Set the user ID in the context for use in handlers
		// For demo purposes, we'll use a fixed user ID
		c.Set("userId", "user123")
		
		c.Next()
	}
}

// AdminAuthMiddleware returns a middleware that implements admin authentication
// In a production environment, this should check for admin privileges
func AdminAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			errResp := utils.NewError(utils.ErrUnauthorized, "Authorization header is required")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// Check if it's a Bearer token
		if !strings.HasPrefix(authHeader, "Bearer ") {
			errResp := utils.NewError(utils.ErrUnauthorized, "Invalid authorization header format")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// Extract the token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			errResp := utils.NewError(utils.ErrUnauthorized, "Token is required")
			c.JSON(http.StatusUnauthorized, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		// In a real implementation, you would validate the token and check for admin privileges
		// For now, we'll just accept a specific "admin" token
		if token != "admin-token" {
			errResp := utils.NewError(utils.ErrForbidden, "Insufficient privileges")
			c.JSON(http.StatusForbidden, gin.H{"error": errResp})
			c.Abort()
			return
		}
		
		c.Next()
	}
}