package handlers

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"mindsaathi-backend/internal/models"
)

type AuthHandler struct {
	db       *mongo.Database
	otpStore map[string]models.OTPStore // phone -> OTP data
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

// SendOTP sends a 6-digit OTP to phone
func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req models.OTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone is required"})
		return
	}

	if req.Phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone is required"})
		return
	}

	// Set default country_id to "+91" for India if not provided
	countryID := req.CountryID
	if countryID == "" {
		countryID = "+91"
	}

	// Generate 6-digit OTP
	otp := generateOTP()
	
	// For MVP, use hardcoded OTP: 123456
	otp = "123456"

	// Store OTP using phone + country_id as key for matching during verification
	otpKey := countryID + req.Phone
	h.mu.Lock()
	h.otpStore[otpKey] = models.OTPStore{
		OTP:       otp,
		Phone:     req.Phone, // Store phone without country code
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

	if req.Phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone is required"})
		return
	}

	// Set default country_id to "+91" for India if not provided
	countryID := req.CountryID
	if countryID == "" {
		countryID = "+91"
	}

	// Check OTP using phone + country_id as key
	otpKey := countryID + req.Phone
	h.mu.RLock()
	stored, exists := h.otpStore[otpKey]
	h.mu.RUnlock()

	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "OTP not found or expired"})
		return
	}

	if time.Now().After(stored.ExpiresAt) {
		h.mu.Lock()
		delete(h.otpStore, otpKey)
		h.mu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"error": "OTP expired"})
		return
	}

	if req.OTP != stored.OTP {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid OTP"})
		return
	}

	// OTP verified - create or get user
	// Find user by phone (not by _id)
	var user models.User
	var userID string
	
	if h.db != nil {
		collection := h.db.Collection("users")
		
		// Phone and country_id are already separate from frontend
		phoneNumber := req.Phone // Phone without country code
		countryID := req.CountryID
		if countryID == "" {
			countryID = "+91"
		}
		
		// Find user by phone (without country code) and country_id
		query := bson.M{
			"phone":      phoneNumber,
			"country_id": countryID,
		}
		
		err := collection.FindOne(c.Request.Context(), query).Decode(&user)
		if err == mongo.ErrNoDocuments {
			// Create new user - MongoDB will auto-generate _id
			now := time.Now()
			
			user = models.User{
				// ID is omitted - MongoDB will auto-generate ObjectID
				Phone:     phoneNumber, // Store without country code
				CountryID: countryID,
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
			// Get the auto-generated ObjectID
			user.ID = result.InsertedID.(primitive.ObjectID)
			userID = user.ID.Hex()
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
			return
		} else {
			// User exists - update last login
			userID = user.ID.Hex()
			collection.UpdateOne(c.Request.Context(), bson.M{"_id": user.ID}, bson.M{
				"$set": bson.M{"last_login": time.Now()},
			})
			// Fetch updated user
			collection.FindOne(c.Request.Context(), bson.M{"_id": user.ID}).Decode(&user)
		}
	} else {
		// Fallback user if no DB - generate a temporary ID
		// Strip country code for consistency
		phoneNumber := req.Phone
		countryID := req.CountryID
		if countryID == "" {
			countryID = "+91"
		}
		if countryID == "+91" && phoneNumber != "" {
			phoneNumber = strings.TrimPrefix(phoneNumber, "+91")
			phoneNumber = strings.TrimPrefix(phoneNumber, "+91 ")
			phoneNumber = strings.TrimSpace(phoneNumber)
		}
		user = models.User{
			ID:        primitive.NewObjectID(),
			Phone:     phoneNumber, // Store without country code
			CountryID: countryID,
		}
		userID = user.ID.Hex()
	}

	// Generate token using MongoDB ObjectID
	token := "stub-token-" + userID

	// Clean up OTP
	h.mu.Lock()
	delete(h.otpStore, req.Phone)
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

