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

// GetPersona returns persona information for a given mood
func (h UserHandler) GetPersona(c *gin.Context) {
	mood := c.Query("mood")
	if mood == "" {
		mood = "calm" // Default
	}
	persona := models.GetPersonaByMood(mood)
	c.JSON(http.StatusOK, persona)
}

// GetAllPersonas returns all available personas
func (h UserHandler) GetAllPersonas(c *gin.Context) {
	personas := models.GetAllPersonas()
	c.JSON(http.StatusOK, gin.H{"personas": personas})
}

// GetDailyWisdom returns daily wisdom for a specific mood, or all personas if no mood specified
func (h UserHandler) GetDailyWisdom(c *gin.Context) {
	mood := c.Query("mood")
	
	if mood != "" {
		// Return wisdom for specific mood
		persona := models.GetPersonaByMood(mood)
		c.JSON(http.StatusOK, gin.H{
			"wisdom": persona.DailyWisdom,
			"author": persona.WisdomAuthor,
			"persona": persona.Name,
			"icon": persona.Icon,
			"mood": persona.Mood,
		})
		return
	}
	
	// Return all personas with their wisdom
	personas := models.GetAllPersonas()
	wisdoms := make([]map[string]interface{}, 0, len(personas))
	for _, persona := range personas {
		wisdoms = append(wisdoms, map[string]interface{}{
			"wisdom": persona.DailyWisdom,
			"author": persona.WisdomAuthor,
			"persona": persona.Name,
			"icon": persona.Icon,
			"mood": persona.Mood,
		})
	}
	
	c.JSON(http.StatusOK, gin.H{
		"total_personas": len(personas),
		"wisdoms": wisdoms,
	})
}

