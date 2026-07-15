package config

import (
	"log"

	sharedConfig "github.com/agrisompo/shared/config"
)

// Config holds the application configuration
type Config struct {
	DBPath    string
	JWTSecret string
	Port      string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	// Load .env file
	if err := sharedConfig.LoadEnvFile(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	return &Config{
		DBPath:    sharedConfig.GetDbPath(),
		JWTSecret: sharedConfig.GetEnv("JWT_SECRET", "agrisompo-platform-secret-key-minimum-256-bits-length-required"),
		Port:      sharedConfig.GetEnv("AUTH_SERVICE_PORT", "8001"),
	}
}
