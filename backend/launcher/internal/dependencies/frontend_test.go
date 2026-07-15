package dependencies

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMarkerMalformed(t *testing.T) {
	repoRoot := t.TempDir()

	os.MkdirAll(filepath.Join(repoRoot, "frontend", "node_modules"), 0755)
	markerPath := filepath.Join(repoRoot, "frontend", "node_modules", ".dependency-freshness")
	os.WriteFile(markerPath, []byte("not-a-valid-hash"), 0644)

	lockPath := filepath.Join(repoRoot, "frontend", "package-lock.json")
	os.WriteFile(lockPath, []byte("{}"), 0644)

	fresh, err := IsFrontendFresh(repoRoot)
	if err != nil {
		t.Fatalf("IsFrontendFresh failed: %v", err)
	}
	if fresh {
		t.Error("Expected stale due to malformed marker")
	}
}

func TestMarkerMismatch(t *testing.T) {
	repoRoot := t.TempDir()

	os.MkdirAll(filepath.Join(repoRoot, "frontend", "node_modules"), 0755)
	markerPath := filepath.Join(repoRoot, "frontend", "node_modules", ".dependency-freshness")
	wrongHash := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	os.WriteFile(markerPath, []byte(wrongHash+"\n"), 0644)

	lockPath := filepath.Join(repoRoot, "frontend", "package-lock.json")
	os.WriteFile(lockPath, []byte(`{"different": "content"}`), 0644)

	fresh, err := IsFrontendFresh(repoRoot)
	if err != nil {
		t.Fatalf("IsFrontendFresh failed: %v", err)
	}
	if fresh {
		t.Error("Expected stale due to hash mismatch")
	}
}

func TestMarkerValid(t *testing.T) {
	repoRoot := t.TempDir()

	os.MkdirAll(filepath.Join(repoRoot, "frontend", "node_modules"), 0755)
	lockContent := []byte(`{"name": "test", "version": "1.0.0"}`)
	lockPath := filepath.Join(repoRoot, "frontend", "package-lock.json")
	os.WriteFile(lockPath, lockContent, 0644)

	computedHash, err := ComputePackageLockHash(repoRoot)
	if err != nil {
		t.Fatalf("ComputePackageLockHash failed: %v", err)
	}

	markerPath := filepath.Join(repoRoot, "frontend", "node_modules", ".dependency-freshness")
	os.WriteFile(markerPath, []byte(computedHash+"\n"), 0644)

	fresh, err := IsFrontendFresh(repoRoot)
	if err != nil {
		t.Fatalf("IsFrontendFresh failed: %v", err)
	}
	if !fresh {
		t.Error("Expected fresh when marker matches")
	}
}

func TestMarkerNodeModulesAbsent(t *testing.T) {
	repoRoot := t.TempDir()

	os.MkdirAll(filepath.Join(repoRoot, "frontend"), 0755)

	fresh, err := IsFrontendFresh(repoRoot)
	if err != nil {
		t.Fatalf("IsFrontendFresh failed: %v", err)
	}
	if fresh {
		t.Error("Expected stale when node_modules absent")
	}
}

func TestPackageLockHashDeterminism(t *testing.T) {
	repoRoot := t.TempDir()

	lockPath := filepath.Join(repoRoot, "frontend", "package-lock.json")
	os.MkdirAll(filepath.Join(repoRoot, "frontend"), 0755)
	os.WriteFile(lockPath, []byte(`{"lockfileVersion": 2}`), 0644)

	h1, err := ComputePackageLockHash(repoRoot)
	if err != nil {
		t.Fatalf("First ComputePackageLockHash failed: %v", err)
	}
	h2, err := ComputePackageLockHash(repoRoot)
	if err != nil {
		t.Fatalf("Second ComputePackageLockHash failed: %v", err)
	}
	if h1 != h2 {
		t.Errorf("Hash not deterministic: %s vs %s", h1, h2)
	}
}

func TestPackageLockHashLength(t *testing.T) {
	repoRoot := t.TempDir()

	lockPath := filepath.Join(repoRoot, "frontend", "package-lock.json")
	os.MkdirAll(filepath.Join(repoRoot, "frontend"), 0755)
	os.WriteFile(lockPath, []byte("{}"), 0644)

	hash, err := ComputePackageLockHash(repoRoot)
	if err != nil {
		t.Fatalf("ComputePackageLockHash failed: %v", err)
	}
	if len(hash) != 64 {
		t.Errorf("Expected 64-char hash, got %d", len(hash))
	}
}

func TestFreshnessMarkerAtomicWrite(t *testing.T) {
	repoRoot := t.TempDir()

	os.MkdirAll(filepath.Join(repoRoot, "frontend", "node_modules"), 0755)
	markerPath := filepath.Join(repoRoot, "frontend", "node_modules", ".dependency-freshness")
	oldContent := []byte("old-stale-content")
	os.WriteFile(markerPath, oldContent, 0644)

	testHash := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	err := writeFreshnessMarker(repoRoot, testHash)
	if err != nil {
		t.Fatalf("writeFreshnessMarker failed: %v", err)
	}

	content, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatalf("Read marker failed: %v", err)
	}

	expected := testHash + "\n"
	if string(content) != expected {
		t.Errorf("Marker content: got %q, want %q", string(content), expected)
	}
}
