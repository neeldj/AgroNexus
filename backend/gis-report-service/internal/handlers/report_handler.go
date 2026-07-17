package handlers

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/agronexus/gis-report-service/internal/services"
	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	gisService    *services.GISService
	reportService *services.ReportService
}

type FilterReportRequest struct {
	District string `json:"district"`
	Crop     string `json:"crop"`
	Farmer   string `json:"farmer"`
}

func (h *ReportHandler) GenerateFilteredReport(c *gin.Context) {
	var req FilterReportRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	authHeader := c.GetHeader("Authorization")

	fields, err := h.gisService.GetFilteredFields(
		req.District,
		req.Crop,
		req.Farmer,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	outputPath := h.reportService.TempFilename("filtered_report", "pdf")
	defer os.Remove(outputPath)

	err = h.reportService.GenerateFilteredPDF(
		authHeader,
		req.District,
		req.Crop,
		req.Farmer,
		fields,
		outputPath,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.FileAttachment(outputPath, "filtered_report.pdf")
}

func NewReportHandler(
	gisService *services.GISService,
	reportService *services.ReportService,
) *ReportHandler {
	return &ReportHandler{
		gisService:    gisService,
		reportService: reportService,
	}
}

func (h *ReportHandler) GenerateDashboardReport(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")

	slog.Info("generating dashboard report")

	outputPath := h.reportService.TempFilename("dashboard_report", "pdf")
	defer os.Remove(outputPath)

	err := h.reportService.GenerateDashboardPDF(authHeader, outputPath)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "dashboard report generated",
	})
}
