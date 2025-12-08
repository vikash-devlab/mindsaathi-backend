package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{}

func NewAuthHandler() AuthHandler {
	return AuthHandler{}
}

// ExchangeClerkSession exchanges a Clerk session for an internal JWT (stub).
func (h AuthHandler) ExchangeClerkSession(c *gin.Context) {
	// TODO: verify Clerk session token via JWKS and mint internal JWT.
	c.JSON(http.StatusOK, gin.H{
		"token":   "stub-internal-jwt",
		"message": "replace with verified JWT exchange",
	})
}

