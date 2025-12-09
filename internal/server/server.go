package server

import (
	"fmt"
	"log"
	"net/http"

	"mindsaathi-backend/internal/config"
	"mindsaathi-backend/internal/services"
	"go.mongodb.org/mongo-driver/mongo"
)

// Deps aggregates services injected into handlers.
type Deps struct {
	AI *services.AIService
	DB *mongo.Database
}

// Run starts the HTTP server.
func Run(cfg config.Config, deps Deps) {
	router := NewRouter(cfg, deps)
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

