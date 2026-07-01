// Package middleware provides GIN middleware.
//
// basst_auth.go replaces the dev-mode HS256 shared-secret middleware
// with real BASST-issued JWT verification. The dev middleware stays in
// security.go for tests that don't want the JWT round-trip.
package middleware

import (
	"net/http"
	"strings"

	"github.com/basst/basst/sdk/go"
	"github.com/gin-gonic/gin"
)

// BasstAuthMiddleware verifies a bearer JWT against BASST's JWKS via
// the SDK's identity client. On success, the parsed claims are stored
// on the gin.Context as:
//
//   userId    (string)   \xE2\x86\x90 claims["sub"]
//   scopes    ([]string) \xE2\x86\x90 parsed from "scope" space-separated
//   aud       (string)   \xE2\x86\x90 claims["aud"]
//   claims    (map[string]any) raw
//
// On failure: 401 with a JSON error envelope.
//
// When basstClient is nil (e.g. local tests), the middleware accepts
// any non-empty bearer and sets "userId" from the bearer string. The
// security middleware that previously did this is preserved as
// `AuthMiddleware` for backwards compat with the test suite.
func BasstAuthMiddleware(basstClient *basst.Client, devMode bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "Authorization: Bearer required"},
			})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "Empty bearer"},
			})
			return
		}

		if basstClient == nil || devMode {
			c.Set("userId", tokenStr)
			c.Set("scopes", []string{})
			c.Set("claims", map[string]any{"sub": tokenStr, "dev": true})
			c.Next()
			return
		}

		claims, err := basstClient.Identity.VerifyBearer(c.Request.Context(), tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "invalid_token", "message": err.Error()},
			})
			return
		}
		userID := basstClient.Identity.SubjectOf(claims)
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "invalid_token", "message": "missing sub claim"},
			})
			return
		}
		scopeStr, _ := claims["scope"].(string)
		scopes := strings.Fields(scopeStr)
		aud, _ := claims["aud"].(string)
		c.Set("userId", userID)
		c.Set("scopes", scopes)
		c.Set("aud", aud)
		c.Set("claims", claims)
		c.Next()
	}
}
