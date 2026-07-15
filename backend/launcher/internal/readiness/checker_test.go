package readiness

import (
	"testing"
	"time"
)

func TestReadinessTimeoutParsing(t *testing.T) {
	checker := NewChecker(30)
	if checker.Timeout != 30*time.Second {
		t.Errorf("Expected 30s timeout, got %v", checker.Timeout)
	}
	if checker.Poll != 1*time.Second {
		t.Errorf("Expected 1s poll, got %v", checker.Poll)
	}
}

func TestDefaultReadinessTimeout(t *testing.T) {
	checker := NewChecker(0)
	if checker.Timeout != 30*time.Second {
		t.Errorf("Expected 30s default timeout, got %v", checker.Timeout)
	}
}

func TestCustomReadinessTimeout(t *testing.T) {
	checker := NewChecker(60)
	if checker.Timeout != 60*time.Second {
		t.Errorf("Expected 60s timeout, got %v", checker.Timeout)
	}
}

func TestNegativeReadinessDefault(t *testing.T) {
	checker := NewChecker(-5)
	if checker.Timeout != 30*time.Second {
		t.Errorf("Expected 30s default for negative, got %v", checker.Timeout)
	}
}

func TestPortValidationNoHeldPorts(t *testing.T) {
	ports := []int{65535}
	err := ValidatePortRelease(ports)
	if err != nil {
		t.Fatalf("Expected no error for unused port, got: %v", err)
	}
}
