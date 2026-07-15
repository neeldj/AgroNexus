package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/agrisompo/auth-service/internal/models"
)

// AuthService handles authentication, OTP, and token operations
type AuthService struct {
	db        *sql.DB
	jwtSecret string
}

// NewAuthService creates a new authentication service
func NewAuthService(db *sql.DB, jwtSecret string) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

// AuthenticateUser verifies user credentials
// Requirement 1.1: Verify email and password against database
func (as *AuthService) AuthenticateUser(email, password string) (*models.User, error) {
	var user models.User

	log.Printf("🔍 Authenticating user: %s", email)

	// Query user by email
	err := as.db.QueryRow(
		"SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		log.Printf("❌ User not found: %s", email)
		// Don't reveal whether email exists
		return nil, errors.New("invalid email or password")
	}
	if err != nil {
		log.Printf("❌ Database error: %v", err)
		return nil, fmt.Errorf("database error: %w", err)
	}

	log.Printf("✓ User found: %s (ID: %s)", email, user.ID)

	// Verify password
	if !user.CheckPassword(password) {
		log.Printf("❌ Password verification failed for: %s", email)
		// Don't reveal whether password is wrong
		return nil, errors.New("invalid email or password")
	}

	log.Printf("✓ Password verified for: %s", email)
	return &user, nil
}

// GenerateOTP creates and stores an OTP for a user
// Requirement 1.2: Generate 6-digit OTP code
// Requirement 1.3: Store OTP with 5-minute expiry
// Requirement 2.1: Accept 6-digit numeric code
func (as *AuthService) GenerateOTP(userID, email string) (string, error) {
	// Generate 6-digit OTP
	code, err := models.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Create OTP record
	otpID := uuid.New().String()
	expiresAt := time.Now().Add(5 * time.Minute)

	_, err = as.db.Exec(
		"INSERT INTO otps (id, user_id, code, expires_at, used, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		otpID, userID, code, expiresAt, false, time.Now(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to store OTP: %w", err)
	}

	// Console log OTP for POC (no email sending)
	log.Printf("🔐 OTP for %s: %s (expires in 5 minutes)", email, code)

	return code, nil
}

// VerifyOTP checks if an OTP is valid and not expired
// Requirement 2.2: Accept OTP verification input
// Requirement 2.3: Validate OTP code, expiry, and single-use
// Requirement 2.4: Reject expired OTP
// Requirement 2.5: Mark OTP as used after successful verification
func (as *AuthService) VerifyOTP(userID, otpCode string) (bool, error) {
	var otp models.OTP

	// Query the most recent OTP for this user
	err := as.db.QueryRow(
		"SELECT id, user_id, code, expires_at, used, created_at FROM otps WHERE user_id = ? ORDER BY created_at DESC LIMIT 1",
		userID,
	).Scan(&otp.ID, &otp.UserID, &otp.Code, &otp.ExpiresAt, &otp.Used, &otp.CreatedAt)

	if err == sql.ErrNoRows {
		return false, errors.New("no OTP found for this user")
	}
	if err != nil {
		return false, fmt.Errorf("database error: %w", err)
	}

	// Check if OTP is expired
	if otp.IsExpired() {
		return false, errors.New("OTP has expired")
	}

	// Check if OTP has already been used
	if otp.IsUsed() {
		return false, errors.New("OTP has already been used")
	}

	// Check if OTP code matches
	if otp.Code != otpCode {
		return false, errors.New("invalid OTP code")
	}

	// Mark OTP as used
	_, err = as.db.Exec("UPDATE otps SET used = true WHERE id = ?", otp.ID)
	if err != nil {
		return false, fmt.Errorf("failed to mark OTP as used: %w", err)
	}

	return true, nil
}

// GenerateTokenPair creates JWT access and refresh tokens
// Requirement 2.7: Generate JWT access and refresh tokens
// Requirement 3.1: Create JWT with 15-minute expiry and refresh token with 7-day expiry
func (as *AuthService) GenerateTokenPair(user *models.User) (*models.TokenPair, error) {
	// Generate refresh token
	refreshTokenStr, err := models.GenerateRefreshToken()
	log.Printf("TOKEN ERROR: %v", err)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Create refresh token record
	refreshTokenID := uuid.New().String()
	refreshTokenExpiry := time.Now().Add(7 * 24 * time.Hour)

	_, err = as.db.Exec(
		"INSERT INTO refresh_tokens (id, user_id, token, expires_at, revoked, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		refreshTokenID, user.ID, refreshTokenStr, refreshTokenExpiry, false, time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Generate access token (JWT with 15-minute expiry)
	accessToken, err := as.createAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		TokenType:    "Bearer",
		ExpiresIn:    15 * 60, // 15 minutes in seconds
	}, nil
}

// createAccessToken creates a JWT access token
func (as *AuthService) createAccessToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(as.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// RefreshAccessToken creates a new access token using a valid refresh token
// Requirement 3.1: Refresh access token using refresh token
func (as *AuthService) RefreshAccessToken(refreshTokenStr string) (*models.TokenPair, error) {
	var rt models.RefreshToken

	// Find the refresh token
	err := as.db.QueryRow(
		"SELECT id, user_id, token, expires_at, revoked, created_at FROM refresh_tokens WHERE token = ?",
		refreshTokenStr,
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt, &rt.Revoked, &rt.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("invalid refresh token")
	}
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Verify token is valid
	if !rt.IsValid() {
		return nil, errors.New("refresh token is revoked or expired")
	}

	// Get user details
	var user models.User
	err = as.db.QueryRow(
		"SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE id = ?",
		rt.UserID,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Create new access token
	accessToken, err := as.createAccessToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr, // Refresh token remains the same
		TokenType:    "Bearer",
		ExpiresIn:    15 * 60,
	}, nil
}

// ValidateToken validates a JWT token and returns the claims
// Requirement 3.2: Validate JWT token
// Requirement 14.2: Extract user_id and role from token claims
func (as *AuthService) ValidateToken(tokenString string) (*models.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify the signing method
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(as.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		return nil, errors.New("invalid user_id claim")
	}

	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return nil, errors.New("invalid email claim")
	}

	role, ok := claims["role"].(string)
	if !ok || role == "" {
		return nil, errors.New("invalid role claim")
	}

	return &models.TokenClaims{
		UserID: userID,
		Email:  email,
		Role:   role,
	}, nil
}

// GetUserByEmail retrieves a user by email address
func (as *AuthService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	err := as.db.QueryRow(
		"SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &user, nil
}

// InvalidateSession revokes all refresh tokens for a user
// Requirement 3.7: Revoke refresh tokens on logout
func (as *AuthService) InvalidateSession(userID string) error {
	_, err := as.db.Exec(
		"UPDATE refresh_tokens SET revoked = true WHERE user_id = ? AND revoked = false",
		userID,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}
	return nil
}
