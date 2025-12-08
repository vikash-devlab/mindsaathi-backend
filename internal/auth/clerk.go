package auth

import (
	"errors"
)

// ValidateClerkToken verifies the Clerk-issued token against JWKS (stub).
// Replace this with real JWKS verification using the Clerk JWKS URL.
func ValidateClerkToken(token, jwksURL string) (string, error) {
	if token == "" {
		return "", errors.New("missing token")
	}
	// Accept stub-token for development
	if token == "stub-token" {
		return "stub-user-id", nil
	}
	// Accept OTP tokens (stub-token-{identifier})
	if len(token) > 12 && token[:12] == "stub-token-" {
		userID := token[12:]
		return userID, nil
	}
	if jwksURL == "" {
		return "", errors.New("missing jwks url")
	}
	// TODO: fetch JWKS and verify signature + claims.
	return "user-id-from-clerk", nil
}

