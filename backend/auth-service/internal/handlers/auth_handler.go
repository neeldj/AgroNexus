package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/agrisompo/auth-service/internal/models"
	"github.com/agrisompo/auth-service/internal/services"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Login handles the login request
// Requirement 1.1: User enters email and password
// Requirement 1.3: Generate OTP and send to email (logged to console for POC)
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	// Parse and validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	log.Printf("📧 Login attempt - Email: %s", req.Email)

	// Authenticate user
	user, err := h.authService.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		log.Printf("❌ Authentication failed: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	log.Printf("✓ Authentication successful for: %s", req.Email)

	// Generate OTP
	_, err = h.authService.GenerateOTP(user.ID, user.Email)
	if err != nil {
		log.Printf("OTP ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate OTP",
		})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Message: "OTP sent to your email (check console logs for POC)",
		OTPSent: true,
	})
}

// VerifyOTP handles OTP verification and token issuance
// Requirement 2.2: Accept OTP verification input
// Requirement 2.7: Generate JWT and refresh token
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req models.OTPVerifyRequest

	// Parse and validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	// Get user by email
	user, err := h.authService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email",
		})
		return
	}

	// Verify OTP
	valid, err := h.authService.VerifyOTP(user.ID, req.OTP)
	if !valid || err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or expired OTP",
		})
		return
	}

	// Generate token pair
	tokenPair, err := h.authService.GenerateTokenPair(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate tokens",
		})
		return
	}

	c.JSON(http.StatusOK, tokenPair)
}

// RefreshToken handles access token refresh
// Requirement 3.1: Refresh access token using valid refresh token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest

	// Parse and validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	// Refresh the token
	tokenPair, err := h.authService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, tokenPair)
}

// ValidateToken validates a JWT token
// Requirement 14.6: Provide token validation endpoint for other services
// Requirement 14.7: Return user info from token
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	// Extract token from Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "missing authorization header",
		})
		return
	}

	if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid authorization header format",
		})
		return
	}
	token := authHeader[7:] // Remove "Bearer "

	// Validate token
	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or expired token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": claims.UserID,
		"email":   claims.Email,
		"role":    claims.Role,
		"valid":   true,
	})
}

// Logout invalidates all user tokens
// Requirement 3.7: Logout revokes tokens
func (h *AuthHandler) Logout(c *gin.Context) {
	userID := c.GetString("user_id")

	err := h.authService.InvalidateSession(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to logout",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "logged out successfully",
	})
}

// Health checks the health of the auth service
// Requirement 24.1: Provide /health endpoint
func (h *AuthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
		"version": "1.0.0",
	})
}
