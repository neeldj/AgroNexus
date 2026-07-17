package handlers

import (
	"net/http"

	"github.com/agronexus/gis-report-service/internal/models"
	"github.com/agronexus/gis-report-service/internal/services"
	"github.com/gin-gonic/gin"
)

// GISHandler handles GIS-related API requests
type GISHandler struct {
	service *services.GISService
}

// NewGISHandler creates a new GIS handler
func NewGISHandler(service *services.GISService) *GISHandler {
	return &GISHandler{service: service}
}

// GetAllFields returns all fields with GIS coordinates
// GET /api/fields
func (h *GISHandler) GetAllFields(c *gin.Context) {
	fields, err := h.service.GetAllFields()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := models.FieldListResponse{
		Fields: fields,
		Total:  len(fields),
	}

	c.JSON(http.StatusOK, response)
}

// GetFieldsByFarmer returns all fields for a specific farmer
// GET /api/fields/farmer/:farmerID
func (h *GISHandler) GetFieldsByFarmer(c *gin.Context) {
	farmerID := c.Param("farmerID")

	fields, err := h.service.GetFieldsByFarmer(farmerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := models.FieldListResponse{
		Fields: fields,
		Total:  len(fields),
	}

	c.JSON(http.StatusOK, response)
}

// GetFieldsByDistrict returns all fields in a district
// GET /api/fields/district/:district
func (h *GISHandler) GetFieldsByDistrict(c *gin.Context) {
	district := c.Param("district")

	fields, err := h.service.GetFieldsByDistrict(district)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := models.FieldListResponse{
		Fields: fields,
		Total:  len(fields),
	}

	c.JSON(http.StatusOK, response)
}

// GetFieldsAsGeoJSON returns all fields in GeoJSON format for mapping
// GET /api/fields/geojson
func (h *GISHandler) GetFieldsAsGeoJSON(c *gin.Context) {
	geoJSON, err := h.service.GetFieldsAsGeoJSON()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, geoJSON)
}

// UpdateFieldCoordinates updates the coordinates for a field
// POST /api/fields/:id/coordinates
func (h *GISHandler) UpdateFieldCoordinates(c *gin.Context) {
	fieldID := c.Param("id")

	var req struct {
		Coordinates [][]float64 `json:"coordinates" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateFieldCoordinates(fieldID, req.Coordinates); err != nil {
		if err.Error() == "field not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Field not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Field coordinates updated successfully"})
}

// Health returns the health status
func (h *GISHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}
