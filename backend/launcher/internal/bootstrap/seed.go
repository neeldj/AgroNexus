package bootstrap

import (
	"fmt"
	"os"
)

type SeedFile struct {
	Name     string
	FullPath string
}

var CanonicalSeeds = []struct {
	Name string
}{
	{Name: "database/seeds/test_data.sql"},
	{Name: "database/seeds/pune_extended_data.sql"},
	{Name: "database/seeds/customer_module_seed.sql"},
}

var canonicalSeedFilenames = map[string]bool{
	"test_data.sql":            true,
	"pune_extended_data.sql":   true,
	"customer_module_seed.sql": true,
}

func DiscoverSeeds(seedsDir string) ([]SeedFile, error) {
	entries, err := os.ReadDir(seedsDir)
	if err != nil {
		return nil, fmt.Errorf("read seeds directory %s: %w", seedsDir, err)
	}

	fileMap := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !canonicalSeedFilenames[entry.Name()] {
			continue
		}
		fileMap[entry.Name()] = entry.Name()
	}

	var seeds []SeedFile
	for _, cs := range CanonicalSeeds {
		baseName := cs.Name
		if idx := lastIndexByte(baseName, '/'); idx >= 0 {
			baseName = baseName[idx+1:]
		}

		if _, ok := fileMap[baseName]; !ok {
			return nil, fmt.Errorf("canonical seed %s not found in %s", cs.Name, seedsDir)
		}

		seeds = append(seeds, SeedFile{
			Name:     cs.Name,
			FullPath: seedsDir + string(os.PathSeparator) + baseName,
		})
	}

	return seeds, nil
}

func lastIndexByte(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}

type AppliedSeed struct {
	Name     string
	Checksum string
}

func ValidateAppliedSeeds(applied []AppliedSeed, discovered []SeedFile) error {
	if len(applied) != len(CanonicalSeeds) {
		return fmt.Errorf("expected %d applied seeds but found %d", len(CanonicalSeeds), len(applied))
	}

	appliedMap := make(map[string]string)
	for _, a := range applied {
		appliedMap[a.Name] = a.Checksum
	}

	for _, cs := range CanonicalSeeds {
		storedChecksum, ok := appliedMap[cs.Name]
		if !ok {
			return fmt.Errorf("canonical seed %s not found in applied seeds", cs.Name)
		}

		baseName := cs.Name
		if idx := lastIndexByte(baseName, '/'); idx >= 0 {
			baseName = baseName[idx+1:]
		}

		seedPath := ""
		for _, d := range discovered {
			if idx := lastIndexByte(d.Name, '/'); idx >= 0 {
				if d.Name[idx+1:] == baseName {
					seedPath = d.FullPath
					break
				}
			} else if d.Name == baseName {
				seedPath = d.FullPath
			}
		}

		if seedPath == "" {
			return fmt.Errorf("cannot find seed file for %s", cs.Name)
		}

		content, err := os.ReadFile(seedPath)
		if err != nil {
			return fmt.Errorf("cannot read seed file %s: %w", seedPath, err)
		}

		currentChecksum, err := ChecksumSQL(content)
		if err != nil {
			return fmt.Errorf("cannot checksum seed %s: %w", cs.Name, err)
		}

		if storedChecksum != currentChecksum {
			return fmt.Errorf(
				"seed checksum mismatch for %s: stored=%s current=%s",
				cs.Name, storedChecksum, currentChecksum,
			)
		}
	}

	return nil
}

func CheckSeedIntegrity(appliedSeeds []AppliedSeed) error {
	if len(appliedSeeds) != len(CanonicalSeeds) {
		return fmt.Errorf("expected %d seeds records but found %d", len(CanonicalSeeds), len(appliedSeeds))
	}

	appliedNames := make(map[string]bool)
	for _, a := range appliedSeeds {
		appliedNames[a.Name] = true
	}

	for _, cs := range CanonicalSeeds {
		if !appliedNames[cs.Name] {
			return fmt.Errorf("canonical seed %s not recorded in schema_seeds", cs.Name)
		}
	}

	if len(appliedNames) != len(CanonicalSeeds) {
		return fmt.Errorf("unexpected seed records found in schema_seeds")
	}

	return nil
}