package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mindsaathi-backend/internal/models"
)

type UserHandler struct{}

func NewUserHandler() UserHandler {
	return UserHandler{}
}

// GetPreferences returns current user preferences (stubbed).
func (h UserHandler) GetPreferences(c *gin.Context) {
	_ = c.GetString("userID")
	// TODO: fetch from Mongo by user id from token
	c.JSON(http.StatusOK, models.Preferences{
		Language: "english",
		Topics:   []string{"stress"},
		Mood:     "neutral",
	})
}

// UpdatePreferences upserts user preferences.
func (h UserHandler) UpdatePreferences(c *gin.Context) {
	var prefs models.Preferences
	if err := c.ShouldBindJSON(&prefs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	_ = c.GetString("userID")
	// TODO: persist to Mongo
	c.JSON(http.StatusOK, prefs)
}

