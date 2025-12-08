package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"mindsaathi-backend/internal/models"
)

type UserHandler struct {
	db *mongo.Database
}

func NewUserHandler(db *mongo.Database) UserHandler {
	return UserHandler{db: db}
}

// GetPreferences returns current user preferences from database.
func (h UserHandler) GetPreferences(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	collection := h.db.Collection("users")
	var user models.User
	
	// Convert userID string to ObjectID
	// Trim any whitespace that might have been introduced
	userID = strings.TrimSpace(userID)
	if len(userID) != 24 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID format", "userID": userID, "length": len(userID)})
		return
	}
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID", "details": err.Error(), "userID": userID})
		return
	}
	
	err = collection.FindOne(c.Request.Context(), bson.M{"_id": objID}).Decode(&user)
	if err != nil {
		// Return default preferences if user not found
		c.JSON(http.StatusOK, models.Preferences{
			Language: "english",
			Topics:   []string{},
			Mood:     "calm",
		})
		return
	}

	c.JSON(http.StatusOK, user.Preferences)
}

// GetUserProfile returns full user profile information.
func (h UserHandler) GetUserProfile(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	collection := h.db.Collection("users")
	var user models.User
	
	// Convert userID string to ObjectID
	// Trim any whitespace that might have been introduced
	userID = strings.TrimSpace(userID)
	if len(userID) != 24 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID format", "userID": userID, "length": len(userID)})
		return
	}
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	
	err = collection.FindOne(c.Request.Context(), bson.M{"_id": objID}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdatePreferences upserts user preferences.
func (h UserHandler) UpdatePreferences(c *gin.Context) {
	var prefs models.Preferences
	if err := c.ShouldBindJSON(&prefs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	collection := h.db.Collection("users")
	
	// Convert userID string to ObjectID
	// Trim any whitespace that might have been introduced
	userID = strings.TrimSpace(userID)
	if len(userID) != 24 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID format", "userID": userID, "length": len(userID)})
		return
	}
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	
	filter := bson.M{"_id": objID}
	update := bson.M{
		"$set": bson.M{
			"preferences": prefs,
			"last_login":  time.Now(),
		},
	}
	_, err = collection.UpdateOne(c.Request.Context(), filter, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update preferences"})
		return
	}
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

