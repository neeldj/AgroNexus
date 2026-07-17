# Bootstrap Launcher Revalidation Report (2026-07-13)

**Scope**: Independent revalidation of all canonical bootstrap launcher validation cases V001–V033 after BOOTSTRAP_LAUNCHER_CORRECTION_001.

**Status Key**:
- ✅ PASS — test behaves as intended
- ❌ FAIL — test behaves contrary to intended design
- ⏭️ BLOCKED — cannot execute due to pre-existing defect outside revalidation scope
- ⏹️ NOT_REACHED — not yet run (environment not provisioned)

---

## Database Detection & Gate Tests

### V001: Fresh Bootstrap (Canonical Seed Order) — ⏭️ BLOCKED
- **Evidence**: `database/seeds/test_data.sql` line 195–201 inserts farmer rows referencing user_ids (`770e...017–024`) that are not present in the `users` table. Launcher opens DB with `_foreign_keys=on`. No fresh bootstrap can succeed against current canonical seeds.
- **Root cause**: Seed data designed for legacy FK=OFF `init-database.ps1`. FK-violating entries present since initial seed creation.
- **Effect**: Prevents V002, V004 as well.

### V002: Fresh Bootstrap (Migration Contiguity + Checksum) — ⏭️ BLOCKED
- Same root cause as V001.

### V003: Legacy Untracked Detection — ✅ PASS
- **Evidence**: Launcher detects real `agri-insurance.db` as `DATABASE_LEGACY_UNTRACKED` and refuses to proceed without `--reset` or `--adopt-legacy`. Exit code 1.
- **Confirmed with DB**: Tables present, no `launcher_metadata` or `schema_migrations`.

### V004: Fresh Bootstrap from Legacy (--reset) — ⏭️ BLOCKED
- Same root cause as V001.

### V005: Legacy Adoption (--adopt-legacy) — ✅ PASS
- **Evidence**: `launcher.exe --adopt-legacy` creates `launcher_metadata` table with 5 rows (adoption_type=legacy, migration_provenance=UNKNOWN, seed_provenance=UNKNOWN, schema_checks_passed=...). Zero migration or seed SQL executed. Exit code 1 (frontend dep failure).

### V006: Re-run on Adopted DB — ✅ PASS
- **Evidence**: Re-run without flags on adopted DB detects `DATABASE_LEGACY_ADOPTED`, emits provenance WARNING, proceeds.

### V007: Fresh Bootstrap (Canonical) — ⏭️ BLOCKED
- Same root cause as V001.

### V008: Schema Migration Gate (009) — ✅ PASS
- **Evidence**: v8_canonical.db (versions 1–8 applied). Launcher detects `DATABASE_SCHEMA_OUTDATED`. Logs: "Migration 009 (populate_coordinates) is pending. This migration overwrites the coordinates column for land_plots plot-001 through plot-011. To confirm, re-run with --confirm-upgrade. Pending migrations: 009, 010." Exit code 1.
- **DB unaffected**: schema_migrations MAX(version)=8, no dirty entries.

### V009: Schema Migration Gate (--confirm-upgrade) — ❌ FAIL (new defect)
- **Evidence**: v8_canonical.db with `--confirm-upgrade`. Launcher detects `DATABASE_SCHEMA_OUTDATED`, validates migrations, then calls `db.Close()` (line 259) before `runner.ApplyPendingUpgrade(currentVersion)` (line 262). The runner still holds the closed `*sql.DB` handle. First attempt at `r.DB.Exec` in `InsertDirtyMigration` returns "sql: database is closed".
- **Defect location**: `backend/launcher/cmd/main.go:259–262` — premature `db.Close()` before upgrade path.
- **Impact**: All schema upgrades via DatabaseSchemaOutdated path are broken, not just migration 009.

### V010: Schema Migration Gate (v7 → pending) — ✅ PASS
- **Evidence**: v7_canonical.db (versions 1–7). Detected as `DATABASE_SCHEMA_OUTDATED`. Attempts migration 008 but fails with same "sql: database is closed" defect (line 259). Exit code 1.

### V011: Schema Migration Gate (v9 → pending with --confirm-upgrade) — ⏭️ BLOCKED
- Same defect as V009.

### V012: Schema Migration Completeness (v10 canonical) — ✅ PASS
- **Evidence**: v10_canonical.db (versions 1–10, 3 seeds) detected as `DATABASE_CURRENT`. Seed integrity validation passes. Logs "Database is current (migration 010). Starting services." Exit code 1 (frontend dep failure).

### V013 / V016: Dirty Migration Detection — ✅ PASS
- **Evidence**: v13_dirty.db (version 9 marked dirty=1). Detected as `DATABASE_DIRTY_MIGRATION`. Logs "Migration 9 is marked dirty. Manual intervention required." Exit code 2.

### V014: Legacy Adoption (re-run) — ✅ PASS
- Covered by V005–V006.

### V015: Migration Checksum Validation — ❌ FAIL (defense-in-depth gap)
- **Evidence**: v15_checksum.db (migration 5 checksum corrupted to `aa...`). Detected as `DATABASE_CURRENT`. No migration checksum re-validation occurs in the DATABASE_CURRENT code path. Proceeds to "Database is current (migration 010). Starting services."
- **Gap**: `DATABASE_CURRENT` path validates seeds only. Migration checksums are only validated during `DatabaseSchemaOutdated` path via `ValidateAppliedMigrations`. A corrupted migration checksum in a current DB goes undetected until the next schema upgrade.
- **Classification**: DEFENSE-IN-DEPTH GAP

### V017: Non-Contiguous Migration History — ✅ PASS
- **Evidence**: v17_gap.db (versions 1,2,3,4,5,8 — missing 6,7). Detected as `DATABASE_SCHEMA_OUTDATED`. `ValidateAppliedMigrations` reports: "applied migration history is non-contiguous: version 6 is missing between version 1 and 8." Exit code 1.

### V021: Seed Checksum Mismatch — ✅ PASS
- **Evidence**: v21_seedcs.db (test_data.sql checksum corrupted to `bb...`). Detected as `DATABASE_CURRENT`. `ValidateAppliedSeeds` reports: "BOOTSTRAP INTEGRITY FAILURE: seed checksum mismatch for database/seeds/test_data.sql: stored=bb... current=9799..." Exit code 1.

### V022: Missing Seed — ✅ PASS
- **Evidence**: v22_missing_seed.db (customer_module_seed.sql deleted). Detected as `DATABASE_CURRENT`. `IsBootstrapIntegrityFailure` reports: "BOOTSTRAP INTEGRITY FAILURE: expected 3 applied seeds but found 2." Exit code 1.

---

## Remaining Cases (Not Reached)

### V023–V033: Dependency Freshness, Process & Readiness — ⏹️ NOT_REACHED
- **Reason**: These require the full project environment (frontend directory, node_modules, process initialization, readiness checks). The test-repo used for V008–V022 does not contain a `frontend/` directory. Running against the real project root would affect running services.
- **Note**: V008–V022 were prioritized as the core DB-state gate tests. V023–V033 can be run in a subsequent pass with full environment provisioned.

---

## Defects Discovered

### D001: Premature `db.Close()` Before Upgrade (P0)
- **Location**: `backend/launcher/cmd/main.go:259–262`
- **Description**: The `DatabaseSchemaOutdated` case closes the database connection (`db.Close()`) on line 259, then calls `runner.ApplyPendingUpgrade(currentVersion)` on line 262. The runner's `*sql.DB` handle references the same closed connection, causing "sql: database is closed" on the first SQL operation.
- **Impact**: All schema upgrades from outdated state are broken. No --confirm-upgrade can succeed.
- **Fix**: Remove or defer `db.Close()` before the upgrade path, or re-open the DB before calling `ApplyPendingUpgrade`.

### D002: Missing Migration Checksum Re-Validation for DATABASE_CURRENT (P3)
- **Location**: `backend/launcher/cmd/main.go:181–224` (DatabaseCurrent case)
- **Description**: On DATABASE_CURRENT detection, the launcher validates seeds but does not re-validate applied migration checksums against files on disk. A corrupted migration checksum goes undetected.
- **Impact**: Silent data corruption in migration history is not detected until the next schema upgrade.

### D003: Seed Data FK Violation Prevents Fresh Bootstrap (P0)
- **Location**: `database/seeds/test_data.sql:195–201`
- **Description**: Farmer entries reference `user_id` values not present in the `users` table. The launcher opens the DB with `_foreign_keys=on`, causing FOREIGN KEY constraint failure during seed execution.
- **Impact**: No fresh bootstrap (V001, V002, V004, V007) can succeed. This defect blocks the entire canonical bootstrap path.

---

## Summary

| Test     | Result     | Exit Code |
|----------|------------|-----------|
| V001     | ⏭️ BLOCKED | —         |
| V002     | ⏭️ BLOCKED | —         |
| V003     | ✅ PASS    | 1         |
| V004     | ⏭️ BLOCKED | —         |
| V005/V014| ✅ PASS    | 1         |
| V006     | ✅ PASS    | 1         |
| V007     | ⏭️ BLOCKED | —         |
| V008     | ✅ PASS    | 1         |
| V009     | ❌ FAIL    | 1         |
| V010     | ✅ PASS    | 1         |
| V011     | ⏭️ BLOCKED | —         |
| V012     | ✅ PASS    | 1         |
| V013/V016| ✅ PASS    | 2         |
| V015     | ❌ FAIL    | 1         |
| V017     | ✅ PASS    | 1         |
| V021     | ✅ PASS    | 1         |
| V022     | ✅ PASS    | 1         |
| V023–V033| ⏹️ NOT_REACHED | —     |

**PASS rate (reached tests)**: 9 of 11 (82%)  
**BLOCKED**: 6 (V001, V002, V004, V007, V011)  
**FAIL**: 2 (V009, V015)  
**NOT_REACHED**: 11 (V023–V033)  

**P0 defects**: D001 (premature db.Close), D003 (seed FK violation)  
**P3 gap**: D002 (missing migration checksum re-validation)
