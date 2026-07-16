package main

import (
	"log"
	"net/http"

	"github.com/agrisompo/analytics-service/internal/config"
	"github.com/agrisompo/analytics-service/internal/handlers"
	"github.com/agrisompo/analytics-service/internal/services"
	sharedConfig "github.com/agrisompo/shared/config"
	"github.com/agrisompo/shared/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := sharedConfig.LoadEnvFile(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	dbPath := sharedConfig.GetDbPath()

	db, err := config.GetDatabase(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	analyticsService := services.NewAnalyticsService(db)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	jwtSecret := sharedConfig.GetEnv("JWT_SECRET", "agrisompo-platform-secret-key-minimum-256-bits-length-required")
	router := SetupRouter(jwtSecret, analyticsHandler)

	port := sharedConfig.GetEnv("ANALYTICS_SERVICE_PORT", "8082")

	log.Printf("Analytics service starting on port %s\n", port)
	if err := router.Run(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func SetupRouter(jwtSecret string, analyticsHandler *handlers.AnalyticsHandler) *gin.Engine {
	router := gin.Default()

	router.Use(corsMiddleware())

	router.GET("/health", analyticsHandler.Health)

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
