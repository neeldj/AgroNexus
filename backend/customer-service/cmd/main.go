package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/agronexus/customer-service/internal/config"
	"github.com/agronexus/customer-service/internal/handlers"
	"github.com/agronexus/customer-service/internal/services"
	sharedConfig "github.com/agronexus/shared/config"
	"github.com/agronexus/shared/logging"
	"github.com/agronexus/shared/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	logging.InitLogger("customer-service")

	if err := sharedConfig.LoadEnvFile(); err != nil {
		slog.Warn("could not load .env file", "error", err)
	}

	results := []sharedConfig.ValidationResult{}
	results = append(results, *sharedConfig.ValidateRequired("DB_PATH", "customer-service"))
	results = append(results, *sharedConfig.ValidatePort("CUSTOMER_SERVICE_PORT", "customer-service"))
	sharedConfig.FailOnInvalid(results)

	dbPath := sharedConfig.GetDbPath()

	db, err := config.NewDB(dbPath)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer config.CloseDB()

	reportService := services.NewReportService(db)
	policyService := services.NewPolicyService(db)
	farmerService := services.NewFarmerService(db)
	policyHandler := handlers.NewPolicyHandler(policyService)
	notificationService := services.NewNotificationService(db)
	claimService := services.NewClaimService(db)
	dashboardService := services.NewDashboardService(db)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	claimDocumentService := services.NewClaimDocumentService(db)
	claimDocumentHandler := handlers.NewClaimDocumentHandler(claimDocumentService)
	claimHandler := handlers.NewClaimHandler(claimService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	reportHandler := handlers.NewReportHandler(reportService)
	farmerHandler := handlers.NewFarmerHandler(farmerService)
	services.EnsureUploadDirectory()

	jwtSecret, err := sharedConfig.GetJWTSecret()
	if err != nil {
		slog.Error("jwt secret required", "error", err)
		os.Exit(1)
	}

	dh := HandlerDeps{
		PolicyHandler:        policyHandler,
		FarmerHandler:        farmerHandler,
		ClaimHandler:         claimHandler,
		ClaimDocumentHandler: claimDocumentHandler,
		NotificationHandler:  notificationHandler,
		DashboardHandler:     dashboardHandler,
		ReportHandler:        reportHandler,
	}

	port := sharedConfig.GetEnv("CUSTOMER_SERVICE_PORT", "8004")
	slog.Info("starting service", "port", port)

	router := SetupRouter(jwtSecret, dh)

	go func() {
		if err := router.Run(":" + port); err != nil {
			slog.Error("server error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
}

type HandlerDeps struct {
	PolicyHandler        *handlers.PolicyHandler
	FarmerHandler        *handlers.FarmerHandler
	ClaimHandler         *handlers.ClaimHandler
	ClaimDocumentHandler *handlers.ClaimDocumentHandler
	NotificationHandler  *handlers.NotificationHandler
	DashboardHandler     *handlers.DashboardHandler
	ReportHandler        *handlers.ReportHandler
}

func SetupRouter(jwtSecret string, h HandlerDeps) *gin.Engine {
	router := gin.Default()
	router.Static("/reports", "./reports")

	router.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return middleware.IsOriginAllowed(origin)
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
		AllowCredentials: true,
	}))

	router.Use(middleware.CorrelationMiddleware())
	router.Use(middleware.MetricsMiddleware())

	router.GET("/health", h.DashboardHandler.Health)
	router.GET("/ready", middleware.ReadyHandler(config.GetDB(), "customer-service"))
	router.GET("/metrics", middleware.GetMetricsHandler())

	customer := router.Group("/api/customer")
	customer.Use(middleware.JWTMiddleware(jwtSecret))
	{
		customer.GET("/farmers/:id", h.FarmerHandler.GetProfile)
		customer.GET("/reports", h.ReportHandler.GetReports)
		customer.POST("/claims/:id/documents", h.ClaimDocumentHandler.UploadDocument)
		customer.GET("/notifications/unread-count", h.NotificationHandler.GetUnreadCount)
		customer.GET("/claims/:id/documents", h.ClaimDocumentHandler.GetDocuments)
		customer.GET("/dashboard", h.DashboardHandler.GetDashboard)
		customer.GET("/notifications", h.NotificationHandler.GetNotifications)
		customer.GET("/claims", h.ClaimHandler.GetClaims)
		customer.GET("/claims/:id", h.ClaimHandler.GetClaim)
		customer.POST("/claims", h.ClaimHandler.CreateClaim)
		customer.GET("/farmers/:id/plots", h.FarmerHandler.GetLandPlots)
		customer.POST("/farmers/profile-update", h.FarmerHandler.UpdateProfileRequest)
		customer.GET("/policies", h.PolicyHandler.GetPolicies)
		customer.GET("/policies/:id", h.PolicyHandler.GetPolicy)
		customer.POST("/policies/:id/change-request", h.PolicyHandler.CreateChangeRequest)
		customer.POST("/policies/:id/cancel-request", h.PolicyHandler.CreateCancellationRequest)
		customer.PUT("/claims/:id/withdraw", h.ClaimHandler.WithdrawClaim)
		customer.PUT("/notifications/:id/read", h.NotificationHandler.MarkAsRead)
	}

	underwriter := router.Group("/api/underwriter")
	underwriter.Use(middleware.JWTMiddleware(jwtSecret))
	{
		underwriter.GET("/policies", h.PolicyHandler.GetAllPolicies)
		underwriter.POST("/policies", h.PolicyHandler.CreatePolicy)
		underwriter.PUT("/policies/:id", h.PolicyHandler.UpdatePolicy)
		underwriter.GET("/policies/:id", h.PolicyHandler.GetPolicy)
		underwriter.GET("/claims", h.ClaimHandler.GetAllClaims)
		underwriter.PUT("/claims/:id/status", h.ClaimHandler.UpdateClaimStatus)
		underwriter.GET("/farmers", h.PolicyHandler.GetAllFarmers)
		underwriter.GET("/farmers/:id/plots", h.PolicyHandler.GetPlotsByFarmer)
		underwriter.GET("/dashboard", h.DashboardHandler.GetDashboard)
	}

	return router
}
