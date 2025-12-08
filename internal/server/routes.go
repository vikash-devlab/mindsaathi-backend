package server

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"mindsaathi-backend/internal/config"
	"mindsaathi-backend/internal/handlers"
	"mindsaathi-backend/internal/middleware"
)

// NewRouter wires Gin routes and middleware.
func NewRouter(cfg config.Config, deps Deps) *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	auth := handlers.NewAuthHandlerWithDB(deps.DB)
	user := handlers.NewUserHandler(deps.DB)
	chat := handlers.NewChatHandler(deps.AI, deps.DB)
	session := handlers.NewSessionHandler(deps.DB)
	stats := handlers.NewStatsHandler(deps.DB)
	admin := handlers.NewAdminHandler(deps.DB)

	// OTP endpoints (public)
	router.POST("/auth/otp/send", auth.SendOTP)
	router.POST("/auth/otp/verify", auth.VerifyOTP)
	
	router.POST("/auth/exchange", auth.ExchangeClerkSession)

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.ClerkJWKSURL))
	{
		protected.GET("/user/preferences", user.GetPreferences)
		protected.PUT("/user/preferences", user.UpdatePreferences)
		protected.GET("/user/profile", user.GetUserProfile)
		protected.GET("/user/persona", user.GetPersona)
		protected.GET("/user/personas", user.GetAllPersonas)
		protected.GET("/user/daily-wisdom", user.GetDailyWisdom)

		protected.POST("/chat", chat.PostMessage)

		protected.POST("/sessions/:id/feedback", session.SaveFeedback)

		protected.GET("/user/stats", stats.GetSessionStats)

		protected.GET("/admin/flagged", admin.ListFlagged)
		protected.POST("/admin/seed", admin.SeedDummyData) // Seed endpoint for development
	}

	return router
}

