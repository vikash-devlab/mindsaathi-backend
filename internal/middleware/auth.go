package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mindsaathi-backend/internal/auth"
)

// AuthMiddleware verifies the Clerk token and injects the user id into context.
func AuthMiddleware(jwksURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")
		userID, err := auth.ValidateClerkToken(token, jwksURL)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("userID", userID)
		c.Next()
	}
}

