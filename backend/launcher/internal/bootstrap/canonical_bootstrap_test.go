package bootstrap

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// findRepoRoot walks up from start looking for .git directory.
func findRepoRoot(t *testing.T, start string) string {
	t.Helper()
	abs, err := filepath.Abs(start)
	if err != nil {
		t.Fatalf("filepath.Abs(%s): %v", start, err)
	}
	dir := abs
	for {
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("repository root not found (no .git) from %s", start)
		}
		dir = parent
	}
}

func canonicalMigrationsDir(repoRoot string) string {
	return filepath.Join(repoRoot, "database", "migrations")
}

func canonicalSeedsDir(repoRoot string) string {
	return filepath.Join(repoRoot, "database", "seeds")
}

func openCanonicalTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	f, err := os.CreateTemp("", "canonical-test-*.db")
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

func applyCanonicalMigrations(t *testing.T, db *sql.DB, migDir string) {
	t.Helper()

	migrations, err := DiscoverMigrations(migDir)
	if err != nil {
		t.Fatalf("DiscoverMigrations(%s): %v", migDir, err)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	if len(migrations) != 10 {
		t.Fatalf("expected 10 canonical migrations, got %d", len(migrations))
	}

	runner := &Runner{DB: db}
	for _, m := range migrations {
		if err := runner.executeMigration(m); err != nil {
			t.Fatalf("migration %03d (%s) failed: %v", m.Version, m.Filename, err)
		}
	}
}

func applyCanonicalSeeds(t *testing.T, db *sql.DB, seedsDir string) {
	t.Helper()

	seeds, err := DiscoverSeeds(seedsDir)
	if err != nil {
		t.Fatalf("DiscoverSeeds(%s): %v", seedsDir, err)
	}

	if len(seeds) != 3 {
		t.Fatalf("expected 3 canonical seeds, got %d", len(seeds))
	}

	runner := &Runner{DB: db}
	for _, s := range seeds {
		if err := runner.executeSeed(s); err != nil {
			t.Fatalf("seed %s failed: %v", s.Name, err)
		}
	}
}

// TestCanonicalBootstrap_I001_I010 performs comprehensive direct invariant
// assertions using the actual canonical migration and seed SQL files.
func TestCanonicalBootstrap_I001_I010(t *testing.T) {
	repoRoot := findRepoRoot(t, ".")
	migDir := canonicalMigrationsDir(repoRoot)
	seedsDir := canonicalSeedsDir(repoRoot)

	if _, err := os.Stat(migDir); os.IsNotExist(err) {
		t.Fatalf("canonical migrations directory not found: %s", migDir)
	}
	if _, err := os.Stat(seedsDir); os.IsNotExist(err) {
		t.Fatalf("canonical seeds directory not found: %s", seedsDir)
	}

	// Verify I007: CanonicalSeeds declaration order
	// (before DB bootstrap, pure code assertion)
	t.Run("I007_CanonicalSeedOrder", func(t *testing.T) {
		expectedNames := []string{
			"database/seeds/test_data.sql",
			"database/seeds/pune_extended_data.sql",
			"database/seeds/customer_module_seed.sql",
		}
		if len(CanonicalSeeds) != 3 {
			t.Fatalf("Expected 3 canonical seeds, got %d", len(CanonicalSeeds))
		}
		for i, cs := range CanonicalSeeds {
			if cs.Name != expectedNames[i] {
				t.Errorf("CanonicalSeeds[%d].Name = %q, expected %q", i, cs.Name, expectedNames[i])
			}
		}
	})

	// I001: Bootstrap canonical migrations + seeds with foreign_keys=ON
	db, dbPath := openCanonicalTestDB(t)
	defer db.Close()
	defer os.Remove(dbPath)

	// Create tracking tables first (BootstrapFresh would do this)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL,
		execution_time_ms INTEGER NOT NULL,
		dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
	)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_seeds (
		name TEXT PRIMARY KEY,
		checksum TEXT NOT NULL,
		applied_at TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create schema_seeds: %v", err)
	}

	// Apply canonical migrations
	t.Run("I001_CanonicalBootstrap", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("I001: canonical bootstrap panicked: %v", r)
			}
		}()

		migrations, err := DiscoverMigrations(migDir)
		if err != nil {
			t.Fatalf("DiscoverMigrations failed: %v", err)
		}
		sort.Slice(migrations, func(i, j int) bool {
			return migrations[i].Version < migrations[j].Version
		})
		if len(migrations) != 10 {
			t.Fatalf("expected 10 migrations, got %d", len(migrations))
		}
		for _, m := range migrations {
			if m.Version != len(migrations)-9+1 {
				// just check we have all 10
			}
		}

		runner := &Runner{DB: db}
		for _, m := range migrations {
			if err := runner.executeMigration(m); err != nil {
				t.Fatalf("migration %03d failed: %v", m.Version, err)
			}
		}

		seeds, err := DiscoverSeeds(seedsDir)
		if err != nil {
			t.Fatalf("DiscoverSeeds failed: %v", err)
		}
		if len(seeds) != 3 {
			t.Fatalf("expected 3 seeds, got %d", len(seeds))
		}
		for _, s := range seeds {
			if err := runner.executeSeed(s); err != nil {
				t.Fatalf("seed %s failed: %v", s.Name, err)
			}
		}
	})

	// I002: PRAGMA foreign_key_check returns zero rows
	t.Run("I002_ForeignKeyCheck", func(t *testing.T) {
		rows, err := db.Query("PRAGMA foreign_key_check;")
		if err != nil {
			t.Fatalf("PRAGMA foreign_key_check failed: %v", err)
		}
		defer rows.Close()

		var violations []string
		for rows.Next() {
			var table string
			var rowid int
			var parent string
			var fkid int
			if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
				t.Fatalf("scan FK violation: %v", err)
			}
			violations = append(violations, fmt.Sprintf("%s(rowid=%d) → %s(fk=%d)", table, rowid, parent, fkid))
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows error: %v", err)
		}
		if len(violations) > 0 {
			t.Errorf("PRAGMA foreign_key_check returned %d violations: %s", len(violations), strings.Join(violations, "; "))
		}
	})

	// I003: PRAGMA integrity_check returns "ok"
	t.Run("I003_IntegrityCheck", func(t *testing.T) {
		var result string
		err := db.QueryRow("PRAGMA integrity_check;").Scan(&result)
		if err != nil {
			t.Fatalf("PRAGMA integrity_check failed: %v", err)
		}
		if result != "ok" {
			t.Errorf("PRAGMA integrity_check = %q, expected %q", result, "ok")
		}
	})

	// I004: farmers.user_id → users.id (LEFT JOIN, zero orphan rows)
	t.Run("I004_FarmersUserReference", func(t *testing.T) {
		rows, err := db.Query(`
			SELECT f.id, f.user_id
			FROM farmers f
			LEFT JOIN users u ON f.user_id = u.id
			WHERE u.id IS NULL
		`)
		if err != nil {
			t.Fatalf("query farmers LEFT JOIN users failed: %v", err)
		}
		defer rows.Close()

		var orphans []string
		for rows.Next() {
			var farmerID, userID string
			if err := rows.Scan(&farmerID, &userID); err != nil {
				t.Fatalf("scan orphan: %v", err)
			}
			orphans = append(orphans, fmt.Sprintf("%s → %s", farmerID, userID))
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows error: %v", err)
		}
		if len(orphans) > 0 {
			t.Errorf("I004 FAIL: %d farmers.user_id orphans: %s", len(orphans), strings.Join(orphans, "; "))
		}
	})

	// I005: land_plots.farmer_id → farmers.id (LEFT JOIN, zero orphan rows)
	t.Run("I005_LandPlotsFarmerReference", func(t *testing.T) {
		rows, err := db.Query(`
			SELECT lp.id, lp.farmer_id
			FROM land_plots lp
			LEFT JOIN farmers f ON lp.farmer_id = f.id
			WHERE f.id IS NULL
		`)
		if err != nil {
			t.Fatalf("query land_plots LEFT JOIN farmers failed: %v", err)
		}
		defer rows.Close()

		var orphans []string
		for rows.Next() {
			var plotID, farmerID string
			if err := rows.Scan(&plotID, &farmerID); err != nil {
				t.Fatalf("scan orphan: %v", err)
			}
			orphans = append(orphans, fmt.Sprintf("%s → %s", plotID, farmerID))
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows error: %v", err)
		}
		if len(orphans) > 0 {
			t.Errorf("I005 FAIL: %d land_plots.farmer_id orphans: %s", len(orphans), strings.Join(orphans, "; "))
		}
	})

	// I006: policies FK resolution via PRAGMA foreign_key_list and
	// explicit orphan checks
	t.Run("I006_PoliciesFkResolution", func(t *testing.T) {
		// Log declared policy FKs
		fkRows, err := db.Query("PRAGMA foreign_key_list(policies);")
		if err != nil {
			t.Fatalf("PRAGMA foreign_key_list(policies) failed: %v", err)
		}
		var policyFKs []string
		for fkRows.Next() {
			var id, seq, table, fromStr, toStr string
			var onUpdate, onDelete, match string
			if err := fkRows.Scan(&id, &seq, &table, &fromStr, &toStr, &onUpdate, &onDelete, &match); err != nil {
				t.Fatalf("scan FK: %v", err)
			}
			policyFKs = append(policyFKs, fmt.Sprintf("policies.%s → %s.%s", fromStr, table, toStr))
		}
		fkRows.Close()
		if err := fkRows.Err(); err != nil {
			t.Fatalf("fkRows error: %v", err)
		}
		t.Logf("policies declared FKs: %s", strings.Join(policyFKs, ", "))

		// Verify zero orphan farmer references in policies
		orphanFarmers, err := db.Query(`
			SELECT p.id, p.farmer_id
			FROM policies p
			LEFT JOIN farmers f ON p.farmer_id = f.id
			WHERE f.id IS NULL
		`)
		if err != nil {
			t.Fatalf("query policies LEFT JOIN farmers failed: %v", err)
		}
		var pOrphans []string
		for orphanFarmers.Next() {
			var pID, farmerID string
			if err := orphanFarmers.Scan(&pID, &farmerID); err != nil {
				t.Fatalf("scan policy orphan: %v", err)
			}
			pOrphans = append(pOrphans, fmt.Sprintf("policy %s → farmer %s", pID, farmerID))
		}
		orphanFarmers.Close()
		if err := orphanFarmers.Err(); err != nil {
			t.Fatalf("orphanFarmers error: %v", err)
		}
		if len(pOrphans) > 0 {
			t.Errorf("I006 FAIL: %d policies with unresolved farmer_id: %s", len(pOrphans), strings.Join(pOrphans, "; "))
		}

		// Verify zero orphan land_plot references in policies
		orphanPlots, err := db.Query(`
			SELECT p.id, p.land_plot_id
			FROM policies p
			LEFT JOIN land_plots lp ON p.land_plot_id = lp.id
			WHERE lp.id IS NULL
		`)
		if err != nil {
			t.Fatalf("query policies LEFT JOIN land_plots failed: %v", err)
		}
		var lOrphans []string
		for orphanPlots.Next() {
			var pID, plotID string
			if err := orphanPlots.Scan(&pID, &plotID); err != nil {
				t.Fatalf("scan policy plot orphan: %v", err)
			}
			lOrphans = append(lOrphans, fmt.Sprintf("policy %s → plot %s", pID, plotID))
		}
		orphanPlots.Close()
		if err := orphanPlots.Err(); err != nil {
			t.Fatalf("orphanPlots error: %v", err)
		}
		if len(lOrphans) > 0 {
			t.Errorf("I006 FAIL: %d policies with unresolved land_plot_id: %s", len(lOrphans), strings.Join(lOrphans, "; "))
		}
	})

	// I008: Fresh bootstrap reaches migration version 10
	t.Run("I008_Version10AfterBootstrap", func(t *testing.T) {
		var maxVersion int
		err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
		if err != nil {
			t.Fatalf("query max version: %v", err)
		}
		if maxVersion != 10 {
			t.Errorf("I008 FAIL: expected maxVersion=10, got %d", maxVersion)
		}
	})

	// I009: Exactly 3 canonical schema_seeds rows with correct identities
	t.Run("I009_ThreeCanonicalSeedRows", func(t *testing.T) {
		var seedCount int
		err := db.QueryRow("SELECT COUNT(*) FROM schema_seeds").Scan(&seedCount)
		if err != nil {
			t.Fatalf("query seed count: %v", err)
		}
		if seedCount != 3 {
			t.Fatalf("I009 FAIL: expected 3 schema_seeds rows, got %d", seedCount)
		}

		rows, err := db.Query("SELECT name FROM schema_seeds ORDER BY name")
		if err != nil {
			t.Fatalf("query seed names: %v", err)
		}
		defer rows.Close()

		var actualNames []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("scan seed name: %v", err)
			}
			actualNames = append(actualNames, name)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows error: %v", err)
		}

		expectedNames := []string{
			"database/seeds/customer_module_seed.sql",
			"database/seeds/pune_extended_data.sql",
			"database/seeds/test_data.sql",
		}
		sort.Strings(expectedNames) // schema_seeds returns ORDER BY name

		for i, name := range actualNames {
			if name != expectedNames[i] {
				t.Errorf("I009 FAIL: schema_seeds[%d] = %q, expected %q", i, name, expectedNames[i])
			}
		}
	})

	// I010: Recorded seed checksums equal current canonical seed file checksums
	t.Run("I010_SeedChecksumVerification", func(t *testing.T) {
		rows, err := db.Query("SELECT name, checksum FROM schema_seeds")
		if err != nil {
			t.Fatalf("query seed checksums: %v", err)
		}
		defer rows.Close()

		var storedSeeds []struct {
			name     string
			checksum string
		}
		for rows.Next() {
			var s struct {
				name     string
				checksum string
			}
			if err := rows.Scan(&s.name, &s.checksum); err != nil {
				t.Fatalf("scan seed: %v", err)
			}
			storedSeeds = append(storedSeeds, s)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows error: %v", err)
		}

		for _, ss := range storedSeeds {
			// Determine actual seed file path
			baseName := ss.name
			if idx := strings.LastIndexByte(baseName, '/'); idx >= 0 {
				baseName = baseName[idx+1:]
			}
			seedPath := filepath.Join(seedsDir, baseName)
			content, err := os.ReadFile(seedPath)
			if err != nil {
				t.Fatalf("cannot read seed file %s: %v", seedPath, err)
			}

			expectedChecksum, err := ChecksumSQL(content)
			if err != nil {
				t.Fatalf("ChecksumSQL(%s) failed: %v", baseName, err)
			}

			if ss.checksum != expectedChecksum {
				t.Errorf("I010 FAIL: checksum mismatch for %s: stored=%s actual=%s",
					ss.name, ss.checksum, expectedChecksum)
			}
		}
	})
}
