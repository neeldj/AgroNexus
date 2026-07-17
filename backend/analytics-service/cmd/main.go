package main

import (
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/agronexus/analytics-service/internal/config"
	"github.com/agronexus/analytics-service/internal/handlers"
	"github.com/agronexus/analytics-service/internal/services"
	sharedConfig "github.com/agronexus/shared/config"
	"github.com/agronexus/shared/logging"
	"github.com/agronexus/shared/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	logging.InitLogger("analytics-service")

	if err := sharedConfig.LoadEnvFile(); err != nil {
		slog.Warn("could not load .env file", "error", err)
	}

	results := []sharedConfig.ValidationResult{}
	results = append(results, *sharedConfig.ValidateRequired("DB_PATH", "analytics-service"))
	results = append(results, *sharedConfig.ValidatePort("ANALYTICS_SERVICE_PORT", "analytics-service"))
	sharedConfig.FailOnInvalid(results)

	dbPath := sharedConfig.GetDbPath()

	db, err := config.GetDatabase(dbPath)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer config.CloseDB()

	analyticsService := services.NewAnalyticsService(db)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	jwtSecret, err := sharedConfig.GetJWTSecret()
	if err != nil {
		slog.Error("jwt secret required", "error", err)
		os.Exit(1)
	}
	router := SetupRouter(jwtSecret, analyticsHandler)

	port := sharedConfig.GetEnv("ANALYTICS_SERVICE_PORT", "8082")

	slog.Info("starting service", "port", port)

	go func() {
		if err := router.Run(":" + port); err != nil && err != http.ErrServerClosed {
			slog.Error("failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
}

func SetupRouter(jwtSecret string, analyticsHandler *handlers.AnalyticsHandler) *gin.Engine {
	router := gin.Default()

	router.Use(corsMiddleware())
	router.Use(middleware.CorrelationMiddleware())
	router.Use(middleware.MetricsMiddleware())

	router.GET("/health", analyticsHandler.Health)
	router.GET("/ready", middleware.ReadyHandler(config.GetDB(), "analytics-service"))
	router.GET("/metrics", middleware.GetMetricsHandler())

	apiGroup := router.Group("/api")
	apiGroup.Use(middleware.JWTMiddleware(jwtSecret))
	{
		apiGroup.GET("/dashboard", analyticsHandler.GetDashboard)
		apiGroup.GET("/policies", analyticsHandler.GetPolicies)
		apiGroup.GET("/policies/:id", analyticsHandler.GetPolicyByID)
		apiGroup.GET("/overview", analyticsHandler.GetOverview)
		apiGroup.GET("/filter-options", analyticsHandler.GetFilterOptions)
	}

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
