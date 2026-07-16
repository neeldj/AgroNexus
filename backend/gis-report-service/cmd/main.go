package main

import (
	"log"
	"net/http"

	"github.com/agrisompo/gis-report-service/internal/config"
	"github.com/agrisompo/gis-report-service/internal/handlers"
	"github.com/agrisompo/gis-report-service/internal/services"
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

	gisService := services.NewGISService(db)
	reportService := services.NewReportService()
	gisHandler := handlers.NewGISHandler(gisService)
	reportHandler := handlers.NewReportHandler(gisService, reportService)

	jwtSecret := sharedConfig.GetEnv("JWT_SECRET", "agrisompo-platform-secret-key-minimum-256-bits-length-required")
	router := SetupRouter(jwtSecret, gisHandler, reportHandler)

	port := sharedConfig.GetEnv("GIS_SERVICE_PORT", "8083")

	log.Printf("GIS Report service starting on port %s\n", port)
	if err := router.Run(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func SetupRouter(jwtSecret string, gisHandler *handlers.GISHandler, reportHandler *handlers.ReportHandler) *gin.Engine {
	router := gin.Default()

	router.Use(corsMiddleware())

	router.GET("/health", gisHandler.Health)

	apiGroup := router.Group("/api")
	apiGroup.Use(middleware.JWTMiddleware(jwtSecret))
	{
		apiGroup.GET("/fields", gisHandler.GetAllFields)
		apiGroup.GET("/fields/farmer/:farmerID", gisHandler.GetFieldsByFarmer)
		apiGroup.GET("/fields/district/:district", gisHandler.GetFieldsByDistrict)
		apiGroup.GET("/fields/geojson", gisHandler.GetFieldsAsGeoJSON)
		apiGroup.POST("/fields/:id/coordinates", gisHandler.UpdateFieldCoordinates)
		apiGroup.POST("/reports/dashboard", reportHandler.GenerateDashboardReport)
		apiGroup.POST("/reports/filter", reportHandler.GenerateFilteredReport)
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
