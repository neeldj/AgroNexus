package database

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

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

func TestDetectState_EmptyDatabase(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	result := DetectState(db, path)
	if result.State != DatabaseEmpty {
		t.Errorf("Expected DatabaseEmpty, got %s", result.State)
	}
}

func TestDetectState_Absent(t *testing.T) {
	result := DetectState(nil, "nonexistent.db")
	if result.State != DatabaseAbsent {
		t.Errorf("Expected DatabaseAbsent, got %s", result.State)
	}
}

func TestDetectState_LegacyUntracked(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY)")
	db.Exec("CREATE TABLE farmers (id INTEGER PRIMARY KEY)")

	result := DetectState(db, path)
	if result.State != DatabaseLegacyUntracked {
		t.Errorf("Expected DatabaseLegacyUntracked, got %s", result.State)
	}
}

func TestDetectState_LegacyAdopted(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY)")
	db.Exec(CreateLauncherMetadata)
	db.Exec("INSERT INTO launcher_metadata (key, value) VALUES ('adoption_type', 'legacy')")

	result := DetectState(db, path)
	if result.State != DatabaseLegacyAdopted {
		t.Errorf("Expected DatabaseLegacyAdopted, got %s", result.State)
	}
}

func TestBootstrapIntegrityFailure_MissingSeedsTable(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (10, '010_test.sql', 'abc', '2024-01-01T00:00:00Z', 100, 0)")

	result := DetectState(db, path)
	if result.State != DatabaseCurrent {
		t.Errorf("Expected DatabaseCurrent, got %s", result.State)
	}

	isIntegrityFailure := result.IsBootstrapIntegrityFailure(db)
	if !isIntegrityFailure {
		t.Error("Expected bootstrap integrity failure when schema_seeds missing")
	}
}

func TestBootstrapIntegrityFailure_IncompleteSeeds(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (10, '010_test.sql', 'abc', '2024-01-01T00:00:00Z', 100, 0)")
	db.Exec(CreateSchemaSeeds)
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('test_data.sql', 'abc', '2024-01-01T00:00:00Z')")

	result := DetectState(db, path)
	if result.State != DatabaseCurrent {
		t.Errorf("Expected DatabaseCurrent, got %s", result.State)
	}

	isIntegrityFailure := result.IsBootstrapIntegrityFailure(db)
	if !isIntegrityFailure {
		t.Error("Expected bootstrap integrity failure when only 1 of 3 seeds recorded")
	}
}

func TestCanonicalTablesVerification(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	for _, name := range CanonicalTableNames {
		_, err := db.Exec("CREATE TABLE " + name + " (id INTEGER PRIMARY KEY)")
		if err != nil {
			t.Fatalf("Create table %s: %v", name, err)
		}
	}

	missing, err := VerifyCanonicalTables(db)
	if err != nil {
		t.Fatalf("VerifyCanonicalTables: %v", err)
	}
	if len(missing) > 0 {
		t.Errorf("Missing tables: %v", missing)
	}
}

func TestCanonicalTablesMissing(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY)")

	missing, err := VerifyCanonicalTables(db)
	if err != nil {
		t.Fatalf("VerifyCanonicalTables: %v", err)
	}
	if len(missing) == 0 {
		t.Error("Expected missing tables, got none")
	}
}

func TestBootstrapIntegrityFailure_WrongSeedNames(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (10, '010_test.sql', 'abc', '2024-01-01T00:00:00Z', 100, 0)")
	db.Exec(CreateSchemaSeeds)
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/wrong_seed.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/test_data.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/pune_extended_data.sql', 'abc', '2024-01-01T00:00:00Z')")

	result := DetectState(db, path)
	if result.State != DatabaseCurrent {
		t.Errorf("Expected DatabaseCurrent, got %s", result.State)
	}

	isIntegrityFailure := result.IsBootstrapIntegrityFailure(db)
	if !isIntegrityFailure {
		t.Error("Expected bootstrap integrity failure when one seed name is wrong (customer_module not present, wrong_seed present)")
	}
}

func TestBootstrapIntegrityFailure_ExtraSeedRow(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (10, '010_test.sql', 'abc', '2024-01-01T00:00:00Z', 100, 0)")
	db.Exec(CreateSchemaSeeds)
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/test_data.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/pune_extended_data.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/customer_module_seed.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/extra_seed.sql', 'abc', '2024-01-01T00:00:00Z')")

	result := DetectState(db, path)
	if result.State != DatabaseCurrent {
		t.Errorf("Expected DatabaseCurrent, got %s", result.State)
	}

	isIntegrityFailure := result.IsBootstrapIntegrityFailure(db)
	if !isIntegrityFailure {
		t.Error("Expected bootstrap integrity failure when extra seed row exists")
	}
}

func TestBootstrapIntegrityFailure_AllCorrect(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (10, '010_test.sql', 'abc', '2024-01-01T00:00:00Z', 100, 0)")
	db.Exec(CreateSchemaSeeds)
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/test_data.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/pune_extended_data.sql', 'abc', '2024-01-01T00:00:00Z')")
	db.Exec("INSERT INTO schema_seeds (name, checksum, applied_at) VALUES ('database/seeds/customer_module_seed.sql', 'abc', '2024-01-01T00:00:00Z')")

	result := DetectState(db, path)
	if result.State != DatabaseCurrent {
		t.Errorf("Expected DatabaseCurrent, got %s", result.State)
	}

	isIntegrityFailure := result.IsBootstrapIntegrityFailure(db)
	if isIntegrityFailure {
		t.Error("Expected NO bootstrap integrity failure when all 3 canonical seed identities are present")
	}
}

func TestDirtyMigrationDetection(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (5, '005_test.sql', 'abc', '2024-01-01T00:00:00Z', 0, 1)")

	result := DetectState(db, path)
	if result.State != DatabaseDirtyMigration {
		t.Errorf("Expected DatabaseDirtyMigration, got %s", result.State)
	}
	if result.DirtyVersion != 5 {
		t.Errorf("Expected DirtyVersion 5, got %d", result.DirtyVersion)
	}
}

func TestSchemaOutdatedDetection(t *testing.T) {
	db, path := openTestDB(t)
	defer db.Close()
	defer os.Remove(path)

	db.Exec(CreateSchemaMigrations)
	for v := 1; v <= 7; v++ {
		db.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at, execution_time_ms, dirty) VALUES (?, ?, 'abc', '2024-01-01T00:00:00Z', 100, 0)", v, "test.sql")
	}

	result := DetectState(db, path)
	if result.State != DatabaseSchemaOutdated {
		t.Errorf("Expected DatabaseSchemaOutdated, got %s", result.State)
	}
	if result.CurrentVersion != 7 {
		t.Errorf("Expected CurrentVersion 7, got %d", result.CurrentVersion)
	}
}
