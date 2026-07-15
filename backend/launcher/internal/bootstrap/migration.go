package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type MigrationFile struct {
	Version   int
	Filename  string
	FullPath  string
}

const CanonicalMinVersion = 1
const CanonicalMaxVersion = 10

func DiscoverMigrations(migrationsDir string) ([]MigrationFile, error) {
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("read migrations directory %s: %w", migrationsDir, err)
	}

	var migrations []MigrationFile
	seen := make(map[int]string)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version, err := parseNumericPrefix(entry.Name())
		if err != nil {
			continue
		}

		if existing, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate migration number %03d: %s and %s", version, existing, entry.Name())
		}
		seen[version] = entry.Name()

		migrations = append(migrations, MigrationFile{
			Version:  version,
			Filename: entry.Name(),
			FullPath: filepath.Join(migrationsDir, entry.Name()),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	if err := validateMigrationSequence(migrations); err != nil {
		return nil, err
	}

	return migrations, nil
}

func parseNumericPrefix(filename string) (int, error) {
	base := strings.TrimSuffix(filename, ".sql")
	parts := strings.SplitN(base, "_", 2)
	if len(parts) == 0 {
		return 0, fmt.Errorf("no prefix in %s", filename)
	}

	version, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("unparseable numeric prefix in %s: %w", filename, err)
	}

	return version, nil
}

func validateMigrationSequence(migrations []MigrationFile) error {
	if len(migrations) == 0 {
		return fmt.Errorf("no migration files found")
	}

	for i, m := range migrations {
		expected := CanonicalMinVersion + i
		if m.Version != expected {
			return fmt.Errorf("migration sequence gap or mismatch: expected version %d but found version %d (%s)", expected, m.Version, m.Filename)
		}
	}

	lastVersion := migrations[len(migrations)-1].Version
	if lastVersion != CanonicalMaxVersion {
		return fmt.Errorf("migration sequence incomplete: last version is %d but canonical maximum is %d", lastVersion, CanonicalMaxVersion)
	}

	return nil
}

func ValidateAppliedMigrations(applied []AppliedMigration, discovered []MigrationFile) error {
	appliedMap := make(map[int]AppliedMigration)
	for _, a := range applied {
		appliedMap[a.Version] = a
	}

	if len(applied) > 0 {
		maxVersion := 0
		for _, a := range applied {
			if a.Version > maxVersion {
				maxVersion = a.Version
			}
		}

		for v := CanonicalMinVersion; v <= maxVersion; v++ {
			if _, ok := appliedMap[v]; !ok {
				return fmt.Errorf(
					"applied migration history is non-contiguous: version %d is missing between version 1 and %d",
					v, maxVersion,
				)
			}
		}
	}

	for _, d := range discovered {
		a, ok := appliedMap[d.Version]
		if !ok {
			continue
		}

		expectedName := d.Filename
		if a.Name != expectedName {
			return fmt.Errorf("migration name mismatch for version %d: recorded %q, expected %q", d.Version, a.Name, expectedName)
		}

		content, err := os.ReadFile(d.FullPath)
		if err != nil {
			return fmt.Errorf("cannot read migration file %s: %w", d.FullPath, err)
		}

		currentChecksum, err := ChecksumSQL(content)
		if err != nil {
			return fmt.Errorf("cannot checksum migration %s: %w", d.FullPath, err)
		}

		if a.Checksum != currentChecksum {
			return fmt.Errorf(
				"migration checksum mismatch for version %d (%s): stored=%s current=%s",
				d.Version, expectedName, a.Checksum, currentChecksum,
			)
		}
	}

	return nil
}

type AppliedMigration struct {
	Version  int
	Name     string
	Checksum string
	Dirty    bool
}
