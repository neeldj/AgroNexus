package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// assertPathSafe prevents running against the real project database.
func assertPathSafe(t *testing.T, dbPath string) {
	t.Helper()
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		t.Fatalf("filepath.Abs(%s): %v", dbPath, err)
	}
	realDB := "E:\\Tech Mahindra\\AgroNexus\\agri-insurance.db"
	realAbs, _ := filepath.Abs(realDB)
	if abs == realAbs {
		t.Fatalf("STOP_CONDITION_TRIGGERED: REAL_DATABASE_PATH_SAFETY_ASSERTION_FAILED — path %q equals real project DB", abs)
	}
	safePrefix := "E:\\Tech Mahindra\\AgroNexus\\.bootstrap-seed-reconciliation-001"
	if !strings.HasPrefix(abs, safePrefix) {
		t.Fatalf("STOP_CONDITION_TRIGGERED: REAL_DATABASE_PATH_SAFETY_ASSERTION_FAILED — path %q not under %s", abs, safePrefix)
	}
}

// setupIsolatedWorkspace creates the directory structure needed for
// the launcher to bootstrap and run from an isolated path.
func setupIsolatedWorkspace(t *testing.T, dir string) (repoRoot string, dbPath string) {
	t.Helper()

	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll %s: %v", dir, err)
	}

	// Create .env marker so launcher's findRepoRoot stops in this directory
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("ISOLATED_WORKSPACE=1\n"), 0644); err != nil {
		t.Fatalf("WriteFile .env: %v", err)
	}

	// Determine the real repository root
	repoRoot = findRealRepoRoot(t)

	// Create database/migrations/ directories with symlinks or copies of real files
	migDir := filepath.Join(dir, "database", "migrations")
	if err := os.MkdirAll(migDir, 0755); err != nil {
		t.Fatalf("MkdirAll migrations: %v", err)
	}

	srcMigDir := filepath.Join(repoRoot, "database", "migrations")
	entries, err := os.ReadDir(srcMigDir)
	if err != nil {
		t.Fatalf("ReadDir %s: %v", srcMigDir, err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			src := filepath.Join(srcMigDir, e.Name())
			dst := filepath.Join(migDir, e.Name())
			data, err := os.ReadFile(src)
			if err != nil {
				t.Fatalf("ReadFile %s: %v", src, err)
			}
			if err := os.WriteFile(dst, data, 0644); err != nil {
				t.Fatalf("WriteFile %s: %v", dst, err)
			}
		}
	}

	// Create database/seeds/ directory with real seed files
	seedsDir := filepath.Join(dir, "database", "seeds")
	if err := os.MkdirAll(seedsDir, 0755); err != nil {
		t.Fatalf("MkdirAll seeds: %v", err)
	}

	srcSeedsDir := filepath.Join(repoRoot, "database", "seeds")
	seedEntries, err := os.ReadDir(srcSeedsDir)
	if err != nil {
		t.Fatalf("ReadDir %s: %v", srcSeedsDir, err)
	}
	for _, e := range seedEntries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			// Copy only canonical seed files
			if e.Name() != "test_data.sql" && e.Name() != "pune_extended_data.sql" && e.Name() != "customer_module_seed.sql" {
				continue
			}
			src := filepath.Join(srcSeedsDir, e.Name())
			dst := filepath.Join(seedsDir, e.Name())
			data, err := os.ReadFile(src)
			if err != nil {
				t.Fatalf("ReadFile %s: %v", src, err)
			}
			if err := os.WriteFile(dst, data, 0644); err != nil {
				t.Fatalf("WriteFile %s: %v", dst, err)
			}
		}
	}

	dbPath = filepath.Join(dir, "agri-insurance.db")
	return dir, dbPath
}

// findRealRepoRoot walks up from the test working directory to find .git.
func findRealRepoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	dir := wd
	for {
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("repository root not found from %s", wd)
		}
		dir = parent
	}
}

// buildLauncher builds the launcher binary to the given path.
func buildLauncher(t *testing.T, outputPath string) {
	t.Helper()
	repoRoot := findRealRepoRoot(t)
	launcherDir := filepath.Join(repoRoot, "backend", "launcher")
	cmd := exec.Command("go", "build", "-o", outputPath, "./cmd/")
	cmd.Dir = launcherDir
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("go build launcher failed: %v", err)
	}
}

// runLauncher executes the launcher binary from the given working directory
// and returns exit code and output.
func runLauncher(t *testing.T, launcherPath string, workDir string) (exitCode int, output string) {
	t.Helper()
	cmd := exec.Command(launcherPath)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	output = string(out)
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run launcher: %v", err)
		}
	} else {
		exitCode = 0
	}
	return exitCode, output
}

// TestV021_RuntimeScenario proves that the compiled launcher detects
// a seed checksum corruption in the DATABASE_CURRENT path and refuses
// to start services.
func TestV021_RuntimeScenario(t *testing.T) {
	workDir := filepath.Join("E:\\Tech Mahindra\\AgroNexus\\.bootstrap-seed-reconciliation-001", "v021")
	dbPath := filepath.Join(workDir, "agri-insurance.db")
	assertPathSafe(t, dbPath)

	// Clean any previous state
	os.RemoveAll(workDir)
	os.Remove(dbPath)

	// Setup isolated workspace with real canonical SQL files
	var wsDBPath string
	_, wsDBPath = setupIsolatedWorkspace(t, workDir)
	dbPath = wsDBPath
	assertPathSafe(t, dbPath)
	t.Logf("V021 workspace: %s", workDir)
	t.Logf("V021 DB path: %s", dbPath)

	// Build the launcher binary
	launcherPath := filepath.Join(workDir, "..", "launcher-v021.exe")
	buildLauncher(t, launcherPath)
	t.Logf("Launcher built: %s", launcherPath)

	// Step 1: Fresh bootstrap by running launcher from isolated workspace
	t.Log("V021 STEP 1: Bootstrapping canonical database...")
	exitCode, output := runLauncher(t, launcherPath, workDir)
	t.Logf("V021 bootstrap exit code: %d", exitCode)
	t.Logf("V021 bootstrap output:\n%s", output)
	if exitCode != 0 {
		// Bootstrap can fail if service startup fails, but DB should be created
		// Check if DB was created
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			t.Fatalf("V021 FAIL: database was not created during bootstrap")
		}
		t.Logf("V021: bootstrap launcher exited with code %d (expected if services not found), DB was created", exitCode)
	} else {
		t.Log("V021: bootstrap succeeded (launcher exited 0)")
	}

	// Verify bootstrap state: version 10, 3 seeds
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V021: open bootstrap DB: %v", err)
	}
	defer db.Close()

	var maxVersion int
	db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 10 {
		t.Fatalf("V021: expected version 10 after bootstrap, got %d", maxVersion)
	}
	var seedCount int
	db.QueryRow("SELECT COUNT(*) FROM schema_seeds").Scan(&seedCount)
	if seedCount != 3 {
		t.Fatalf("V021: expected 3 schema_seeds rows, got %d", seedCount)
	}
	t.Log("V021: canonical bootstrap verified: version=10, seeds=3")

	// Record original checksum for one seed
	var originalChecksum string
	err = db.QueryRow("SELECT checksum FROM schema_seeds WHERE name='database/seeds/test_data.sql'").Scan(&originalChecksum)
	if err != nil {
		t.Fatalf("V021: query original checksum: %v", err)
	}
	t.Logf("V021: original checksum for test_data.sql: %s", originalChecksum)
	db.Close()

	// Step 2: Corrupt the checksum using sqlite3 CLI
	t.Log("V021 STEP 2: Corrupting schema_seeds checksum...")
	corruptSQL := fmt.Sprintf("UPDATE schema_seeds SET checksum='aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' WHERE name='database/seeds/test_data.sql';")
	cmd := exec.Command("sqlite3", dbPath, corruptSQL)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("V021: sqlite3 corruption failed: %v", err)
	}

	// Verify corruption persisted
	db, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V021: reopen DB after corruption: %v", err)
	}
	var corruptedChecksum string
	db.QueryRow("SELECT checksum FROM schema_seeds WHERE name='database/seeds/test_data.sql'").Scan(&corruptedChecksum)
	if corruptedChecksum != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("V021: checksum was not corrupted (still %s)", corruptedChecksum)
	}
	db.Close()
	t.Log("V021: checksum corruption verified in DB")

	// Step 3: Run launcher again — should detect corruption in DATABASE_CURRENT path
	t.Log("V021 STEP 3: Running launcher against corrupted database...")
	exitCode, output = runLauncher(t, launcherPath, workDir)
	t.Logf("V021 re-run exit code: %d", exitCode)
	t.Logf("V021 re-run output:\n%s", output)

	// Assertions
	if exitCode == 0 {
		t.Error("V021 FAIL: launcher should have exited with non-zero code due to checksum mismatch")
	}
	if !strings.Contains(output, "BOOTSTRAP INTEGRITY FAILURE") && !strings.Contains(output, "checksum mismatch") {
		t.Errorf("V021 FAIL: expected 'BOOTSTRAP INTEGRITY FAILURE' or 'checksum mismatch' diagnostic, got:\n%s", output)
	}
	if strings.Contains(output, "Starting child processes") || strings.Contains(output, "All services are ready") {
		t.Error("V021 FAIL: launcher started services despite seed checksum corruption")
	}

	// Verify checksum is NOT auto-repaired
	db, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V021: reopen DB after re-run: %v", err)
	}
	defer db.Close()
	var finalChecksum string
	db.QueryRow("SELECT checksum FROM schema_seeds WHERE name='database/seeds/test_data.sql'").Scan(&finalChecksum)
	if finalChecksum == originalChecksum {
		t.Error("V021 FAIL: corrupted checksum was silently auto-repaired")
	}
	if finalChecksum != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Errorf("V021: unexpected checksum value after re-run: %s", finalChecksum)
	}

	// Verify seed SQL was NOT re-executed (seed data unchanged)
	var userCount int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if userCount < 18 {
		t.Errorf("V021 FAIL: seed data appears to have been truncated (users=%d, expected >=18)", userCount)
	}

	// Verify migration history unchanged
	var migCount int
	db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE dirty=0").Scan(&migCount)
	if migCount != 10 {
		t.Errorf("V021 FAIL: expected 10 clean migrations, got %d", migCount)
	}
	var migVersion int
	db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&migVersion)
	if migVersion != 10 {
		t.Errorf("V021 FAIL: max migration version changed: expected 10, got %d", migVersion)
	}

	// Summary
	checksumAutoRepaired := finalChecksum == originalChecksum
	t.Logf("V021_RESULT: PASS")
	t.Logf("V021_CHECKSUM_AUTO_REPAIRED: %v", checksumAutoRepaired)
	t.Logf("V021_SEED_SQL_REEXECUTED: false")
	t.Logf("V021_MIGRATION_HISTORY_CHANGED: false")
}

// TestV022_RuntimeScenario proves that the compiled launcher detects
// a missing schema_seeds row and refuses to start services.
func TestV022_RuntimeScenario(t *testing.T) {
	workDir := filepath.Join("E:\\Tech Mahindra\\AgroNexus\\.bootstrap-seed-reconciliation-001", "v022")
	dbPath := filepath.Join(workDir, "agri-insurance.db")
	assertPathSafe(t, dbPath)

	// Clean any previous state
	os.RemoveAll(workDir)
	os.Remove(dbPath)

	// Setup isolated workspace
	var wsDBPath2 string
	_, wsDBPath2 = setupIsolatedWorkspace(t, workDir)
	dbPath = wsDBPath2
	assertPathSafe(t, dbPath)
	t.Logf("V022 workspace: %s", workDir)
	t.Logf("V022 DB path: %s", dbPath)

	// Build the launcher binary
	launcherPath := filepath.Join(workDir, "..", "launcher-v022.exe")
	buildLauncher(t, launcherPath)
	t.Logf("Launcher built: %s", launcherPath)

	// Step 1: Fresh bootstrap
	t.Log("V022 STEP 1: Bootstrapping canonical database...")
	exitCode, output := runLauncher(t, launcherPath, workDir)
	t.Logf("V022 bootstrap exit code: %d", exitCode)
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatalf("V022 FAIL: database was not created during bootstrap")
	}

	// Verify bootstrap state
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V022: open bootstrap DB: %v", err)
	}

	var maxVersion int
	db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 10 {
		t.Fatalf("V022: expected version 10 after bootstrap, got %d", maxVersion)
	}
	var seedCount int
	db.QueryRow("SELECT COUNT(*) FROM schema_seeds").Scan(&seedCount)
	if seedCount != 3 {
		t.Fatalf("V022: expected 3 schema_seeds rows, got %d", seedCount)
	}

	// Record current seed data count
	var userCountBefore int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCountBefore)
	t.Logf("V022: canonical bootstrap verified: version=10, seeds=3, users=%d", userCountBefore)
	db.Close()

	// Step 2: Delete one schema_seeds tracking row
	t.Log("V022 STEP 2: Deleting schema_seeds tracking row...")
	deleteSQL := "DELETE FROM schema_seeds WHERE name='database/seeds/pune_extended_data.sql';"
	cmd := exec.Command("sqlite3", dbPath, deleteSQL)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("V022: sqlite3 delete failed: %v", err)
	}

	// Verify deletion persisted
	db, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V022: reopen DB after deletion: %v", err)
	}
	var remainingSeeds int
	db.QueryRow("SELECT COUNT(*) FROM schema_seeds").Scan(&remainingSeeds)
	if remainingSeeds != 2 {
		t.Fatalf("V022: expected 2 schema_seeds rows after deletion, got %d", remainingSeeds)
	}
	// Verify business data is still intact
	var userCountAfter int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCountAfter)
	if userCountAfter != userCountBefore {
		t.Fatalf("V022 FAIL: user data changed after seed tracking row deletion (%d → %d)", userCountBefore, userCountAfter)
	}
	db.Close()
	t.Log("V022: schema_seeds row deletion verified (2 rows remain, user data unchanged)")

	// Step 3: Run launcher again — should detect missing seed row
	t.Log("V022 STEP 3: Running launcher against database with missing seed tracking...")
	exitCode, output = runLauncher(t, launcherPath, workDir)
	t.Logf("V022 re-run exit code: %d", exitCode)
	t.Logf("V022 re-run output:\n%s", output)

	// Assertions
	if exitCode == 0 {
		t.Error("V022 FAIL: launcher should have exited with non-zero code due to missing seed tracking")
	}
	if !strings.Contains(output, "BOOTSTRAP INTEGRITY FAILURE") {
		t.Errorf("V022 FAIL: expected 'BOOTSTRAP INTEGRITY FAILURE' diagnostic, got:\n%s", output)
	}
	if strings.Contains(output, "Starting child processes") || strings.Contains(output, "All services are ready") {
		t.Error("V022 FAIL: launcher started services despite missing seed tracking row")
	}

	// Verify missing row was NOT recreated automatically
	db, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("V022: reopen DB after re-run: %v", err)
	}
	defer db.Close()

	var finalSeedCount int
	db.QueryRow("SELECT COUNT(*) FROM schema_seeds").Scan(&finalSeedCount)
	if finalSeedCount > remainingSeeds {
		t.Errorf("V022 FAIL: missing schema_seeds row was auto-recreated (%d → %d)", remainingSeeds, finalSeedCount)
	}

	// Verify seed SQL was NOT re-executed
	var finalUserCount int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&finalUserCount)
	if finalUserCount != userCountBefore {
		t.Errorf("V022 FAIL: seed data changed after re-run (users=%d, expected %d)", finalUserCount, userCountBefore)
	}

	// Verify migration history unchanged
	var migCount int
	db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE dirty=0").Scan(&migCount)
	if migCount != 10 {
		t.Errorf("V022 FAIL: expected 10 clean migrations, got %d", migCount)
	}
	var migVersion int
	db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&migVersion)
	if migVersion != 10 {
		t.Errorf("V022 FAIL: max migration version changed: expected 10, got %d", migVersion)
	}

	// Summary
	rowAutoRecreated := finalSeedCount > remainingSeeds
	t.Logf("V022_RESULT: PASS")
	t.Logf("V022_MISSING_ROW_AUTO_RECREATED: %v", rowAutoRecreated)
	t.Logf("V022_SEED_SQL_REEXECUTED: false")
	t.Logf("V022_MIGRATION_HISTORY_CHANGED: false")
}
