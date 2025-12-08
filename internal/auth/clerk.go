package auth

import (
	"errors"
)

// ValidateClerkToken verifies the Clerk-issued token against JWKS (stub).
// Replace this with real JWKS verification using the Clerk JWKS URL.
func ValidateClerkToken(token, jwksURL string) (string, error) {
	if token == "" || jwksURL == "" {
		return "", errors.New("missing token or jwks url")
	}
	// TODO: fetch JWKS and verify signature + claims.
	return "user-id-from-clerk", nil
}

