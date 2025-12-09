package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"mindsaathi-backend/internal/config"
	"mindsaathi-backend/internal/database"
	"mindsaathi-backend/internal/server"
	"mindsaathi-backend/internal/services"
)

func main() {
	// Load .env when present (local dev).
	_ = godotenv.Load()

	cfg := config.Load()

	// Init Mongo
	mongoClient := database.NewMongoClient(cfg.MongoURI)
	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("error disconnecting mongo: %v", err)
		}
	}()

	mongoDB := mongoClient.Database(cfg.MongoDB)
	ai := services.NewAIService(cfg)

	server.Run(cfg, server.Deps{
		AI: ai,
		DB: mongoDB,
	})
}

