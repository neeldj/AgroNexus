package models

import (
	"crypto/rand"
	"fmt"
	"time"
)

// OTP represents a one-time password for two-factor authentication
type OTP struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Code      string    `json:"-" db:"code"` // Never expose OTP in JSON responses
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Used      bool      `json:"used" db:"used"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// OTPVerifyRequest represents the OTP verification input
type OTPVerifyRequest struct {
	Email string `json:"email" binding:"required,email"`
	OTP   string `json:"otp" binding:"required,len=6"`
}

// OTPVerifyResponse represents the response after successful OTP verification
type OTPVerifyResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// GenerateOTP creates a new 6-digit numeric OTP code
// Requirement 1.2: Generate 6-digit OTP code
func GenerateOTP() (string, error) {
	// Generate random 6-digit code (100000-999999)
	randomInt := make([]byte, 3)
	_, err := rand.Read(randomInt)
	if err != nil {
		return "", err
	}

	// Convert to 6-digit number
	num := (int64(randomInt[0])<<16 | int64(randomInt[1])<<8 | int64(randomInt[2])) % 900000
	code := fmt.Sprintf("%06d", 100000+num)
	return code, nil
}

// IsExpired checks if the OTP has expired
// Requirement 2.4: OTP expires after 5 minutes
func (o *OTP) IsExpired() bool {
	return time.Now().After(o.ExpiresAt)
}

// IsUsed checks if the OTP has already been used
// Requirement 2.5: OTP can only be used once
func (o *OTP) IsUsed() bool {
	return o.Used
}
