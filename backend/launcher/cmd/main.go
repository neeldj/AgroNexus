package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/agronexus/launcher/internal/bootstrap"
	"github.com/agronexus/launcher/internal/database"
	"github.com/agronexus/launcher/internal/dependencies"
	"github.com/agronexus/launcher/internal/process"
	"github.com/agronexus/launcher/internal/readiness"
	_ "github.com/mattn/go-sqlite3"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitDirty   = 2
)

func main() {
	os.Exit(run())
}

func run() int {
	reset := flag.Bool("reset", false, "Destroy existing database and perform fresh bootstrap")
	adoptLegacy := flag.Bool("adopt-legacy", false, "Adopt a legacy (pre-launcher) database with UNKNOWN provenance")
	confirmUpgrade := flag.Bool("confirm-upgrade", false, "Confirm migration upgrade including 009 coordinate overwrite")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags]\n\nFlags:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() > 0 {
		log.Printf("Unknown argument: %s", flag.Arg(0))
		flag.Usage()
		return exitFailure
	}

	if *reset && *adoptLegacy {
		log.Println("--reset and --adopt-legacy are contradictory. Choose one.")
		return exitFailure
	}

	repoRoot, err := findRepoRoot()
	if err != nil {
		log.Printf("Cannot find repository root: %v", err)
		return exitFailure
	}
	log.Printf("Repository root: %s", repoRoot)

	if err := validatePrerequisites(); err != nil {
		log.Printf("Prerequisite validation failed: %v", err)
		return exitFailure
	}

	readinessTimeout := loadReadinessTimeout()
	if readinessTimeout < 0 {
		return exitFailure
	}

	dbPath := filepath.Join(repoRoot, "agri-insurance.db")
	log.Printf("Database path: %s", dbPath)

	if *reset {
		log.Println("--reset: removing existing database...")
		os.Remove(dbPath)
		os.Remove(dbPath + "-wal")
		os.Remove(dbPath + "-shm")
		log.Println("Database removed.")
	}

	db, err := openBootstrapDB(dbPath)
	if err != nil {
		db = nil
	}

	state := database.DatabaseAbsent
	stateResult := database.DetectionResult{}
	if db != nil {
		stateResult = database.DetectState(db, dbPath)
		state = stateResult.State
	}
	log.Printf("Database state: %s", state)

	switch state {
	case database.DatabaseAbsent:
		if *adoptLegacy {
			log.Println("Cannot adopt legacy: database does not exist.")
			if db != nil {
				db.Close()
			}
			return exitFailure
		}
		if err := ensureDBAndClose(&db, dbPath); err != nil {
			log.Printf("Failed to create database: %v", err)
			return exitFailure
		}
		if err := performFreshBootstrap(repoRoot, dbPath); err != nil {
			log.Printf("Fresh bootstrap failed: %v", err)
			return exitFailure
		}
		if db != nil {
			db.Close()
		}

	case database.DatabaseEmpty:
		if *adoptLegacy {
			log.Println("Cannot adopt legacy: database is empty.")
			if db != nil {
				db.Close()
			}
			return exitFailure
		}
		if db != nil {
			db.Close()
		}
		if err := performFreshBootstrap(repoRoot, dbPath); err != nil {
			log.Printf("Fresh bootstrap failed: %v", err)
			return exitFailure
		}

	case database.DatabaseLegacyUntracked:
		if db != nil {
			db.Close()
		}
		if *reset {
			if err := performFreshBootstrap(repoRoot, dbPath); err != nil {
				log.Printf("Fresh bootstrap after reset failed: %v", err)
				return exitFailure
			}
		} else if *adoptLegacy {
			if err := performLegacyAdoption(repoRoot, dbPath); err != nil {
				log.Printf("Legacy adoption failed: %v", err)
				return exitFailure
			}
		} else {
			log.Println("Legacy untracked database detected. This database was created by a pre-launcher script.")
			log.Println("Use --reset to destroy and re-bootstrap, or --adopt-legacy to adopt with provenance=UNKNOWN.")
			return exitFailure
		}

	case database.DatabaseLegacyAdopted:
		if db != nil {
			db.Close()
		}
		if *reset {
			os.Remove(dbPath)
			os.Remove(dbPath + "-wal")
			os.Remove(dbPath + "-shm")
			if err := performFreshBootstrap(repoRoot, dbPath); err != nil {
				log.Printf("Fresh bootstrap after reset failed: %v", err)
				return exitFailure
			}
		} else {
			log.Println("WARNING: Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN")
			log.Println("Starting services with legacy adopted database (zero migration/seed SQL executed)")
		}

	case database.DatabaseDirtyMigration:
		if db != nil {
			db.Close()
		}
		dirtyVersion := stateResult.DirtyVersion
		log.Printf("Migration %d is marked dirty. Manual intervention required. "+
			"The migration may have failed partway. Manual database recovery is needed.", dirtyVersion)
		return exitDirty

	case database.DatabaseCurrent:
		if db == nil {
			log.Println("Cannot validate current database state: connection lost")
			return exitFailure
		}

		integrityRunner := bootstrap.NewRunner(db, repoRoot)

		appliedMigrations, getMigErr := getAppliedMigrationRecords(db)
		if getMigErr != nil {
			db.Close()
			log.Printf("Cannot read applied migrations: %v", getMigErr)
			return exitFailure
		}

		discoveredMigrations, discMigErr := bootstrap.DiscoverMigrations(integrityRunner.MigrationsDir)
		if discMigErr != nil {
			db.Close()
			log.Printf("Migration discovery for integrity check failed: %v", discMigErr)
			return exitFailure
		}

		if err := bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations); err != nil {
			db.Close()
			log.Printf("MIGRATION INTEGRITY FAILURE: %v", err)
			log.Println("This database is not DATABASE_CURRENT. Use --reset for fresh canonical bootstrap.")
			return exitFailure
		}

		discoveredSeeds, discErr := bootstrap.DiscoverSeeds(integrityRunner.SeedsDir)
		if discErr != nil {
			db.Close()
			log.Printf("Seed discovery for integrity check failed: %v", discErr)
			return exitFailure
		}

		appliedSeedRecords, getErr := database.GetAppliedSeeds(db)
		if getErr != nil {
			db.Close()
			log.Printf("Cannot read applied seeds: %v", getErr)
			return exitFailure
		}

		var appliedSeeds []bootstrap.AppliedSeed
		for _, s := range appliedSeedRecords {
			appliedSeeds = append(appliedSeeds, bootstrap.AppliedSeed{Name: s.Name, Checksum: s.Checksum})
		}

		if err := bootstrap.ValidateAppliedSeeds(appliedSeeds, discoveredSeeds); err != nil {
			db.Close()
			log.Printf("BOOTSTRAP INTEGRITY FAILURE: %v", err)
			log.Println("This database is not DATABASE_CURRENT. Use --reset for fresh canonical bootstrap.")
			return exitFailure
		}

		isIntegrityFailure := stateResult.IsBootstrapIntegrityFailure(db)
		db.Close()

		if isIntegrityFailure {
			log.Println("BOOTSTRAP INTEGRITY FAILURE: schema_migrations reaches version 010 but " +
				"schema_seeds is absent, incomplete, or checksum-mismatched.")
			log.Println("This database is not DATABASE_CURRENT. Use --reset for fresh canonical bootstrap.")
			return exitFailure
		}
		log.Println("Database is current (migration 010). Starting services.")

	case database.DatabaseSchemaOutdated:
		if db == nil {
			log.Println("Cannot validate schema outdated state: connection lost")
			return exitFailure
		}

		appliedMigrations, err := getAppliedMigrationRecords(db)
		if err != nil {
			db.Close()
			log.Printf("Cannot read applied migrations: %v", err)
			return exitFailure
		}

		runner := bootstrap.NewRunner(db, repoRoot)
		discoveredMigrations, discErr := bootstrap.DiscoverMigrations(runner.MigrationsDir)
		if discErr != nil {
			db.Close()
			log.Printf("Migration discovery failed: %v", discErr)
			return exitFailure
		}

		validateErr := bootstrap.ValidateAppliedMigrations(appliedMigrations, discoveredMigrations)
		if validateErr != nil {
			db.Close()
			log.Printf("Migration history validation failed: %v", validateErr)
			return exitFailure
		}

		currentVersion, err := database.GetMaxCleanMigrationVersion(db)
		if err != nil {
			db.Close()
			log.Printf("Cannot get current migration version: %v", err)
			return exitFailure
		}
		runner.ConfirmUpgrade = *confirmUpgrade
		if err := runner.ApplyPendingUpgrade(currentVersion); err != nil {
			if strings.Contains(err.Error(), "Migration 009") {
				log.Printf("%v", err)
			} else {
				log.Printf("Upgrade failed: %v", err)
			}
			db.Close()
			return exitFailure
		}

		db.Close()

		finalDB, openErr := openBootstrapDB(dbPath)
		if openErr == nil {
			postUpgradeRunner := bootstrap.NewRunner(finalDB, repoRoot)
			postUpgradeSeeds, postDiscErr := bootstrap.DiscoverSeeds(postUpgradeRunner.SeedsDir)
			if postDiscErr == nil {
				postSeedRecords, postGetErr := database.GetAppliedSeeds(finalDB)
				if postGetErr == nil {
					var postAppliedSeeds []bootstrap.AppliedSeed
					for _, s := range postSeedRecords {
						postAppliedSeeds = append(postAppliedSeeds, bootstrap.AppliedSeed{Name: s.Name, Checksum: s.Checksum})
					}
					if err := bootstrap.ValidateAppliedSeeds(postAppliedSeeds, postUpgradeSeeds); err != nil {
						finalDB.Close()
						log.Printf("BOOTSTRAP INTEGRITY FAILURE after upgrade: %v", err)
						log.Println("Use --reset for fresh canonical bootstrap.")
						return exitFailure
					}
				}
			}

			isIntegrity := stateResult.IsBootstrapIntegrityFailure(finalDB)
			finalDB.Close()
			if isIntegrity {
				log.Println("BOOTSTRAP INTEGRITY FAILURE after upgrade: schema_migrations reaches version 010 " +
					"but schema_seeds is absent, incomplete, or checksum-mismatched.")
				log.Println("Use --reset for fresh canonical bootstrap.")
				return exitFailure
			}
		}
		log.Println("Upgrade complete. Starting services.")
	}

	if err := dependencies.EnsureFrontendDependencies(repoRoot); err != nil {
		log.Printf("Frontend dependency check failed: %v", err)
		return exitFailure
	}

	var preflightChecks []readiness.PortCheck
	for _, child := range process.BackendChildren {
		preflightChecks = append(preflightChecks, readiness.PortCheck{
			Port:    child.Port,
			Service: child.Label,
		})
	}
	if conflicts := readiness.PreflightCheck(preflightChecks); len(conflicts) > 0 {
		readiness.PrintPreflightReport(conflicts)
		return exitFailure
	}

	pm := process.NewManager(repoRoot)
	log.Println("Starting child processes...")

	if err := pm.StartAll(); err != nil {
		log.Printf("Failed to start child processes: %v", err)
		pm.ShutdownAll()
		return exitFailure
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	failCh := make(chan process.ChildError, pm.ChildCount())
	go func() {
		pm.Monitor(func(ce process.ChildError) {
			log.Printf("UNEXPECTED CHILD EXIT: [%s] PID %d exited: %v", ce.Label, ce.PID, ce.Err)
			failCh <- ce
		})
	}()

	checker := readiness.NewChecker(readinessTimeout)
	readyCh := make(chan error, 1)
	go func() {
		readyCh <- waitForAllServices(checker, pm)
	}()

	var isReady bool
	for !isReady {
		select {
		case <-sigCh:
			log.Println("Shutdown signal received during readiness check")
			pm.ShutdownAll()
			return exitSuccess
		case ce := <-failCh:
			log.Printf("FAIL FAST: %s (PID %d) exited unexpectedly. Initiating shutdown.", ce.Label, ce.PID)
			pm.ShutdownAll()
			return exitFailure
		case err := <-readyCh:
			if err != nil {
				log.Printf("Readiness check failed: %v", err)
				pm.ShutdownAll()
				return exitFailure
			}
			isReady = true
		}
	}

	log.Println("All services are ready. Launcher is supervising child processes.")
	log.Println("Press Ctrl+C to shutdown.")

	select {
	case <-sigCh:
		log.Println("Shutdown signal received")
	case ce := <-failCh:
		log.Printf("FAIL FAST: %s (PID %d) exited unexpectedly. Initiating shutdown.", ce.Label, ce.PID)
	}

	pm.BoundedShutdown()

	shutdownBound := 10
	done := make(chan struct{})
	go func() {
		time.Sleep(time.Duration(shutdownBound) * time.Second)
		close(done)
	}()

	select {
	case <-done:
		pm.ForceKill()
		log.Println("Force kill after shutdown bound")
	case <-time.After(time.Duration(shutdownBound) * time.Second):
		pm.ForceKill()
		log.Println("Force kill after shutdown bound")
	}

	ports := []int{8001, 8004, 8082, 8083, 3000}
	if err := readiness.ValidatePortRelease(ports); err != nil {
		log.Printf("Port release warning: %v", err)
	}

	if pm.HasFailed() {
		log.Println("Launcher exiting with failure due to unexpected child exit")
		return exitFailure
	}

	log.Println("Launcher shutdown complete")
	return exitSuccess
}

func findRepoRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := wd
	for {
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return dir, nil
		}

		envPath := filepath.Join(dir, ".env")
		if info, err := os.Stat(envPath); err == nil && !info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("repository root not found (no .git or .env found from %s)", wd)
		}
		dir = parent
	}
}

func validatePrerequisites() error {
	required := []string{"go", "node", "npm"}
	var missing []string
	for _, name := range required {
		if _, err := execLookPath(name); err != nil {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing prerequisites: %s", strings.Join(missing, ", "))
	}
	log.Printf("Prerequisites verified: go, node, npm")
	return nil
}

func execLookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func loadReadinessTimeout() int {
	val := os.Getenv("AGRONEXUS_READINESS_TIMEOUT_SECONDS")
	if val == "" {
		return 30
	}
	seconds, err := strconv.Atoi(val)
	if err != nil {
		log.Printf("Invalid AGRONEXUS_READINESS_TIMEOUT_SECONDS value %q: must be a positive integer", val)
		return -1
	}
	if seconds <= 0 {
		log.Printf("Invalid AGRONEXUS_READINESS_TIMEOUT_SECONDS value %d: must be positive", seconds)
		return -1
	}
	return seconds
}

func openBootstrapDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open bootstrap database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping bootstrap database: %w", err)
	}

	// Apply production PRAGMAs during bootstrap so WAL mode and other
	// settings are active before any service connection is established.
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA cache_size=-64000",
		"PRAGMA temp_store=MEMORY",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("bootstrap pragma %q: %w", p, err)
		}
	}

	return db, nil
}

func ensureDBAndClose(db **sql.DB, dbPath string) error {
	if *db != nil {
		(*db).Close()
		*db = nil
	}

	f, err := os.OpenFile(dbPath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("create database file: %w", err)
	}
	f.Close()

	newDB, err := openBootstrapDB(dbPath)
	if err != nil {
		return err
	}
	*db = newDB
	return nil
}

func performFreshBootstrap(repoRoot, dbPath string) error {
	db, err := openBootstrapDB(dbPath)
	if err != nil {
		return fmt.Errorf("open database for fresh bootstrap: %w", err)
	}
	defer db.Close()

	runner := bootstrap.NewRunner(db, repoRoot)
	if err := runner.BootstrapFresh(); err != nil {
		return fmt.Errorf("fresh bootstrap: %w", err)
	}

	log.Println("Fresh bootstrap complete: 10 migrations applied, 3 seeds executed.")
	return nil
}

func performLegacyAdoption(repoRoot, dbPath string) error {
	db, err := openBootstrapDB(dbPath)
	if err != nil {
		return fmt.Errorf("open database for legacy adoption: %w", err)
	}
	defer db.Close()

	runner := bootstrap.NewRunner(db, repoRoot)
	if err := runner.PerformLegacyAdoption(dbPath); err != nil {
		return fmt.Errorf("legacy adoption: %w", err)
	}

	log.Println("Legacy adoption complete: launcher_metadata created, zero migration/seed SQL executed.")
	return nil
}

func getAppliedMigrationRecords(db *sql.DB) ([]bootstrap.AppliedMigration, error) {
	records, err := database.GetAppliedMigrations(db)
	if err != nil {
		return nil, err
	}

	var result []bootstrap.AppliedMigration
	for _, r := range records {
		result = append(result, bootstrap.AppliedMigration{
			Version:  r.Version,
			Name:     r.Name,
			Checksum: r.Checksum,
			Dirty:    r.Dirty,
		})
	}
	return result, nil
}

func waitForAllServices(checker *readiness.Checker, pm *process.Manager) error {
	servicePorts := []struct {
		label string
		port  int
		hasHealth bool
	}{
		{"auth-service", 8001, true},
		{"customer-service", 8004, true},
		{"analytics-service", 8082, true},
		{"gis-report-service", 8083, true},
		{"frontend", 3000, false},
	}

	for _, svc := range servicePorts {
		var err error
		if svc.hasHealth {
			err = checker.WaitForHealthEndpoint(svc.label, svc.port)
		} else {
			err = checker.WaitForGeneric(svc.label, svc.port)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
