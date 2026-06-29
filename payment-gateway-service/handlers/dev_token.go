package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// DevTokenHandler issues a JWT for local dev. Disable in production.
type DevTokenHandler struct{ Secret string }

func NewDevTokenHandler(secret string) *DevTokenHandler { return &DevTokenHandler{Secret: secret} }

func (h *DevTokenHandler) Mint(c *gin.Context) {
	var req struct {
		UserID string   `json:"userId" binding:"required"`
		Roles  []string `json:"roles"`
		TTL    int64    `json:"ttlSeconds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.TTL <= 0 {
		req.TTL = 3600
	}
	if len(req.Roles) == 0 {
		req.Roles = []string{"BUYER"}
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   req.UserID,
		"roles": req.Roles,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Duration(req.TTL) * time.Second).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(h.Secret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": signed, "userId": req.UserID, "roles": req.Roles, "expiresInSeconds": req.TTL})
}
