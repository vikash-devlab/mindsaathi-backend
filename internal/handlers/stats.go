package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type StatsHandler struct {
	db *mongo.Database
}

func NewStatsHandler(db *mongo.Database) *StatsHandler {
	return &StatsHandler{db: db}
}

// SessionStats represents statistics about user sessions
type SessionStats struct {
	TotalSessions   int64                    `json:"total_sessions"`
	ByPersona       map[string]int64          `json:"by_persona"`
	RecentSessions   []map[string]interface{} `json:"recent_sessions,omitempty"`
}

// GetSessionStats returns statistics about user's chat sessions
func (h *StatsHandler) GetSessionStats(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	collection := h.db.Collection("chat_sessions")
	ctx := c.Request.Context()

	// Count total sessions
	totalCount, err := collection.CountDocuments(ctx, bson.M{"user_id": userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get session count"})
		return
	}

	// Get all sessions to analyze by mood/persona
	cursor, err := collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get sessions"})
		return
	}
	defer cursor.Close(ctx)

	// Count sessions by mood/persona
	byPersona := make(map[string]int64)
	
	// Get recent sessions (last 10)
	var recentSessions []map[string]interface{}
	
	for cursor.Next(ctx) {
		var session map[string]interface{}
		if err := cursor.Decode(&session); err != nil {
			continue
		}
		
		// Get mood from session, default to "calm" if not set
		mood, ok := session["mood"].(string)
		if !ok || mood == "" {
			mood = "calm"
		}
		
		byPersona[mood]++
		
		// Collect recent sessions (last 10)
		if len(recentSessions) < 10 {
			recentSessions = append(recentSessions, map[string]interface{}{
				"id":         session["_id"],
				"created_at": session["created_at"],
				"mood":       mood,
			})
		}
	}

	// If no sessions, return empty stats
	if totalCount == 0 {
		c.JSON(http.StatusOK, SessionStats{
			TotalSessions: 0,
			ByPersona:      make(map[string]int64),
			RecentSessions: []map[string]interface{}{},
		})
		return
	}

	c.JSON(http.StatusOK, SessionStats{
		TotalSessions: totalCount,
		ByPersona:     byPersona,
		RecentSessions: recentSessions,
	})
}

