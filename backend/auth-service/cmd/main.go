package main

import (
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/agronexus/auth-service/internal/config"
	"github.com/agronexus/auth-service/internal/handlers"
	"github.com/agronexus/auth-service/internal/services"
	"github.com/agronexus/shared/database"
	"github.com/agronexus/shared/logging"
	"github.com/agronexus/shared/middleware"
)

func main() {
	logging.InitLogger("auth-service")

	cfg := config.LoadConfig()
	slog.Info("starting service", "port", cfg.Port)

	router := SetupRouter(cfg)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")

	if err := server.Close(); err != nil {
		slog.Error("server shutdown error", "error", err)
	}

	slog.Info("stopped")
}

func SetupRouter(cfg *config.Config) *gin.Engine {
	slog.Info("connecting to database", "path", cfg.DBPath)
	dbConfig := database.DefaultConfig(cfg.DBPath)
	dbConnection, err := database.NewConnection(dbConfig)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	authService := services.NewAuthService(dbConnection.DB, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService, cfg.DemoMode)

	router := gin.Default()

	router.Use(corsMiddleware())
	router.Use(middleware.CorrelationMiddleware())
	router.Use(middleware.MetricsMiddleware())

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
	router.GET("/ready", middleware.ReadyHandler(dbConnection.DB, "auth-service"))
	router.GET("/metrics", middleware.GetMetricsHandler())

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
