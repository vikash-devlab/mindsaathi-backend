package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() AdminHandler {
	return AdminHandler{}
}

// ListFlagged returns placeholder flagged sessions.
func (h AdminHandler) ListFlagged(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"flagged": []string{},
	})
}

