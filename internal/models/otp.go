package models

import "time"

// OTPRequest represents a request to send OTP
type OTPRequest struct {
	Phone     string `json:"phone" binding:"required"`     // Phone number without country code
	CountryID string `json:"country_id,omitempty"`        // Default: "+91" for India
}

// OTPVerificationRequest represents a request to verify OTP
type OTPVerificationRequest struct {
	Phone     string `json:"phone" binding:"required"`
	CountryID string `json:"country_id,omitempty"` // Default: "+91" for India
	Name      string `json:"name,omitempty"`       // User's name from frontend
	OTP       string `json:"otp" binding:"required"`
}

// OTPResponse represents the response after sending OTP
type OTPResponse struct {
	Message string `json:"message"`
	OTP     string `json:"otp,omitempty"` // Only in dev mode
}

// OTPVerificationResponse represents the response after verifying OTP
type OTPVerificationResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// OTPStore represents stored OTP in memory (for MVP, use in-memory map)
type OTPStore struct {
	OTP       string
	Phone     string
	ExpiresAt time.Time
}

