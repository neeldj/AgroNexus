package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/agrisompo/customer-service/internal/models"
	"github.com/agrisompo/customer-service/internal/services"
)

type FarmerHandler struct {
	service *services.FarmerService
}

func NewFarmerHandler(service *services.FarmerService) *FarmerHandler {
	return &FarmerHandler{
		service: service,
	}
}

// func (h *FarmerHandler) GetProfile(c *gin.Context) {

// 	farmerID := c.Param("id")

// 	profile, err := h.service.GetFarmerProfile(farmerID)

// 	if err != nil {
// 		c.JSON(http.StatusNotFound,
// 			gin.H{"error": "farmer not found"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, profile)
// }
func (h *FarmerHandler) GetProfile(c *gin.Context) {

    userID := c.Param("id")

    farmerID, err := h.service.GetFarmerIDByUserID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "farmer not found",
        })
        return
    }

    profile, err := h.service.GetFarmerProfile(farmerID)
    if err != nil {
        c.JSON(http.StatusNotFound,
            gin.H{"error": "farmer not found"})
        return
    }

    c.JSON(http.StatusOK, profile)
}
func (h *FarmerHandler) GetLandPlots(c *gin.Context) {

	// farmerID := c.Param("id")

	// plots, err := h.service.GetLandPlots(farmerID)
userID := c.Param("id")

farmerID, err := h.service.GetFarmerIDByUserID(userID)
if err != nil {
    c.JSON(http.StatusNotFound, gin.H{
        "error": "farmer not found",
    })
    return
}

plots, err := h.service.GetLandPlots(farmerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, plots)
}

func (h *FarmerHandler) UpdateProfileRequest(c *gin.Context) {

	var req models.ProfileUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest,
			gin.H{"error": err.Error()})
		return
	}

	err := h.service.CreateProfileUpdateRequest(req)

	if err != nil {

		c.JSON(http.StatusInternalServerError,
			gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK,
		gin.H{
			"message": "profile update request submitted",
		})
}
