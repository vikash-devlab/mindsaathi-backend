package config

import (
	"log"
	"os"
	"strings"
)

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port             string
	MongoURI         string
	MongoDB          string
	ClerkJWKSURL     string
	InternalJWTSecret string
	OpenAIAPIKey     string
	OpenAIModel      string
	AllowedOrigins   []string
}

// Load builds Config from env vars; exits if required fields are missing.
func Load() Config {
	cfg := Config{
		Port:             getEnv("PORT", "8080"),
		MongoURI:         getEnv("MONGO_URI", ""),
		MongoDB:          getEnv("MONGO_DB", "mindsaathi"),
		ClerkJWKSURL:     getEnv("CLERK_JWKS_URL", ""),
		InternalJWTSecret: getEnv("INTERNAL_JWT_SECRET", ""),
		OpenAIAPIKey:     getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:      getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		AllowedOrigins:   strings.Split(getEnv("ALLOWED_ORIGINS", ""), ","),
	}

	if cfg.MongoURI == "" || cfg.ClerkJWKSURL == "" || cfg.InternalJWTSecret == "" {
		log.Fatalf("missing required environment variables")
	}
	// OpenAI API key is optional for development (can use dummy key)
	if cfg.OpenAIAPIKey == "" {
		log.Printf("WARNING: OPENAI_API_KEY not set, using dummy key for development")
		cfg.OpenAIAPIKey = "sk-dummy-key-for-development"
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

