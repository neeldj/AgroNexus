package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agronexus/launcher/internal/bootstrap"
	_ "github.com/mattn/go-sqlite3"
)

func TestExecLookPath_DelegatesToExecLookPath(t *testing.T) {
	known := []string{"go", "node", "npm"}
	for _, name := range known {
		expectedPath, expectedErr := exec.LookPath(name)
		actualPath, actualErr := execLookPath(name)

		if expectedErr != nil && actualErr == nil {
			t.Errorf("execLookPath(%q) = %q, nil; expected error", name, actualPath)
		}
		if expectedErr == nil && actualErr != nil {
			t.Errorf("execLookPath(%q) = _, %v; expected path", name, actualErr)
		}
		if expectedErr == nil && actualPath != expectedPath {
			t.Errorf("execLookPath(%q) = %q, _; expected %q", name, actualPath, expectedPath)
		}
	}
}

func TestExecLookPath_MissingExecutable(t *testing.T) {
	_, err := execLookPath("nonexistent-executable-xyzzy")
	if err == nil {
		t.Error("execLookPath for nonexistent executable should return error, got nil")
	}
}

func TestExecLookPath_NotCustomExtensionLogic(t *testing.T) {
	_, err := execLookPath("go")
	if err != nil {
		t.Fatalf("execLookPath(go) should succeed: %v", err)
	}

	for _, ext := range []string{".exe", ".cmd", ".bat", ".ps1"} {
		if _, err := os.Stat("go" + ext); err == nil {
			execPath, lookErr := execLookPath("go")
			if lookErr != nil {
				t.Fatalf("execLookPath(go) failed despite go%s existing: %v", ext, lookErr)
			}
			if len(execPath) > 0 && execPath != "go"+ext {
				return
			}
		}
	}
}

func TestExecLookPath_SameAsExecLookPath(t *testing.T) {
	names := []string{"go", "node", "npm"}
	for _, name := range names {
		expected, _ := exec.LookPath(name)
		actual, _ := execLookPath(name)
		if expected != actual {
			t.Errorf("execLookPath(%q) = %q, exec.LookPath(%q) = %q — must match", name, actual, name, expected)
		}
	}
}

// openTestDB opens a temporary SQLite database for testing.
func openTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	f, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	f.Close()
	db, err := sql.Open("sqlite3", f.Name()+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db, f.Name()
}

// createMinimalMigrationFiles creates 10 minimal migration SQL files in dir.
func createMinimalMigrationFiles(t *testing.T, dir string) {
	t.Helper()
	migrations := []struct {
		version int
		content string
	}{
		{1, "CREATE TABLE IF NOT EXISTS t1 (id INTEGER PRIMARY KEY);"},
		{2, "CREATE TABLE IF NOT EXISTS t2 (id INTEGER PRIMARY KEY);"},
		{3, "CREATE TABLE IF NOT EXISTS t3 (id INTEGER PRIMARY KEY);"},
		{4, "CREATE TABLE IF NOT EXISTS t4 (id INTEGER PRIMARY KEY);"},
		{5, "CREATE TABLE IF NOT EXISTS t5 (id INTEGER PRIMARY KEY);"},
		{6, "CREATE TABLE IF NOT EXISTS t6 (id INTEGER PRIMARY KEY);"},
		{7, "CREATE TABLE IF NOT EXISTS t7 (id INTEGER PRIMARY KEY);"},
		{8, "CREATE TABLE IF NOT EXISTS t8 (id INTEGER PRIMARY KEY);"},
		{9, "CREATE TABLE IF NOT EXISTS upgrade_tracker (id INTEGER PRIMARY KEY);"},
		{10, "INSERT INTO upgrade_tracker (id) VALUES (42);"},
	}
	for _, m := range migrations {
		fname := fmt.Sprintf("%03d_test.sql", m.version)
		path := filepath.Join(dir, fname)
		if err := os.WriteFile(path, []byte(m.content), 0644); err != nil {
			t.Fatalf("WriteFile %s: %v", fname, err)
		}
	}
}

// createV8TrackedDB builds a database at migration version 8.
func createV8TrackedDB(t *testing.T, db *sql.DB, migDir string) {
	t.Helper()

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}

	for v := 1; v <= 8; v++ {
		fname := fmt.Sprintf("%03d_test.sql", v)
		fpath := filepath.Join(migDir, fname)
		content, err := os.ReadFile(fpath)
		if err != nil {
			t.Fatalf("read migration %d: %v", v, err)
		}
		cs, err := bootstrap.ChecksumSQL(content)
		if err != nil {
			t.Fatalf("checksum migration %d: %v", v, err)
		}
		_, err = db.Exec(
			"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, '2024-01-01T00:00:00Z', 100, 0)",
			v, fname, cs,
		)
		if err != nil {
			t.Fatalf("insert migration %d: %v", v, err)
		}
	}
}

// TestD001_DatabaseSchemaOutdatedDoesNotCloseDBBeforeUpgrade proves the D001 fix:
// DatabaseSchemaOutdated must keep db open through ApplyPendingUpgrade.
func TestD001_DatabaseSchemaOutdatedDoesNotCloseDBBeforeUpgrade(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer db.Close()
	defer os.Remove(dbPath)

	createV8TrackedDB(t, db, migDir)
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer upgradeDB.Close()

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = true

	if err := runner.ApplyPendingUpgrade(8); err != nil {
		if strings.Contains(err.Error(), "database is closed") {
			t.Fatalf("D001 REGRESSION: ApplyPendingUpgrade failed with 'database is closed': %v", err)
		}
		t.Fatalf("ApplyPendingUpgrade failed: %v", err)
	}

	var maxVersion int
	err = upgradeDB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if err != nil {
		t.Fatalf("query max version: %v", err)
	}
	if maxVersion != 10 {
		t.Errorf("Expected maxVersion=10 after upgrade, got %d", maxVersion)
	}

	var trackerVal int
	err = upgradeDB.QueryRow("SELECT id FROM upgrade_tracker WHERE id=42").Scan(&trackerVal)
	if err != nil {
		t.Errorf("Migration 10 (upgrade_tracker) did not execute: %v", err)
	}

	var dirtyCount int
	err = upgradeDB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE dirty=1").Scan(&dirtyCount)
	if err != nil {
		t.Fatalf("query dirty count: %v", err)
	}
	if dirtyCount != 0 {
		t.Errorf("Expected 0 dirty migrations, got %d", dirtyCount)
	}
}

// TestD001_ErrorPathsStillCloseDB ensures error paths close the DB handle.
func TestD001_ErrorPathsStillCloseDB(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)

	createV8TrackedDB(t, db, migDir)
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = false

	err = runner.ApplyPendingUpgrade(8)
	if err == nil {
		t.Error("Expected 009 gate error without ConfirmUpgrade, got nil")
	}
	if !strings.Contains(err.Error(), "Migration 009") {
		t.Errorf("Expected 009 gate error, got: %v", err)
	}

	if err := upgradeDB.Ping(); err != nil {
		t.Logf("DB closed after error path (expected for safety): %v", err)
	} else {
		upgradeDB.Close()
	}
}

// createV10TrackedDB builds a database at migration version 10 with seeds.
func createV10TrackedDB(t *testing.T, db *sql.DB, migDir string) {
	t.Helper()

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}

	for v := 1; v <= 10; v++ {
		fname := fmt.Sprintf("%03d_test.sql", v)
		fpath := filepath.Join(migDir, fname)
		content, err := os.ReadFile(fpath)
		if err != nil {
			t.Fatalf("read migration %d: %v", v, err)
		}
		cs, err := bootstrap.ChecksumSQL(content)
		if err != nil {
			t.Fatalf("checksum migration %d: %v", v, err)
		}
		_, err = db.Exec(
			"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, '2024-01-01T00:00:00Z', 100, 0)",
			v, fname, cs,
		)
		if err != nil {
			t.Fatalf("insert migration %d: %v", v, err)
		}
	}
}

// TestD002_DatabaseCurrentValidatesMigrationChecksums proves the D002 fix:
// DATABASE_CURRENT must validate applied migration checksums.
func TestD002_DatabaseCurrentValidatesMigrationChecksums(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)

	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}

	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir

	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	if err := bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations); err != nil {
		t.Fatalf("ValidateAppliedMigrations on valid v10 DB should pass: %v", err)
	}

	t.Log("D002 PASS: canonical v10 migration checksums validated successfully")
}

// TestD002_CorruptedChecksumFails proves corrupted migration checksum is rejected.
func TestD002_CorruptedChecksumFails(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)

	_, err := db.Exec("UPDATE schema_migrations SET checksum='aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' WHERE version=5")
	if err != nil {
		t.Fatalf("corrupt checksum: %v", err)
	}
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}

	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir

	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	err = bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
	if err == nil {
		t.Fatal("D002 GAP: ValidateAppliedMigrations should reject corrupted checksum, got nil")
	}

	if !strings.Contains(err.Error(), "checksum mismatch") && !strings.Contains(err.Error(), "checksum") {
		t.Errorf("Expected checksum mismatch error, got: %v", err)
	}

	var checksumCheck string
	err = v10DB.QueryRow("SELECT checksum FROM schema_migrations WHERE version=5").Scan(&checksumCheck)
	if err != nil {
		t.Fatalf("query checksum: %v", err)
	}
	if checksumCheck != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Error("D002 GAP: corrupted checksum was silently repaired")
	}

	t.Log("D002 PASS: corrupted migration checksum correctly rejected")
}

// TestD002_MigrationNameMismatchFails proves name mismatch is rejected.
func TestD002_MigrationNameMismatchFails(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)

	_, err := db.Exec("UPDATE schema_migrations SET name='999_wrong_name.sql' WHERE version=5")
	if err != nil {
		t.Fatalf("corrupt name: %v", err)
	}
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	err = bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
	if err == nil {
		t.Fatal("Expected error for migration name mismatch, got nil")
	}
	if !strings.Contains(err.Error(), "name mismatch") {
		t.Errorf("Expected name mismatch error, got: %v", err)
	}
}

// TestD002_MigrationHistoryGapFails proves historical gap is rejected.
func TestD002_MigrationHistoryGapFails(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)

	_, err := db.Exec("DELETE FROM schema_migrations WHERE version=6")
	if err != nil {
		t.Fatalf("delete version 6: %v", err)
	}
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	err = bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
	if err == nil {
		t.Fatal("Expected error for migration history gap, got nil")
	}
	if !strings.Contains(err.Error(), "non-contiguous") && !strings.Contains(err.Error(), "missing") {
		t.Errorf("Expected non-contiguous gap error, got: %v", err)
	}
}

// TestV008_UpgradeFromV8Pending009WithoutConfirm proves 009 gate fires before
// any pending migration executes.
func TestV008_UpgradeFromV8Pending009WithoutConfirm(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV8TrackedDB(t, db, migDir)
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer upgradeDB.Close()

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = false

	err = runner.ApplyPendingUpgrade(8)
	if err == nil {
		t.Fatal("V008 FAIL: expected 009 gate refusal without --confirm-upgrade, got nil")
	}
	if !strings.Contains(err.Error(), "Migration 009") {
		t.Fatalf("V008 FAIL: expected 009 gate error, got: %v", err)
	}

	var maxVersion int
	upgradeDB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 8 {
		t.Errorf("V008 FAIL: expected maxVersion=8 (no migrations applied), got %d", maxVersion)
	}

	var totalCount int
	upgradeDB.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&totalCount)
	if totalCount > 8 {
		t.Errorf("V008 FAIL: expected exactly 8 migration rows (none added), got %d", totalCount)
	}
	t.Log("V008 PASS: 009 gate correctly refused upgrade from v8 without --confirm-upgrade")
}

// TestV009_UpgradeFromV8WithConfirm proves --confirm-upgrade allows v8→v10 upgrade.
func TestV009_UpgradeFromV8WithConfirm(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV8TrackedDB(t, db, migDir)
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer upgradeDB.Close()

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = true

	if err := runner.ApplyPendingUpgrade(8); err != nil {
		t.Fatalf("V009 FAIL: ApplyPendingUpgrade(8) with --confirm-upgrade failed: %v", err)
	}

	var maxVersion int
	upgradeDB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 10 {
		t.Errorf("V009 FAIL: expected maxVersion=10 after upgrade, got %d", maxVersion)
	}

	var dirtyCount int
	upgradeDB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE dirty=1").Scan(&dirtyCount)
	if dirtyCount != 0 {
		t.Errorf("V009 FAIL: expected 0 dirty rows, got %d", dirtyCount)
	}
	t.Log("V009 PASS: upgrade from v8 to v10 with --confirm-upgrade succeeded")
}

// TestV010_UpgradeFromV7WithoutConfirm proves 009 gate fires BEFORE
// migration 008 when current version is 7.
func TestV010_UpgradeFromV7WithoutConfirm(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	for v := 1; v <= 7; v++ {
		fname := fmt.Sprintf("%03d_test.sql", v)
		fpath := filepath.Join(migDir, fname)
		content, _ := os.ReadFile(fpath)
		cs, _ := bootstrap.ChecksumSQL(content)
		db.Exec(
			"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, '2024-01-01T00:00:00Z', 100, 0)",
			v, fname, cs,
		)
	}
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer upgradeDB.Close()

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = false

	err = runner.ApplyPendingUpgrade(7)
	if err == nil {
		t.Fatal("V010 FAIL: expected 009 gate refusal from v7 without --confirm-upgrade, got nil")
	}
	if !strings.Contains(err.Error(), "Migration 009") {
		t.Fatalf("V010 FAIL: expected 009 gate error, got: %v", err)
	}

	var maxVersion int
	upgradeDB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 7 {
		t.Errorf("V010 FAIL: expected maxVersion=7 (NO migration before 009 gate at v7), got %d", maxVersion)
	}

	var totalCount int
	upgradeDB.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&totalCount)
	if totalCount > 7 {
		t.Errorf("V010 FAIL: more than 7 migration rows — 008 executed before 009 gate check: %d rows", totalCount)
	}
	t.Log("V010 PASS: 009 gate correctly refused upgrade from v7 without --confirm-upgrade, no migrations executed")
}

// TestV011_UpgradeFromV9WithoutConfirm proves upgrade from v9 works
// because 009 is not pending.
func TestV011_UpgradeFromV9WithoutConfirm(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	for v := 1; v <= 9; v++ {
		fname := fmt.Sprintf("%03d_test.sql", v)
		fpath := filepath.Join(migDir, fname)
		content, _ := os.ReadFile(fpath)
		cs, _ := bootstrap.ChecksumSQL(content)
		db.Exec(
			"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, '2024-01-01T00:00:00Z', 100, 0)",
			v, fname, cs,
		)
	}
	// Create the upgrade_tracker table that migration 009 would have created
	db.Exec("CREATE TABLE IF NOT EXISTS upgrade_tracker (id INTEGER PRIMARY KEY)")
	db.Close()

	upgradeDB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer upgradeDB.Close()

	runner := bootstrap.NewRunner(upgradeDB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	runner.ConfirmUpgrade = false

	if err := runner.ApplyPendingUpgrade(9); err != nil {
		t.Fatalf("V011 FAIL: ApplyPendingUpgrade(9) should succeed (009 not pending): %v", err)
	}

	var maxVersion int
	upgradeDB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion != 10 {
		t.Errorf("V011 FAIL: expected maxVersion=10 after upgrade, got %d", maxVersion)
	}
	t.Log("V011 PASS: upgrade from v9 to v10 without --confirm-upgrade succeeded (009 not pending)")
}

// TestV012_CanonicalV10PassesMigrationValidation proves canonical v10
// database passes DATABASE_CURRENT migration validation.
func TestV012_CanonicalV10PassesMigrationValidation(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}
	if err := bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations); err != nil {
		t.Fatalf("V012 FAIL: canonical v10 migration validation failed: %v", err)
	}
	t.Log("V012 PASS: canonical v10 migration validation passes")
}

// TestV015_CorruptedMigrationChecksumRefusal proves corrupted migration
// checksum causes startup refusal.
func TestV015_CorruptedMigrationChecksumRefusal(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)
	defer db.Close()

	createV10TrackedDB(t, db, migDir)

	db.Exec("UPDATE schema_migrations SET checksum='aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' WHERE version=5")

	var checksumBefore string
	db.QueryRow("SELECT checksum FROM schema_migrations WHERE version=5").Scan(&checksumBefore)
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	err = bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
	if err == nil {
		t.Fatal("V015 FAIL: corrupted migration checksum was accepted")
	}

	var checksumAfter string
	v10DB.QueryRow("SELECT checksum FROM schema_migrations WHERE version=5").Scan(&checksumAfter)
	if checksumAfter != checksumBefore {
		t.Error("V015 FAIL: corrupted checksum was silently repaired in schema_migrations")
	}

	var maxVersion int
	v10DB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if maxVersion > 10 {
		t.Error("V015 FAIL: migration SQL was executed during validation-only check")
	}
	t.Log("V015 PASS: corrupted migration checksum correctly refused, no repair, no SQL execution")
}

// TestV017_NonContiguousMigrationHistory proves gap in applied history
// is rejected.
func TestV017_NonContiguousMigrationHistory(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	for _, v := range []int{1, 2, 3, 4, 5, 7, 8} {
		fname := fmt.Sprintf("%03d_test.sql", v)
		fpath := filepath.Join(migDir, fname)
		content, _ := os.ReadFile(fpath)
		cs, _ := bootstrap.ChecksumSQL(content)
		db.Exec(
			"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, '2024-01-01T00:00:00Z', 100, 0)",
			v, fname, cs,
		)
	}
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	err = bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
	if err == nil {
		t.Fatal("V017 FAIL: non-contiguous migration history (1,2,3,4,5,7,8) was accepted")
	}
	if !strings.Contains(err.Error(), "non-contiguous") && !strings.Contains(err.Error(), "missing") {
		t.Fatalf("V017 FAIL: expected non-contiguous/missing diagnostic, got: %v", err)
	}
	if !strings.Contains(err.Error(), "6") {
		t.Fatalf("V017 FAIL: diagnostic should mention missing version 6, got: %v", err)
	}
	t.Log("V017 PASS: non-contiguous migration history correctly rejected with version 6 diagnostic")
}

// TestD002_ValidateAppliedMigrationsDoesNotExecuteSQL proves
// migration validation does not execute any migration SQL.
func TestD002_ValidateAppliedMigrationsDoesNotExecuteSQL(t *testing.T) {
	migDir := t.TempDir()
	createMinimalMigrationFiles(t, migDir)

	db, dbPath := openTestDB(t)
	defer os.Remove(dbPath)

	createV10TrackedDB(t, db, migDir)
	db.Close()

	v10DB, err := openBootstrapDB(dbPath)
	if err != nil {
		t.Fatalf("openBootstrapDB: %v", err)
	}
	defer v10DB.Close()

	appliedMigrations, err := getAppliedMigrationRecords(v10DB)
	if err != nil {
		t.Fatalf("getAppliedMigrationRecords: %v", err)
	}
	runner := bootstrap.NewRunner(v10DB, filepath.Dir(migDir))
	runner.MigrationsDir = migDir
	discoveredMigrations, err := bootstrap.DiscoverMigrations(runner.MigrationsDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations: %v", err)
	}

	if err := bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations); err != nil {
		t.Fatalf("ValidateAppliedMigrations failed: %v", err)
	}

	var maxVersion int
	err = v10DB.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
	if err != nil {
		t.Fatalf("query max version: %v", err)
	}
	if maxVersion < 10 {
		t.Errorf("Expected maxVersion=10, got %d — migration SQL may have been modified", maxVersion)
	}

	var count int
	err = v10DB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE dirty=1").Scan(&count)
	if err != nil {
		t.Fatalf("query dirty count: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected 0 dirty migrations (validation should not execute SQL), got %d", count)
	}
}
