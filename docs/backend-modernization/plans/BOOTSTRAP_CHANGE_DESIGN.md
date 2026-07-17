# Bootstrap Change-Design — Canonical Implementation Source of Truth

**DOCUMENT_TYPE:** CANONICAL_CHANGE_DESIGN  
**DESIGN_ID:** BOOTSTRAP-SIMPLIFICATION  
**DESIGN_REVIEW:** PASSED  
**IMPLEMENTATION_SOURCE_OF_TRUTH:** YES  
**IMPLEMENTATION_AUTHORIZATION:** GRANTED
**SELECTED_ARCHITECTURE:** ARCHITECTURE B — SINGLE GO SUPERVISOR / DATABASE BOOTSTRAP EXECUTABLE  

---

## Document role

This document is the single canonical implementation source of truth for bootstrap simplification.

Historical correction artifacts (BOOTSTRAP_DESIGN_CORRECTION_002.md and the historically referenced but physically absent BOOTSTRAP_DESIGN_CORRECTION_001.md) are design-review provenance only.

An implementer must not need to reconstruct required behavior from correction documents or chat history.

---

## 1. User-facing goal

The target experience is:

1. Clone repository.
2. Run `npm install` in frontend if dependencies are not already valid, OR allow the launcher to perform the approved dependency bootstrap/freshness behavior.
3. Launch the project through one single launcher entrypoint.
4. The launcher determines SQLite database state.
5. If fresh, it creates and canonically bootstraps agri-insurance.db.
6. It starts all required backend services and frontend without opening multiple terminal windows.
7. It supervises all child processes.
8. It performs readiness validation.
9. The user interacts with the application.
10. Runtime admin/underwriter/customer writes persist in the shared writable SQLite database.
11. Normal restart does not destroy, reset, or reseed the database.

SQLite is a required runtime persistence engine for this project. Runtime data must persist across launcher restarts.

---

## 2. Architecture B — Single Go supervisor / database bootstrap executable

### Selected path

The launcher executable is a new Go module at:

```
backend/launcher/
```

`backend/launcher/go.mod` declares `module github.com/agronexus/launcher` and depends on `github.com/agronexus/shared` for database operations and configuration loading. A `replace` directive maps the shared dependency `../shared`.

### Justification

- `backend/shared/` is an existing Go module consumed by all services via `replace` directives — the launcher follows the same pattern.
- The shared module already contains `database.NewConnection`, `config.GetDbPath`, `config.GetEnv`, and `config.LoadEnvFile`. The launcher reuses these directly instead of duplicating them.
- The shared module does NOT contain HTTP/Gin dependencies that would be unused in the launcher — `go.mod` already has gin as an indirect dependency; the launcher's build will not import it.
- Placing the launcher outside any existing service module prevents import cycles and keeps the launcher decoupled from service-internal packages.
- No existing Go module (shared, auth-service, analytics-service, customer-service, gis-report-service) is a better host — all five have service-specific responsibilities or internal packages that should not import launcher code.

### Owned responsibilities

The launcher executable owns:

- **Repository-root discovery**: Detect project root (NOT from CWD alone; search upward for `.git` or well-known marker file).
- **Prerequisite validation**: Verify `go`, `node`, and `npm` are on PATH before attempting to start anything.
- **Frontend dependency freshness/bootstrap policy**: The approved SHA256 package-lock freshness-marker design (see Section 10).
- **SQLite database state detection**: The 7-state machine (see Section 7).
- **SQLite bootstrap**: Create empty DB file if absent/empty.
- **Migration discovery**: List files in `database/migrations/`.
- **Migration ordering**: Parse numeric prefix, order numerically.
- **Migration execution**: Execute SQL transactionally per migration.
- **Migration tracking**: Maintain `schema_migrations` for launcher-managed databases.
- **Seed execution**: Execute 3 canonical seeds once during fresh bootstrap.
- **Seed tracking**: Maintain `schema_seeds` for launcher-managed databases.
- **Legacy database detection**: Detect legacy (pre-launcher) databases.
- **Legacy adoption**: The `--adopt-legacy` flag writes `launcher_metadata` only.
- **Destructive reset handling**: The `--reset` flag deletes the database.
- **Migration 009 confirmation gate**: Check `--confirm-upgrade`.
- **Child process creation**: Start 5 child process trees.
- **stdout/stderr handling**: Capture and prefix child output with process label.
- **Readiness checks**: HTTP GET /health on each service.
- **Process supervision**: Monitor child processes, handle unexpected exits.
- **Coordinated shutdown**: Signal children, bounded wait, force kill, Job Object cleanup.
- **Windows process-tree cleanup semantics**: KILL_ON_JOB_CLOSE.
- **Final exit-code behavior**: 0 on success, 1 on user-actionable failure, 2 on dirty database state.

### DISTINCTION: design vs. implementation

This document defines the DESIGN. Implementation details (exact CLI flag parsing library, HTTP client construction for readiness, exact PRAGMA settings already established by shared/database/connection.go) are implementation-phase decisions.

### Internal package structure

The launcher module at `backend/launcher/` uses the following internal package structure:

```
backend/launcher/
  go.mod
  cmd/main.go
  internal/bootstrap/
  internal/database/
  internal/dependencies/
  internal/process/
  internal/readiness/
```

Package responsibilities:

- **cmd/main.go**: Parse approved CLI flags, discover repository root, load launcher configuration, coordinate top-level launcher lifecycle, map final failure category to process exit code.
- **internal/bootstrap**: Canonical migration discovery, numeric ordering validation, canonical seed discovery, migration/seed checksum calculation, migration execution orchestration, seed execution orchestration, migration 009 confirmation gate.
- **internal/database**: Database state detection, schema_migrations management, schema_seeds management, launcher_metadata management, canonical table identity verification, bootstrap integrity validation.
- **internal/dependencies**: Frontend package-lock SHA256, dependency freshness marker validation, npm install execution, atomic marker update.
- **internal/process**: Child process definitions, child launch, stdout/stderr prefixing, process supervision, unexpected-exit fail-fast handling, coordinated shutdown, platform-specific process-tree cleanup.
- **internal/readiness**: HTTP readiness polling, timeout handling, readiness diagnostics, final port-release validation.

Do not create a single giant main.go.
Do not create cross-package import cycles.

---

## 3. SQLite runtime model

- `agri-insurance.db` is the shared writable SQLite runtime database.
- Backend services continue to read and write this database.
- Admin/underwriter/customer workflows may create or update runtime data.
- Runtime data must persist across launcher restarts.
- Seeds are bootstrap-only. Normal startup must never reapply seeds.
- `DATABASE_CURRENT` must never reset or reseed.
- `DATABASE_SCHEMA_OUTDATED` may apply pending migrations but must never reapply seeds.
- `--reset` is explicitly destructive and operator initiated.

### Current database path assumptions and risks

Three different path resolution strategies exist across the five services:

| Service | Resolution strategy | Risk |
|---------|-------------------|------|
| auth-service | `shared/config.GetDbPath()` — searches upward for .env, joins DB_PATH or defaults to `agri-insurance.db` in project root | None — consistent with shared module |
| analytics-service | `shared/config.GetDbPath()` — same as auth | None |
| gis-report-service | `shared/config.GetDbPath()` — same as auth | None |
| customer-service | Hardcoded `"../../agri-insurance.db"` relative to CWD at `cmd/main.go:20` | Fragile — breaks if CWD differs from `backend/customer-service/`; also ignores DB_PATH env |

**Implementation concern:** The customer-service hardcoded relative path (`../../agri-insurance.db`) is inconsistent with the other three services. The launcher starts services from the repository root; customer-service must be started from the correct CWD or its path resolution must be updated. This is an implementation concern within the bootstrap simplification scope.

---

## 4. Canonical migration set

### Migration files

Reconciled from repository source truth in `database/migrations/`:

| # | Filename | Contents |
|---|----------|----------|
| 001 | `001_create_users.sql` | CREATE TABLE users, indexes, trigger |
| 002 | `002_create_otps.sql` | CREATE TABLE otps, indexes |
| 003 | `003_create_refresh_tokens.sql` | CREATE TABLE refresh_tokens, indexes |
| 004 | `004_create_farmers.sql` | CREATE TABLE farmers, indexes, trigger |
| 005 | `005_create_land_plots.sql` | CREATE TABLE land_plots, indexes, trigger |
| 006 | `006_create_policies.sql` | CREATE TABLE policies, indexes, trigger |
| 007 | `007_create_reports.sql` | CREATE TABLE reports, indexes |
| 008 | `008_add_coordinates_to_land_plots.sql` | ALTER TABLE land_plots ADD COLUMN coordinates TEXT |
| 009 | `009_populate_coordinates.sql` | 11 UPDATE statements overwriting coordinates for plot-001 through plot-011 |
| 010 | `010_customer_module_schema.sql` | CREATE TABLE claims, claim_documents, policy_change_requests, policy_cancellation_requests, profile_update_requests, notifications; indexes; triggers |

Total: **10 canonical migrations**.

### Ordering rule

Migration ordering must use parsed numeric prefixes (three-digit prefix from filename before the first `_`). Lexicographic filename sorting alone is not the canonical ordering rule, although for the current prefix set (`001`–`010`) both produce the same result.

### Validation rules

- **Duplicate migration numbers**: If two files share the same numeric prefix, refuse startup with diagnostic.
- **Missing numbers**: If any number in the expected 001–010 sequence is absent, refuse startup with diagnostic.

### Migration history schema

Canonical `schema_migrations` table design:

```sql
CREATE TABLE schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL,
    execution_time_ms INTEGER NOT NULL,
    dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
);
```

### Execution semantics

- Each migration executes as a single SQL batch.
- Transaction boundary: Each migration is wrapped in `BEGIN` / `COMMIT`. If the migration SQL itself begins a transaction, the outer transaction must not double-wrap. The implementation must reconcile SQLite transaction behavior against the actual migration SQL files before execution. If a canonical migration file itself contains BEGIN/COMMIT transaction control, stop and report the exact file before implementation rather than inventing nested transaction semantics.
- On SQL execution failure: roll back, refuse startup, emit diagnostic with the failing migration number and error.
- For launcher-managed databases (DATABASE_ABSENT → fresh bootstrap, DATABASE_SCHEMA_OUTDATED → upgrade): each successfully executed migration records a row in `schema_migrations`.

### Migration checksum algorithm

1. Read migration SQL file bytes.
2. Interpret content as UTF-8.
3. Normalize CRLF line endings to LF.
4. Normalize remaining standalone CR line endings to LF.
5. Trim leading and trailing Unicode whitespace from the full SQL content.
6. Compute SHA256 over the UTF-8 bytes of the normalized content.
7. Store lowercase hexadecimal SHA256.

### Migration checksum verification

For every migration version recorded in `schema_migrations`:

- Locate the canonical migration file with the same parsed numeric version.
- Compute current normalized SHA256.
- Compare against stored checksum.

**If stored checksum != current checksum:**
- Refuse startup.
- Execute zero migration SQL.
- Execute zero seed SQL.
- Start zero services.
- Emit diagnostic containing: migration version, migration filename, expected stored checksum, actual current checksum.
- Do not silently repair the checksum.
- Do not update the stored checksum.
- Do not replay the migration.

### Dirty migration semantics

Before executing migration N:

1. Insert `schema_migrations` row for N with:
   - `version=N`
   - `name=`canonical filename
   - `checksum=`computed checksum
   - `applied_at=`current ISO8601 timestamp
   - `execution_time_ms=0`
   - `dirty=1`

2. Execute migration N transactionally.

3. On successful COMMIT:
   - Update the same row: `execution_time_ms=`measured execution duration, `dirty=0`.

4. If SQL execution or COMMIT fails:
   - Attempt rollback.
   - Leave migration N recorded `dirty=1`.
   - Exit with DATABASE_DIRTY_MIGRATION semantics.
   - Do not execute later migrations.
   - Do not execute seeds.
   - Do not start services.

---

## 5. Canonical seed set

### Seed files

Reconciled from `init-database.ps1:141` (source truth for legacy bootstrap seed order):

| # | File | Destructive operations | user_id column | Status |
|---|------|----------------------|----------------|--------|
| 1 | `database/seeds/test_data.sql` | INSERT OR REPLACE only | YES | CANONICAL |
| 2 | `database/seeds/pune_extended_data.sql` | DELETE FROM policies, land_plots, farmers (lines 8-10) | YES | CANONICAL |
| 3 | `database/seeds/customer_module_seed.sql` | DELETE FROM 7 tables (lines 5-11); wrapped in BEGIN/COMMIT | N/A — customer module tables | CANONICAL |

Total: **3 canonical seeds**.

Seed execution order (matching `init-database.ps1:141`):
1. `database/seeds/test_data.sql`
2. `database/seeds/pune_extended_data.sql`
3. `database/seeds/customer_module_seed.sql`

### Classification of load_pune_data.sql

`database/seeds/load_pune_data.sql` is classified as:

**NOT_PART_OF_CANONICAL_BOOTSTRAP.**

Evidence:
- Not referenced in `init-database.ps1:141` seed array.
- Line 5: `INSERT INTO farmers` omits the `user_id` column (`user_id TEXT NOT NULL UNIQUE REFERENCES users(id)` defined in `004_create_farmers.sql:6`). With `PRAGMA foreign_keys=ON`, this INSERT would fail with a NOT NULL constraint violation.
- Retained for development utility use only. The launcher seed loader must NOT include it in the canonical seed loop.

### Execution semantics during fresh bootstrap

Seeds execute only during DATABASE_ABSENT or DATABASE_EMPTY full canonical bootstrap.

After seed execution, the launcher records that seeds have been applied (see Section 6 — seed tracking).

### Destructive SQL present in canonical seeds

- `pune_extended_data.sql` lines 8-10: `DELETE FROM policies; DELETE FROM land_plots; DELETE FROM farmers;` — destroys previously inserted seed data and replaces it with Pune-specific data. This is intentional: the canonical seed ordering expects `test_data.sql` to create base data, then `pune_extended_data.sql` to replace it with Pune-specific records.
- `customer_module_seed.sql` lines 5-11: `DELETE FROM` 7 tables (claim_documents, claims, policy_change_requests, policy_cancellation_requests, profile_update_requests, notifications, reports) then DELETEs 3 specific policies and re-inserts them with PMFBY-compliant policy numbers.

### Seed tracking — resolved design

Canonical `schema_seeds` table design:

```sql
CREATE TABLE schema_seeds (
    name TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL
);
```

**Seed checksum algorithm** is IDENTICAL to the migration checksum algorithm (Section 4).

**Canonical seed identities** are exact repository-relative filenames:
- `database/seeds/test_data.sql`
- `database/seeds/pune_extended_data.sql`
- `database/seeds/customer_module_seed.sql`

**Seed execution scope:** Seeds execute ONLY during fresh canonical bootstrap (DATABASE_ABSENT, DATABASE_EMPTY, or explicit `--reset` transition into fresh bootstrap).

**Seed execution order:**
1. `database/seeds/test_data.sql`
2. `database/seeds/pune_extended_data.sql`
3. `database/seeds/customer_module_seed.sql`

**After each seed successfully completes:**
Insert its name, checksum, and current ISO8601 `applied_at` into `schema_seeds`.

**Seed failure behavior:**
- If any canonical seed fails: attempt rollback according to the seed's actual transaction ownership, refuse startup, do not start services, do not execute later seeds.
- The database is considered bootstrap-failed and must not be classified DATABASE_CURRENT merely because `schema_migrations` reached version 010.

**Bootstrap integrity failure condition:**
If migration version 010 is current but `schema_seeds` is absent, incomplete, or checksum-mismatched for a launcher-managed database:
- Do not classify DATABASE_CURRENT.
- Do not automatically rerun seeds.
- Record this as an explicit bootstrap integrity failure diagnostic requiring `--reset`.
- This is outside the 7-state normal state machine. It is a bootstrap integrity failure condition, not an eighth normal state.

---

## 6. Seed tracking — resolved design

The canonical `schema_seeds` table (defined in Section 5) is the sole deterministic record of seed execution for launcher-managed databases.

### Seed execution rules

- Seeds execute ONLY during DATABASE_ABSENT → fresh bootstrap or DATABASE_EMPTY → fresh bootstrap.
- Seed execution is allowed ONLY when `--reset` transitions into a fresh bootstrap.
- After each seed successfully completes: the launcher inserts a row in `schema_seeds` with the seed's canonical filename, computed checksum, and ISO8601 timestamp.
- Ordinary startup (DATABASE_CURRENT, DATABASE_SCHEMA_OUTDATED, DATABASE_LEGACY_ADOPTED) never executes seeds.
- DATABASE_SCHEMA_OUTDATED migration upgrades never execute seeds.

### Bootstrap integrity failure

If `schema_migrations` reports version 010 but `schema_seeds` is absent, incomplete, or contains a checksum mismatch:
- The database is NOT classified DATABASE_CURRENT.
- The launcher records this as a bootstrap integrity failure condition requiring operator `--reset`.
- This is a failure condition outside the normal 7-state machine. No eighth normal state is created.

### Legacy adopted databases

DATABASE_LEGACY_ADOPTED databases have no `schema_seeds` table and are not subject to seed tracking requirements. They start normally with zero seed SQL executed.

---

## 7. Exact 7-state database state machine

The canonical design contains exactly these seven designed states.

### State 1: DATABASE_ABSENT

| Aspect | Detail |
|--------|--------|
| Detection | `os.Stat("agri-insurance.db")` returns error (file does not exist) |
| Allowed flags | `--reset` (no-op — nothing to reset), `--adopt-legacy` (refuse — no legacy db to adopt) |
| Migration behavior | Apply all 10 migrations (001→010) |
| Seed behavior | Run all 3 canonical seeds in order |
| Startup behavior | Full canonical bootstrap. Create DB, run migrations, run seeds, start services |
| Diagnostic | "Database not found. Performing fresh bootstrap..." |

### State 2: DATABASE_EMPTY

| Aspect | Detail |
|--------|--------|
| Detection | File exists, `SELECT count(*) FROM sqlite_master WHERE type='table'` = 0 |
| Allowed flags | `--reset` (delete and recreate — same effect), `--adopt-legacy` (refuse — no tables to adopt) |
| Migration behavior | Same as ABSENT — apply all 10 migrations |
| Seed behavior | Same as ABSENT — run all 3 canonical seeds |
| Startup behavior | Same as ABSENT — full canonical bootstrap |
| Diagnostic | "Database file exists but is empty. Performing fresh bootstrap..." |

### State 3: DATABASE_LEGACY_UNTRACKED

| Aspect | Detail |
|--------|--------|
| Detection | File exists; application tables exist (>0); `schema_migrations` absent; `launcher_metadata` absent |
| Allowed flags | `--reset` or `--adopt-legacy` |
| Migration behavior | REFUSE. No migration execution without operator intent |
| Seed behavior | REFUSE. No seed execution without operator intent |
| Startup behavior | **REFUSED.** Diagnostic: "Legacy untracked database detected. This database was created by a pre-launcher script. Use --reset to destroy and re-bootstrap, or --adopt-legacy to adopt with provenance=UNKNOWN." |
| State transitions | `--reset` → DATABASE_ABSENT (delete file). `--adopt-legacy` → DATABASE_LEGACY_ADOPTED |

### State 4: DATABASE_LEGACY_ADOPTED

| Aspect | Detail |
|--------|--------|
| Detection | `launcher_metadata` exists with `adoption_type='legacy'`; `schema_migrations` absent |
| Allowed flags | `--reset` (destroy and re-bootstrap) |
| Migration behavior | **SKIP ALL.** Execute zero migration SQL. Never compute `pending_migrations` |
| Seed behavior | **SKIP ALL.** Execute zero seed SQL |
| Startup behavior | **ALLOWED.** Emit provenance warning: "Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN" |
| State transitions | Only `--reset` → DATABASE_ABSENT (delete file then fresh bootstrap) |
| Upgrade path | **NONE.** There is no `--upgrade` flag. The launcher never enters migration or seed execution code paths for this state |

### State 5: DATABASE_CURRENT

| Aspect | Detail |
|--------|--------|
| Detection | `schema_migrations` exists; migration versions 001–010 present; every migration dirty=0; all recorded migration checksums match canonical files; `schema_seeds` exists; exactly the 3 canonical seed identities recorded; all 3 recorded seed checksums match canonical seed files |
| Allowed flags | `--reset` (destroy and re-bootstrap) |
| Migration behavior | NONE. All migrations applied |
| Seed behavior | NONE. Seeds are bootstrap-only |
| Startup behavior | ALLOWED. "Database is current (migration 010). Starting services." |
| State transitions | `--reset` → DATABASE_ABSENT |
| Bootstrap integrity failure | If `schema_migrations` reports version 010 but `schema_seeds` is absent/incomplete/mismatched: NOT classified DATABASE_CURRENT. Record explicit bootstrap integrity failure diagnostic requiring `--reset`. |

### State 6: DATABASE_SCHEMA_OUTDATED

| Aspect | Detail |
|--------|--------|
| Detection | `schema_migrations` exists; no dirty migration exists; migration history/checksums for already-applied migrations are valid; applied migration versions form a contiguous prefix starting at 001; `SELECT max(version) FROM schema_migrations WHERE dirty=0` = N (N < 10) |
| Allowed flags | `--reset`, `--confirm-upgrade` (see Migration 009 gate) |
| Migration behavior | Compute `pending_migrations` = {N+1, N+2, ..., 10}. Apply pending migrations if `--confirm-upgrade` is provided (or if 009 is not in the pending set). See Section 9 for 009 gate |
| Seed behavior | **NEVER.** DATABASE_SCHEMA_OUTDATED must never reapply seeds |
| Startup behavior | Conditional — may refuse if 009 gate triggers (see Section 9). After successful migration execution, re-check state |
| Diagnostic | Emit pending set: "Pending migrations: 008, 009, 010." |

### State 7: DATABASE_DIRTY_MIGRATION

| Aspect | Detail |
|--------|--------|
| Detection | `schema_migrations` has any row with `dirty=true` |
| Allowed flags | None (manual intervention required) |
| Migration behavior | REFUSE |
| Seed behavior | REFUSE |
| Startup behavior | **REFUSED.** Diagnostic: "Migration <N> is marked dirty. Manual intervention required. The migration may have failed partway. Manual database recovery is needed." |
| Exit code | 2 |
| State transitions | Only manual recovery (outside launcher scope) |

---

## 8. Legacy adoption (`--adopt-legacy`)

### Pre-adoption verification

Query `SELECT name FROM sqlite_master WHERE type='table' AND name IN (<13 canonical table names>)`.

The 13 canonical application tables (derived from migration source truth):

| # | Table | Created in migration |
|---|-------|---------------------|
| 1 | `users` | 001 |
| 2 | `otps` | 002 |
| 3 | `refresh_tokens` | 003 |
| 4 | `farmers` | 004 |
| 5 | `land_plots` | 005 |
| 6 | `policies` | 006 |
| 7 | `reports` | 007 |
| 8 | `claims` | 010 |
| 9 | `claim_documents` | 010 |
| 10 | `policy_change_requests` | 010 |
| 11 | `policy_cancellation_requests` | 010 |
| 12 | `profile_update_requests` | 010 |
| 13 | `notifications` | 010 |

If any of the 13 required tables is missing: refuse adoption with diagnostic listing the missing table names.

### Adoption action

Successful adoption creates `launcher_metadata` only (a simple key-value table):

```sql
CREATE TABLE launcher_metadata (
    key TEXT PRIMARY KEY,
    value TEXT
);
```

**Rows inserted during adoption:**

| key | value |
|-----|-------|
| `adoption_type` | `legacy` |
| `adoption_timestamp` | ISO8601 datetime |
| `migration_provenance` | `UNKNOWN` |
| `seed_provenance` | `UNKNOWN` |
| `schema_checks_passed` | comma-separated list of verified canonical table names |

### What the launcher does NOT create during legacy adoption

- `schema_migrations` — NO
- `schema_seeds` — NO
- Any fabricated version claim — NO

### Post-adoption detection predicate

`launcher_metadata` exists AND `adoption_type = 'legacy'` AND `schema_migrations` absent → **DATABASE_LEGACY_ADOPTED**

### Normal adopted startup behavior

- **ALLOWED.** Skip ALL migration checks. Skip ALL seed checks. Execute ZERO migration SQL. Execute ZERO seed SQL.
- Emit provenance warning.
- Start services.

### Upgrade path

**NONE.** Because migration version is UNKNOWN, the launcher never computes `pending_migrations` or enters any migration/seed execution code path for DATABASE_LEGACY_ADOPTED.

There is no `--upgrade` flag and no runtime upgrade-attempt path.

The only transition out of DATABASE_LEGACY_ADOPTED is `--reset` to destroy and re-bootstrap the database.

---

## 9. Migration 009 confirmation gate

### Source evidence

`database/migrations/009_populate_coordinates.sql` lines 5-35 contain 11 hardcoded `UPDATE` statements:

```sql
UPDATE land_plots SET coordinates = '...' WHERE id = 'plot-001';
...
UPDATE land_plots SET coordinates = '...' WHERE id = 'plot-011';
```

These UPDATEs overwrite any manually corrected or externally-sourced coordinate data (set by migration 008 which added the nullable `coordinates` column). The risk is irreversible data loss if an operator has curated per-plot coordinates.

### Exact predicate

```
IF 009 ∈ pending_migrations AND NOT --confirm-upgrade THEN refuse startup
```

Where `pending_migrations` = `{N+1, N+2, ..., 10}` and N = `SELECT max(version) FROM schema_migrations WHERE dirty=0`.

### Scope

This predicate applies ONLY to DATABASE_SCHEMA_OUTDATED with trustworthy `schema_migrations` history.

It does NOT apply to DATABASE_LEGACY_ADOPTED (the launcher never computes `pending_migrations` for legacy adopted databases).

### Examples

| Current max version | Pending set | 009 in pending? | Confirmation required? |
|---------------------|-------------|----------------|------------------------|
| 7 | {008, 009, 010} | YES | YES |
| 8 | {009, 010} | YES | YES |
| 9 | {010} | NO | NO |
| 10 | {} | NO | NO |
| absent (legacy) | UNKNOWN | UNKNOWN | NO — launcher never computes pending set for DATABASE_LEGACY_ADOPTED |

### Error diagnostic

```
Migration 009 (populate_coordinates) is pending. This migration overwrites the coordinates
column for land_plots plot-001 through plot-011. To confirm, re-run with --confirm-upgrade.
Pending migrations: 009, 010.
```

### Stale predicates — DO NOT USE

- v7 or below
- crossing 009
- version <9
- below 8

---

## 10. Frontend dependency freshness policy

### Required invariant

The launcher must deterministically decide whether frontend dependencies (installed in `frontend/node_modules/`) correspond to the current `frontend/package-lock.json` without running `npm install` on every startup.

### Approved design — resolved (DEC-003)

**Selected marker:** `frontend/node_modules/.dependency-freshness`

The marker is generated machine state. It is not repository source state. It must not be committed.

**Marker content:**
Lowercase hexadecimal SHA256 of the current `frontend/package-lock.json` bytes.

**Package-lock freshness hashing:**
Compute SHA256 over the raw `package-lock.json` file bytes. Do NOT normalize `package-lock.json`.

**Freshness predicate:**

Frontend dependencies are STALE if ANY of:
- `frontend/node_modules` does not exist
- `frontend/node_modules/.dependency-freshness` does not exist
- Marker content is not a valid 64-character lowercase hexadecimal SHA256
- Marker hash != SHA256(raw `frontend/package-lock.json` bytes)

**When stale:**
1. Run `npm install` from `frontend/` using direct child-process execution without opening a new terminal window.
2. If `npm install` exits successfully: recompute SHA256 of raw `frontend/package-lock.json` bytes and atomically write the lowercase hexadecimal hash to `frontend/node_modules/.dependency-freshness`.
3. If `npm install` fails: do not write/update marker, do not start services, exit non-zero.

**When fresh:**
Skip `npm install`.

**What NOT to use (explicit prohibitions):**
- Do NOT compare `package-lock.json` against `node_modules/.package-lock.json`.
- Do NOT use mtimes as freshness truth.
- Do NOT use any marker outside `node_modules/` (e.g. `frontend/.dependency-freshness` or `frontend/.bootstrap-freshness`).

---

## 11. Process supervision

### Single launcher process model

The launcher starts all 5 child process trees as a single OS process supervisor. No multiple terminal windows. No `Start-Process`-per-service terminal explosion.

### Child process families

| # | Label | Command | Port | Startup priority |
|---|-------|---------|------|------------------|
| 1 | auth-service | `go run ./cmd/` in `backend/auth-service/` | 8001 | 1 |
| 2 | customer-service | `go run ./cmd/` in `backend/customer-service/` | 8004 | 2 |
| 3 | analytics-service | `go run ./cmd/` in `backend/analytics-service/` | 8082 | 3 |
| 4 | gis-report-service | `go run ./cmd/` in `backend/gis-report-service/` | 8083 | 4 |
| 5 | frontend | `npm run dev` in `frontend/` | 3000 | 5 |

**Process launch ordering:** Backend services (1-4) start before frontend (5), because the frontend dev server may proxy requests during its own startup.

**CWD for each child:** Must be set to the service's own root directory so that relative path resolution (especially customer-service's `../../agri-insurance.db`) works correctly.

### stdout/stderr strategy

Each child's stdout and stderr are captured and prefixed with the process label. Example output:

```
[auth-service] Starting Auth Service on port 8001
[customer-service] Starting Customer Service on port 8004
```

### Readiness checks

For each backend service, perform HTTP GET to `http://127.0.0.1:<port>/health`:

- **Readiness timeout:** Configurable via `AGRONEXUS_READINESS_TIMEOUT_SECONDS`. Default: 30 seconds. Invalid, zero, or negative values: refuse launcher startup with diagnostic.
- **Polling interval:** 1 second. The launcher polls readiness once per second until ready, configured timeout expires, or child exits before readiness.
- **Max attempts:** Derived from timeout / interval. Do not encode a separate contradictory fixed max-attempt constant.

Frontend readiness: Verify the Vite dev server responds on port 3000 (HTTP GET `/` returns non-error).

If a service does not become ready within the configured timeout, the launcher exits with an error diagnostic.

If a child exits before becoming ready, the unexpected-exit policy applies (see below).

### Child unexpected-exit behavior — FAIL FAST

If any supervised child exits unexpectedly after launch:

1. Log child label.
2. Log PID.
3. Log exit code or available termination reason.
4. Mark launcher run failed.
5. Initiate coordinated shutdown of all remaining children.
6. Perform bounded shutdown.
7. Perform forced cleanup if necessary.
8. Validate final port release.
9. Launcher exits non-zero.

**Do not automatically restart children.**

### Launcher exit behavior

On SIGINT/SIGTERM (or operator Ctrl+C):

1. Initiate coordinated shutdown.
2. Send shutdown signal to all children.
3. Wait bounded duration for graceful shutdown.
4. If children still running after timeout, force-kill process tree.
5. Verify ports are released.
6. Exit.

### Windows process-tree semantics

**Approved design: Windows Job Object with `KILL_ON_JOB_CLOSE`.**

Each child process is assigned to a Windows Job Object. When the launcher exits (even unexpectedly), the Job Object handle is closed by the OS, which terminates all associated processes.

**DO NOT claim:**
- `TerminateProcess` sends SIGINT (it does not — it terminates immediately without cleanup).
- Deterministic graceful Ctrl+C propagation to all Windows child processes (Windows does not guarantee this across process trees).

**Distinction:**
- Graceful shutdown: Send Ctrl+Break or equivalent signal; wait bounded time.
- Bounded wait: 10 seconds (DEC-005).
- Forced termination: `TerminateProcess` (last resort).
- Job Object guarantee: OS-level cleanup if launcher dies unexpectedly.

### Final port-release validation

After shutdown, verify that ports 8001, 8004, 8082, 8083, 3000 are no longer in use. Emit warning if any port remains held.

---

## 12. Proxy architecture preservation

The project already completed proxy reconciliation (P0-001 JWT enforcement and POST_P0_001_FRONTEND_ALIGNMENT).

### Contract

The launcher starts services on their service ports:

| Service | Port |
|---------|------|
| auth-service | 8001 |
| customer-service | 8004 |
| analytics-service | 8082 |
| gis-report-service | 8083 |
| frontend (Vite dev) | 3000 |

Frontend uses stable relative `/api/*` request paths. The launcher must NOT cause frontend source to bypass the proxy architecture. Frontend must NOT contain hardcoded backend service origins (`http://localhost:8001`, `http://localhost:8004`, `http://localhost:8082`, `http://localhost:8083`).

### Six known request families

| Family | Frontend path | Proxy routing | Target service |
|--------|--------------|---------------|----------------|
| AUTH | `/api/auth/*` | Vite → 127.0.0.1:8001; Nginx → auth_service | auth-service |
| CUSTOMER | `/api/customer/*` | Vite → 127.0.0.1:8004; Nginx → customer_service | customer-service |
| UNDERWRITER | `/api/underwriter/*` | Vite → 127.0.0.1:8004; Nginx → customer_service | customer-service |
| ANALYTICS | `/api/analytics/*` | Vite → 127.0.0.1:8082 (rewrite /api/analytics → /api); Nginx → analytics_service (rewrite /api/analytics/(.*) → /api/$1) | analytics-service |
| GIS | `/api/gis/*` | Vite → 127.0.0.1:8083 (rewrite /api/gis → /api); Nginx → gis_service (rewrite /api/gis/(.*) → /api/$1) | gis-report-service |
| REPORTS | `/api/reports/*`, `/reports/*` | Vite → 127.0.0.1:8083 / 8004; Nginx → gis_service / customer_service | gis-report-service, customer-service |

This bootstrap design is not authorized to redesign these API contracts.

### Development vs. production

- Development: Vite proxy (configured in `frontend/vite.config.ts` and `frontend/vite.config.js`).
- Production: Nginx reverse-proxy (`nginx/conf.d/agrisompo.conf`).
- The launcher's presence does not alter this architecture. The launcher starts the same services on the same ports; the proxy layer remains between frontend and backend.

---

## 13. Legacy script retirement design

### Current script inventory

| Script | Path | Classification | Notes |
|--------|------|---------------|-------|
| `init-database.ps1` | Repository root | **CANONICAL_REPLACEMENT_TARGET** | Legacy database init script; to be replaced by launcher bootstrap |
| `start-services.ps1` | Repository root | **CANONICAL_REPLACEMENT_TARGET** | Multi-window service starter; to be replaced by launcher process supervision |
| `start-nginx.ps1` | `nginx/` | **DEVELOPMENT_UTILITY** | Nginx start convenience script; may remain for development use |
| `stop-nginx.ps1` | `nginx/` | **DEVELOPMENT_UTILITY** | Nginx stop convenience script; may remain for development use |

### Classification definitions

| Classification | Meaning |
|---------------|---------|
| `CANONICAL_REPLACEMENT_TARGET` | This script's functionality is absorbed by the launcher. After launcher implementation, this script is redundant for the canonical workflow. |
| `LEGACY_REDUNDANT` | Already superceded; no longer needed. |
| `DEVELOPMENT_UTILITY` | Not part of canonical bootstrap; useful for development workflows that bypass the launcher. |
| `ALREADY_DELETED_PRE_MODERNIZATION` | Present in Git history but not in working tree; predates modernization. |
| `HUMAN_DECISION_REQUIRED` | Requires operator decision about retention or deletion. |

### Future disposition

After launcher implementation:

- `init-database.ps1` → retained as reference; not deleted (historical evidence).
- `start-services.ps1` → retained as reference; not deleted (historical evidence).
- `start-nginx.ps1` / `stop-nginx.ps1` → retained as development utility.
- The launcher becomes the single documented entrypoint.

---

## 14. Validation plan

### Database-state validation cases (33 required)

| ID | Purpose | Precondition | Action | Expected result |
|----|---------|-------------|--------|-----------------|
| V001 | Fresh bootstrap from absent | No `agri-insurance.db` | Run launcher | DB created, 10 migrations applied, 3 seeds applied, `schema_migrations` version=10, all services ready |
| V002 | Fresh bootstrap from empty | Empty DB file, no app tables | Run launcher | Same as V001 |
| V003 | Legacy db refuses startup | Legacy db via `init-database.ps1` | Run launcher WITHOUT flags | Refuses with "Legacy untracked database detected" diagnostic |
| V004 | Legacy db --reset | Legacy db present | Run launcher WITH `--reset` | Delete DB, fresh bootstrap (10 migrations + 3 seeds), services start |
| V005 | Legacy db --adopt-legacy | Legacy db present | Run launcher WITH `--adopt-legacy` | Schema verified (13 tables), `launcher_metadata` created with `adoption_type='legacy'` + `migration_provenance='UNKNOWN'`, no migrations/seeds run, services start |
| V006 | Legacy adopted startup | `launcher_metadata` `adoption_type='legacy'` | Run launcher | DATABASE_LEGACY_ADOPTED. Provenance warning. No migrations/seeds. Services start. |
| V007 | Legacy adopted zero migration/seed execution | `launcher_metadata` `adoption_type='legacy'`, canonical migration files 001-010 exist on disk, canonical seed files exist on disk | Run launcher with migration/seed execution monitoring | DATABASE_LEGACY_ADOPTED. Provenance warning emitted. **Zero migration SQL executed. Zero seed SQL executed.** Services start. No upgrade code path entered. |
| V008 | Upgrade from v8 pending 009 | DB at migration v8 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {009,010}. 009 ∈ pending → refuses, exits 1. |
| V009 | Upgrade from v8 with confirm | DB at migration v8 | Run launcher WITH `--confirm-upgrade` | Pending = {009,010}. Confirm present → applies 009, 010. Coordinates overwritten. Services start. |
| V010 | Upgrade from v7 pending 009 | DB at migration v7 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {008,009,010}. 009 ∈ pending → refuses, exits 1. |
| V011 | Upgrade from v9, 009 not pending | DB at migration v9 | Run launcher WITHOUT `--confirm-upgrade` | Pending = {010}. 009 ∉ pending → applies 010. Services start. |
| V012 | Database already at v10 | DB at migration v10 | Run launcher | DATABASE_CURRENT. No migrations/seeds. Services start. |
| V013 | Dirty migration state | `schema_migrations` dirty=true | Run launcher | Refuses, dirty-state diagnostic, exit 2. |
| V014 | Legacy adoption metadata verification | `launcher_metadata` exists | Read `launcher_metadata` rows | `adoption_type='legacy'`, `migration_provenance='UNKNOWN'`, `seed_provenance='UNKNOWN'`, `adoption_timestamp` present. `schema_migrations` absent. |
| V015 | Migration checksum mismatch refusal | DB with known checksum in `schema_migrations`; alter migration file on disk | Run launcher | Refuses startup with diagnostic: migration version, filename, expected checksum, actual checksum. Zero migration SQL. Zero seed SQL. Zero services. |
| V016 | Migration dirty-row behavior | `schema_migrations` row with dirty=1 | Run launcher | DATABASE_DIRTY_MIGRATION. Diagnostic. Exit 2. |
| V017 | Migration history gap rejection | `schema_migrations` has versions 001-005, 007 (missing 006) | Run launcher | Refuses startup with gap diagnostic. |
| V018 | Migration duplicate-number rejection | Two migration files with prefix 006 | Run launcher | Refuses startup with duplicate diagnostic. |
| V019 | Migration missing-file rejection | `schema_migrations` records version 006 but no 006 file exists | Run launcher | Refuses with missing file diagnostic. |
| V020 | schema_seeds exact canonical identity verification | Bootstrap with canonical seeds | Verify `schema_seeds` | Exactly 3 rows: `test_data.sql`, `pune_extended_data.sql`, `customer_module_seed.sql`. |
| V021 | Seed checksum mismatch bootstrap integrity failure | Bootstrap complete; alter seed file, delete `schema_seeds`, re-run | Run launcher | Bootstrap integrity failure diagnostic. Not DATABASE_CURRENT. Requires `--reset`. |
| V022 | Incomplete seed tracking bootstrap integrity failure | Bootstrap complete; delete one `schema_seeds` row | Run launcher | Bootstrap integrity failure diagnostic. |
| V023 | Dependency marker absent | Delete `frontend/node_modules/.dependency-freshness` | Run launcher | npm install executed. Marker created. Services start. |
| V024 | Dependency marker malformed | Write invalid content to `frontend/node_modules/.dependency-freshness` | Run launcher | npm install executed. Marker replaced. Services start. |
| V025 | Dependency marker hash mismatch | Write wrong SHA256 to `frontend/node_modules/.dependency-freshness` | Run launcher | npm install executed. Marker updated. Services start. |
| V026 | Dependency marker valid | Fresh deps, correct marker present | Run launcher | npm install skipped. Services start. |
| V027 | npm install failure leaves marker unchanged | Corrupt `package-lock.json`; remove marker | Run launcher | npm install fails. Marker not written. Launcher exits non-zero. No services start. |
| V028 | Readiness timeout configuration validation | Set `AGRONEXUS_READINESS_TIMEOUT_SECONDS=5`; service takes >5s to start | Run launcher | Readiness timeout diagnostic. Launcher exits. |
| V029 | Child exits before readiness | child process exits before health check succeeds | Run launcher | Fail-fast triggered. Coordinated shutdown. Launcher exits non-zero. |
| V030 | Child exits after readiness | child process exits after passing health check | Run launcher | Fail-fast triggered. Coordinated shutdown. Launcher exits non-zero. |
| V031 | Fail-fast coordinated shutdown | Start launcher; kill one child process | Verify behavior | Child exit logged. All remaining children receive shutdown signal. Launcher exits non-zero. |
| V032 | 10-second shutdown bound | Start launcher; make child ignore shutdown signal | Verify behavior | After 10s, forced termination. Launcher exits. Ports released. |
| V033 | No automatic restart | Kill a child process | Verify behavior | Child is not restarted. Launcher exits non-zero. |

### Non-database validation categories (design-level)

| Category | Description |
|----------|-------------|
| Migration ordering | Verify that migrations are applied in numeric 001→010 order |
| Duplicate migration rejection | Verify that a duplicate numeric prefix causes refusal |
| Missing migration rejection | Verify that a gap in 001–010 causes refusal |
| Seed order | Verify seeds execute in canonical order (test_data → pune_extended_data → customer_module_seed) |
| Seed non-reapplication | Verify that DATABASE_CURRENT and DATABASE_SCHEMA_OUTDATED never reapply seeds |
| Frontend dependency freshness | Verify the launcher correctly detects stale/non-stale frontend deps |
| Child startup | Verify all 5 child processes start and reach ready state |
| Readiness failure | Verify that a failing service readiness check causes launcher exit |
| Child unexpected exit | Verify launcher behavior when a child process exits unexpectedly |
| Coordinated shutdown | Verify SIGINT/SIGTERM initiates graceful shutdown of all children |
| Windows process-tree cleanup | Verify Job Object terminates orphaned processes |
| Port release | Verify all 5 ports are released after shutdown |
| Proxy preservation | Verify frontend can reach all 6 API families through proxy |
| Persistence across restart | Verify runtime data survives a normal launcher restart |

---

## 15. Stale claim search — zero remaining

After construction, the canonical design has been searched for the following stale claims. Zero remain.

| Stale claim | Status |
|-------------|--------|
| 4 canonical seeds | NOT PRESENT — canonical seed count = 3 |
| `load_pune_data.sql` is canonical | NOT PRESENT — classified as NOT_PART_OF_CANONICAL_BOOTSTRAP |
| `--adopt-legacy` creates `schema_migrations` version 10 | NOT PRESENT — creates `launcher_metadata` only |
| `--adopt-legacy` creates `schema_seeds` | NOT PRESENT — does NOT create `schema_seeds` |
| Adopted normal startup refuses | NOT PRESENT — DATABASE_LEGACY_ADOPTED startup is ALLOWED |
| Automatic legacy upgrade is a runtime action | NOT PRESENT — upgrade path NONE |
| `--upgrade` flag exists | NOT PRESENT — no `--upgrade` flag |
| v7 or below gate | NOT PRESENT — exact predicate: `009 ∈ pending_migrations` |
| crossing 009 gate | NOT PRESENT — exact predicate used |
| version <9 gate | NOT PRESENT — exact predicate used |
| below 8 gate | NOT PRESENT — exact predicate used |
| mtime is dependency freshness truth | NOT PRESENT — SHA256 hash design specified |
| `package-lock.json` must hash-match `node_modules/.package-lock.json` | NOT PRESENT — marker design using SHA256 of `package-lock.json` |
| `TerminateProcess` sends SIGINT | NOT PRESENT — explicitly warned against |
| Deterministic Windows child Ctrl+C propagation is guaranteed | NOT PRESENT — explicitly stated as not guaranteed |
| `CHECKSUM_DESIGN_PROVENANCE: INSUFFICIENT` | NOT PRESENT — resolved with full checksum semantics in Section 4 (DEC-001) |
| `FRONTEND_FRESHNESS_MARKER_DESIGN_PROVENANCE: INSUFFICIENT` | NOT PRESENT — resolved with exact marker design in Section 10 (DEC-003) |
| Seed tracking unresolved | NOT PRESENT — resolved with `schema_seeds` table (DEC-002) |
| Implementation cannot proceed (DEC-001 blocking) | NOT PRESENT — resolved, blocking removed |
| Implementation cannot proceed (DEC-002 blocking) | NOT PRESENT — resolved, blocking removed |
| Implementation cannot proceed (DEC-003 blocking) | NOT PRESENT — resolved, blocking removed |
| Single `main.go` recommended | NOT PRESENT — internal package structure selected (DEC-008) |
| `frontend/.dependency-freshness` recommended | NOT PRESENT — `frontend/node_modules/.dependency-freshness` selected (DEC-003) |
| `frontend/.bootstrap-freshness` recommended | NOT PRESENT — `frontend/node_modules/.dependency-freshness` selected (DEC-003) |
| `schema_migrations` version+dirty only | NOT PRESENT — full history with checksum selected (DEC-001) |
| Row-count seed heuristic | NOT PRESENT — separate `schema_seeds` table selected (DEC-002) |
| Automatic child restart | NOT PRESENT — fail-fast policy with no automatic restart (DEC-006) |

---

## 16. Resolved design decision register

All 8 Human/ChatGPT design decisions have been resolved. None remain blocking.

### DEC-001: Migration checksum and history semantics

**STATUS: RESOLVED**

**SELECTED_OPTION:** FULL MIGRATION HISTORY WITH CHECKSUM + DIRTY TRACKING

**FINAL_SEMANTICS:**

Canonical `schema_migrations` schema:

```sql
CREATE TABLE schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL,
    execution_time_ms INTEGER NOT NULL,
    dirty INTEGER NOT NULL CHECK (dirty IN (0, 1))
);
```

**Migration checksum algorithm:**
1. Read migration SQL file bytes.
2. Interpret content as UTF-8.
3. Normalize CRLF line endings to LF.
4. Normalize remaining standalone CR line endings to LF.
5. Trim leading and trailing Unicode whitespace from the full SQL content.
6. Compute SHA256 over the UTF-8 bytes of the normalized content.
7. Store lowercase hexadecimal SHA256.

**Migration checksum verification:**
For every migration version recorded in `schema_migrations`:
- Locate the canonical migration file with the same parsed numeric version.
- Compute current normalized SHA256.
- Compare against stored checksum.
- IF stored checksum != current checksum: refuse startup, execute zero migration SQL, execute zero seed SQL, start zero services, emit diagnostic containing migration version, migration filename, expected stored checksum, actual current checksum.
- Do not silently repair the checksum. Do not update the stored checksum. Do not replay the migration.

**Dirty migration semantics:**
- Before executing migration N: insert `schema_migrations` row for N with version=N, name=canonical filename, checksum=computed checksum, applied_at=current ISO8601 timestamp, execution_time_ms=0, dirty=1.
- Execute migration N transactionally.
- On successful COMMIT: update the same row with execution_time_ms=measured execution duration, dirty=0.
- If SQL execution or COMMIT fails: attempt rollback, leave migration N recorded dirty=1, exit with DATABASE_DIRTY_MIGRATION semantics, do not execute later migrations, do not execute seeds, do not start services.
- The implementation must reconcile SQLite transaction behavior against the actual migration SQL files before execution. Do not double-wrap SQL that already owns an explicit transaction. If a canonical migration file itself contains BEGIN/COMMIT transaction control: stop and report the exact file before implementation rather than inventing nested transaction semantics.

---

### DEC-002: Seed tracking mechanism

**STATUS: RESOLVED**

**SELECTED_OPTION:** SEPARATE `schema_seeds` TRACKING TABLE

**FINAL_SEMANTICS:**

Canonical `schema_seeds` schema:

```sql
CREATE TABLE schema_seeds (
    name TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    applied_at TEXT NOT NULL
);
```

**Seed checksum algorithm:** IDENTICAL to migration checksum normalization and SHA256 (DEC-001).

**Canonical seed identities** (exact repository-relative filenames):
- `database/seeds/test_data.sql`
- `database/seeds/pune_extended_data.sql`
- `database/seeds/customer_module_seed.sql`

**Seed execution scope:** Allowed ONLY during fresh canonical bootstrap (DATABASE_ABSENT, DATABASE_EMPTY, or explicit `--reset` transition into fresh bootstrap).

**Seed execution order:**
1. `database/seeds/test_data.sql`
2. `database/seeds/pune_extended_data.sql`
3. `database/seeds/customer_module_seed.sql`

**After each seed successfully completes:** insert its name, checksum, and current ISO8601 `applied_at` into `schema_seeds`.

**Seed failure behavior:**
- If any canonical seed fails: attempt rollback according to the seed's actual transaction ownership, refuse startup, do not start services, do not execute later seeds.
- The database is considered bootstrap-failed and must not be classified DATABASE_CURRENT merely because `schema_migrations` reached version 010.

**IMPORTANT STATE DETECTION CORRECTION:**
- DATABASE_CURRENT must require: `schema_migrations` exists, migration versions 001 through 010 are present, every migration dirty=0, all recorded migration checksums match canonical files, `schema_seeds` exists, exactly the 3 canonical seed identities are recorded, all 3 recorded seed checksums match canonical seed files.
- DATABASE_SCHEMA_OUTDATED applies only when: `schema_migrations` exists, no dirty migration exists, migration history/checksums for already-applied migrations are valid, applied migration versions form a contiguous prefix starting at 001, max applied version < 010.
- DATABASE_SCHEMA_OUTDATED must NEVER require seeds to exist and must NEVER execute seeds.
- If migration version 010 is current but `schema_seeds` is absent/incomplete/mismatched for a launcher-managed database: do not classify DATABASE_CURRENT. Do not automatically rerun seeds. Record this as an explicit bootstrap integrity failure diagnostic requiring `--reset`.
- Do NOT add an eighth normal database state. Represent this as a bootstrap integrity failure condition outside the exact 7-state normal state machine.
- Legacy adopted databases remain unchanged. Do not apply `schema_seeds` requirements to DATABASE_LEGACY_ADOPTED.

---

### DEC-003: Frontend SHA256 freshness marker

**STATUS: RESOLVED**

**SELECTED_OPTION:** `frontend/node_modules/.dependency-freshness`

**FINAL_SEMANTICS:**
- The marker is generated machine state, not repository source state. It must not be committed.
- Marker content: lowercase hexadecimal SHA256 of the current `frontend/package-lock.json` bytes.
- Package-lock freshness hashing: compute SHA256 over the raw `package-lock.json` file bytes. Do NOT normalize `package-lock.json`.
- Freshness predicate: IF `frontend/node_modules` does not exist OR `frontend/node_modules/.dependency-freshness` does not exist OR marker content is not a valid 64-character lowercase hexadecimal SHA256 OR marker hash != SHA256(raw `frontend/package-lock.json` bytes) THEN frontend dependencies are STALE.
- When stale: run `npm install` from `frontend/` using direct child-process execution without opening a new terminal window.
- Only if `npm install` exits successfully: recompute SHA256 of raw `frontend/package-lock.json` bytes and atomically write the lowercase hexadecimal hash to `frontend/node_modules/.dependency-freshness`.
- If `npm install` fails: do not write/update marker, do not start services, exit non-zero.
- When marker matches: skip `npm install`.
- Do not compare `package-lock.json` against `node_modules/.package-lock.json`. Do not use mtimes.

---

### DEC-004: Process readiness timeout

**STATUS: RESOLVED**

**SELECTED_OPTION:** CONFIGURABLE VIA ENV VAR WITH 30s DEFAULT

**FINAL_SEMANTICS:**
- Environment variable: `AGRONEXUS_READINESS_TIMEOUT_SECONDS`
- Default: 30 seconds
- Invalid, zero, or negative values: refuse launcher startup with diagnostic

---

### DEC-005: Shutdown timeout

**STATUS: RESOLVED**

**SELECTED_OPTION:** 10 SECONDS BOUNDED

**FINAL_SEMANTICS:**
- Bounded graceful shutdown timeout: 10 seconds
- After 10 seconds: force process-tree termination according to platform-specific supervision semantics

---

### DEC-006: Child unexpected-exit policy

**STATUS: RESOLVED**

**SELECTED_OPTION:** FAIL FAST (no automatic restart)

**FINAL_SEMANTICS:**
If any supervised child exits unexpectedly after launch:
1. Log child label
2. Log PID
3. Log exit code or available termination reason
4. Mark launcher run failed
5. Initiate coordinated shutdown of all remaining children
6. Perform bounded shutdown (10 seconds)
7. Perform forced cleanup if necessary
8. Validate final port release
9. Launcher exits non-zero
Do not automatically restart children.

---

### DEC-007: Readiness check retry interval

**STATUS: RESOLVED**

**SELECTED_OPTION:** 1s POLLING, MAX DURATION = AGRONEXUS_READINESS_TIMEOUT_SECONDS

**FINAL_SEMANTICS:**
- Readiness retry interval: 1 second
- Maximum readiness duration: `AGRONEXUS_READINESS_TIMEOUT_SECONDS`
- Default timeout: 30 seconds
- The launcher polls readiness once per second until: ready, configured timeout expires, or child exits before readiness
- Do not encode a separate contradictory fixed max-attempt constant

---

### DEC-008: Launcher executable module structure

**STATUS: RESOLVED**

**SELECTED_OPTION:** `cmd/main.go` + `internal/` PACKAGES

**FINAL_SEMANTICS:**

The canonical launcher module structure is:

```
backend/launcher/
  go.mod
  cmd/main.go
  internal/bootstrap/
  internal/database/
  internal/dependencies/
  internal/process/
  internal/readiness/
```

Package responsibilities are documented in Section 2. Do not create a single giant `main.go`. Do not create cross-package import cycles.

---

### Summary

| Metric | Value |
|--------|-------|
| TOTAL_HUMAN_DESIGN_DECISIONS | 8 |
| RESOLVED_DESIGN_DECISIONS | 8 |
| UNRESOLVED_DESIGN_DECISIONS | 0 |
| IMPLEMENTATION_BLOCKING_DECISIONS | 0 |

---

## 17. Readiness contract correction

### Pre-implementation source truth

Inspection of the four Go backend service routers before launcher implementation:

| Service | GET /health present? | Source location |
|---------|---------------------|-----------------|
| auth-service | YES | `backend/auth-service/cmd/main.go:80` |
| customer-service | **NO** | `backend/customer-service/cmd/main.go` — not present |
| analytics-service | YES | `backend/analytics-service/cmd/main.go:47` |
| gis-report-service | YES | `backend/gis-report-service/cmd/main.go:49` |

### Initial implementation deviation

The launcher implementation discovered that customer-service did not expose GET /health. Per IMPLEMENTATION REQUIREMENT 19, this should have stopped implementation and reported the conflict. Instead, the implementation introduced `WaitForGeneric` as a fallback for customer-service, using HTTP GET `/` (which would return a Gin 404 response) as a proxy readiness signal.

This was not authorized.

### Human/ChatGPT reconciliation

**HUMAN_CHATGPT_DECISION:** CHOICE_A
**READINESS_CONTRACT_DECISION:** ALL FOUR GO BACKEND SERVICES USE HTTP GET /health FOR LAUNCHER READINESS

**Scope expansion:** Authorized modification of customer-service source code only as required to expose:

```
GET /health
```

**Contract:**
- METHOD: GET
- PATH: /health
- AUTHENTICATION: PUBLIC
- JWT: NOT REQUIRED
- DATABASE ACCESS: NONE
- MUTATION: NONE
- EXPECTED STATUS: HTTP 200

**Implementation:**
- Health handler added to `backend/customer-service/internal/handlers/dashboard_handler.go` as `DashboardHandler.Health`
- Route `router.GET("/health", h.DashboardHandler.Health)` registered in `backend/customer-service/cmd/main.go` after CORS middleware, outside JWT-protected groups
- Response body: `{"status": "healthy"}` — matching the analytics-service and gis-report-service minimal pattern

### Launcher correction

- `customer-service` readiness in `waitForAllServices` changed from `hasHealth: false` → `hasHealth: true`
- `WaitForPort` (TCP dial readiness) removed — was dead code from the unauthorized deviation, never called by any production path
- `WaitForGeneric` retained for frontend readiness only (Vite dev server does not expose /health)
- All four Go backend services now use `WaitForHealthEndpoint` → `GET /health`

### Final readiness matrix

| Service | Port | Method | Path | Public | Launcher readiness function |
|---------|------|--------|------|--------|---------------------------|
| auth-service | 8001 | GET | /health | PUBLIC | `WaitForHealthEndpoint` |
| customer-service | 8004 | GET | /health | PUBLIC | `WaitForHealthEndpoint` |
| analytics-service | 8082 | GET | /health | PUBLIC | `WaitForHealthEndpoint` |
| gis-report-service | 8083 | GET | /health | PUBLIC | `WaitForHealthEndpoint` |
| frontend (Vite) | 3000 | GET | / | PUBLIC | `WaitForGeneric` |

---

## 18. Git and scope verification

- **CORRECTION_002_MODIFIED:** NO — preserved as historical design-review evidence.
- **CUSTOMER_SERVICE_SOURCE_MODIFIED:** YES — `dashboard_handler.go` (Health handler added), `cmd/main.go` (route registered)
- **LAUNCHER_READINESS_MODIFIED:** YES — `cmd/main.go` (customer-service hasHealth: true), `internal/readiness/checker.go` (WaitForPort removed)
- **CANONICAL_DESIGN_MODIFIED:** YES — Section 17 added documenting readiness contract correction chronology
- **FRONTEND_SOURCE_MODIFIED:** NO
- **APPLICATION_CONFIG_MODIFIED:** NO
- **DATABASE_SQL_MODIFIED:** NO
- **SEED_SQL_MODIFIED:** NO
- **NGINX_CONFIG_MODIFIED:** NO
- **VITE_CONFIG_MODIFIED:** NO
- **OTHER_BACKEND_SERVICE_SOURCE_MODIFIED:** NO
- **COMMIT_CREATED:** NO
- **PUSH_PERFORMED:** NO

---

## Design summary

| Metric | Value |
|--------|-------|
| SELECTED_ARCHITECTURE | ARCHITECTURE B — single Go supervisor/database bootstrap executable |
| SELECTED_LAUNCHER_LOCATION | `backend/launcher/` (new Go module) |
| DATABASE_STATE_COUNT | 7 |
| CANONICAL_MIGRATION_COUNT | 10 (001–010) |
| CANONICAL_SEED_COUNT | 3 |
| LEGACY_ADOPTED_NORMAL_STARTUP | ALLOWED (provenance warning, zero migration/seed SQL) |
| LEGACY_ADOPTED_MIGRATION_SQL_EXECUTED | ZERO |
| LEGACY_ADOPTED_SEED_SQL_EXECUTED | ZERO |
| LEGACY_ADOPTED_UPGRADE_PATH | NONE (only `--reset` exits the state) |
| MIGRATION_009_GATE | `IF 009 ∈ pending_migrations AND NOT --confirm-upgrade THEN refuse` |
| SELECTED_LAUNCHER_STRUCTURE | `backend/launcher/` with `cmd/main.go` + `internal/` packages |
| VALIDATION_DATABASE_CASE_COUNT | 33 (V001–V033) |
| HUMAN_CHATGPT_DESIGN_DECISIONS_TOTAL | 8 |
| RESOLVED_DESIGN_DECISIONS | 8 |
| UNRESOLVED_DESIGN_DECISIONS | 0 |
| IMPLEMENTATION_BLOCKING_DECISIONS | 0 |
| STALE_CLAIMS_REMAINING | 0 |
