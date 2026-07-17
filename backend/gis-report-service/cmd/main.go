package main

import (
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/agronexus/gis-report-service/internal/config"
	"github.com/agronexus/gis-report-service/internal/handlers"
	"github.com/agronexus/gis-report-service/internal/services"
	sharedConfig "github.com/agronexus/shared/config"
	"github.com/agronexus/shared/logging"
	"github.com/agronexus/shared/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	logging.InitLogger("gis-report-service")

	if err := sharedConfig.LoadEnvFile(); err != nil {
		slog.Warn("could not load .env file", "error", err)
	}

	results := []sharedConfig.ValidationResult{}
	results = append(results, *sharedConfig.ValidateRequired("DB_PATH", "gis-report-service"))
	results = append(results, *sharedConfig.ValidatePort("GIS_SERVICE_PORT", "gis-report-service"))
	sharedConfig.FailOnInvalid(results)

	dbPath := sharedConfig.GetDbPath()

	db, err := config.GetDatabase(dbPath)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer config.CloseDB()

	gisService := services.NewGISService(db)
	reportService := services.NewReportService()
	gisHandler := handlers.NewGISHandler(gisService)
	reportHandler := handlers.NewReportHandler(gisService, reportService)

	jwtSecret, err := sharedConfig.GetJWTSecret()
	if err != nil {
		slog.Error("jwt secret required", "error", err)
		os.Exit(1)
	}
	router := SetupRouter(jwtSecret, gisHandler, reportHandler)

	port := sharedConfig.GetEnv("GIS_SERVICE_PORT", "8083")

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

func SetupRouter(jwtSecret string, gisHandler *handlers.GISHandler, reportHandler *handlers.ReportHandler) *gin.Engine {
	router := gin.Default()

	router.Use(corsMiddleware())
	router.Use(middleware.CorrelationMiddleware())
	router.Use(middleware.MetricsMiddleware())

	router.GET("/health", gisHandler.Health)
	router.GET("/ready", middleware.ReadyHandler(config.GetDB(), "gis-report-service"))
	router.GET("/metrics", middleware.GetMetricsHandler())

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
