package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestParseNumericPrefix(t *testing.T) {
	tests := []struct {
		filename string
		expected int
		wantErr  bool
	}{
		{"001_create_users.sql", 1, false},
		{"010_customer_module_schema.sql", 10, false},
		{"abc.sql", 0, true},
		{"", 0, true},
		{"001.sql", 1, false},
	}
	for _, tt := range tests {
		v, err := parseNumericPrefix(tt.filename)
		if tt.wantErr && err == nil {
			t.Errorf("parseNumericPrefix(%q) expected error", tt.filename)
		}
		if !tt.wantErr && v != tt.expected {
			t.Errorf("parseNumericPrefix(%q) = %d, want %d", tt.filename, v, tt.expected)
		}
	}
}

func TestValidateMigrationSequence_Complete(t *testing.T) {
	migrations := []MigrationFile{
		{Version: 1, Filename: "001_test.sql"},
		{Version: 2, Filename: "002_test.sql"},
		{Version: 3, Filename: "003_test.sql"},
		{Version: 4, Filename: "004_test.sql"},
		{Version: 5, Filename: "005_test.sql"},
		{Version: 6, Filename: "006_test.sql"},
		{Version: 7, Filename: "007_test.sql"},
		{Version: 8, Filename: "008_test.sql"},
		{Version: 9, Filename: "009_test.sql"},
		{Version: 10, Filename: "010_test.sql"},
	}
	err := validateMigrationSequence(migrations)
	if err != nil {
		t.Errorf("Expected no error for complete sequence, got: %v", err)
	}
}

func TestValidateMigrationSequence_Gap(t *testing.T) {
	migrations := []MigrationFile{
		{Version: 1, Filename: "001_test.sql"},
		{Version: 2, Filename: "002_test.sql"},
		{Version: 4, Filename: "004_test.sql"},
	}
	err := validateMigrationSequence(migrations)
	if err == nil {
		t.Error("Expected error for sequence gap, got nil")
	}
}

func TestValidateMigrationSequence_Duplicate(t *testing.T) {
	_, err := DiscoverMigrations("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent directory")
	}
}

func TestDuplicateMigrationRejection(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "001_first.sql"), []byte("SELECT 1;"), 0644)
	os.WriteFile(filepath.Join(dir, "001_second.sql"), []byte("SELECT 2;"), 0644)
	os.WriteFile(filepath.Join(dir, "002_third.sql"), []byte("SELECT 3;"), 0644)

	_, err := DiscoverMigrations(dir)
	if err == nil {
		t.Error("Expected error for duplicate migration numbers")
	}
}

func TestMissingMigrationRejection(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "001_first.sql"), []byte("SELECT 1;"), 0644)
	os.WriteFile(filepath.Join(dir, "002_second.sql"), []byte("SELECT 2;"), 0644)
	os.WriteFile(filepath.Join(dir, "004_fourth.sql"), []byte("SELECT 4;"), 0644)

	_, err := DiscoverMigrations(dir)
	if err == nil {
		t.Error("Expected error for missing migration numbers")
	}
}

func TestMigrationOrdering(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "003_third.sql"), []byte("SELECT 3;"), 0644)
	os.WriteFile(filepath.Join(dir, "001_first.sql"), []byte("SELECT 1;"), 0644)
	os.WriteFile(filepath.Join(dir, "002_second.sql"), []byte("SELECT 2;"), 0644)
	os.WriteFile(filepath.Join(dir, "010_tenth.sql"), []byte("SELECT 10;"), 0644)
	os.WriteFile(filepath.Join(dir, "004_fourth.sql"), []byte("SELECT 4;"), 0644)
	os.WriteFile(filepath.Join(dir, "005_fifth.sql"), []byte("SELECT 5;"), 0644)
	os.WriteFile(filepath.Join(dir, "006_sixth.sql"), []byte("SELECT 6;"), 0644)
	os.WriteFile(filepath.Join(dir, "007_seventh.sql"), []byte("SELECT 7;"), 0644)
	os.WriteFile(filepath.Join(dir, "008_eighth.sql"), []byte("SELECT 8;"), 0644)
	os.WriteFile(filepath.Join(dir, "009_ninth.sql"), []byte("SELECT 9;"), 0644)

	migrations, err := DiscoverMigrations(dir)
	if err != nil {
		t.Fatalf("DiscoverMigrations failed: %v", err)
	}

	if len(migrations) != 10 {
		t.Fatalf("Expected 10 migrations, got %d", len(migrations))
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	for i, m := range migrations {
		if m.Version != i+1 {
			t.Errorf("Migration at index %d has version %d, expected %d", i, m.Version, i+1)
		}
	}
}

func TestValidateAppliedMigrations_NameMismatch(t *testing.T) {
	applied := []AppliedMigration{
		{Version: 1, Name: "001_wrong.sql", Checksum: "abc", Dirty: false},
	}
	discovered := []MigrationFile{
		{Version: 1, Filename: "001_right.sql"},
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err == nil {
		t.Error("Expected error for name mismatch, got nil")
	}
}

func TestMigrationHistoryGap(t *testing.T) {
	applied := []AppliedMigration{
		{Version: 1, Name: "001_test.sql", Checksum: "abc", Dirty: false},
		{Version: 3, Name: "003_test.sql", Checksum: "def", Dirty: false},
	}
	discovered := []MigrationFile{
		{Version: 1, Filename: "001_test.sql"},
		{Version: 2, Filename: "002_test.sql"},
		{Version: 3, Filename: "003_test.sql"},
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err == nil {
		t.Error("Expected error for history gap (missing version 2), got nil")
	}
}

func TestMigrationGap_Missing1(t *testing.T) {
	applied := []AppliedMigration{
		{Version: 2, Name: "002_test.sql", Checksum: "abc", Dirty: false},
		{Version: 3, Name: "003_test.sql", Checksum: "def", Dirty: false},
	}
	discovered := []MigrationFile{
		{Version: 1, Filename: "001_test.sql"},
		{Version: 2, Filename: "002_test.sql"},
		{Version: 3, Filename: "003_test.sql"},
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err == nil {
		t.Error("Expected error for gap: missing version 1, got nil")
	}
}

func TestMigrationGap_1to5Valid(t *testing.T) {
	dir := t.TempDir()
	var applied []AppliedMigration
	var discovered []MigrationFile
	for i := 1; i <= 5; i++ {
		fname := fmt.Sprintf("%03d_test.sql", i)
		fpath := filepath.Join(dir, fname)
		os.WriteFile(fpath, []byte(fmt.Sprintf("SELECT %d;", i)), 0644)
		checksum, _ := ChecksumSQL([]byte(fmt.Sprintf("SELECT %d;", i)))
		applied = append(applied, AppliedMigration{Version: i, Name: fname, Checksum: checksum, Dirty: false})
		discovered = append(discovered, MigrationFile{Version: i, Filename: fname, FullPath: fpath})
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err != nil {
		t.Errorf("Expected no error for contiguous 1-5, got: %v", err)
	}
}

func TestMigrationGap_1to8Valid(t *testing.T) {
	dir := t.TempDir()
	var applied []AppliedMigration
	var discovered []MigrationFile
	for i := 1; i <= 8; i++ {
		fname := fmt.Sprintf("%03d_test.sql", i)
		fpath := filepath.Join(dir, fname)
		os.WriteFile(fpath, []byte(fmt.Sprintf("SELECT %d;", i)), 0644)
		checksum, _ := ChecksumSQL([]byte(fmt.Sprintf("SELECT %d;", i)))
		applied = append(applied, AppliedMigration{Version: i, Name: fname, Checksum: checksum, Dirty: false})
		discovered = append(discovered, MigrationFile{Version: i, Filename: fname, FullPath: fpath})
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err != nil {
		t.Errorf("Expected no error for contiguous 1-8, got: %v", err)
	}
}

func TestMigrationGap_1to10Valid(t *testing.T) {
	dir := t.TempDir()
	var applied []AppliedMigration
	var discovered []MigrationFile
	for i := 1; i <= 10; i++ {
		fname := fmt.Sprintf("%03d_test.sql", i)
		fpath := filepath.Join(dir, fname)
		os.WriteFile(fpath, []byte(fmt.Sprintf("SELECT %d;", i)), 0644)
		checksum, _ := ChecksumSQL([]byte(fmt.Sprintf("SELECT %d;", i)))
		applied = append(applied, AppliedMigration{Version: i, Name: fname, Checksum: checksum, Dirty: false})
		discovered = append(discovered, MigrationFile{Version: i, Filename: fname, FullPath: fpath})
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err != nil {
		t.Errorf("Expected no error for contiguous 1-10, got: %v", err)
	}
}

func TestMigrationGap_1to5and7(t *testing.T) {
	applied := []AppliedMigration{
		{Version: 1, Name: "001_test.sql", Checksum: "abc", Dirty: false},
		{Version: 2, Name: "002_test.sql", Checksum: "abc", Dirty: false},
		{Version: 3, Name: "003_test.sql", Checksum: "abc", Dirty: false},
		{Version: 4, Name: "004_test.sql", Checksum: "abc", Dirty: false},
		{Version: 5, Name: "005_test.sql", Checksum: "abc", Dirty: false},
		{Version: 7, Name: "007_test.sql", Checksum: "abc", Dirty: false},
	}
	discovered := []MigrationFile{
		{Version: 1, Filename: "001_test.sql"},
		{Version: 2, Filename: "002_test.sql"},
		{Version: 3, Filename: "003_test.sql"},
		{Version: 4, Filename: "004_test.sql"},
		{Version: 5, Filename: "005_test.sql"},
		{Version: 6, Filename: "006_test.sql"},
		{Version: 7, Filename: "007_test.sql"},
	}
	err := ValidateAppliedMigrations(applied, discovered)
	if err == nil {
		t.Error("Expected error for gap: missing version 6 below highest applied (7), got nil")
	}
}
