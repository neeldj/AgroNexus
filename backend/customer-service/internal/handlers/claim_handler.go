package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/agronexus/customer-service/internal/models"
	"github.com/agronexus/customer-service/internal/services"
)
import "database/sql"

type ClaimHandler struct {
	service *services.ClaimService
}

func NewClaimHandler(
	service *services.ClaimService,
) *ClaimHandler {

	return &ClaimHandler{
		service: service,
	}
}

// GET /claims?farmerId=farmer-001
// func (h *ClaimHandler) GetClaims(
// 	c *gin.Context,
// ) {

// 	//farmerID := c.Query("farmerId")
// userID := c.Query("farmerId") // temporary until JWT

// farmerID, err := h.service.GetFarmerIDByUserID(userID)
// 	claims, err :=
// 		h.service.GetFarmerIDByUserID(farmerID)

// 	if err != nil {
// 		c.JSON(
// 			http.StatusInternalServerError,
// 			gin.H{"error": err.Error()},
// 		)
// 		return
// 	}

// 	c.JSON(http.StatusOK, claims)
// }
func (h *ClaimHandler) GetClaims(c *gin.Context) {

	userID := c.Query("farmerId") // temporary until JWT

	farmerID, err := h.service.GetFarmerIDByUserID(userID)
	if err != nil {
		c.JSON(
			http.StatusNotFound,
			gin.H{"error": "farmer not found"},
		)
		return
	}

	claims, err := h.service.GetClaimsByFarmer(farmerID)
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, claims)
}
// GET /claims/:id
func (h *ClaimHandler) GetClaim(
	c *gin.Context,
) {

	claimID := c.Param("id")

	claim, err :=
		h.service.GetClaimByID(claimID)

	if err != nil {
		c.JSON(
			http.StatusNotFound,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, claim)
}

// POST /claims
func (h *ClaimHandler) CreateClaim(
	c *gin.Context,
) {

	var req models.CreateClaimRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return
	}

	err := h.service.CreateClaim(req)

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
			"message": "claim created successfully",
		},
	)
}

// func (h *ClaimHandler) WithdrawClaim(
//     c *gin.Context,
// ) {

//     claimID := c.Param("id")

//     err := h.service.WithdrawClaim(claimID)

//     if err != nil {
//         c.JSON(
//             http.StatusInternalServerError,
//             gin.H{"error": err.Error()},
//         )
//         return
//     }

//     c.JSON(
//         http.StatusOK,
//         gin.H{
//             "message": "claim withdrawn successfully",
//         },
//     )
// }

func (h *ClaimHandler) WithdrawClaim(
	c *gin.Context,
) {

	claimID := c.Param("id")

	err := h.service.WithdrawClaim(claimID)

	if err != nil {

		if err == sql.ErrNoRows {

			c.JSON(
				http.StatusNotFound,
				gin.H{
					"error": "claim not found",
				},
			)
			return
		}

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "claim withdrawn successfully",
		},
	)
}

func (h *ClaimHandler) GetClaimDocuments(
	c *gin.Context,
) {

	claimID := c.Param("id")

	docs, err :=
		h.service.GetClaimDocuments(claimID)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)

		return
	}

	c.JSON(http.StatusOK, docs)
}

// ====== Underwriter Endpoints ======

// GET /api/underwriter/claims — list all claims
func (h *ClaimHandler) GetAllClaims(
	c *gin.Context,
) {
	claims, err := h.service.GetAllClaims()
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}
	c.JSON(http.StatusOK, claims)
}

// PUT /api/underwriter/claims/:id/status — update claim status
func (h *ClaimHandler) UpdateClaimStatus(
	c *gin.Context,
) {
	claimID := c.Param("id")

	var req models.UpdateClaimStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return
	}

	err := h.service.UpdateClaimStatus(claimID, req.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(
				http.StatusNotFound,
				gin.H{"error": "claim not found"},
			)
			return
		}
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "claim status updated successfully",
	})
}
