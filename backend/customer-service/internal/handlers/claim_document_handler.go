package handlers

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"github.com/agrisompo/customer-service/internal/services"
)

type ClaimDocumentHandler struct {
	service *services.ClaimDocumentService
}

func NewClaimDocumentHandler(
	service *services.ClaimDocumentService,
) *ClaimDocumentHandler {

	return &ClaimDocumentHandler{
		service: service,
	}
}

func (h *ClaimDocumentHandler) UploadDocument(
	c *gin.Context,
) {

	claimID := c.Param("id")

	file, err := c.FormFile("file")

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "file required"},
		)
		return
	}

	filePath :=
		filepath.Join(
			"uploads",
			"claims",
			file.Filename,
		)

	err = c.SaveUploadedFile(
		file,
		filePath,
	)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	err = h.service.SaveDocument(
		claimID,
		file.Filename,
		filePath,
	)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(
		http.StatusCreated,
		gin.H{
			"message": "document uploaded",
		},
	)
}

func (h *ClaimDocumentHandler) GetDocuments(
	c *gin.Context,
) {

	claimID := c.Param("id")

	docs, err :=
		h.service.GetDocuments(claimID)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, docs)
}
