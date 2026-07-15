package main

import (
	"log"

	"github.com/agrisompo/customer-service/internal/config"
	"github.com/agrisompo/customer-service/internal/handlers"
	"github.com/agrisompo/customer-service/internal/services"
	sharedConfig "github.com/agrisompo/shared/config"
	"github.com/agrisompo/shared/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := sharedConfig.LoadEnvFile(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	db, err := config.NewDB("../../agri-insurance.db")
	if err != nil {
		log.Fatal(err)
	}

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

	jwtSecret := sharedConfig.GetEnv("JWT_SECRET", "agrisompo-platform-secret-key-minimum-256-bits-length-required")

	dh := HandlerDeps{
		PolicyHandler:        policyHandler,
		FarmerHandler:        farmerHandler,
		ClaimHandler:         claimHandler,
		ClaimDocumentHandler: claimDocumentHandler,
		NotificationHandler:  notificationHandler,
		DashboardHandler:     dashboardHandler,
		ReportHandler:        reportHandler,
	}

	router := SetupRouter(jwtSecret, dh)
	router.Run(":8004")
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
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:3001",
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

	router.GET("/health", h.DashboardHandler.Health)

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
