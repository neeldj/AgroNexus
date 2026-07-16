package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/agrisompo/auth-service/internal/config"
	"github.com/agrisompo/auth-service/internal/handlers"
	"github.com/agrisompo/auth-service/internal/services"
	"github.com/agrisompo/shared/database"
	"github.com/agrisompo/shared/middleware"
)

func main() {
	cfg := config.LoadConfig()
	log.Printf("Starting Auth Service on port %s", cfg.Port)

	router := SetupRouter(cfg)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Auth Service...")

	if err := server.Close(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Auth Service stopped")
}

func SetupRouter(cfg *config.Config) *gin.Engine {
	log.Printf("Attempting to connect to database at: %s", cfg.DBPath)
	dbConfig := database.DefaultConfig(cfg.DBPath)
	dbConnection, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	authService := services.NewAuthService(dbConnection.DB, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	router := gin.Default()

	router.Use(corsMiddleware())
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	publicRoutes := router.Group("/api/auth")
	{
		publicRoutes.POST("/login", authHandler.Login)
		publicRoutes.POST("/verify-otp", authHandler.VerifyOTP)
		publicRoutes.POST("/refresh", authHandler.RefreshToken)
		publicRoutes.GET("/validate", authHandler.ValidateToken)
	}

	protectedRoutes := router.Group("/api/auth")
	protectedRoutes.Use(middleware.JWTMiddleware(cfg.JWTSecret))
	{
		protectedRoutes.POST("/logout", authHandler.Logout)
	}

	router.GET("/health", authHandler.Health)

	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if middleware.IsOriginAllowed(origin) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
