package main

import (
	"context"
	"log"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"mindsaathi-backend/internal/config"
	"mindsaathi-backend/internal/database"
	"mindsaathi-backend/internal/models"
)

func main() {
	// Load .env
	_ = godotenv.Load()

	cfg := config.Load()

	// Connect to MongoDB
	mongoClient := database.NewMongoClient(cfg.MongoURI)
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("error disconnecting mongo: %v", err)
		}
	}()

	db := mongoClient.Database(cfg.MongoDB)
	ctx := context.Background()

	// Create dummy user
	userID := "user-id-from-clerk" // This matches the stub token user ID
	usersCollection := db.Collection("users")
	sessionsCollection := db.Collection("chat_sessions")

	// Check if user already exists
	var existingUser models.User
	err := usersCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&existingUser)
	if err == nil {
		log.Printf("User %s already exists, skipping user creation", userID)
	} else {
		// Create new user
		now := time.Now()
		user := models.User{
			ID:    userID,
			Email: "testuser@mindsaathi.com",
			Phone: "+919876543210",
			Preferences: models.Preferences{
				Language: "english",
				Topics:   []string{"stress", "anxiety", "work-life balance"},
				Mood:     "happy",
				Companion: "friend",
			},
			CreatedAt: now,
			LastLogin: now,
		}

		_, err = usersCollection.InsertOne(ctx, user)
		if err != nil {
			log.Fatalf("Failed to insert user: %v", err)
		}
		log.Printf("Created user: %s", userID)
	}

	// Create dummy sessions
	sessionCounts := map[string]int{
		"happy":    3,
		"sad":      2,
		"anxious":  4,
		"stressed": 2,
		"calm":     1,
	}

	// Delete existing sessions for this user
	_, err = sessionsCollection.DeleteMany(ctx, bson.M{"user_id": userID})
	if err != nil {
		log.Printf("Warning: Failed to delete existing sessions: %v", err)
	}

	totalSessions := 0
	for mood, count := range sessionCounts {
		for i := 0; i < count; i++ {
			sessionID := primitive.NewObjectID()
			createdAt := time.Now().Add(-time.Duration(totalSessions*24) * time.Hour) // Spread over days
			
			session := models.ChatSession{
				ID:        sessionID.Hex(),
				UserID:    userID,
				Mood:      mood,
				Messages: []models.ChatMessage{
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
				IsFlagged: false,
				Feedback:  "better",
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}

			// Convert to BSON document
			doc := bson.M{
				"_id":        sessionID,
				"user_id":    session.UserID,
				"mood":       session.Mood,
				"messages":   session.Messages,
				"is_flagged": session.IsFlagged,
				"feedback":   session.Feedback,
				"created_at": session.CreatedAt,
				"updated_at": session.UpdatedAt,
			}

			_, err = sessionsCollection.InsertOne(ctx, doc)
			if err != nil {
				log.Printf("Failed to insert session: %v", err)
				continue
			}
			totalSessions++
		}
	}

	log.Printf("Seeded %d sessions for user %s", totalSessions, userID)
	log.Println("Seed data inserted successfully!")
}

