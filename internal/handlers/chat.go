package handlers

import (
	"context"
	"net/http"
	"time"

	"mindsaathi-backend/internal/models"
	"mindsaathi-backend/internal/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ChatHandler struct {
	ai *services.AIService
	db *mongo.Database
}

func NewChatHandler(ai *services.AIService, db *mongo.Database) ChatHandler {
	return ChatHandler{ai: ai, db: db}
}

type chatRequest struct {
	Message   string `json:"message" binding:"required"`
	SessionID string `json:"session_id,omitempty"` // Optional: continue existing session
	Mood      string `json:"mood,omitempty"`       // Optional: override mood for this session
	Language  string `json:"language,omitempty"`   // Optional: language preference for response
}

// PostMessage accepts a user message and returns an AI response.
func (h ChatHandler) PostMessage(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}

	userID := c.GetString("userID")

	// Get user mood from preferences or use provided mood
	mood := req.Mood
	if mood == "" {
		mood = h.getUserMood(c.Request.Context(), userID)
	}

	// Get language from request or user preferences
	language := req.Language
	if language == "" {
		language = h.getUserLanguage(c.Request.Context(), userID)
	}

	// Load conversation history if session exists
	var conversationHistory []models.ChatMessage
	if req.SessionID != "" {
		conversationHistory = h.getConversationHistory(c.Request.Context(), req.SessionID)
	}

	resp, flagged, err := h.ai.GenerateResponse(c.Request.Context(), userID, req.Message, mood, language, conversationHistory)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get response"})
		return
	}

	// Get or create session with mood
	sessionID, err := h.getOrCreateSession(c.Request.Context(), userID, req.SessionID, mood)
	if err != nil {
		// Log error but continue - session tracking is not critical
		sessionID = ""
	}

	// Save messages to session if we have a sessionID
	if sessionID != "" {
		h.saveMessages(c.Request.Context(), sessionID, req.Message, resp)
	}

	c.JSON(http.StatusOK, gin.H{
		"response":  resp,
		"flagged":   flagged,
		"sessionId": sessionID,
	})
}

func (h ChatHandler) getOrCreateSession(ctx context.Context, userID, existingSessionID, mood string) (string, error) {
	collection := h.db.Collection("chat_sessions")

	// If existing session ID provided, verify it belongs to user
	if existingSessionID != "" {
		objID, err := primitive.ObjectIDFromHex(existingSessionID)
		if err != nil {
			// Invalid ID, create new session
		} else {
			var session models.ChatSession
			err := collection.FindOne(ctx, bson.M{"_id": objID, "user_id": userID}).Decode(&session)
			if err == nil {
				return existingSessionID, nil
			}
		}
	}

	// Create new session with mood
	session := models.ChatSession{
		UserID:    userID,
		Mood:      mood, // Store mood with session
		Messages:  []models.ChatMessage{},
		IsFlagged: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := collection.InsertOne(ctx, session)
	if err != nil {
		return "", err
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

// getUserMood fetches the user's current mood from preferences
func (h ChatHandler) getUserMood(ctx context.Context, userID string) string {
	collection := h.db.Collection("users")
	var user models.User
	err := collection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		return "calm" // Default mood
	}

	if user.Preferences.Mood == "" {
		return "calm" // Default mood
	}

	return user.Preferences.Mood
}

// getUserLanguage fetches the user's language preference
func (h ChatHandler) getUserLanguage(ctx context.Context, userID string) string {
	collection := h.db.Collection("users")
	var user models.User
	err := collection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		return "english" // Default language
	}

	if user.Preferences.Language == "" {
		return "english" // Default language
	}

	return user.Preferences.Language
}

// getConversationHistory loads conversation history from session
func (h ChatHandler) getConversationHistory(ctx context.Context, sessionID string) []models.ChatMessage {
	objID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return []models.ChatMessage{}
	}

	collection := h.db.Collection("chat_sessions")
	var session models.ChatSession
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&session)
	if err != nil {
		return []models.ChatMessage{}
	}

	// Return last 15 messages for context (to manage token usage)
	if len(session.Messages) > 15 {
		return session.Messages[len(session.Messages)-15:]
	}
	return session.Messages
}

func (h ChatHandler) saveMessages(ctx context.Context, sessionID, userMsg, aiMsg string) {
	objID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return
	}

	collection := h.db.Collection("chat_sessions")
	now := time.Now()

	userMessage := models.ChatMessage{
		Role: "user",
		Text: userMsg,
		TS:   now,
	}
	aiMessage := models.ChatMessage{
		Role: "assistant",
		Text: aiMsg,
		TS:   now,
	}

	collection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{
			"$push": bson.M{"messages": bson.M{"$each": []models.ChatMessage{userMessage, aiMessage}}},
			"$set":  bson.M{"updated_at": now},
		},
	)
}
