package database

import (
	"database/sql"
	"fmt"
	"time"
)

const CreateSchemaMigrations = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL,
    execution_time_ms INTEGER NOT NULL,
    dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
);`

const CreateSchemaSeeds = `CREATE TABLE IF NOT EXISTS schema_seeds (
    name TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL
);`

const CreateLauncherMetadata = `CREATE TABLE IF NOT EXISTS launcher_metadata (
    key TEXT PRIMARY KEY,
    value TEXT
);`

type MigrationRecord struct {
	Version        int
	Name           string
	Checksum       string
	AppliedAt      string
	ExecutionTimeMs int
	Dirty          bool
}

type SeedRecord struct {
	Name      string
	Checksum  string
	AppliedAt string
}

func CreateTrackingTables(db *sql.DB) error {
	if _, err := db.Exec(CreateSchemaMigrations); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	if _, err := db.Exec(CreateSchemaSeeds); err != nil {
		return fmt.Errorf("create schema_seeds: %w", err)
	}
	return nil
}

func GetAppliedMigrations(db *sql.DB) ([]MigrationRecord, error) {
	rows, err := db.Query("SELECT version, name, checksum, applied_at, execution_time_ms, dirty FROM schema_migrations ORDER BY version ASC")
	if err != nil {
		return nil, fmt.Errorf("query migrations: %w", err)
	}
	defer rows.Close()

	var records []MigrationRecord
	for rows.Next() {
		var r MigrationRecord
		if err := rows.Scan(&r.Version, &r.Name, &r.Checksum, &r.AppliedAt, &r.ExecutionTimeMs, &r.Dirty); err != nil {
			return nil, fmt.Errorf("scan migration: %w", err)
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func GetAppliedSeeds(db *sql.DB) ([]SeedRecord, error) {
	rows, err := db.Query("SELECT name, checksum, applied_at FROM schema_seeds ORDER BY name ASC")
	if err != nil {
		return nil, fmt.Errorf("query seeds: %w", err)
	}
	defer rows.Close()

	var records []SeedRecord
	for rows.Next() {
		var r SeedRecord
		if err := rows.Scan(&r.Name, &r.Checksum, &r.AppliedAt); err != nil {
			return nil, fmt.Errorf("scan seed: %w", err)
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func InsertDirtyMigration(db *sql.DB, version int, name, checksum string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(
		"INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, ?, ?, 0, 1)",
		version, name, checksum, now,
	)
	return err
}

func MarkMigrationComplete(db *sql.DB, version int, executionTimeMs int64) error {
	_, err := db.Exec(
		"UPDATE schema_migrations SET execution_time_ms=?, dirty=0 WHERE version=?",
		executionTimeMs, version,
	)
	return err
}

func GetMaxCleanMigrationVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&version)
	return version, err
}

func InsertSeedRecord(db *sql.DB, name, checksum string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(
		"INSERT INTO schema_seeds (name, checksum, applied_at) VALUES (?, ?, ?)",
		name, checksum, now,
	)
	return err
}

type LauncherMetadataRow struct {
	Key   string
	Value string
}

func InsertMetadata(db *sql.DB, key, value string) error {
	_, err := db.Exec(
		"INSERT INTO launcher_metadata (key, value) VALUES (?, ?)",
		key, value,
	)
	return err
}

var CanonicalSeedNames = []string{
	"database/seeds/test_data.sql",
	"database/seeds/pune_extended_data.sql",
	"database/seeds/customer_module_seed.sql",
}

var CanonicalTableNames = []string{
	"users", "otps", "refresh_tokens", "farmers", "land_plots",
	"policies", "reports", "claims", "claim_documents",
	"policy_change_requests", "policy_cancellation_requests",
	"profile_update_requests", "notifications",
}

func VerifyCanonicalTables(db *sql.DB) ([]string, error) {
	var missing []string
	for _, name := range CanonicalTableNames {
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)", name).Scan(&exists)
		if err != nil || !exists {
			missing = append(missing, name)
		}
	}
	return missing, nil
}
