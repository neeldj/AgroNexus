package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/agronexus/auth-service/internal/models"
)

type AuthService struct {
	db        *sql.DB
	jwtSecret string
}

func NewAuthService(db *sql.DB, jwtSecret string) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

func (as *AuthService) AuthenticateUser(email, password string) (*models.User, error) {
	var user models.User

	slog.Info("authenticating user", "email", email)

	err := as.db.QueryRow(
		"SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		slog.Warn("user not found", "email", email)
		return nil, errors.New("invalid email or password")
	}
	if err != nil {
		slog.Error("database error during authentication", "error", err)
		return nil, fmt.Errorf("database error: %w", err)
	}

	if !user.CheckPassword(password) {
		slog.Warn("password verification failed", "email", email)
		return nil, errors.New("invalid email or password")
	}

	slog.Info("password verified", "email", email, "user_id", user.ID)
	return &user, nil
}

func (as *AuthService) GenerateOTP(userID, email string) (string, error) {
	code, err := models.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	otpID := uuid.New().String()
	expiresAt := time.Now().Add(5 * time.Minute)

	_, err = as.db.Exec(
		"INSERT INTO otps (id, user_id, code, expires_at, used, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		otpID, userID, code, expiresAt, false, time.Now(),
	)
	if err != nil {
		return "", fmt.Errorf("failed to store OTP: %w", err)
	}

	slog.Info("otp generated", "user_id", userID)

	return code, nil
}

func (as *AuthService) VerifyOTP(userID, otpCode string) (bool, error) {
	var otp models.OTP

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

	if otp.IsExpired() {
		return false, errors.New("OTP has expired")
	}

	if otp.IsUsed() {
		return false, errors.New("OTP has already been used")
	}

	if otp.Code != otpCode {
		return false, errors.New("invalid OTP code")
	}

	_, err = as.db.Exec("UPDATE otps SET used = true WHERE id = ?", otp.ID)
	if err != nil {
		return false, fmt.Errorf("failed to mark OTP as used: %w", err)
	}

	return true, nil
}

func (as *AuthService) GenerateTokenPair(user *models.User) (*models.TokenPair, error) {
	refreshTokenStr, err := models.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	refreshTokenID := uuid.New().String()
	refreshTokenExpiry := time.Now().Add(7 * 24 * time.Hour)

	_, err = as.db.Exec(
		"INSERT INTO refresh_tokens (id, user_id, token, expires_at, revoked, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		refreshTokenID, user.ID, refreshTokenStr, refreshTokenExpiry, false, time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	accessToken, err := as.createAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		TokenType:    "Bearer",
		ExpiresIn:    15 * 60,
	}, nil
}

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

func (as *AuthService) RefreshAccessToken(refreshTokenStr string) (*models.TokenPair, error) {
	var rt models.RefreshToken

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

	if !rt.IsValid() {
		return nil, errors.New("refresh token is revoked or expired")
	}

	var user models.User
	err = as.db.QueryRow(
		"SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE id = ?",
		rt.UserID,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	accessToken, err := as.createAccessToken(&user)
	if err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		TokenType:    "Bearer",
		ExpiresIn:    15 * 60,
	}, nil
}

func (as *AuthService) ValidateToken(tokenString string) (*models.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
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
