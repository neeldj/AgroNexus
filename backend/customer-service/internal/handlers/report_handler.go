package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/agronexus/customer-service/internal/services"
)
//import "GetFarmerIDByUserID" from "/home/varsha/Documents/intern/AGRONEXUS/AgroNexus/backend/customer-service/internal/handlers/policy_handler.go";
type ReportHandler struct {
	service *services.ReportService
}

func NewReportHandler(service *services.ReportService) *ReportHandler {
	return &ReportHandler{
		service: service,
	}
}

// func (h *ReportHandler) GetReports(c *gin.Context) {

// 	farmerID := c.Query("farmerId")
// // userID := c.Query("farmerId") // temporary

// // farmerID, err := h.service.GetFarmerIDByUserID(userID)
// // if err != nil {
// // 	c.JSON(http.StatusNotFound, gin.H{
// // 		"error": "farmer not found",
// // 	})
// // 	return
// // }
// 	reports, err := h.service.GetReportsByFarmer(farmerID)

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError,
// 			gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, reports)
// }
func (h *ReportHandler) GetReports(c *gin.Context) {

	userID := c.Query("farmerId") // temporary until JWT

	farmerID, err := h.service.GetFarmerIDByUserID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "farmer not found",
		})
		return
	}

	reports, err := h.service.GetReportsByFarmer(farmerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, reports)
}
