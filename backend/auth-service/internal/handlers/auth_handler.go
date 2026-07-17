package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/agronexus/auth-service/internal/models"
	"github.com/agronexus/auth-service/internal/services"
	"github.com/agronexus/shared/logging"
)

type AuthHandler struct {
	authService *services.AuthService
	demoMode    bool
}

func NewAuthHandler(authService *services.AuthService, demoMode bool) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		demoMode:    demoMode,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	logging.FromGin(c).Info("login attempt", "email", req.Email)

	user, err := h.authService.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		logging.FromGin(c).Warn("authentication failed", "email", req.Email, "error", err)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	logging.FromGin(c).Info("authentication successful", "user_id", user.ID)

	otpCode, err := h.authService.GenerateOTP(user.ID, user.Email)
	if err != nil {
		logging.FromGin(c).Error("otp generation failed", "user_id", user.ID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate OTP",
		})
		return
	}

	resp := models.LoginResponse{
		Message: "OTP sent to your email (check console logs for POC)",
		OTPSent: true,
	}
	if h.demoMode {
		resp.DemoOTP = &otpCode
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req models.OTPVerifyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	user, err := h.authService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email",
		})
		return
	}

	valid, err := h.authService.VerifyOTP(user.ID, req.OTP)
	if !valid || err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or expired OTP",
		})
		return
	}

	tokenPair, err := h.authService.GenerateTokenPair(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate tokens",
		})
		return
	}

	c.JSON(http.StatusOK, tokenPair)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format",
		})
		return
	}

	tokenPair, err := h.authService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, tokenPair)
}

func (h *AuthHandler) ValidateToken(c *gin.Context) {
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
	token := authHeader[7:]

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

func (h *AuthHandler) Logout(c *gin.Context) {
	userID := c.GetString("user_id")

	err := h.authService.InvalidateSession(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to logout",
		})
		return
	}

	logging.FromGin(c).Info("user logged out", "user_id", userID)

	c.JSON(http.StatusOK, gin.H{
		"message": "logged out successfully",
	})
}

func (h *AuthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
		"version": "1.0.0",
	})
}
