package handlers

import (
	"net/http"

	"github.com/agronexus/analytics-service/internal/models"
	"github.com/agronexus/analytics-service/internal/services"
	"github.com/gin-gonic/gin"
)

// AnalyticsHandler handles analytics API requests
type AnalyticsHandler struct {
	service *services.AnalyticsService
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(service *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: service}
}

// GetDashboard returns the dashboard overview with recent policies and filter options
func (h *AnalyticsHandler) GetDashboard(c *gin.Context) {
	// Get overview
	overview, err := h.service.GetPolicyOverview()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get recent policies
	recentPolicies, err := h.service.GetRecentPolicies(5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get filter options
	filterOptions, err := h.service.GetFilterOptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	dashboard := models.DashboardResponse{
		Overview:       *overview,
		RecentPolicies: recentPolicies,
		FilterOptions:  *filterOptions,
	}

	c.JSON(http.StatusOK, dashboard)
}

// GetPolicies returns filtered and paginated policies
func (h *AnalyticsHandler) GetPolicies(c *gin.Context) {
	var filter models.PolicyFilter

	// Bind query parameters
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get filtered policies
	response, err := h.service.GetFilteredPolicies(&filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetPolicyByID returns a specific policy by ID
func (h *AnalyticsHandler) GetPolicyByID(c *gin.Context) {
	policyID := c.Param("id")

	policy, err := h.service.GetPolicyByID(policyID)
	if err != nil {
		if err.Error() == "policy not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Policy not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, policy)
}

// GetOverview returns aggregated policy statistics
func (h *AnalyticsHandler) GetOverview(c *gin.Context) {
	overview, err := h.service.GetPolicyOverview()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, overview)
}

// GetFilterOptions returns all available filter options
func (h *AnalyticsHandler) GetFilterOptions(c *gin.Context) {
	options, err := h.service.GetFilterOptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, options)
}

// Health returns the health status
func (h *AnalyticsHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}
