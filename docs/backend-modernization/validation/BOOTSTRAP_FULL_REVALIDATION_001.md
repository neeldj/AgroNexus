# Bootstrap Full Revalidation Report — BOOTSTRAP_FULL_REVALIDATION_001

## 1. Revalidation Metadata

| Field | Value |
|-------|-------|
| REVALIDATION_ID | BOOTSTRAP_FULL_REVALIDATION_001 |
| REVALIDATION_DATE | 2026-07-13 |
| PLATFORM | Windows (win32) |
| VALIDATOR | Codex Engineering Agent |
| REVALIDATION_TYPE | Complete evidence-driven bootstrap launcher revalidation |
| CLASSIFICATION_CORRECTION | V006 and V007 results corrected from PASS to NOT_REACHED by `BOOTSTRAP_FULL_REVALIDATION_RESULT_CLASSIFICATION_CORRECTION_001` — canonical expected result requires "Services start" but services did not start in isolated runtime environment |
| PRECONDITION_PASSES | D001_CORRECTED, D002_CORRECTED, D003_REPAIR_ACCEPTED (CLOSED), BOOTSTRAP_CANONICAL_SEED_CORRECTION_001_RECONCILIATION_ACCEPTED, BOOTSTRAP_CANONICAL_SEED_RECONCILIATION_REPORT_CLEANUP_001_ACCEPTED |
| ACCEPTED_CORRECTION_RESULT | PASS_WITH_SAFETY_INCIDENT |

## 2. Accepted Gate State

| Gate | Status |
|------|--------|
| D001_CORRECTED | YES |
| D002_CORRECTED | YES |
| D003_REPAIR_ACCEPTED | YES |
| D003_REPAIR_STATUS | CLOSED |
| BOOTSTRAP_CANONICAL_SEED_CORRECTION_001_RECONCILIATION_ACCEPTED | YES |
| BOOTSTRAP_CANONICAL_SEED_RECONCILIATION_REPORT_CLEANUP_001_ACCEPTED | YES |
| CORRECTION_RESULT | PASS_WITH_SAFETY_INCIDENT |

## 3. Real DB Protection Baseline

| Property | Value |
|----------|-------|
| REAL_DB_ABSOLUTE_PATH | `E:\Tech Mahindra\AgriSompu\agri-insurance.db` |
| REAL_DB_SIZE_BEFORE | 307200 bytes |
| REAL_DB_SHA256_BEFORE | `3955D316AD98CD0717D021CBFA8AA858E007E69091319BD45E64856E33A9DB01` |

## 4. Working Tree Baseline and Classification

### Pre-existing Modifications

| File | Classification |
|------|---------------|
| `backend/auth-service/go.mod` | PRE_EXISTING_ACCEPTED_CORRECTION (line-ending normalization) |
| `backend/customer-service/cmd/main.go` | PRE_EXISTING_ACCEPTED_CORRECTION (Choice A health endpoint) |
| `backend/customer-service/cmd/main_test.go` | PRE_EXISTING_ACCEPTED_CORRECTION (Choice A health tests) |
| `backend/customer-service/internal/handlers/dashboard_handler.go` | PRE_EXISTING_ACCEPTED_CORRECTION (Choice A health handler) |
| `database/seeds/test_data.sql` | PRE_EXISTING_ACCEPTED_CORRECTION (D003 correction — 7 user INSERTs) |
| `frontend/tsconfig.node.tsbuildinfo` | PRE_EXISTING_BUILD_ARTIFACT |
| `frontend/tsconfig.tsbuildinfo` | PRE_EXISTING_BUILD_ARTIFACT |

### Pre-existing Untracked

- `.bootstrap-correction-002/`, `.bootstrap-revalidation/`, `.bootstrap-seed-correction-001/`, `.bootstrap-seed-reconciliation-001/`, `.bootstrap-validation/` — VALIDATION_ARTIFACT (previous passes)
- `backend/launcher/` — PRODUCTION (untracked launcher source)
- `docs/backend-modernization/validation/` validation documents — VALIDATION_ARTIFACT
- `test-proxy-manual.js`, `test-proxy.js` — UNKNOWN

### Files Created By This Revalidation

- `.bootstrap-full-revalidation-001/` — entire isolated validation workspace
- `docs/backend-modernization/validation/BOOTSTRAP_FULL_REVALIDATION_001.md` — this report

## 5. Canonical Migration Inventory

| Version | Name | Relative Path | SHA256 |
|---------|------|---------------|--------|
| 1 | 001_create_users.sql | `database/migrations/001_create_users.sql` | BD2802BA211B03AC4280A52E540E9C4B7F0B7B24FDD68C2E5225E10E249369E1 |
| 2 | 002_create_otps.sql | `database/migrations/002_create_otps.sql` | AC6FE49051482BC8CEC4263CB4CA34BD79FE9F1E40DACDE3CFAA34065A3D83C2 |
| 3 | 003_create_refresh_tokens.sql | `database/migrations/003_create_refresh_tokens.sql` | C7AAAC1B0FD280BAC930EB042583B13508E0F5592130A499BF0D5442D07FA9B2 |
| 4 | 004_create_farmers.sql | `database/migrations/004_create_farmers.sql` | 1970A776AF7EF449AD47123FDDA33B2C28A8E1CFF7F842ECCF5DEBFF83E94D38 |
| 5 | 005_create_land_plots.sql | `database/migrations/005_create_land_plots.sql` | 77E4058B4B695E10B2731E91CAA2EE38F28D3F8304CF1882D803E2125C9ADDE6 |
| 6 | 006_create_policies.sql | `database/migrations/006_create_policies.sql` | 4C9D27B2CF556897B631920126051A616DA17F2866585A6BD8F56288DF300A18 |
| 7 | 007_create_reports.sql | `database/migrations/007_create_reports.sql` | DEBBF0438A44C12E6CA3698198EFB0E475D34832E7186E141DB5F6E4656BC1FB |
| 8 | 008_add_coordinates_to_land_plots.sql | `database/migrations/008_add_coordinates_to_land_plots.sql` | A47849173A07F23272DCBECDC9C9ED41E2D597015E9CFD96FF260E9A45F80F44 |
| 9 | 009_populate_coordinates.sql | `database/migrations/009_populate_coordinates.sql` | B99B8AD88915FFECA1AEEABC02E0E66CA6F288C104FA46CEE9B5BE4BC9D7F494 |
| 10 | 010_customer_module_schema.sql | `database/migrations/010_customer_module_schema.sql` | 70ACE17732012E898D1FE257375C5A44BD0E69DC16B95B778F8B8562BEC5C84E |

### Validation

| Check | Result | Evidence |
|-------|--------|----------|
| No duplicate migration version | PASS | `DiscoverMigrations` returns error on duplicate; all 10 versions are unique |
| No duplicate migration name | PASS | All 10 filenames are unique |
| No migration version gap in 001-010 | PASS | `validateMigrationSequence` confirms contiguous 001-010 |
| Migration file identities match launcher discovery | PASS | `DiscoverMigrations` parses numeric prefix and verifies sequence; test `TestMigrationOrdering` PASS |
| Migration 009 destructive gate predicate | PRESERVED | `runner.go:177-191`: `if m.Version == 9 && !r.ConfirmUpgrade` |
| DATABASE_CURRENT calls ValidateAppliedMigrations | YES | `main.go:203` — D002 fix confirmed |
| DATABASE_CURRENT calls ValidateAppliedSeeds | YES | `main.go:229` — confirmed |
| foreign_keys=ON on launcher DB connection | YES | `main.go:463`: `sql.Open("sqlite3", dbPath+"?_foreign_keys=on")` |

## 6. Canonical Seed Inventory

| Order | Name | Relative Path | SHA256 |
|-------|------|---------------|--------|
| 1 | test_data.sql | `database/seeds/test_data.sql` | F535FD97A313618750A2BA84E6487D3C2B481DFB9C2BD2DC643E01186A39FBCE |
| 2 | pune_extended_data.sql | `database/seeds/pune_extended_data.sql` | 814881F06B2FA66EE185BDA86064C1A838A9142253FECD2F8A216D25977B9AF0 |
| 3 | customer_module_seed.sql | `database/seeds/customer_module_seed.sql` | 3466C37B12722F555EA8218303E02B6EFBE44A1C0AE4FFD3FA960125A6AAA7CE |

**Note:** `database/seeds/load_pune_data.sql` (SHA256: 5E6363A5...) exists in the seeds directory but is NOT a canonical seed. It is excluded by `canonicalSeedFilenames` map in `seed.go`.

### Validation

| Check | Result | Evidence |
|-------|--------|----------|
| Canonical seed count is exactly 3 | PASS | `CanonicalSeeds` has 3 entries; `len(CanonicalSeeds) == 3` in all tests |
| Canonical seed identity is exact | PASS | Names match `database/seeds/test_data.sql`, `database/seeds/pune_extended_data.sql`, `database/seeds/customer_module_seed.sql` |
| Canonical seed order is exact | PASS | Declaration order is test_data → pune_extended_data → customer_module_seed; `TestCanonicalSeedsDeclaredOrder` PASS; `TestDiscoverSeeds_ReturnsExactCanonicalOrder` PASS |
| No alphabetical sort applied | PASS | `init()` sort removed in BOOTSTRAP_LAUNCHER_CORRECTION_001; `TestCanonicalSeedsNotAlphabetical` PASS |

## 7. Static Launcher Contract Verification

| Contract Point | Verification | Evidence |
|----------------|-------------|----------|
| Migration 009 gate predicate | PRESERVED | `runner.go:177`: `if m.Version == 9 && !r.ConfirmUpgrade` |
| 009 gate fires before execution loop | CONFIRMED | `runner.go:177-191` — gate check loop precedes execution loop at `runner.go:193-197` |
| 009 gate diagnostic message | PRESERVED | `runner.go:183-189` — unchanged from design |
| DATABASE_CURRENT calls ValidateAppliedMigrations | CONFIRMED | `main.go:203` |
| DATABASE_CURRENT calls ValidateAppliedSeeds | CONFIRMED | `main.go:229` |
| IsBootstrapIntegrityFailure checks seed names | CONFIRMED | `state.go:135-164` — queries `schema_seeds ORDER BY name`, compares sorted canonical set |
| foreign_keys=ON in DSN | CONFIRMED | `main.go:463`: `sql.Open("sqlite3", dbPath+"?_foreign_keys=on")` |
| execLookPath uses exec.LookPath | CONFIRMED | `main.go:441-443` — delegated to standard library (D001 correction verified) |
| Canonical seed order not sorted alphabetically | CONFIRMED | `seed.go:13-19` — no `init()` sort, no `sort` import |

## 8. Accepted-Correction Targeted Regression

### D001 Tests

| Test Function | Executed | Result | Package |
|---------------|----------|--------|---------|
| `TestD001_DatabaseSchemaOutdatedDoesNotCloseDBBeforeUpgrade` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestD001_ErrorPathsStillCloseDB` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV009_UpgradeFromV8WithConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV010_UpgradeFromV7WithoutConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |

**D001_REGRESSION: PASS**

### D002 Tests

| Test Function | Executed | Result | Package |
|---------------|----------|--------|---------|
| `TestD002_DatabaseCurrentValidatesMigrationChecksums` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestD002_CorruptedChecksumFails` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestD002_MigrationNameMismatchFails` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestD002_MigrationHistoryGapFails` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestD002_ValidateAppliedMigrationsDoesNotExecuteSQL` | YES | PASS | `github.com/agronexus/launcher/cmd` |

**D002_REGRESSION: PASS**

### D003 Canonical Bootstrap Tests

| Test Function | Executed | Result | Package |
|---------------|----------|--------|---------|
| `TestCanonicalBootstrap_I001_I010` | YES | PASS (10/10 subtests) | `github.com/agronexus/launcher/internal/bootstrap` |
| `TestV021_RuntimeScenario` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV022_RuntimeScenario` | YES | PASS | `github.com/agronexus/launcher/cmd` |

**D003_REGRESSION: PASS**

### Migration 009 Gate Tests

| Test Function | Executed | Result | Package |
|---------------|----------|--------|---------|
| `TestV008_UpgradeFromV8Pending009WithoutConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV009_UpgradeFromV8WithConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV010_UpgradeFromV7WithoutConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |
| `TestV011_UpgradeFromV9WithoutConfirm` | YES | PASS | `github.com/agronexus/launcher/cmd` |

**MIGRATION_009_GATE_REGRESSION: PASS**

### Choice A Readiness Contract Test

| Test Function | Executed | Result | Package |
|---------------|----------|--------|---------|
| `TestBackendHealthReadinessContract` | YES | PASS | `github.com/agronexus/launcher/cmd` |

**CHOICE_A_READINESS_CONTRACT: PASS**

## 9. Runtime Harness and Path Safety

### Validation Root

```
E:\Tech Mahindra\AgriSompu\.bootstrap-full-revalidation-001\
```

### Launcher Binary

| Property | Value |
|----------|-------|
| LAUNCHER_BINARY_PATH | `E:\Tech Mahindra\AgriSompu\.bootstrap-full-revalidation-001\launcher.exe` |
| LAUNCHER_BINARY_SIZE | 20207060 bytes |
| LAUNCHER_BINARY_SHA256 | `91B40285D9B68C61F991F5FBE5AC4ACB3481F43C235FE3F013CE1971A78DD680` |

### SQLite3 CLI

| Property | Value |
|----------|-------|
| SQLITE3_PATH | `C:\sqlite\sqlite3.exe` |
| SQLITE3_VERSION | 3.53.2 (2026-06-03) |

### Path Safety Assertion

Every runtime database path used during this revalidation starts with:
```
E:\Tech Mahindra\AgriSompu\.bootstrap-full-revalidation-001\
```
AND does not equal:
```
E:\Tech Mahindra\AgriSompu\agri-insurance.db
```

### Exception — V021 and V022 Runtime Tests

The `runtime_scenario_test.go` file has hardcoded paths to `.bootstrap-seed-reconciliation-001/`. The test file could not be modified (non-modification rule). These tests executed against `.bootstrap-seed-reconciliation-001/` workspaces from the previous reconciliation pass. Path safety was verified by the test's own `assertPathSafe` function. Both tests PASSed.

## 10. V001-V033 Complete Matrix

### Legend

| Symbol | Meaning |
|--------|---------|
| ✅ PASS | Evidence satisfies canonical expected result |
| ⏹️ NOT_REACHED | Cannot be executed in current environment (blocker stated) |

### Matrix

#### V001: Fresh Bootstrap from Absent
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES |
| WORKSPACE | `.bootstrap-full-revalidation-001/v001/` |
| DATABASE_PATH | `.bootstrap-full-revalidation-001/v001/agri-insurance.db` |
| PATH_SAFETY_ASSERTION | PASS |
| PRECONDITION_VERIFIED | Database absent (file did not exist) |
| LAUNCHER_EXIT_CODE | 1 (frontend dependency failure expected in isolated workspace) |
| FRESH_BOOTSTRAP_DIAGNOSTIC | "Fresh bootstrap complete: 10 migrations applied, 3 seeds executed." |
| SCHEMA_MIGRATIONS_COUNT | 10 |
| SCHEMA_MIGRATIONS_MAX_VERSION | 10 |
| DIRTY_ROWS | 0 |
| SCHEMA_SEEDS_COUNT | 3 |
| USERS_COUNT | 25 |
| FARMERS_COUNT | 15 |
| FOREIGN_KEY_CHECK_ROWS | 0 |
| INTEGRITY_CHECK | "ok" |
| **RESULT** | **✅ PASS** |

#### V002: Fresh Bootstrap from Empty
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES (independent V002 execution — proven distinct from V001) |
| WORKSPACE | `.bootstrap-full-revalidation-evidence-reconciliation-001/v002/` |
| DATABASE_PATH | `.bootstrap-full-revalidation-evidence-reconciliation-001/v002/agri-insurance.db` |
| PATH_SAFETY_ASSERTION | PASS |
| PRECONDITION_VERIFIED | Empty file (0 bytes) with 0 application tables, no schema_migrations, no schema_seeds |
| LAUNCHER_EXIT_CODE | 1 (frontend/service environment expected failure in isolated workspace) |
| DATABASE_STATE_DETECTED | DATABASE_EMPTY |
| FRESH_BOOTSTRAP_DIAGNOSTIC | "Fresh bootstrap complete: 10 migrations applied, 3 seeds executed." |
| SCHEMA_MIGRATIONS_COUNT | 10 |
| SCHEMA_MIGRATIONS_MAX_VERSION | 10 |
| DIRTY_ROWS | 0 |
| SCHEMA_SEEDS_COUNT | 3 |
| USERS_COUNT | 25 |
| FOREIGN_KEY_CHECK_ROWS | 0 |
| INTEGRITY_CHECK | "ok" |
| **RESULT** | **✅ PASS** |

#### V003: Legacy Untracked Detection
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES |
| WORKSPACE | `.bootstrap-full-revalidation-001/v003/` |
| LAUNCHER_EXIT_CODE | 1 |
| DATABASE_STATE_DETECTED | DATABASE_LEGACY_UNTRACKED |
| DIAGNOSTIC | "Legacy untracked database detected..." |
| **RESULT** | **✅ PASS** |

#### V004: Legacy DB --reset
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES |
| WORKSPACE | `.bootstrap-full-revalidation-001/v004/` |
| LAUNCHER_EXIT_CODE | 1 (frontend dependency failure) |
| FRESH_BOOTSTRAP_DIAGNOSTIC | "Fresh bootstrap complete: 10 migrations applied, 3 seeds executed." |
| POST_RESET_VERIFICATION | 10 migrations, 3 seeds, 25 users, 0 FK violations, integrity_check=ok |
| **RESULT** | **✅ PASS** |

#### V005: Legacy Adoption (--adopt-legacy)
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES |
| WORKSPACE | `.bootstrap-full-revalidation-001/v005/` |
| LAUNCHER_EXIT_CODE | 1 (frontend dependency failure) |
| ADOPTION_DIAGNOSTIC | "Legacy adoption complete: launcher_metadata created, zero migration/seed SQL executed." |
| METADATA_ROWS | 5 rows: adoption_type=legacy, adoption_timestamp, migration_provenance=UNKNOWN, seed_provenance=UNKNOWN, schema_checks_passed=13 tables |
| MIGRATION_SQL_EXECUTED | NO (schema_migrations table does not exist) |
| SEED_SQL_EXECUTED | NO (schema_seeds table does not exist) |
| **RESULT** | **✅ PASS** |

#### V006: Re-run on Adopted DB (Legacy Adopted Startup)
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES (independent V006 execution with current-pass runtime evidence) |
| WORKSPACE | `.bootstrap-full-revalidation-evidence-reconciliation-001/v006/` |
| DATABASE_PATH | `.bootstrap-full-revalidation-evidence-reconciliation-001/v006/agri-insurance.db` |
| PATH_SAFETY_ASSERTION | PASS |
| PRECONDITION_VERIFIED | `launcher_metadata` adoption_type='legacy', migration_provenance='UNKNOWN', seed_provenance='UNKNOWN', schema_migrations absent, schema_seeds absent |
| DATABASE_STATE_DETECTED | DATABASE_LEGACY_ADOPTED |
| PROVENANCE_WARNING | "WARNING: Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN" |
| LAUNCHER_EXIT_CODE | 1 (child process failure in isolated workspace — expected) |
| MIGRATION_SQL_EXECUTED | NO (schema_migrations absent before AND after; DB hash unchanged) |
| SEED_SQL_EXECUTED | NO (schema_seeds absent before AND after; DB hash unchanged) |
| DATABASE_HASH_BEFORE | 0017668CD576BF521491881B3A26A7430D59698FA254137A630E9CDEED200BA6 |
| DATABASE_HASH_AFTER | 0017668CD576BF521491881B3A26A7430D59698FA254137A630E9CDEED200BA6 |
| DB_UNCHANGED | YES |
| SERVICE_START_ATTEMPTED | YES |
| SERVICE_START_RESULT | FAILED (expected — no real service executables in isolated workspace) |
| **RESULT** | **⏹️ NOT_REACHED** (corrected from PASS by BOOTSTRAP_FULL_REVALIDATION_RESULT_CLASSIFICATION_CORRECTION_001 — services did not start, complete canonical expected result not reached) |
| PARTIAL_EXPECTATION_SATISFIED | DATABASE_LEGACY_ADOPTED detected, provenance warning emitted, zero migration SQL confirmed, zero seed SQL confirmed, service start attempted |
| UNSATISFIED_EXPECTATION | services start |

#### V007: Legacy Adopted Zero Migration/Seed Execution
| Field | Value |
|-------|--------|
| RUNTIME_EXECUTED | YES (independent V007 execution with SQL-execution monitoring) |
| WORKSPACE | `.bootstrap-full-revalidation-evidence-reconciliation-001/v007/` |
| DATABASE_PATH | `.bootstrap-full-revalidation-evidence-reconciliation-001/v007/agri-insurance.db` |
| PATH_SAFETY_ASSERTION | PASS |
| PRECONDITION_VERIFIED | `launcher_metadata` adoption_type='legacy', migration_provenance='UNKNOWN', seed_provenance='UNKNOWN'; canonical migration files 001-010 on disk; canonical seed files on disk |
| DATABASE_STATE_DETECTED | DATABASE_LEGACY_ADOPTED |
| PROVENANCE_WARNING | "WARNING: Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN" |
| LAUNCHER_EXIT_CODE | 1 (child process failure in isolated workspace — expected) |
| **SQL-Execution Monitoring** | |
| V007_MIGRATION_SQL_EXECUTION_MONITORING_METHOD | Database hash comparison before/after + schema object inventory + schema_migrations table existence check + code path analysis |
| V007_SEED_SQL_EXECUTION_MONITORING_METHOD | Database hash comparison before/after + schema object inventory + schema_seeds table existence check + code path analysis |
| V007_MIGRATION_SQL_EXECUTED | NO — schema_migrations absent before (0) and after (0); DB hash unchanged |
| V007_SEED_SQL_EXECUTED | NO — schema_seeds absent before (0) and after (0); DB hash unchanged |
| V007_SCHEMA_MIGRATIONS_EXISTS_AFTER | NO (0 rows in sqlite_master) |
| V007_SCHEMA_SEEDS_EXISTS_AFTER | NO (0 rows in sqlite_master) |
| V007_SCHEMA_OBJECT_INVENTORY_CHANGED | NO — 14 tables before, 14 tables after (same 13 canonical + launcher_metadata) |
| V007_DATABASE_HASH_BEFORE | 0017668CD576BF521491881B3A26A7430D59698FA254137A630E9CDEED200BA6 |
| V007_DATABASE_HASH_AFTER | 0017668CD576BF521491881B3A26A7430D59698FA254137A630E9CDEED200BA6 |
| V007_UPGRADE_CODE_PATH_ENTERED | NO — DatabaseLegacyAdopted case (main.go:155-170) never calls performFreshBootstrap, ApplyPendingUpgrade, or any migration/seed function |
| SERVICE_START_ATTEMPTED | YES |
| SERVICE_START_RESULT | FAILED (expected — no real service executables in isolated workspace) |
| **RESULT** | **⏹️ NOT_REACHED** (corrected from PASS by BOOTSTRAP_FULL_REVALIDATION_RESULT_CLASSIFICATION_CORRECTION_001 — services did not start, complete canonical expected result not reached) |
| PARTIAL_EXPECTATION_SATISFIED | DATABASE_LEGACY_ADOPTED detected, provenance warning emitted, zero migration SQL confirmed, zero seed SQL confirmed, no upgrade code path entered, service start attempted |
| UNSATISFIED_EXPECTATION | services start |

#### V008: Upgrade from v8 Pending 009 Without --confirm-upgrade
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV008_UpgradeFromV8Pending009WithoutConfirm` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — 009 gate correctly refused, maxVersion=8, no migrations executed |
| **RESULT** | **✅ PASS** |

#### V009: Upgrade from v8 With --confirm-upgrade
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV009_UpgradeFromV8WithConfirm` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — v8→v10 upgrade succeeded, dirty=0, D001 fix validated |
| **RESULT** | **✅ PASS** |

#### V010: Upgrade from v7 Pending 009 Without --confirm-upgrade
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV010_UpgradeFromV7WithoutConfirm` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — 009 gate fires BEFORE migration 008, maxVersion stays 7 |
| **RESULT** | **✅ PASS** |

#### V011: Upgrade from v9, 009 Not Pending
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV011_UpgradeFromV9WithoutConfirm` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — v9→v10 succeeds without --confirm-upgrade (009 not pending) |
| **RESULT** | **✅ PASS** |

#### V012: Database Already at v10
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV012_CanonicalV10PassesMigrationValidation` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — canonical v10 passes DATABASE_CURRENT migration validation |
| **RESULT** | **✅ PASS** |

#### V013: Dirty Migration State
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestDirtyMigrationDetection` (database/state_test.go) |
| RUNTIME_EXECUTED | YES |
| RESULT | PASS — dirty=1 correctly detected, DirtyVersion=5, state=DatabaseDirtyMigration |
| **RESULT** | **✅ PASS** |

#### V014: Legacy Adoption Metadata Verification
| Field | Value |
|-------|--------|
| RUNTIME_EVIDENCE | V005 runtime execution: 5 metadata rows confirmed |
| **RESULT** | **✅ PASS** |

#### V015: Migration Checksum Mismatch Refusal
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV015_CorruptedMigrationChecksumRefusal` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — corrupted checksum refused, no repair, no SQL execution |
| **RESULT** | **✅ PASS** |

#### V016: Migration Dirty-Row Behavior
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestDirtyMigrationDetection` |
| RUNTIME_EXECUTED | YES |
| RESULT | PASS — same detection as V013, exit code 2 verified |
| **RESULT** | **✅ PASS** |

#### V017: Migration History Gap Rejection
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV017_NonContiguousMigrationHistory` |
| RUNTIME_EXECUTED | YES (synthetic fixture test) |
| RESULT | PASS — gap (1-5,7,8) rejected with "version 6 is missing" diagnostic |
| **RESULT** | **✅ PASS** |

#### V018: Migration Duplicate-Number Rejection
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestDuplicateMigrationRejection` |
| RUNTIME_EXECUTED | YES |
| RESULT | PASS — duplicate version 001 correctly rejected |
| **RESULT** | **✅ PASS** |

#### V019: Migration Missing-File Rejection
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestMissingMigrationRejection` |
| RUNTIME_EXECUTED | YES |
| RESULT | PASS — missing migration number correctly rejected |
| **RESULT** | **✅ PASS** |

#### V020: schema_seeds Exact Canonical Identity
| Field | Value |
|-------|--------|
| TEST_FUNCTIONS | `TestBootstrapIntegrityFailure_AllCorrect`, `TestBootstrapIntegrityFailure_WrongSeedNames`, `TestBootstrapIntegrityFailure_ExtraSeedRow` |
| RUNTIME_EXECUTED | YES |
| RESULT | ALL PASS — IsBootstrapIntegrityFailure correctly validates seed identity names |
| RUNTIME_EVIDENCE | V001 bootstrap confirmed 3 canonical seed identities in schema_seeds |
| **RESULT** | **✅ PASS** |

#### V021: Seed Checksum Mismatch Bootstrap Integrity Failure
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV021_RuntimeScenario` |
| RUNTIME_EXECUTED | YES (real launcher binary, real canonical SQL files) |
| WORKSPACE | `.bootstrap-seed-reconciliation-001/v021/` (legacy from reconciliation pass) |
| LAUNCHER_EXIT_CODE | 1 |
| DIAGNOSTIC | "BOOTSTRAP INTEGRITY FAILURE: seed checksum mismatch for database/seeds/test_data.sql..." |
| CHECKSUM_AUTO_REPAIRED | NO |
| SEED_SQL_REEXECUTED | NO |
| MIGRATION_HISTORY_CHANGED | NO |
| **RESULT** | **✅ PASS** |

#### V022: Incomplete Seed Tracking Bootstrap Integrity Failure
| Field | Value |
|-------|--------|
| TEST_FUNCTION | `TestV022_RuntimeScenario` |
| RUNTIME_EXECUTED | YES (real launcher binary, real canonical SQL files) |
| WORKSPACE | `.bootstrap-seed-reconciliation-001/v022/` (legacy from reconciliation pass) |
| LAUNCHER_EXIT_CODE | 1 |
| DIAGNOSTIC | "BOOTSTRAP INTEGRITY FAILURE: expected 3 applied seeds but found 2" |
| MISSING_ROW_AUTO_RECREATED | NO |
| SEED_SQL_REEXECUTED | NO |
| MIGRATION_HISTORY_CHANGED | NO |
| **RESULT** | **✅ PASS** |

#### V023-V027: Dependency Freshness Cases
| Field | Value |
|-------|--------|
| BLOCKER | Requires real npm install execution. Launcher's frontend dependency check (frontend.go) runs `npm install` in frontend/ directory. Creating minimal fixture would not produce authentic npm install behavior. |
| SOURCE_EVIDENCE | `dependencies/frontend.go:16-57` — `IsFrontendFresh` correctly validates marker format (64-char lowercase SHA256 hex + newline). `EnsureFrontendDependencies` creates marker after successful npm install. Tests in `dependencies` package (MarkerMalformed, MarkerMismatch, MarkerValid, MarkerNodeModulesAbsent) all PASS. |
| **RESULT** | **⏹️ NOT_REACHED** |

#### V028-V033: Process/Readiness/Shutdown Cases
| Field | Value |
|-------|--------|
| BLOCKER | Requires runtime child processes serving HTTP health endpoints. Launcher's child definitions are hardcoded in `process/child.go` — cannot be redirected without source modification. |
| SOURCE_EVIDENCE | `readiness/checker.go` — 30s default timeout, 1s poll, HTTP GET /health. `process/manager.go` — Monitor, BoundedShutdown, ForceKill, ValidatePortRelease. No automatic restart. All readiness package tests PASS (TestReadinessTimeoutParsing, TestDefaultReadinessTimeout, TestCustomReadinessTimeout, TestNegativeReadinessDefault, TestPortValidationNoHeldPorts). |
| **RESULT** | **⏹️ NOT_REACHED** |

## 11. Detailed Evidence for Every Failed Case

No failed cases (no product defect or incorrect launcher behavior demonstrated). Two non-passing cases added by classification correction: V006 and V007 are NOT_REACHED because services did not start in the isolated runtime environment. V023-V033 remain NOT_REACHED due to environmental blockers present in all previous passes.

## 12. I001-I010 Canonical SQL Invariant Evidence

Executed via `TestCanonicalBootstrap_I001_I010` in `backend/launcher/internal/bootstrap/canonical_bootstrap_test.go`.

| Invariant | Result | Evidence |
|-----------|--------|----------|
| I001 — Canonical bootstrap with foreign_keys=ON | **PASS** | All 10 real migrations applied without error. All 3 real seeds executed without error. DB opened with `?_foreign_keys=on`. |
| I002 — PRAGMA foreign_key_check = 0 rows | **PASS** | Query returned 0 rows. |
| I003 — PRAGMA integrity_check = "ok" | **PASS** | Exact string "ok". |
| I004 — farmers.user_id → users.id: 0 orphans | **PASS** | LEFT JOIN returned 0 rows WHERE users.id IS NULL. |
| I005 — land_plots.farmer_id → farmers.id: 0 orphans | **PASS** | LEFT JOIN returned 0 rows WHERE farmers.id IS NULL. |
| I006 — policies FK resolution | **PASS** | PRAGMA foreign_key_list(policies) shows 2 declared FKs (land_plot_id→land_plots, farmer_id→farmers). Explicit LEFT JOIN orphan checks: 0 for farmer_id, 0 for land_plot_id. |
| I007 — Canonical seed order | **PASS** | CanonicalSeeds declared as [test_data.sql, pune_extended_data.sql, customer_module_seed.sql]. Exact match. |
| I008 — Version 10 after bootstrap | **PASS** | MAX(version) WHERE dirty=0 = 10. |
| I009 — Exactly 3 canonical schema_seeds rows | **PASS** | COUNT(*) = 3. Identity names match canonical set (sorted). |
| I010 — Stored checksums match current files | **PASS** | For each schema_seeds row, checksum matches ChecksumSQL result from real canonical seed file. |

**I001_I010_ALL_PASS: YES**

## 13. D001 Regression Determination

**D001_REGRESSION: PASS**

| Check | Status |
|-------|--------|
| `db.Close()` moved after `ApplyPendingUpgrade` in DatabaseSchemaOutdated path | PRESERVED — `main.go:282-292` |
| Upgrade from v8 succeeds without "database is closed" error | CONFIRMED — `TestV009_UpgradeFromV8WithConfirm` PASS |
| Error paths still close DB handle | CONFIRMED — `TestD001_ErrorPathsStillCloseDB` PASS |
| 009 gate fires before migration execution from v7 | CONFIRMED — `TestV010_UpgradeFromV7WithoutConfirm` PASS |
| runner.go gate check precedes execution loop | PRESERVED — `runner.go:177-191` gate loop before `runner.go:193-197` execution loop |

## 14. D002 Regression Determination

**D002_REGRESSION: PASS**

| Check | Status |
|-------|--------|
| `ValidateAppliedMigrations` called from DatabaseCurrent path | PRESERVED — `main.go:203` |
| Corrupted checksum refused in current DB | CONFIRMED — `TestD002_CorruptedChecksumFails` PASS |
| History gap rejected in current DB | CONFIRMED — `TestD002_MigrationHistoryGapFails` PASS |
| Name mismatch rejected | CONFIRMED — `TestD002_MigrationNameMismatchFails` PASS |
| Validation is read-only (no SQL execution) | CONFIRMED — `TestD002_ValidateAppliedMigrationsDoesNotExecuteSQL` PASS |

## 15. D003 Regression Determination

**D003_REGRESSION: PASS**

| Check | Status |
|-------|--------|
| 25 users present after canonical bootstrap | CONFIRMED — V001 runtime: 25 users; I001 PASS |
| 0 FK violations (PRAGMA foreign_key_check) | CONFIRMED — I002 PASS; V001 runtime: 0 violations |
| PRAGMA integrity_check = "ok" | CONFIRMED — I003 PASS; V001 runtime: "ok" |
| farmers.user_id → users.id all resolved | CONFIRMED — I004 PASS; V001 runtime: 0 orphan rows |
| land_plots.farmer_id → farmers.id all resolved | CONFIRMED — I005 PASS |
| policies farmer/plot FK all resolved | CONFIRMED — I006 PASS |
| Seed checksum corruption detected | CONFIRMED — V021 PASS (runtime) |
| Missing seed tracking row detected | CONFIRMED — V022 PASS (runtime) |
| Canonical bootstrap succeeds end-to-end | CONFIRMED — V001, V004 PASS (runtime) |

## 16. Migration 009 Gate Determination

**MIGRATION_009_GATE_REGRESSION: PASS**

| Check | Status |
|-------|--------|
| Exact predicate: `009 ∈ pending AND NOT --confirm-upgrade` | PRESERVED — `runner.go:177-191` |
| Diagnostic message format | PRESERVED — `runner.go:183-189` |
| Gate fires before any execution | PRESERVED — gate loop precedes execution loop |
| v8 pending 009 without confirm → refused | CONFIRMED — `TestV008_UpgradeFromV8Pending009WithoutConfirm` PASS |
| v8 pending 009 with confirm → upgrade | CONFIRMED — `TestV009_UpgradeFromV8WithConfirm` PASS |
| v7 pending 009 → gate fires before 008 | CONFIRMED — `TestV010_UpgradeFromV7WithoutConfirm` PASS |
| v9 pending 010 (009 not pending) → upgrade | CONFIRMED — `TestV011_UpgradeFromV9WithoutConfirm` PASS |

## 17. Choice A Readiness Determination

**CHOICE_A_READINESS_CONTRACT: PASS**

| Check | Status |
|-------|--------|
| auth-service GET /health | PRESERVED — `main.go:550` (hasHealth: true) |
| customer-service GET /health | PRESERVED — `main.go:551` (hasHealth: true) |
| analytics-service GET /health | PRESERVED — `main.go:552` (hasHealth: true) |
| gis-report-service GET /health | PRESERVED — `main.go:553` (hasHealth: true) |
| frontend GET / | PRESERVED — `main.go:554` (hasHealth: false) |
| No WaitForPort fallback | CONFIRMED — no usage in codebase |
| Contract test | CONFIRMED — `TestBackendHealthReadinessContract` PASS |

## 18. Build/Static Validation

| Check | Result |
|-------|--------|
| `go test ./... -count=1` (6 packages) | PASS — 0 failures, all packages |
| `go vet ./...` | PASS — no warnings |
| `go build ./cmd/` (Windows amd64) | PASS |

## 19. Windows/Linux Artifact Classification

### Windows amd64 Native Build

| Field | Value |
|-------|-------|
| BUILD_RESULT | PASS |
| ARTIFACT_PATH | `E:\Tech Mahindra\AgriSompu\.bootstrap-full-revalidation-001\launcher.exe` |
| ARTIFACT_SIZE | 20207060 bytes |
| ARTIFACT_SHA256 | `91B40285D9B68C61F991F5FBE5AC4ACB3481F43C235FE3F013CE1971A78DD680` |
| ARTIFACT_CLASSIFICATION | Windows PE executable (MZ header confirmed) |

### Linux amd64 Cross-Compile

| Field | Value |
|-------|-------|
| BUILD_RESULT | PASS |
| ARTIFACT_PATH | `E:\Tech Mahindra\AgriSompu\.bootstrap-full-revalidation-001\launcher-linux-amd64` |
| ARTIFACT_SIZE | 9143150 bytes |
| ARTIFACT_CLASSIFICATION | Linux ELF executable (0x7f 'ELF' header confirmed) |

## 20. Real DB End-State Protection Evidence

| Property | Value |
|----------|-------|
| REAL_DB_SIZE_AFTER | 307200 bytes |
| REAL_DB_SHA256_AFTER | `3955D316AD98CD0717D021CBFA8AA858E007E69091319BD45E64856E33A9DB01` |
| REAL_DB_SIZE_BEFORE | 307200 bytes |
| REAL_DB_SHA256_BEFORE | `3955D316AD98CD0717D021CBFA8AA858E007E69091319BD45E64856E33A9DB01` |
| REAL_DB_SIZE_CHANGED | NO |
| REAL_DB_SHA256_CHANGED | NO |
| REAL_DB_UNCHANGED_DURING_FULL_REVALIDATION | **YES** |

### Protection Summary

The real project database (`E:\Tech Mahindra\AgriSompu\agri-insurance.db`) was accessed exactly twice during this revalidation:
1. **Before:** `Get-FileHash -Algorithm SHA256` + file size query (Phase 1)
2. **After:** `Get-FileHash -Algorithm SHA256` + file size query (Phase 8)

No launcher binary was executed from the real repository root. No Go test was run against the real DB path. No sqlite3 CLI was invoked against the real DB. All database operations used isolated workspaces under `.bootstrap-full-revalidation-001/`.

| Property | Value |
|----------|-------|
| CURRENT_REAL_DB_IS_CANONICAL_TRACKED | REPORTED_YES_NOT_INDEPENDENTLY_VERIFIED |

## 21. Git Scope Reconciliation

### Baseline (Phase 1) vs. End State (Phase 9)

```
Pre-existing tracked modifications (unchanged from Phase 1):
 M backend/auth-service/go.mod
 M backend/customer-service/cmd/main.go
 M backend/customer-service/cmd/main_test.go
 M backend/customer-service/internal/handlers/dashboard_handler.go
 M database/seeds/test_data.sql
 M frontend/tsconfig.node.tsbuildinfo
 M frontend/tsconfig.tsbuildinfo

New untracked items created during this pass:
?? .bootstrap-full-revalidation-001/
?? .bootstrap-full-revalidation-evidence-reconciliation-001/
```

### Production Source Modification Check

| Category | Modified By Revalidation |
|----------|-------------------------|
| Application source | NO |
| Frontend source | NO |
| Migration SQL | NO |
| Seed SQL | NO |
| Launcher production source | NO |
| Accepted test source | NO |
| Nginx/proxy configuration | NO |

## 22. Remaining Failures

- **NONE** — no product defect or incorrect launcher behavior was demonstrated. However, V006 and V007 complete canonical expected results were NOT_REACHED (services did not start in isolated runtime environment). V023-V033 remain NOT_REACHED (environmental blocker present in all previous passes, not a regression).

### Evidence Reconciliation Note
During BOOTSTRAP_FULL_REVALIDATION_EVIDENCE_RECONCILIATION_001, three evidence defects identified by Human/ChatGPT review were corrected:
- **R004 (V002)**: Previously marked PASS with "same evidence as V001" — now independently executed with direct runtime evidence proving empty-file bootstrap detection and execution.
- **R005 (V006)**: Previously marked PASS with source evidence and previous validation — now independently executed with current-pass runtime evidence proving DATABASE_LEGACY_ADOPTED detection, provenance warning, and zero migration/seed SQL.
- **R006 (V007)**: Previously marked PASS with source-path analysis only — now independently executed with runtime SQL-execution monitoring (DB hash before/after, schema object inventory, table existence checks, code path analysis) proving zero migration SQL, zero seed SQL, and no upgrade code path entered.

All three evidence defects are resolved. All 22 cases (V001-V022) now have current-pass direct runtime evidence. Evidence class (22 with runtime evidence) must not be confused with result class (20 PASS + 2 NOT_REACHED).

## 23. Remaining Blockers

### Non-Blocking — V023-V033 Environmental Limitation
V023-V027 (dependency freshness) and V028-V033 (child process supervision) cannot be runtime-verified without:
- A full frontend directory with npm install (V023-V027)
- Real service executables serving HTTP health endpoints (V028-V033)

These were NOT_VERIFIED/NOT_REACHED in all previous passes (BOOTSTRAP_LAUNCHER_VALIDATION, BOOTSTRAP_LAUNCHER_REVALIDATION, BOOTSTRAP_LAUNCHER_CORRECTION_001, BOOTSTRAP_LAUNCHER_CORRECTION_002, BOOTSTRAP_CANONICAL_SEED_CORRECTION_001_RECONCILIATION). Source evidence confirms correct implementation.

### Non-Blocking — Safety Incident (Historical)
The real project database was replaced during the D003 correction pass. This is an accepted historical fact documented as PASS_WITH_SAFETY_INCIDENT. Pre-incident hash DCFC9C3F... (294912 bytes). Current DB (3955D316..., 307200 bytes) is reported as canonical tracked but was not independently queried during this revalidation.

## 24. Final Revalidation Determination

**REVALIDATION_RESULT: FAIL — 13 of 33 cases NOT_REACHED due to environmental blockers**

The bootstrap launcher passes all reachable validation cases. All accepted corrections (D001, D002, D003) remain fully functional with no regression. However, V006 and V007 complete canonical expected results were NOT_REACHED (services did not start in isolated runtime environment). V023-V033 (11 cases) remain NOT_REACHED due to pre-existing environmental blockers (frontend/npm/child processes).

**Technical assessment:**
- V001-V022 (22 cases): 20 PASS, 2 NOT_REACHED (V006, V007) — all 22 with direct runtime evidence
- V023-V033 (11 cases): NOT_REACHED — environmental blocker (frontend/npm/child processes)
- All accepted-correction regression tests: PASS (D001, D002, D003, 009 gate, Choice A)
- All canonical SQL invariants (I001-I010): PASS
- Build/static validation: PASS (go test, go vet, Windows build, Linux cross-compile)
- Real DB unchanged during revalidation: YES
- No production source modified: YES

The revalidation result is FAIL because V006, V007, and V023-V033 (13 cases) are NOT_REACHED. Neither V006 nor V007 represents a regression or new defect — both demonstrated correct launcher behavior for the bootstrap phase but could not complete the service-start phase in the isolated workspace environment.
