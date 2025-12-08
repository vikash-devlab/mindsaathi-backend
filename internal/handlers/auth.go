package handlers

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"mindsaathi-backend/internal/models"
)

type AuthHandler struct {
	db       *mongo.Database
	otpStore map[string]models.OTPStore // phone/email -> OTP data
	mu       sync.RWMutex
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		otpStore: make(map[string]models.OTPStore),
	}
}

// NewAuthHandlerWithDB creates AuthHandler with database access
func NewAuthHandlerWithDB(db *mongo.Database) *AuthHandler {
	return &AuthHandler{
		db:       db,
		otpStore: make(map[string]models.OTPStore),
	}
}

// generateOTP generates a 6-digit OTP
func generateOTP() string {
	otp := make([]byte, 3)
	rand.Read(otp)
	return fmt.Sprintf("%06d", int(otp[0])*256*256+int(otp[1])*256+int(otp[2]))[:6]
}

// SendOTP sends a 6-digit OTP to phone or email
func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req struct {
		Phone string `json:"phone"`
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	identifier := req.Phone
	if identifier == "" {
		identifier = req.Email
	}
	if identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone or email required"})
		return
	}

	// Generate 6-digit OTP
	otp := generateOTP()
	
	// For MVP, use hardcoded OTP: 123456
	otp = "123456"

	// Store OTP (expires in 10 minutes)
	h.mu.Lock()
	h.otpStore[identifier] = models.OTPStore{
		OTP:       otp,
		Phone:     req.Phone,
		Email:     req.Email,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	h.mu.Unlock()

	// In production, send OTP via SMS/Email service
	// For MVP, return OTP in response (dev only)
	c.JSON(http.StatusOK, models.OTPResponse{
		Message: "OTP sent successfully",
		OTP:     otp, // Remove in production
	})
}

// VerifyOTP verifies the OTP and returns a JWT token
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req models.OTPVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	identifier := req.Phone
	if identifier == "" {
		identifier = req.Email
	}
	if identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone or email required"})
		return
	}

	// Check OTP
	h.mu.RLock()
	stored, exists := h.otpStore[identifier]
	h.mu.RUnlock()

	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "OTP not found or expired"})
		return
	}

	if time.Now().After(stored.ExpiresAt) {
		h.mu.Lock()
		delete(h.otpStore, identifier)
		h.mu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"error": "OTP expired"})
		return
	}

	if req.OTP != stored.OTP {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid OTP"})
		return
	}

	// OTP verified - create or get user
	userID := identifier // Use phone/email as user ID for MVP
	var user models.User
	
	if h.db != nil {
		collection := h.db.Collection("users")
		err := collection.FindOne(c.Request.Context(), bson.M{"_id": userID}).Decode(&user)
		if err == mongo.ErrNoDocuments {
		// Create new user
		now := time.Now()
		user = models.User{
			ID:    userID,
			Phone: req.Phone,
			Email: req.Email,
			Preferences: models.Preferences{
				Language: "english",
				Topics:   []string{},
				Mood:     "happy",
			},
			CreatedAt: now,
			LastLogin: now,
		}
		result, err := collection.InsertOne(c.Request.Context(), user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		// Log successful user creation for debugging
		_ = result // Use result to avoid unused variable warning
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
			return
		} else {
			// Update last login
			collection.UpdateOne(c.Request.Context(), bson.M{"_id": userID}, bson.M{
				"$set": bson.M{"last_login": time.Now()},
			})
			// Fetch updated user
			collection.FindOne(c.Request.Context(), bson.M{"_id": userID}).Decode(&user)
		}
	} else {
		// Fallback user if no DB
		user = models.User{
			ID:    userID,
			Phone: req.Phone,
			Email: req.Email,
		}
	}

	// Generate token (for MVP, use simple token)
	token := "stub-token-" + userID

	// Clean up OTP
	h.mu.Lock()
	delete(h.otpStore, identifier)
	h.mu.Unlock()

	c.JSON(http.StatusOK, models.OTPVerificationResponse{
		Token: token,
		User:  user,
	})
}

// ExchangeClerkSession exchanges a Clerk session for an internal JWT (stub).
func (h *AuthHandler) ExchangeClerkSession(c *gin.Context) {
	// TODO: verify Clerk session token via JWKS and mint internal JWT.
	c.JSON(http.StatusOK, gin.H{
		"token":   "stub-internal-jwt",
		"message": "replace with verified JWT exchange",
	})
}

