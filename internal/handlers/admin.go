package handlers

import (
	"net/http"
	"time"

	"mindsaathi-backend/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AdminHandler struct {
	db *mongo.Database
}

func NewAdminHandler(db *mongo.Database) AdminHandler {
	return AdminHandler{db: db}
}

// ListFlagged returns placeholder flagged sessions.
func (h AdminHandler) ListFlagged(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"flagged": []string{},
	})
}

// SeedDummyData creates dummy user and session data for development
func (h AdminHandler) SeedDummyData(c *gin.Context) {
	ctx := c.Request.Context()
	userID := "stub-user-id" // This matches the stub token user ID from auth middleware
	usersCollection := h.db.Collection("users")
	sessionsCollection := h.db.Collection("chat_sessions")

	// Check if user already exists by phone (since we're using ObjectID now)
	var existingUser models.User
	err := usersCollection.FindOne(ctx, bson.M{"phone": "+919876543210"}).Decode(&existingUser)
	if err == nil {
		// User exists, use their ID
		userID = existingUser.ID.Hex()
	} else {
		// Create new user - MongoDB will auto-generate _id
		now := time.Now()
		user := models.User{
			// ID is omitted - MongoDB will auto-generate ObjectID
			Email: "testuser@mindsaathi.com",
			Phone: "+919876543210",
			Preferences: models.Preferences{
				Language:  "english",
				Topics:    []string{"stress", "anxiety", "work-life balance"},
				Mood:      "happy",
				Companion: "friend",
			},
			CreatedAt: now,
			LastLogin: now,
		}

		result, err := usersCollection.InsertOne(ctx, user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		// Get the auto-generated ObjectID
		userID = result.InsertedID.(primitive.ObjectID).Hex()
	}

	// Delete existing sessions for this user
	_, _ = sessionsCollection.DeleteMany(ctx, bson.M{"user_id": userID})

	// Create dummy sessions
	sessionCounts := map[string]int{
		"happy":    3,
		"sad":      2,
		"anxious":  4,
		"stressed": 2,
		"calm":     1,
	}

	totalSessions := 0
	for mood, count := range sessionCounts {
		for i := 0; i < count; i++ {
			sessionID := primitive.NewObjectID()
			createdAt := time.Now().Add(-time.Duration(totalSessions*24) * time.Hour)

			doc := bson.M{
				"_id":     sessionID,
				"user_id": userID,
				"mood":    mood,
				"messages": []models.ChatMessage{
					{
						Role: "user",
						Text: "Hello, I'm feeling " + mood + " today.",
						TS:   createdAt,
					},
					{
						Role: "assistant",
						Text: "I understand. Let's talk about how you're feeling.",
						TS:   createdAt.Add(1 * time.Minute),
					},
				},
				"is_flagged": false,
				"feedback":   "better",
				"created_at": createdAt,
				"updated_at": createdAt,
			}

			_, err = sessionsCollection.InsertOne(ctx, doc)
			if err != nil {
				continue
			}
			totalSessions++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Dummy data seeded successfully",
		"total_sessions": totalSessions,
	})
}
