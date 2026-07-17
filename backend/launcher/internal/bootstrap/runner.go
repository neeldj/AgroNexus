package bootstrap

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	launcherdb "github.com/agronexus/launcher/internal/database"
)

type Runner struct {
	DB             *sql.DB
	RepoRoot       string
	MigrationsDir  string
	SeedsDir       string
	ConfirmUpgrade bool
}

func NewRunner(db *sql.DB, repoRoot string) *Runner {
	return &Runner{
		DB:            db,
		RepoRoot:      repoRoot,
		MigrationsDir: repoRoot + string(os.PathSeparator) + "database" + string(os.PathSeparator) + "migrations",
		SeedsDir:      repoRoot + string(os.PathSeparator) + "database" + string(os.PathSeparator) + "seeds",
	}
}

func (r *Runner) BootstrapFresh() error {
	if err := launcherdb.CreateTrackingTables(r.DB); err != nil {
		return fmt.Errorf("create tracking tables: %w", err)
	}

	migrations, err := DiscoverMigrations(r.MigrationsDir)
	if err != nil {
		return fmt.Errorf("discover migrations: %w", err)
	}

	for _, m := range migrations {
		if err := r.executeMigration(m); err != nil {
			return fmt.Errorf("migration %03d: %w", m.Version, err)
		}
	}

	if err := r.executeSeeds(); err != nil {
		return fmt.Errorf("seed execution: %w", err)
	}

	return nil
}

func (r *Runner) executeMigration(m MigrationFile) error {
	content, err := os.ReadFile(m.FullPath)
	if err != nil {
		return fmt.Errorf("read file %s: %w", m.FullPath, err)
	}

	checksum, err := ChecksumSQL(content)
	if err != nil {
		return fmt.Errorf("checksum %s: %w", m.FullPath, err)
	}

	if err := launcherdb.InsertDirtyMigration(r.DB, m.Version, m.Filename, checksum); err != nil {
		return fmt.Errorf("insert dirty marker for version %d: %w", m.Version, err)
	}

	start := time.Now()

	sqlContent := string(content)
	tx, err := r.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction for migration %d: %w", m.Version, err)
	}

	if _, err := tx.Exec(sqlContent); err != nil {
		tx.Rollback()
		return fmt.Errorf("execute migration %d: %w", m.Version, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %d: %w", m.Version, err)
	}

	elapsed := time.Since(start).Milliseconds()

	if err := launcherdb.MarkMigrationComplete(r.DB, m.Version, elapsed); err != nil {
		return fmt.Errorf("mark migration %d complete: %w", m.Version, err)
	}

	return nil
}

func (r *Runner) executeSeeds() error {
	seeds, err := DiscoverSeeds(r.SeedsDir)
	if err != nil {
		return fmt.Errorf("discover seeds: %w", err)
	}

	for _, s := range seeds {
		if err := r.executeSeed(s); err != nil {
			return err
		}
	}

	return nil
}

func (r *Runner) executeSeed(s SeedFile) error {
	content, err := os.ReadFile(s.FullPath)
	if err != nil {
		return fmt.Errorf("read seed %s: %w", s.Name, err)
	}

	checksum, err := ChecksumSQL(content)
	if err != nil {
		return fmt.Errorf("checksum seed %s: %w", s.Name, err)
	}

	sqlContent := strings.TrimSpace(string(content))

	baseName := s.Name
	if idx := strings.LastIndexByte(baseName, '/'); idx >= 0 {
		baseName = baseName[idx+1:]
	}

	var ownsTransaction bool
	if baseName == "customer_module_seed.sql" {
		ownsTransaction = true
	}

	if ownsTransaction {
		if _, err := r.DB.Exec(sqlContent); err != nil {
			return fmt.Errorf("execute seed %s (self-transaction): %w", s.Name, err)
		}
	} else {
		tx, err := r.DB.Begin()
		if err != nil {
			return fmt.Errorf("begin transaction for seed %s: %w", s.Name, err)
		}
		if _, err := tx.Exec(sqlContent); err != nil {
			tx.Rollback()
			return fmt.Errorf("execute seed %s: %w", s.Name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit seed %s: %w", s.Name, err)
		}
	}

	if err := launcherdb.InsertSeedRecord(r.DB, s.Name, checksum); err != nil {
		return fmt.Errorf("record seed %s: %w", s.Name, err)
	}

	return nil
}

func (r *Runner) ApplyPendingUpgrade(currentVersion int) error {
	migrations, err := DiscoverMigrations(r.MigrationsDir)
	if err != nil {
		return fmt.Errorf("discover migrations: %w", err)
	}

	var pending []MigrationFile
	for _, m := range migrations {
		if m.Version > currentVersion {
			pending = append(pending, m)
		}
	}

	if len(pending) == 0 {
		return nil
	}

	// Check 009 gate BEFORE executing any pending migration.
	// This ensures that when 009 is in the pending set and --confirm-upgrade
	// is false, no migration (including 008 from v7) executes before refusal.
	for _, m := range pending {
		if m.Version == 9 && !r.ConfirmUpgrade {
			var pendingVersions []string
			for _, p := range pending {
				pendingVersions = append(pendingVersions, fmt.Sprintf("%03d", p.Version))
			}
			return fmt.Errorf(
				"Migration 009 (populate_coordinates) is pending. This migration overwrites the coordinates "+
					"column for land_plots plot-001 through plot-011. "+
					"To confirm, re-run with --confirm-upgrade. "+
					"Pending migrations: %s.",
				strings.Join(pendingVersions, ", "),
			)
		}
	}

	for _, m := range pending {
		if err := r.executeMigration(m); err != nil {
			return fmt.Errorf("pending migration %03d: %w", m.Version, err)
		}
	}

	return nil
}

func (r *Runner) PerformLegacyAdoption(dbPath string) error {
	missing, err := launcherdb.VerifyCanonicalTables(r.DB)
	if err != nil {
		return fmt.Errorf("verify canonical tables: %w", err)
	}
	if len(missing) > 0 {
		return fmt.Errorf("legacy adoption refused: missing tables: %s", strings.Join(missing, ", "))
	}

	if _, err := r.DB.Exec(launcherdb.CreateLauncherMetadata); err != nil {
		return fmt.Errorf("create launcher_metadata: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if err := launcherdb.InsertMetadata(r.DB, "adoption_type", "legacy"); err != nil {
		return fmt.Errorf("insert adoption_type: %w", err)
	}
	if err := launcherdb.InsertMetadata(r.DB, "adoption_timestamp", now); err != nil {
		return fmt.Errorf("insert adoption_timestamp: %w", err)
	}
	if err := launcherdb.InsertMetadata(r.DB, "migration_provenance", "UNKNOWN"); err != nil {
		return fmt.Errorf("insert migration_provenance: %w", err)
	}
	if err := launcherdb.InsertMetadata(r.DB, "seed_provenance", "UNKNOWN"); err != nil {
		return fmt.Errorf("insert seed_provenance: %w", err)
	}

	tableList := strings.Join(launcherdb.CanonicalTableNames, ",")
	if err := launcherdb.InsertMetadata(r.DB, "schema_checks_passed", tableList); err != nil {
		return fmt.Errorf("insert schema_checks_passed: %w", err)
	}

	return nil
}
