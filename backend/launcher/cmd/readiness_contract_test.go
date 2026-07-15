package main

import (
	"strings"
	"testing"

	"github.com/agrisompo/launcher/internal/process"
	"github.com/agrisompo/launcher/internal/readiness"
)

func TestBackendHealthReadinessContract(t *testing.T) {
	servicePorts := []struct {
		label     string
		port      int
		hasHealth bool
	}{
		{"auth-service", 8001, true},
		{"customer-service", 8004, true},
		{"analytics-service", 8082, true},
		{"gis-report-service", 8083, true},
		{"frontend", 3000, false},
	}

	backendCount := 0
	for _, svc := range servicePorts {
		if svc.label != "frontend" {
			backendCount++
			if !svc.hasHealth {
				t.Errorf("backend service %s must use HTTP /health readiness", svc.label)
			}
		}
	}

	if backendCount != 4 {
		t.Errorf("expected 4 backend services, got %d", backendCount)
	}

	frontend := servicePorts[len(servicePorts)-1]
	if frontend.label != "frontend" {
		t.Errorf("expected frontend as last service, got %s", frontend.label)
	}
	if frontend.hasHealth {
		t.Error("frontend should NOT use /health readiness")
	}
}

func findChild(label string) *process.ChildDefinition {
	for i := range process.BackendChildren {
		if process.BackendChildren[i].Label == label {
			return &process.BackendChildren[i]
		}
	}
	return nil
}

func TestFRC001_ProductionFrontendCommandIsNpm(t *testing.T) {
	f := findChild("frontend")
	if f == nil {
		t.Fatal("frontend child not found in BackendChildren")
	}
	if f.Cmd != "npm" {
		t.Errorf("FRC001 FAIL: frontend command = %q, want %q", f.Cmd, "npm")
	}
}

func TestFRC002_ProductionFrontendArgs(t *testing.T) {
	f := findChild("frontend")
	if f == nil {
		t.Fatal("frontend child not found in BackendChildren")
	}
	want := []string{"run", "dev", "--", "--host", "127.0.0.1"}
	if len(f.Args) != len(want) {
		t.Fatalf("FRC002 FAIL: frontend args length = %d, want %d\n  got:  %v\n  want: %v",
			len(f.Args), len(want), f.Args, want)
	}
	for i := range want {
		if f.Args[i] != want[i] {
			t.Errorf("FRC002 FAIL: frontend args[%d] = %q, want %q", i, f.Args[i], want[i])
		}
	}
}

func TestFRC003_ProductionFrontendWorkDir(t *testing.T) {
	f := findChild("frontend")
	if f == nil {
		t.Fatal("frontend child not found in BackendChildren")
	}
	if f.WorkDir != "frontend/" {
		t.Errorf("FRC003 FAIL: frontend WorkDir = %q, want %q", f.WorkDir, "frontend/")
	}
}

func TestFRC004_ProductionBackendDefinitionsUnchanged(t *testing.T) {
	expected := []process.ChildDefinition{
		{Label: "auth-service", Port: 8001, Cmd: "go", Args: []string{"run", "./cmd/"}, WorkDir: "backend/auth-service/"},
		{Label: "customer-service", Port: 8004, Cmd: "go", Args: []string{"run", "./cmd/"}, WorkDir: "backend/customer-service/"},
		{Label: "analytics-service", Port: 8082, Cmd: "go", Args: []string{"run", "./cmd/"}, WorkDir: "backend/analytics-service/"},
		{Label: "gis-report-service", Port: 8083, Cmd: "go", Args: []string{"run", "./cmd/"}, WorkDir: "backend/gis-report-service/"},
	}

	for _, want := range expected {
		got := findChild(want.Label)
		if got == nil {
			t.Errorf("FRC004 FAIL: backend child %q not found", want.Label)
			continue
		}
		if got.Port != want.Port {
			t.Errorf("FRC004 FAIL: %s port = %d, want %d", want.Label, got.Port, want.Port)
		}
		if got.Cmd != want.Cmd {
			t.Errorf("FRC004 FAIL: %s cmd = %q, want %q", want.Label, got.Cmd, want.Cmd)
		}
		if len(got.Args) != len(want.Args) {
			t.Errorf("FRC004 FAIL: %s args length = %d, want %d", want.Label, len(got.Args), len(want.Args))
		} else {
			for i := range want.Args {
				if got.Args[i] != want.Args[i] {
					t.Errorf("FRC004 FAIL: %s args[%d] = %q, want %q", want.Label, i, got.Args[i], want.Args[i])
				}
			}
		}
		if got.WorkDir != want.WorkDir {
			t.Errorf("FRC004 FAIL: %s WorkDir = %q, want %q", want.Label, got.WorkDir, want.WorkDir)
		}
	}

	if got := countBackends(); got != 4 {
		t.Errorf("FRC004 FAIL: expected exactly 4 backend children, got %d", got)
	}
}

func countBackends() int {
	count := 0
	for _, c := range process.BackendChildren {
		if c.Label != "frontend" {
			count++
		}
	}
	return count
}

func TestFRC005_FrontendReadinessProbeTargets127001(t *testing.T) {
	if !strings.Contains(readiness.GenericEndpointFormat, "127.0.0.1") {
		t.Errorf("FRC005 FAIL: GenericEndpointFormat %q does not contain 127.0.0.1", readiness.GenericEndpointFormat)
	}
}

func TestFRC006_FrontendReadinessPathIsRoot(t *testing.T) {
	if !strings.HasSuffix(readiness.GenericEndpointFormat, "/") {
		t.Errorf("FRC006 FAIL: GenericEndpointFormat %q does not end with /", readiness.GenericEndpointFormat)
	}
}

func TestFRC007_BackendReadinessIsHealth(t *testing.T) {
	if !strings.HasSuffix(readiness.HealthEndpointFormat, "/health") {
		t.Errorf("FRC007 FAIL: HealthEndpointFormat %q does not end with /health", readiness.HealthEndpointFormat)
	}
	if !strings.Contains(readiness.HealthEndpointFormat, "127.0.0.1") {
		t.Errorf("FRC007 FAIL: HealthEndpointFormat %q does not contain 127.0.0.1", readiness.HealthEndpointFormat)
	}
}

func TestFRC008_FrontendDoesNotUseHealthReadiness(t *testing.T) {
	for _, c := range process.BackendChildren {
		if c.Label == "frontend" {
			if strings.Contains(readiness.GenericEndpointFormat, "health") {
				t.Error("FRC008 FAIL: frontend readiness endpoint should not contain /health")
			}
			return
		}
	}
	t.Fatal("frontend child not found")
}

func TestFRC009_NoLocalhostIPv6Fallback(t *testing.T) {
	f := findChild("frontend")
	if f == nil {
		t.Fatal("frontend child not found")
	}
	joined := strings.Join(f.Args, " ")
	if !strings.Contains(joined, "--host 127.0.0.1") {
		t.Errorf("FRC009 FAIL: frontend args %v do not contain --host 127.0.0.1", f.Args)
	}
	if strings.Contains(joined, "localhost") {
		t.Error("FRC009 FAIL: frontend args contain localhost fallback")
	}
	if strings.Contains(joined, "::1") || strings.Contains(joined, "[::1]") {
		t.Error("FRC009 FAIL: frontend args contain IPv6 address")
	}
	if !strings.Contains(readiness.GenericEndpointFormat, "127.0.0.1") {
		t.Error("FRC009 FAIL: readiness probe does not use 127.0.0.1")
	}
	if strings.Contains(readiness.GenericEndpointFormat, "localhost") {
		t.Error("FRC009 FAIL: readiness probe uses localhost instead of 127.0.0.1")
	}
}

func TestFRC010_LaunchAndReadinessUseSameExplicitHost(t *testing.T) {
	f := findChild("frontend")
	if f == nil {
		t.Fatal("frontend child not found")
	}

	hostFound := false
	for _, arg := range f.Args {
		if arg == "127.0.0.1" {
			hostFound = true
			break
		}
	}
	if !hostFound {
		t.Errorf("FRC010 FAIL: frontend args %v do not contain 127.0.0.1", f.Args)
	}

	if !strings.Contains(readiness.GenericEndpointFormat, "127.0.0.1") {
		t.Errorf("FRC010 FAIL: readiness format %q does not contain 127.0.0.1", readiness.GenericEndpointFormat)
	}
}
