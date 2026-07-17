package config

import (
	"log/slog"

	sharedConfig "github.com/agronexus/shared/config"
)

type Config struct {
	DBPath    string
	JWTSecret string
	Port      string
	DemoMode  bool
}

func LoadConfig() *Config {
	if err := sharedConfig.LoadEnvFile(); err != nil {
		slog.Warn("could not load .env file", "error", err)
	}

	jwtSecret, err := sharedConfig.GetJWTSecret()
	if err != nil {
		slog.Error("jwt secret required", "error", err)
		panic(err)
	}

	results := []sharedConfig.ValidationResult{}
	results = append(results, *sharedConfig.ValidateRequired("DB_PATH", "auth-service"))
	results = append(results, *sharedConfig.ValidatePort("AUTH_SERVICE_PORT", "auth-service"))
	sharedConfig.FailOnInvalid(results)

	return &Config{
		DBPath:    sharedConfig.GetDbPath(),
		JWTSecret: jwtSecret,
		Port:      sharedConfig.GetEnv("AUTH_SERVICE_PORT", "8001"),
		DemoMode:  sharedConfig.GetEnv("DEMO_MODE", "false") == "true",
	}
}
