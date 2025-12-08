package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"mindsaathi-backend/internal/models"
)

type SessionHandler struct {
	db *mongo.Database
}

func NewSessionHandler(db *mongo.Database) *SessionHandler {
	return &SessionHandler{db: db}
}

// SaveSessionFeedback saves feedback for a completed session
func (h *SessionHandler) SaveFeedback(c *gin.Context) {
	sessionID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var feedback models.SessionFeedback
	if err := c.ShouldBindJSON(&feedback); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate mood value
	if feedback.Mood != "better" && feedback.Mood != "same" && feedback.Mood != "worse" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mood value. Must be 'better', 'same', or 'worse'"})
		return
	}

	// Convert sessionID to ObjectID
	objID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	// Update session with feedback
	collection := h.db.Collection("chat_sessions")
	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}
	update := bson.M{
		"$set": bson.M{
			"feedback":   feedback.Mood,
			"updated_at": time.Now(),
		},
	}

	result, err := collection.UpdateOne(c.Request.Context(), filter, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save feedback"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Feedback saved successfully"})
}

