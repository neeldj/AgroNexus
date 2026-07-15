-- Migration: Create otps table
-- Description: Stores one-time password codes for two-factor authentication

CREATE TABLE IF NOT EXISTS otps (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    code TEXT NOT NULL,
    expires_at DATETIME NOT NULL,
    used BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create index on user_id for efficient OTP lookup by user
CREATE INDEX IF NOT EXISTS idx_otps_user_id ON otps(user_id);

-- Create index on expires_at for efficient cleanup of expired OTPs
CREATE INDEX IF NOT EXISTS idx_otps_expires_at ON otps(expires_at);

-- Create composite index for OTP verification queries
CREATE INDEX IF NOT EXISTS idx_otps_user_code ON otps(user_id, code, used);
