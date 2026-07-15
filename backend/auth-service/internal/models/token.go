package models

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// RefreshToken represents a long-lived refresh token for token renewal
type RefreshToken struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Token     string    `json:"-" db:"token"` // Never expose token value in JSON
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Revoked   bool      `json:"revoked" db:"revoked"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

// TokenPair represents an access token and refresh token pair
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// RefreshTokenRequest represents the input for refreshing an access token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// GenerateRefreshToken creates a new cryptographically random refresh token
// Requirement 3.1: Generate refresh token with 7-day expiry
func GenerateRefreshToken() (string, error) {
	// Generate 32 random bytes and encode as hex
	tokenBytes := make([]byte, 32)
	_, err := rand.Read(tokenBytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(tokenBytes), nil
}

// IsExpired checks if the refresh token has expired
// Requirement 3.5: Validate token expiry time
func (rt *RefreshToken) IsExpired() bool {
	return time.Now().After(rt.ExpiresAt)
}

// IsRevoked checks if the refresh token has been revoked
// Requirement 3.7: Token can be revoked but not deleted
func (rt *RefreshToken) IsRevoked() bool {
	return rt.Revoked
}

// IsValid checks if the token is both not revoked and not expired
func (rt *RefreshToken) IsValid() bool {
	return !rt.IsRevoked() && !rt.IsExpired()
}
