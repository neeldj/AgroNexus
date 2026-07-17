# Bootstrap Change-Design Correction — Round 2

**CORRECTION_ID:** BOOTSTRAP-DESIGN-CORRECTION-002
**DATE:** 2026-07-13
**SELECTED_ARCHITECTURE:** ARCHITECTURE B — SINGLE GO SUPERVISOR / DATABASE BOOTSTRAP EXECUTABLE
**IMPLEMENTATION_AUTHORIZATION:** NOT_GRANTED
**PREVIOUS_CORRECTION:** BOOTSTRAP-DESIGN-CORRECTION-001 (4 defects)

---

## Correction scope

Three defects identified in the bootstrap change-design after second-round adversarial review:

| DEFECT | TITLE | SEVERITY |
|--------|-------|----------|
| D-002-001 | --adopt-legacy fabricates migration/seed provenance | HIGH |
| D-002-002 | Migration 009 confirmation predicate inconsistent | MEDIUM |
| D-002-003 | Seed count and canonical set unreconciled | MEDIUM |

---

## D-002-001: Legacy adoption provenance

### Problem

The prior design proposed that `--adopt-legacy` would create `schema_migrations` with version=10 and create a `schema_seeds` marker, fabricating the claim that migrations 001-010 and all seeds had executed in the canonical bootstrap order. This is false — the launcher cannot know which migrations or seeds ran during the legacy `init-database.ps1` era.

### Source evidence

`init-database.ps1:95-106` executes 10 sequential `.read` commands for migrations 001 through 010, then at line 141 executes `test_data.sql`, `pune_extended_data.sql`, and `customer_module_seed.sql` via `.read`. The script creates no version table, no seed tracking table, and records no hash or checksum. The launcher cannot reconstruct which operations succeeded or whether any were manually modified before execution.

### Correction

The legacy adoption model now uses a launcher-owned metadata table that records honest provenance:

**New table:** `launcher_metadata` (created by the launcher during `--adopt-legacy`)
- `key TEXT PRIMARY KEY`
- `value TEXT`

**Rows inserted during adoption:**

| key | value |
|-----|-------|
| `adoption_type` | `legacy` |
| `adoption_timestamp` | ISO8601 datetime |
| `migration_provenance` | `UNKNOWN` |
| `seed_provenance` | `UNKNOWN` |
| `schema_checks_passed` | comma-separated list of verified canonical table names |

**What the launcher does NOT create during legacy adoption:**
- `schema_migrations` — NO
- `schema_seeds` — NO

**Pre-adoption verification:**
- Query `SELECT name FROM sqlite_master WHERE type='table' AND name IN (<13 canonical table names>)`
- If all 13 exist: adoption proceeds
- If any are missing: refuse with diagnostic listing missing tables

**Post-adoption future starts:**
- `launcher_metadata` exists AND `adoption_type='legacy'` AND `schema_migrations` absent → DATABASE_LEGACY_ADOPTED
- Skip ALL migration checks and seed checks. Start services directly.
- Emit informational log: `Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN`

**Upgrade path: NONE.**
- Because migration version is UNKNOWN, the launcher never computes pending migrations or enters any migration/seed execution code path for DATABASE_LEGACY_ADOPTED
- There is no separate `--upgrade` flag and no runtime upgrade-attempt path
- The only transition out of DATABASE_LEGACY_ADOPTED is `--reset` to destroy and re-bootstrap the database

**State machine update:**

| State | Detection | Action |
|-------|-----------|--------|
| DATABASE_LEGACY_UNTRACKED | File exists, app tables > 0, `schema_migrations` absent, `launcher_metadata` absent | REFUSE startup. Require `--reset` or `--adopt-legacy`. |
| DATABASE_LEGACY_ADOPTED | `launcher_metadata` exists with `adoption_type='legacy'`, `schema_migrations` absent | Skip all migration/seed checks. Start services. Emit provenance warning. No migration/seed execution code path — upgrade not possible. |

---

## D-002-002: Migration 009 confirmation predicate

### Problem

The prior design described the 009 confirmation gate with inconsistent predicates: "v7 or below", "crossing 009", "version <9", "below 8". These are all stale approximations. The exact predicate must be computable from database state alone.

### Source evidence

`database/migrations/009_populate_coordinates.sql:5-35` — contains 11 hardcoded `UPDATE land_plots SET coordinates = '...' WHERE id = 'plot-00X'` statements using Pune coordinates. These UPDATEs will overwrite any manually corrected or externally-sourced coordinate data.

Migration pending set is derived from `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`:

| Current max version | Pending set | 009 in pending? | Confirmation required? |
|---------------------|-------------|----------------|------------------------|
| 7 | {008, 009, 010} | YES | YES |
| 8 | {009, 010} | YES | YES |
| 9 | {010} | NO | NO |
| 10 | {} | NO | NO |
| absent (legacy) | UNKNOWN | UNKNOWN | No upgrade path — launcher never computes pending set or enters migration execution for DATABASE_LEGACY_ADOPTED |

### Correction

**Exact predicate:**

```
IF 009 ∈ pending_migrations AND NOT --confirm-upgrade THEN refuse startup
```

Where `pending_migrations` = `{N+1, N+2, ..., 10}` and `N` = `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`.

**All stale predicates replaced:**
- "v7 or below" → replaced with exact pending set predicate
- "crossing 009" → replaced (ambiguous, removed)
- "version <9" → replaced (version 8 confirmation required for same reason as v7)
- "below 8" → replaced (should be "009 in pending set")

**Error message when gated:**
```
Migration 009 (populate_coordinates) is pending. This migration overwrites the coordinates
column for land_plots plot-001 through plot-011. To confirm, re-run with --confirm-upgrade.
Pending migrations: 009, 010.
```

---

## D-002-003: Canonical seed set reconciliation

### Problem

The prior design inconsistently referenced "all 4 seeds" and "all 3 seeds" without a canonical determination. The actual canonical set must be established from repository evidence.

### Source evidence

`init-database.ps1:141` defines the canonical seed-loading array:

```powershell
$seedFiles = @("test_data.sql", "pune_extended_data.sql", "customer_module_seed.sql")
```

This array determines the bootstrap seed set. Exactly 3 files.

### Seed file inventory

| Seed file | Referenced by init-database.ps1? | Destructive ops | user_id column in farmers INSERT? | Canonical member? |
|-----------|--------------------------------|----------------|-----------------------------------|-------------------|
| `database/seeds/test_data.sql` | YES (`"test_data.sql"` at line 141) | NONE — INSERT OR REPLACE | YES | YES |
| `database/seeds/pune_extended_data.sql` | YES (`"pune_extended_data.sql"` at line 141) | YES — line 8-10: DELETE FROM policies, land_plots, farmers | YES | YES |
| `database/seeds/customer_module_seed.sql` | YES (`"customer_module_seed.sql"` at line 141) | YES — line 5-11: DELETE FROM 7 tables | YES | YES |
| `database/seeds/load_pune_data.sql` | NO (not in seedFiles array) | YES — line 1-3: DELETE FROM policies, land_plots, farmers | NO — MISSING at line 5 | NO |

`database/seeds/load_pune_data.sql` line 5:
```sql
INSERT INTO farmers (id, name, email, phone, address, village, district, state, ...)
--                                                    ^^^^ MISSING user_id
```

Migration `004_create_farmers.sql:6` defines:
```sql
user_id TEXT NOT NULL UNIQUE REFERENCES users(id)
```

This INSERT would fail with a NOT NULL constraint violation when `PRAGMA foreign_keys=ON`. This confirms `load_pune_data.sql` was designed for an incompatible schema version and is NOT part of the canonical bootstrap.

### Correction

**Canonical seed count:** 3
**Canonical seed execution order (matching init-database.ps1:141):**
1. `database/seeds/test_data.sql`
2. `database/seeds/pune_extended_data.sql`
3. `database/seeds/customer_module_seed.sql`

**`load_pune_data.sql` classification:** NOT_PART_OF_CANONICAL_BOOTSTRAP. Retained for development utility use only. The launcher seed loader must NOT include it in the canonical seed loop.

**All stale seed count references corrected:**
- "all 4 seeds" → corrected to "3 canonical seeds"
- "all 3 seeds" (when referring to something other than the canonical set) → verified against source truth

---

## Updated database state machine

| State | Detection | Action |
|-------|-----------|--------|
| DATABASE_ABSENT | `os.Stat("agri-insurance.db")` error | Create DB. Run 10 migrations (001→010). Run 3 canonical seeds in order. Create `schema_migrations` + `schema_seeds`. Start services. |
| DATABASE_EMPTY | File exists, 0 app tables | Same as ABSENT — full bootstrap. |
| DATABASE_LEGACY_UNTRACKED | App tables > 0, `schema_migrations` absent, `launcher_metadata` absent | REFUSE. Diagnostic: legacy untracked database. `--reset` or `--adopt-legacy` required. |
| DATABASE_LEGACY_ADOPTED | `launcher_metadata` exists with `adoption_type='legacy'`, `schema_migrations` absent | Skip all migrations/seeds. Start services. Provenance warning. No upgrade path — launcher never computes pending migrations or enters migration/seed execution. |
| DATABASE_CURRENT | `schema_migrations` max version = 10, dirty = false | No migrations/seeds. Start services. |
| DATABASE_SCHEMA_OUTDATED | Max version < 10, dirty = false | Compute pending set. IF 009 ∈ pending AND NOT `--confirm-upgrade`: refuse with diagnostic. Else apply pending migrations. Do NOT reapply seeds. Re-check state. |
| DATABASE_DIRTY_MIGRATION | `schema_migrations` dirty = true | Diagnostic. Refuse startup. Exit code 2. |

State count: **7 designed states** (was 6 after correction 001, +1 for LEGACY_ADOPTED separation from LEGACY_UNTRACKED).

---

## Updated validation plan

| ID | Purpose | Precondition | Action | Expected result |
|----|---------|-------------|--------|-----------------|
| V001 | Fresh bootstrap from absent | No `agri-insurance.db` | Run launcher | DB created, 10 migrations, 3 seeds, `schema_migrations` version=10, all services ready |
| V002 | Fresh bootstrap from empty | Empty DB file, no app tables | Run launcher | Same as V001 |
| V003 | Legacy db refuses startup | Legacy db via init-database.ps1 | Run launcher WITHOUT flags | Refuses with "Legacy untracked database detected" diagnostic |
| V004 | Legacy db --reset | Legacy db present | Run launcher WITH `--reset` | Delete DB, fresh bootstrap (10 migrations + 3 seeds), services start |
| V005 | Legacy db --adopt-legacy | Legacy db present | Run launcher WITH `--adopt-legacy` | Schema verified, `launcher_metadata` created with `adoption_type='legacy'` + `migration_provenance='UNKNOWN'`, no migrations/seeds run, services start |
| V006 | Legacy adopted startup | `launcher_metadata` adoption_type='legacy' | Run launcher | DATABASE_LEGACY_ADOPTED. Provenance warning. No migrations/seeds. Services start. |
| V007 | Legacy adopted zero migration/seed execution | `launcher_metadata` adoption_type='legacy', canonical migration files 001-010 exist on disk, canonical seed files exist on disk | Run launcher with migration/seed execution monitoring | DATABASE_LEGACY_ADOPTED. Provenance warning emitted. Zero migration SQL executed. Zero seed SQL executed. Services start. No upgrade code path entered. |
| V008 | Upgrade from v8 pending 009 | DB at migration v8 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {009,010}. 009 ∈ pending → refuses, exits 1. |
| V009 | Upgrade from v8 with confirm | DB at migration v8 | Run launcher WITH `--confirm-upgrade` | Pending = {009,010}. Confirm present → applies 009, 010. Coordinates overwritten. Services start. |
| V010 | Upgrade from v7 pending 009 | DB at migration v7 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {008,009,010}. 009 ∈ pending → refuses, exits 1. |
| V011 | Upgrade from v9, 009 not pending | DB at migration v9 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {010}. 009 ∉ pending → applies 010. Services start. |
| V012 | Database already at v10 | DB at migration v10 | Run launcher | DATABASE_CURRENT. No migrations/seeds. Services start. |
| V013 | Dirty migration state | `schema_migrations` dirty=true | Run launcher | Refuses, dirty-state diagnostic, exit 2. |
| V014 | Legacy adoption metadata | `launcher_metadata` exists | Read `launcher_metadata` rows | adoption_type='legacy', migration_provenance='UNKNOWN', seed_provenance='UNKNOWN', adoption_timestamp present. schema_migrations absent. |

Validation test count: **14** (was 13 after correction 001, +1 for V014 legacy metadata verification).

---

## Evidence summary

### Defect 1 evidence

- `init-database.ps1:95-106` — runs 10 `.read` migration commands sequentially, no version tracking
- `init-database.ps1:141` — runs 3 `.read` seed commands, no seed tracking
- No `schema_migrations` or version table created by legacy script
- Conclusion: LEGACY_ADOPTED must record `migration_provenance='UNKNOWN'` and `seed_provenance='UNKNOWN'`, not fabricate version/seed claims

### Defect 2 evidence

- `database/migrations/009_populate_coordinates.sql:5-35` — 11 hardcoded UPDATE statements overwriting plot-001 through plot-011 coordinates
- The gate predicate must be computable from `schema_migrations` alone (version or absence)
- Conclusion: exact predicate = `IF 009 ∈ pending_migrations AND NOT --confirm-upgrade THEN refuse`

### Defect 3 evidence

- `init-database.ps1:141` defines `$seedFiles = @("test_data.sql", "pune_extended_data.sql", "customer_module_seed.sql")` — **3 canonical seeds**
- `database/seeds/load_pune_data.sql:5` — farmers INSERT omits required `user_id TEXT NOT NULL UNIQUE` (migration `004_create_farmers.sql:6`), confirming structural incompatibility with canonical schema
- `database/seeds/load_pune_data.sql` is NOT in `init-database.ps1:141` seed array
- Conclusion: canonical seed count = 3; `load_pune_data.sql` is NOT_PART_OF_CANONICAL_BOOTSTRAP

---

## Stale claims removed

| Stale claim | Replacement |
|-------------|-------------|
| "all 4 seeds" | Corrected to "3 canonical seeds" |
| "v7 or below" 009 gate | Replaced with "009 ∈ pending_migrations" |
| "crossing 009" gate | Replaced (ambiguous) |
| "version <9" gate | Replaced (version 8 also requires confirmation) |
| "below 8" gate | Replaced |
| "create schema_migrations version=10" during adopt-legacy | Replaced with `launcher_metadata` migration_provenance='UNKNOWN' |
| "create schema_seeds marker" during adopt-legacy | Removed entirely |
| "pretending canonical seeds ran" during adopt-legacy | Removed — provenance is UNKNOWN |

---

## Stopping conditions

| Condition | Triggered | Evidence |
|-----------|-----------|----------|
| Provenance-safe legacy adoption cannot be designed | NO | `launcher_metadata` with `migration_provenance='UNKNOWN'` does not fabricate history |
| Migration 009 predicate cannot use exact pending set | NO | Directly computable from `SELECT version FROM schema_migrations ORDER BY DESC LIMIT 1` |
| Seed set cannot be determined from source truth | NO | `init-database.ps1:141` defines exact 3-file seed array; `load_pune_data.sql:5` missing `user_id` column confirms non-canonical status |

**CORRECTION_002_STATUS:** COMPLETE
**NEXT_REQUIRED_GATE:** DESIGN_CORRECTION_REVIEW → BOOTSTRAP_CHANGE_DESIGN_ARTIFACT_UPDATE → IMPLEMENTATION_AUTHORIZATION
