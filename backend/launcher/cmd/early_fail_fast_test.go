package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Tests validating EFC001-EFC010 production lifecycle behaviors.
// We use the real launcher binary against an isolated workspace to avoid
// disconnected test-only service matrices.

func TestEFC_LifecycleBoundaries(t *testing.T) {
	workDir := filepath.Join("E:\\Tech Mahindra\\AgroNexus\\.bootstrap-seed-reconciliation-001", "efc")
	dbPath := filepath.Join(workDir, "agri-insurance.db")
	assertPathSafe(t, dbPath)

	_, dbPath = setupIsolatedWorkspace(t, workDir)
	assertPathSafe(t, dbPath)

	os.MkdirAll(filepath.Join(workDir, "frontend"), 0755)
	os.WriteFile(filepath.Join(workDir, "frontend", "package.json"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(workDir, "frontend", "package-lock.json"), []byte("{}"), 0644)

	os.MkdirAll(filepath.Join(workDir, "backend", "auth-service"), 0755)
	os.MkdirAll(filepath.Join(workDir, "backend", "customer-service"), 0755)
	os.MkdirAll(filepath.Join(workDir, "backend", "analytics-service"), 0755)
	os.MkdirAll(filepath.Join(workDir, "backend", "gis-report-service"), 0755)

	launcherPath := filepath.Join(workDir, "..", "launcher-efc.exe")
	buildLauncher(t, launcherPath)

	t.Run("EFC003_EarlyChildExitFailFast", func(t *testing.T) {
		cmd := exec.Command(launcherPath)
		cmd.Dir = workDir
		cmd.Env = append(cmd.Environ(), "AGRONEXUS_READINESS_TIMEOUT_SECONDS=1")

		start := time.Now()
		out, err := cmd.CombinedOutput()
		duration := time.Since(start)

		output := string(out)

		if err == nil {
			t.Error("EFC003 FAIL: Expected launcher to exit non-zero")
		}
		if !strings.Contains(output, "FAIL FAST") {
			t.Errorf("EFC003 FAIL: Expected FAIL FAST message, got: %s", output)
		}
		if duration > 10*time.Second {
			t.Errorf("EFC003 FAIL: Took too long, did not fail fast: %v", duration)
		}
	})
}
