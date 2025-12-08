package handlers

import (
	"net/http"

	"mindsaathi-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	ai services.AIService
}

func NewChatHandler(ai services.AIService) ChatHandler {
	return ChatHandler{ai: ai}
}

type chatRequest struct {
	Message string `json:"message" binding:"required"`
}

// PostMessage accepts a user message and returns an AI response.
func (h ChatHandler) PostMessage(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}

	userID := c.GetString("userID")
	resp, flagged, err := h.ai.GenerateResponse(c.Request.Context(), userID, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get response"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"response": resp,
		"flagged":  flagged,
	})
}
