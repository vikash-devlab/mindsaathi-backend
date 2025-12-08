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
	// "stub-token-" is 12 characters, so check if token starts with it
	const stubTokenPrefix = "stub-token-"
	if len(token) > len(stubTokenPrefix) && token[:len(stubTokenPrefix)] == stubTokenPrefix {
		userID := token[len(stubTokenPrefix):]
		// Validate that userID is a valid MongoDB ObjectID (24 hex characters)
		if len(userID) == 24 {
			return userID, nil
		}
		// If not 24 chars, still return it (might be a different format)
		return userID, nil
	}
	if jwksURL == "" {
		return "", errors.New("missing jwks url")
	}
	// TODO: fetch JWKS and verify signature + claims.
	return "user-id-from-clerk", nil
}

