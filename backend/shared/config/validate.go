package config

import (
	"fmt"
	"log/slog"
	"os"
)

type ValidationResult struct {
	Variable string
	Status   string
	Message  string
}

func ValidateRequired(key, serviceName string) *ValidationResult {
	val := os.Getenv(key)
	if val == "" {
		return &ValidationResult{
			Variable: key,
			Status:   "FAIL",
			Message:  fmt.Sprintf("%s: missing required environment variable %s", serviceName, key),
		}
	}
	return &ValidationResult{
		Variable: key,
		Status:   "OK",
		Message:  fmt.Sprintf("%s: %s is set", serviceName, key),
	}
}

func ValidatePort(key, serviceName string) *ValidationResult {
	val := os.Getenv(key)
	if val == "" {
		return &ValidationResult{
			Variable: key,
			Status:   "INFO",
			Message:  fmt.Sprintf("%s: %s not set, will use default port", serviceName, key),
		}
	}
	return &ValidationResult{
		Variable: key,
		Status:   "OK",
		Message:  fmt.Sprintf("%s: %s is set to %s", serviceName, key, val),
	}
}

func FailOnInvalid(results []ValidationResult) {
	for _, r := range results {
		if r.Status == "FAIL" {
			slog.Error("configuration validation failed",
				"variable", r.Variable,
				"message", r.Message,
			)
			fmt.Fprintf(os.Stderr, "FATAL: %s\n", r.Message)
			os.Exit(1)
		}
	}
}
