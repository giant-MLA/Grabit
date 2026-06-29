package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware parses `Authorization: Bearer <jwt>` and stores `userId` in
// the gin Context. For dev/tests an empty secret allows any non-empty token.
func AuthMiddleware(secret string) gin.HandlerFunc {
	key := []byte(secret)
	devMode := secret == "" || secret == "insecure-dev-secret"
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization: Bearer required"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		if devMode {
			if tokenStr == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "empty bearer token"})
				return
			}
			c.Set("userId", tokenStr)
			c.Next()
			return
		}
		parsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return key, nil
		})
		if err != nil || !parsed.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		if claims, ok := parsed.Claims.(jwt.MapClaims); ok {
			if sub, _ := claims.GetSubject(); sub != "" {
				c.Set("userId", sub)
			}
		}
		c.Next()
	}
}
