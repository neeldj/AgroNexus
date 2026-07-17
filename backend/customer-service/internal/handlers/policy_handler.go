package handlers

import (
	"net/http"

	"github.com/agronexus/customer-service/internal/models"
	"github.com/agronexus/customer-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PolicyHandler struct {
	service *services.PolicyService
}

func NewPolicyHandler(service *services.PolicyService) *PolicyHandler {
	return &PolicyHandler{
		service: service,
	}
}

// func (h *PolicyHandler) GetPolicies(c *gin.Context) {

// 	farmerID := c.Query("farmerId")

// 	//policies, err := h.service.GetPoliciesByFarmer(farmerID)
// // userID := c.Query("farmerId") // temporary

// // farmerID, err := h.service.GetFarmerIDByUserID(userID)
// // if err != nil {
// // 	c.JSON(http.StatusNotFound, gin.H{
// // 		"error": "farmer not found",
// // 	})
// // 	return
// // }

//  policies, err := h.service.GetPoliciesByFarmer(farmerID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, policies)
// }
func (h *PolicyHandler) GetPolicies(c *gin.Context) {

	// Currently frontend sends logged-in user ID.
	// Later this will come from JWT.
	userID := c.Query("farmerId")

	farmerID, err := h.service.GetFarmerIDByUserID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "farmer not found",
		})
		return
	}

	policies, err := h.service.GetPoliciesByFarmer(farmerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, policies)
}
func (h *PolicyHandler) GetPolicy(c *gin.Context) {

	id := c.Param("id")

	policy, err := h.service.GetPolicyByID(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "policy not found",
		})

		return
	}

	c.JSON(http.StatusOK, policy)
}

func (h *PolicyHandler) CreateChangeRequest(c *gin.Context) {

	policyID := c.Param("id")

	var req models.PolicyChangeRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	req.ID = uuid.New().String()
	req.PolicyID = policyID

	err := h.service.CreateChangeRequest(req)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "change request created",
	})
}

func (h *PolicyHandler) CreateCancellationRequest(c *gin.Context) {

	policyID := c.Param("id")

	var req models.CancellationRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	req.ID = uuid.New().String()
	req.PolicyID = policyID

	err := h.service.CreateCancellationRequest(req)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "cancellation request submitted",
	})
}

// ====== Underwriter Endpoints ======

// GET /api/underwriter/policies — list all policies
func (h *PolicyHandler) GetAllPolicies(c *gin.Context) {
	policies, err := h.service.GetAllPolicies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, policies)
}

// POST /api/underwriter/policies — create a new policy
func (h *PolicyHandler) CreatePolicy(c *gin.Context) {
	var req models.CreatePolicyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	id, err := h.service.CreatePolicy(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "policy created successfully",
		"policy_id": id,
	})
}

// PUT /api/underwriter/policies/:id — update an existing policy
func (h *PolicyHandler) UpdatePolicy(c *gin.Context) {
	id := c.Param("id")

	var req models.UpdatePolicyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.service.UpdatePolicy(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "policy updated successfully",
	})
}

// GET /api/underwriter/farmers — list all farmers for dropdown
func (h *PolicyHandler) GetAllFarmers(c *gin.Context) {
	farmers, err := h.service.GetAllFarmers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, farmers)
}

// GET /api/underwriter/farmers/:id/plots — list farmer plots for dropdown
func (h *PolicyHandler) GetPlotsByFarmer(c *gin.Context) {
	farmerID := c.Param("id")
	plots, err := h.service.GetPlotsByFarmer(farmerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, plots)
}
