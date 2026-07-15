package database

import (
	"database/sql"
	"os"
	"sort"
)

type DatabaseState int

const (
	DatabaseAbsent           DatabaseState = iota
	DatabaseEmpty                         = iota
	DatabaseLegacyUntracked               = iota
	DatabaseLegacyAdopted                 = iota
	DatabaseCurrent                       = iota
	DatabaseSchemaOutdated                = iota
	DatabaseDirtyMigration                = iota
)

func (s DatabaseState) String() string {
	switch s {
	case DatabaseAbsent:
		return "DATABASE_ABSENT"
	case DatabaseEmpty:
		return "DATABASE_EMPTY"
	case DatabaseLegacyUntracked:
		return "DATABASE_LEGACY_UNTRACKED"
	case DatabaseLegacyAdopted:
		return "DATABASE_LEGACY_ADOPTED"
	case DatabaseCurrent:
		return "DATABASE_CURRENT"
	case DatabaseSchemaOutdated:
		return "DATABASE_SCHEMA_OUTDATED"
	case DatabaseDirtyMigration:
		return "DATABASE_DIRTY_MIGRATION"
	default:
		return "DATABASE_UNKNOWN"
	}
}

type DetectionResult struct {
	State          DatabaseState
	CurrentVersion int
	DirtyVersion   int
}

func DetectState(db *sql.DB, dbPath string) DetectionResult {
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return DetectionResult{State: DatabaseAbsent}
	} else if err != nil {
		return DetectionResult{State: DatabaseAbsent}
	}

	var tableCount int
	err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table'").Scan(&tableCount)
	if err != nil {
		return DetectionResult{State: DatabaseEmpty}
	}
	if tableCount == 0 {
		return DetectionResult{State: DatabaseEmpty}
	}

	var metadataExists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='launcher_metadata')").Scan(&metadataExists)
	if err != nil {
		metadataExists = false
	}

	var migrationsExists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='schema_migrations')").Scan(&migrationsExists)
	if err != nil {
		migrationsExists = false
	}

	if metadataExists && !migrationsExists {
		var adoptionType string
		err = db.QueryRow("SELECT value FROM launcher_metadata WHERE key='adoption_type'").Scan(&adoptionType)
		if err == nil && adoptionType == "legacy" {
			return DetectionResult{State: DatabaseLegacyAdopted}
		}
	}

	if !migrationsExists && !metadataExists && tableCount > 0 {
		return DetectionResult{State: DatabaseLegacyUntracked}
	}

	if migrationsExists {
		var hasDirty bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE dirty=1)").Scan(&hasDirty)
		if err != nil {
			return DetectionResult{State: DatabaseDirtyMigration}
		}
		if hasDirty {
			var dirtyVersion int
			err = db.QueryRow("SELECT version FROM schema_migrations WHERE dirty=1 LIMIT 1").Scan(&dirtyVersion)
			if err != nil {
				dirtyVersion = 0
			}
			return DetectionResult{State: DatabaseDirtyMigration, DirtyVersion: dirtyVersion}
		}

		var maxVersion int
		err = db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE dirty=0").Scan(&maxVersion)
		if err != nil {
			maxVersion = 0
		}

		if maxVersion >= 10 {
			return DetectionResult{State: DatabaseCurrent, CurrentVersion: maxVersion}
		}
		return DetectionResult{State: DatabaseSchemaOutdated, CurrentVersion: maxVersion}
	}

	return DetectionResult{State: DatabaseLegacyUntracked}
}

func (r DetectionResult) IsBootstrapIntegrityFailure(db *sql.DB) bool {
	if r.State != DatabaseCurrent {
		return false
	}

	var seedsTableExists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='schema_seeds')").Scan(&seedsTableExists)
	if err != nil || !seedsTableExists {
		return true
	}

	var seedCount int
	err = db.QueryRow("SELECT count(*) FROM schema_seeds").Scan(&seedCount)
	if err != nil || seedCount != len(CanonicalSeedNames) {
		return true
	}

	rows, err := db.Query("SELECT name FROM schema_seeds ORDER BY name")
	if err != nil {
		return true
	}
	defer rows.Close()

	var actualNames []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return true
		}
		actualNames = append(actualNames, name)
	}
	if rows.Err() != nil {
		return true
	}

	expectedNames := make([]string, len(CanonicalSeedNames))
	copy(expectedNames, CanonicalSeedNames)
	sort.Strings(expectedNames)

	if len(actualNames) != len(expectedNames) {
		return true
	}
	for i, name := range actualNames {
		if name != expectedNames[i] {
			return true
		}
	}

	return false
}
