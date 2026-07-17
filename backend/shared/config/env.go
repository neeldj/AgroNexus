package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// LoadEnvFile loads environment variables from a .env file
// It searches for .env starting from the current directory and goes up to the project root
func LoadEnvFile() error {
	// Try to find .env file starting from current directory
	workDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	// Search up the directory tree for .env file
	currentDir := workDir
	for {
		envPath := filepath.Join(currentDir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			// .env file found, load it
			return loadEnvFile(envPath)
		}

		// Move up one directory
		parent := filepath.Dir(currentDir)
		if parent == currentDir {
			// Reached filesystem root without finding .env
			// This is not an error - .env is optional
			return nil
		}
		currentDir = parent
	}
}

// loadEnvFile reads and parses the .env file
func loadEnvFile(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read .env file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Only set if not already set in environment
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return nil
}

// GetEnv returns an environment variable with a default value
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvOrError returns an environment variable or an error if not set
func GetEnvOrError(key string) (string, error) {
	if value := os.Getenv(key); value != "" {
		return value, nil
	}
	return "", fmt.Errorf("environment variable %s not set", key)
}

// GetDbPath returns the absolute database path
func GetDbPath() string {
	dbPath := GetEnv("DB_PATH", "agri-insurance.db")

	// If path is absolute, return as-is
	if filepath.IsAbs(dbPath) {
		return dbPath
	}

	// If relative, make it relative to the project root
	// The project root is where .env file is located
	if projectRoot, err := findProjectRoot(); err == nil {
		dbPath = filepath.Join(projectRoot, dbPath)
	}

	// Convert to absolute path
	if absPath, err := filepath.Abs(dbPath); err == nil {
		return absPath
	}

	return dbPath
}

// DevJWTSecret is the fallback secret used in development mode only.
// Production deployments must set JWT_SECRET explicitly.
const DevJWTSecret = "agronexus-platform-secret-key-minimum-256-bits-length-required"

// GetJWTSecret returns the JWT secret from the environment.
//
// In production mode (GIN_MODE=release), startup fails if JWT_SECRET is missing.
// In development mode, a warning is logged and a hardcoded fallback is used
// so that existing developer workflows remain simple.
func GetJWTSecret() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret != "" {
		return secret, nil
	}

	mode := os.Getenv("GIN_MODE")
	if mode == "release" {
		return "", fmt.Errorf("JWT_SECRET environment variable is required in production mode")
	}

	log.Println("WARNING: JWT_SECRET not set. Using development fallback. Do not use in production.")
	return DevJWTSecret, nil
}

// findProjectRoot finds the project root by looking for .env file
func findProjectRoot() (string, error) {
	workDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	currentDir := workDir
	for {
		envPath := filepath.Join(currentDir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			return currentDir, nil
		}

		parent := filepath.Dir(currentDir)
		if parent == currentDir {
			// Reached filesystem root
			return workDir, nil
		}
		currentDir = parent
	}
}
