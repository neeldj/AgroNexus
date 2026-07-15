package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalSeedsDeclaredOrder(t *testing.T) {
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
}

func TestCanonicalSeedsNotAlphabetical(t *testing.T) {
	if len(CanonicalSeeds) < 2 {
		t.Fatal("Need at least 2 seeds to test ordering")
	}

	expectedFirst := "database/seeds/test_data.sql"
	if CanonicalSeeds[0].Name != expectedFirst {
		t.Errorf("CanonicalSeeds[0] = %q, expected %q (proves alphabetical sort is NOT applied)", CanonicalSeeds[0].Name, expectedFirst)
	}

	alphabeticallyFirst := "database/seeds/customer_module_seed.sql"
	if CanonicalSeeds[0].Name == alphabeticallyFirst {
		t.Error("Alphabetical ordering is STILL applied: customer_module_seed.sql is first")
	}
}

func TestDiscoverSeeds_ReturnsExactCanonicalOrder(t *testing.T) {
	dir := t.TempDir()

	seedFiles := []string{"test_data.sql", "pune_extended_data.sql", "customer_module_seed.sql"}
	for _, f := range seedFiles {
		err := os.WriteFile(filepath.Join(dir, f), []byte("SELECT 1;"), 0644)
		if err != nil {
			t.Fatalf("WriteFile %s: %v", f, err)
		}
	}

	seeds, err := DiscoverSeeds(dir)
	if err != nil {
		t.Fatalf("DiscoverSeeds failed: %v", err)
	}

	if len(seeds) != 3 {
		t.Fatalf("Expected 3 seeds, got %d", len(seeds))
	}

	expectedNames := []string{
		"database/seeds/test_data.sql",
		"database/seeds/pune_extended_data.sql",
		"database/seeds/customer_module_seed.sql",
	}
	for i, s := range seeds {
		if s.Name != expectedNames[i] {
			t.Errorf("seeds[%d].Name = %q, expected %q", i, s.Name, expectedNames[i])
		}
	}
}

func TestDiscoverSeeds_OrderDeterministic(t *testing.T) {
	dir := t.TempDir()

	seedFiles := []string{"test_data.sql", "pune_extended_data.sql", "customer_module_seed.sql"}
	for _, f := range seedFiles {
		err := os.WriteFile(filepath.Join(dir, f), []byte("SELECT 1;"), 0644)
		if err != nil {
			t.Fatalf("WriteFile %s: %v", f, err)
		}
	}

	for run := 0; run < 10; run++ {
		seeds, err := DiscoverSeeds(dir)
		if err != nil {
			t.Fatalf("DiscoverSeeds failed on run %d: %v", run, err)
		}
		if len(seeds) != 3 {
			t.Fatalf("Run %d: expected 3 seeds, got %d", run, len(seeds))
		}
		if seeds[0].Name != "database/seeds/test_data.sql" {
			t.Errorf("Run %d: first seed is %q, expected test_data.sql", run, seeds[0].Name)
		}
	}
}
