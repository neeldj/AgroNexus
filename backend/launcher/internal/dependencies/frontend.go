package dependencies

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const FreshnessMarker = "frontend/node_modules/.dependency-freshness"
const PackageLockPath = "frontend/package-lock.json"
const NodeModulesPath = "frontend/node_modules"

func IsFrontendFresh(repoRoot string) (bool, error) {
	nodeModules := filepath.Join(repoRoot, NodeModulesPath)
	markerPath := filepath.Join(repoRoot, FreshnessMarker)
	lockPath := filepath.Join(repoRoot, PackageLockPath)

	if _, err := os.Stat(nodeModules); os.IsNotExist(err) {
		return false, nil
	}

	if _, err := os.Stat(markerPath); os.IsNotExist(err) {
		return false, nil
	}

	markerContent, err := os.ReadFile(markerPath)
	if err != nil {
		return false, nil
	}

	normalizedMarker := strings.TrimSpace(string(markerContent))
	if len(normalizedMarker) != 64 {
		return false, nil
	}
	for _, c := range normalizedMarker {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false, nil
		}
	}

	lockBytes, err := os.ReadFile(lockPath)
	if err != nil {
		return true, fmt.Errorf("package-lock.json not found at %s", lockPath)
	}

	computedHash := sha256.Sum256(lockBytes)
	computedHex := fmt.Sprintf("%x", computedHash)

	if normalizedMarker != computedHex {
		return false, nil
	}

	return true, nil
}

func ComputePackageLockHash(repoRoot string) (string, error) {
	lockPath := filepath.Join(repoRoot, PackageLockPath)
	lockBytes, err := os.ReadFile(lockPath)
	if err != nil {
		return "", fmt.Errorf("read package-lock.json: %w", err)
	}

	hash := sha256.Sum256(lockBytes)
	return fmt.Sprintf("%x", hash), nil
}

func EnsureFrontendDependencies(repoRoot string) error {
	fresh, err := IsFrontendFresh(repoRoot)
	if err != nil {
		return err
	}
	if fresh {
		return nil
	}

	frontendDir := filepath.Join(repoRoot, "frontend")
	cmd := exec.Command("npm", "install")
	cmd.Dir = frontendDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("npm install failed: %w", err)
	}

	hash, err := ComputePackageLockHash(repoRoot)
	if err != nil {
		return fmt.Errorf("compute post-install hash: %w", err)
	}

	if err := writeFreshnessMarker(repoRoot, hash); err != nil {
		return fmt.Errorf("write freshness marker: %w", err)
	}

	return nil
}

func writeFreshnessMarker(repoRoot string, hash string) error {
	markerPath := filepath.Join(repoRoot, FreshnessMarker)
	nodeModules := filepath.Join(repoRoot, NodeModulesPath)

	if err := os.MkdirAll(nodeModules, 0755); err != nil {
		return fmt.Errorf("ensure node_modules exists: %w", err)
	}

	tmpFile := markerPath + ".tmp"
	if err := os.WriteFile(tmpFile, []byte(hash+"\n"), 0644); err != nil {
		return fmt.Errorf("write temp marker: %w", err)
	}

	if err := os.Rename(tmpFile, markerPath); err != nil {
		os.Remove(tmpFile)
		return fmt.Errorf("rename marker: %w", err)
	}

	return nil
}
