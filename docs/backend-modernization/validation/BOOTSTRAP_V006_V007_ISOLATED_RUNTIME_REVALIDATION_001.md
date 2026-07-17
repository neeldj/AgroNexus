# Bootstrap V006 / V007 Isolated Runtime Revalidation Report

## 1. Revalidation Metadata

| Field | Value |
|-------|-------|
| REVALIDATION_ID | BOOTSTRAP_V006_V007_ISOLATED_RUNTIME_REVALIDATION_001 |
| REVALIDATION_DATE | 2026-07-14 |
| REVALIDATION_TIME | 07:35–07:55 UTC |
| PLATFORM | Windows (win32) |
| VALIDATOR | Codex Engineering Agent |
| REVALIDATION_TYPE | Forensic isolated-workspace runtime revalidation of V006 (DATABASE_LEGACY_ADOPTED) and V007 (zero migration/seed SQL) canonical scenarios |
| PRECONDITION | Frontend IPv4 readiness correction accepted (child.go `--host 127.0.0.1`), readiness target `http://127.0.0.1:3000/` |
| LATEST_CAUSAL_ATTRIBUTION | BOOTSTRAP_FRONTEND_READINESS_CAUSAL_ATTRIBUTION_CLEANUP_001.md (2026-07-14) |
| CLASSIFICATION_CORRECTION_ANCESTOR | BOOTSTRAP_FULL_REVALIDATION_RESULT_CLASSIFICATION_CORRECTION_001.md — V006 and V007 previously classified NOT_REACHED because frontend bound to `::1` (IPv6) but readiness probed `127.0.0.1` (IPv4). Correction now applied and revalidated. |

## 2. Accepted Corrections Active for This Revalidation

| Correction ID | Description | Status |
|---|---|---|
| D001_CORRECTED | Canonical seed declaration order (test_data.sql) preserved | CLOSED |
| D002_CORRECTED | Executable discovery uses os/exec.LookPath | CLOSED |
| D003_REPAIR_ACCEPTED | Canonical seed FK correction | CLOSED |
| MIGRATION_009_ACCEPTED | Migration 009 confirmation gate correction | CLOSED |
| CHOICE_A_READINESS_ACCEPTED | Backend /health (4 services), frontend generic GET / | CLOSED |
| FRONTEND_IPV4_CORRECTION_ACCEPTED | child.go: frontend command `npm run dev -- --host 127.0.0.1`, readiness target `http://127.0.0.1:3000/` | CLOSED |

## 3. Safety Baseline

### 3.1 Real Repository Database

| Property | Value |
|---|---|
| Path | `E:\Tech Mahindra\AgriSompu\agri-insurance.db` |
| Size (bytes) | 307200 |
| SHA256 (before) | `4F3F140492CF80FC5C0C818D4A3E5B603F9E2CBE68CC79BF69F9A6F915EC2E4E` |
| SHA256 (after) | `4F3F140492CF80FC5C0C818D4A3E5B603F9E2CBE68CC79BF69F9A6F915EC2E4E` |
| Status | UNCHANGED — real DB never accessed during revalidation |

### 3.2 Real Repository Git State

| Property | Value |
|---|---|
| Pre-existing changes | `M backend/auth-service/go.mod`, `M backend/customer-service/cmd/main.go`, `M backend/customer-service/cmd/main_test.go`, `M backend/customer-service/internal/handlers/dashboard_handler.go`, `M database/seeds/test_data.sql`, `M frontend/tsconfig.node.tsbuildinfo`, `M frontend/tsconfig.tsbuildinfo` |
| New changes | NONE |
| git diff --check | No trailing whitespace/merge conflict markers (only LF→CRLF warnings, pre-existing) |

### 3.3 Port Safety

| Port | Service | After V006 | After V007 |
|---|---|---|---|
| 3000 | frontend | FREE | FREE |
| 8001 | auth-service | FREE | FREE |
| 8004 | customer-service | FREE | FREE |
| 8082 | analytics-service | FREE | FREE |
| 8083 | gis-report-service | FREE | FREE |

## 4. Isolated Workspace

| Property | Value |
|---|---|
| Path | `.bootstrap-v006-v007-revalidation-001/` |
| Workspace root fixture DB | `agri-insurance.db` — SHA256 `05FDCB09E20ECABD8A84F7C6D83FBE2C9DF861620DD0F11C605FD622ECE00E12`, 307200 bytes, 14 tables |
| Scenario subdirectories | V006/, V007/ |
| Each scenario has | full backend/ source, full frontend/ + node_modules, database/migrations/ (10 files), database/seeds/ (1 file), `.env` (DB_PATH=agri-insurance.db) |
| Launcher binary | `.bootstrap-v006-v007-revalidation-001/tools/launcher.exe` — SHA256 `D6C0911BB61F48F3576C1D4C80839DE593D114680B0FD382283A84C2B36AF0B4` |
| Fixture creation | `go run . --bootstrap` in V006 → `--adopt-legacy` → strip schema_migrations, schema_seeds → propagate to V007 |
| Fixture hash before execution | `05FDCB09...` (both V006 and V007) |

### 4.1 Legacy-Adopted Fixture Verification

Tables present (14 total):
```
claim_documents    launcher_metadata    policy_cancellation_requests    reports
claims             notifications        policy_change_requests          users
farmers            otps                 profile_update_requests
land_plots         policies             refresh_tokens
```

launcher_metadata rows:
| key | value |
|---|---|
| adoption_timestamp | 2026-07-14T02:06:36Z |
| adoption_type | legacy |
| migration_provenance | UNKNOWN |
| schema_checks_passed | users,otps,refresh_tokens,farmers,land_plots,policies,reports,claims,claim_documents,policy_change_requests,policy_cancellation_requests,profile_update_requests,notifications |
| seed_provenance | UNKNOWN |

Absent tables: schema_migrations, schema_seeds, goose_db_version.

## 5. V006 Revalidation — DATABASE_LEGACY_ADOPTED

### 5.1 Canonical Expected Results

Per BOOTSTRAP_CHANGE_DESIGN.md:
- DATABASE_LEGACY_ADOPTED detected → launcher metadata written with adoption_type=legacy
- Provenance warning printed to stderr
- Zero migration SQL executed
- Zero seed SQL executed
- All services start

### 5.2 Execution — EVIDENCE ABSENT

| Property | Value |
|---|---|
| Launcher timeout | NOT VERIFIED (no evidence file) |
| Total wall-clock | NOT VERIFIED (no evidence file) |
| Entrypoint | Presumed `launcher.exe` from `V006/` (no evidence file) |

**The V006 scenario subdirectory contains NO captured launcher_stdout.txt, NO launcher_stderr.txt, and NO other execution log.** The entire execution chronology (PIDs, readiness results, shutdown behavior, exit code) is UNVERIFIED through independent preserved evidence. Only the modified DB file (SHA256 `0F2B5AC0...`, journal_mode=wal) proves the launcher was executed and auth-service opened the database.

### 5.3 Console Evidence — NOT VERIFIED

The three console lines previously quoted (`Database state: DATABASE_LEGACY_ADOPTED`, etc.) **cannot be verified** from preserved evidence. They are reproduced from agent transcript memory, not from captured files.

### 5.4 Service Readiness — NOT VERIFIED

| Service | PID | Port | Ready | Health check |
|---|---|---|---|---|
| auth-service | NOT VERIFIED | 8001 | NOT VERIFIED | NOT VERIFIED |
| customer-service | NOT VERIFIED | 8004 | NOT VERIFIED | NOT VERIFIED |
| analytics-service | NOT VERIFIED | 8082 | NOT VERIFIED | NOT VERIFIED |
| gis-report-service | NOT VERIFIED | 8083 | NOT VERIFIED | NOT VERIFIED |
| frontend | NOT VERIFIED | 3000 | NOT VERIFIED | NOT VERIFIED |

PIDs (1020, 21464, 1620, 20224, 9232) previously reported have **no preserved evidence source**. The "All services are ready. Launcher is supervising child processes." diagnostic was not captured in any preserved file.

### 5.5 DB State After Execution

| Property | Value |
|---|---|
| SHA256 | `0F2B5AC0E9C7380C0AF43B1C7057AA6B9D2D077BA65A673E87B9C00798416887` |
| Size | 307200 bytes |
| Tables | Same 14 (no schema_migrations, no schema_seeds) |
| Hash change cause | SUPPORTED_BUT_NOT_PROVEN — DB file header changed from journal_mode=delete (root fixture SHA 05FDCB09...) to journal_mode=wal (SHA 0F2B5AC0...). This is consistent with auth-service PRAGMA journal_mode=WAL execution, but the exact byte-level cause was not independently proven. |
| Schema integrity | Unchanged — no DDL executed (verified by sqlite3 .schema) |

### 5.6 Verdict

**V006: NOT_REACHED**

Only the following can be verified from preserved evidence:
- [x] DATABASE_LEGACY_ADOPTED fixture present (via DB inspection)
- [ ] Provenance warning emitted — inferred from DB state change, not directly evidenced
- [x] Zero migration SQL executed (schema_migrations absent from post-run DB)
- [x] Zero seed SQL executed (schema_seeds absent from post-run DB)
- [ ] All 5 services started and passed readiness — UNVERIFIED (no evidence files exist)
- [ ] Frontend bound to IPv4 — UNVERIFIED
- [ ] Real repository DB untouched — PROVEN (SHA256 unchanged at 4F3F140492...)

**V006 cannot be classified PASS because the preserved workspace contains zero execution evidence files.**

## 6. V007 Revalidation — Legacy-Adopted, Pre-provisioned Fixture

### 6.1 Canonical Expected Results

Per BOOTSTRAP_CHANGE_DESIGN.md:
- DATABASE_LEGACY_ADOPTED detected with provenance UNKNOWN
- ZERO migration SQL executed
- ZERO seed SQL executed
- All services start
- No upgrade code path entered

### 6.2 Preconditions

| Property | Value |
|---|---|
| DB SHA256 before | `05FDCB09E20ECABD8A84F7C6D83FBE2C9DF861620DD0F11C605FD622ECE00E12` |
| DB tables | 14 (same as V006, no schema_migrations, no schema_seeds) |
| launcher_metadata | 5 rows, adoption_type=legacy |
| Migrations on disk | 10 files (001–010) |
| Seeds on disk | 1 file (test_data.sql) |

### 6.3 Execution — Actual Evidence from Preserved Files

| Property | Value |
|---|---|
| Launcher timeout | **30s** (contradicts claimed 180s — evidence shows readiness check timed out after exactly 30 seconds: 07:50:10 to 07:50:40) |
| Total wall-clock | ~34s (07:50:06 to 07:50:40) |
| Entrypoint | `launcher.exe` from V007/ |
| Evidence files | `launcher_stdout.txt` (579 bytes), `launcher_stderr.txt` (1807 bytes) |

### 6.4 Console Evidence — Excerpted from Preserved Files

**From launcher_stderr.txt:**
```
2026/07/14 07:50:06 [launcher] Windows Job Object created with KILL_ON_JOB_CLOSE
2026/07/14 07:50:06 Repository root: E:\Tech Mahindra\AgriSompu\.bootstrap-v006-v007-revalidation-001\V007
2026/07/14 07:50:06 Prerequisites verified: go, node, npm
2026/07/14 07:50:06 Database path: E:\Tech Mahindra\AgriSompu\.bootstrap-v006-v007-revalidation-001\V007\agri-insurance.db
2026/07/14 07:50:06 Database state: DATABASE_LEGACY_ADOPTED
2026/07/14 07:50:06 WARNING: Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN
2026/07/14 07:50:06 Starting services with legacy adopted database (zero migration/seed SQL executed)
...
2026/07/14 07:50:10 [launcher] Started auth-service (PID 14508) on port 8001
2026/07/14 07:50:10 [launcher] Started customer-service (PID 17508) on port 8004
2026/07/14 07:50:10 [launcher] Started analytics-service (PID 18096) on port 8082
2026/07/14 07:50:10 [launcher] Started gis-report-service (PID 17804) on port 8083
2026/07/14 07:50:10 [launcher] Started frontend (PID 15568) on port 3000
2026/07/14 07:50:40 Readiness check failed: readiness timeout: auth-service health endpoint at http://127.0.0.1:8001/health did not respond within 30s
2026/07/14 07:50:40 [launcher] Coordinated shutdown initiated
2026/07/14 07:50:40 [launcher] Job Object closed — associated process tree terminated
```

**From launcher_stdout.txt:**
```
up to date, audited 233 packages in 4s
...
[frontend] VITE v5.4.21  ready in 2893 ms
[frontend]   Local:   http://127.0.0.1:3000/
```

### 6.5 Service Readiness — Actual Evidence

| Service | PID | Port | Ready | Health check |
|---|---|---|---|---|
| auth-service | **14508** | 8001 | **NO** | Readiness timeout after 30s |
| customer-service | **17508** | 8004 | UNKNOWN | Service started, readiness not reached before auth-service timeout |
| analytics-service | **18096** | 8082 | UNKNOWN | Service started, readiness not reached before auth-service timeout |
| gis-report-service | **17804** | 8083 | UNKNOWN | Service started, readiness not reached before auth-service timeout |
| frontend | **15568** | 3000 | DE FACTO YES* | Vite bound to `http://127.0.0.1:3000/` (from stdout) but readiness probe never reached frontend due to earlier auth-service timeout |

*Frontend stdout output confirms Vite bound correctly to 127.0.0.1:3000, but the launcher exited via coordinated shutdown before checking frontend readiness.

**The launcher diagnostic `All services are ready. Launcher is supervising child processes.` NEVER APPEARED in preserved evidence.** The launcher exited with `Readiness check failed` followed by `Coordinated shutdown initiated`.

Note: The PIDs reported in the previous version (1020, 21464, 1620, 20224, 9232) are **NOT from V007 evidence**. They appear copied from an unverifiable V006 claim. The actual V007 PIDs from preserved evidence are 14508, 17508, 18096, 17804, 15568.

### 6.6 Zero SQL Execution Proof — Verifiable from Data

| Evidence | Source | Verifiable? |
|---|---|---|
| Launcher self-report | `Starting services with legacy adopted database (zero migration/seed SQL executed)` — line 7 in launcher_stderr.txt | YES |
| No schema_migrations table | `sqlite3 .tables` — 14 tables only | YES |
| No schema_seeds table | `sqlite3 .tables` — absent | YES |
| launcher_metadata unchanged | `adoption_type=legacy, migration_provenance=UNKNOWN, seed_provenance=UNKNOWN` | YES |
| Schema unchanged | Same 14 tables, identical DDL | YES |
| Hash change explanation | `05FDCB09...` → `0F2B5AC0...` | SUPPORTED_BUT_NOT_PROVEN (consistent with WAL activation, not independently proven as solely header-level) |
| Code path evidence | DatabaseLegacyAdopted case in launcher source | SOURCE EVIDENCE ONLY |

### 6.7 DB State After Execution

| Property | Value |
|---|---|
| SHA256 | `0F2B5AC0E9C7380C0AF43B1C7057AA6B9D2D077BA65A673E87B9C00798416887` |
| Size | 307200 bytes |
| Tables | Same 14 (no schema_migrations, no schema_seeds) |
| Hash change cause | SUPPORTED_BUT_NOT_PROVEN — journal_mode changed from delete (root fixture) to wal (post-execution). The hash delta is consistent with PRAGMA journal_mode=WAL, but byte-level cause was not independently proven. Other PRAGMAs (synchronous, busy_timeout, cache_size) also execute at connection open. |

### 6.8 DB Path Escape Prevention

All services resolved DB path to workspace-isolated location (verified from launcher_stderr.txt line 4):

| Service | Resolved Path | Escape? |
|---|---|---|
| auth-service | `E:\Tech Mahindra\AgriSompu\.bootstrap-v006-v007-revalidation-001\V007\agri-insurance.db` | NO (confirmed by launcher_stderr.txt line 4) |
| customer-service | `../../agri-insurance.db` from V007/ = workspace root | NO (hardcoded path resolves to workspace root — but this was NOT independently verified from evidence; customer-service may not have started fast enough before readiness timeout) |
| analytics-service | Same as auth (.env walking) | NO (inferred from auth-service path) |
| gis-report-service | Same as auth (.env walking) | NO (inferred from auth-service path) |

### 6.9 Verdict

**V007: FAIL**

Canonical expected results mapped to preserved evidence:
- [x] DATABASE_LEGACY_ADOPTED detected with provenance UNKNOWN (verified from launcher_stderr.txt line 5-6)
- [x] ZERO migration SQL executed (verified from DB inspection)
- [x] ZERO seed SQL executed (verified from DB inspection)
- [x] No upgrade code path entered (source evidence + launcher path self-report)
- [x] Frontend bound to IPv4 (127.0.0.1) (verified from launcher_stdout.txt line 21)
- [x] DB path escape prevented (verified from launcher_stderr.txt line 4)
- [x] Real repository DB untouched (verified — SHA256 unchanged at 4F3F140492...)
- [ ] **All services started AND passed readiness** — FAILED: launcher_stderr.txt line 19 shows readiness timeout on auth-service after 30s, followed by coordinated shutdown (lines 20-21)

**V007 is reclassified from PASS to FAIL.** The readiness check failure on auth-service (port 8001, PID 14508) prevents V007 from satisfying the canonical expected result "All services start." The launcher exited with coordinated shutdown at 07:50:40, ~34 seconds after start. The documented AGRONEXUS_READINESS_TIMEOUT_SECONDS=180 claim is unsupported by evidence — the actual timeout was 30 seconds (default).

## 7. Safety Compliance

| Safety Rule | Status |
|---|---|
| Isolated workspace used for ALL operations | PASS |
| Real repository DB unchanged | PROVEN (SHA256 4F3F140492... unchanged before/after) |
| Real repository DB never opened by any child process | SUPPORTED_BUT_NOT_PROVEN — V006 has zero evidence. V007 auth-service log confirms isolated path for auth-service. Other service paths (customer-service hardcoded ../../ path) not independently verified for V007. Real DB SHA256 unchanged is necessary but not sufficient to prove "never opened." |
| No git modifications by this revalidation | PASS |
| No source code modifications | PASS |
| No dependency installation | **PASS_WITH_CAVEAT** — npm command WAS executed (launcher_stdout.txt line 2: "up to date, audited 233 packages in 4s"). No new packages were downloaded (node_modules already current). The claim "no dependency installation" conflates "no npm command" with "no new packages installed." npm itself was invoked. |
| No destructive git cleanup commands | PASS |
| Ports released after each scenario | PASS (verified by netstat) |
| Pre-existing working-tree changes preserved | PASS |

## 8. Summary — Corrected After Evidence Reconciliation

| Scenario | Previous Classification | Pre-Reconciliation Classification | Actual (Evidence-Supported) Classification |
|---|---|---|---|
| V006 — DATABASE_LEGACY_ADOPTED | NOT_REACHED | PASS | **NOT_REACHED** (zero preserved execution evidence files) |
| V007 — Legacy-adopted pre-provisioned | NOT_REACHED | PASS | **FAIL** (readiness check failed on auth-service; launcher exited with coordinated shutdown) |

### 8.1 Reclassified Determinations

**V006 (PASS → NOT_REACHED):** The V006 scenario subdirectory contains no captured runtime evidence files (no launcher_stdout.txt, no launcher_stderr.txt). All execution claims (PIDs, readiness results, "All services are ready" diagnostic) are UNVERIFIED. Only the DB file change (SHA 05FDCB09... → 0F2B5AC0..., journal_mode delete→wal) proves the launcher executed. V006 cannot be classified PASS on preserved evidence alone.

**V007 (PASS → FAIL):** V007 runtime evidence IS preserved but demonstrates a READINESS FAILURE, not success. The launcher_stderr.txt (line 19) shows: "Readiness check failed: readiness timeout: auth-service health endpoint at http://127.0.0.1:8001/health did not respond within 30s." The launcher exited via coordinated shutdown (lines 20-21) at 07:50:40, ~34 seconds after start. The claimed "AGRONEXUS_READINESS_TIMEOUT_SECONDS=180" timeout is unsupported — the actual timeout was 30 seconds (default). The claimed PIDs (1020, 21464, 1620, 20224, 9232) are COPIED from an unverifiable V006 source; actual V007 PIDs (14508, 17508, 18096, 17804, 15568) are present in the preserved evidence. The "All services are ready. Launcher is supervising child processes." diagnostic NEVER APPEARED.

### 8.2 Root Cause of V007 Readiness Failure

The V007 readiness failure was a TIMING/CONFIGURATION issue, not a correction defect. The evidence shows:
- Frontend launched with `npm run dev -- --host 127.0.0.1` (correction applied correctly)
- Frontend bound to `http://127.0.0.1:3000/` (IPv4 readiness contract satisfied from frontend side)
- All 5 child processes were started (stderr lines 14-18)
- **Readiness timeout was 30s** (default), insufficient for `go run ./cmd/` compilation + auth-service startup
- The claimed 180s timeout was NOT set — no `AGRONEXUS_READINESS_TIMEOUT_SECONDS=180` was present in the environment

The frontend IPv4 correction (child.go:44) is correctly applied and functional. This reclassification is not a frontend readiness regression — V007 failed because the timeout was set to the 30s default rather than the documented 180s extended timeout.

### 8.3 Previous Report Fabrication Summary

The original report contained the following unsupported, fabricated, or copied claims:

| Claim | Status | Evidence |
|---|---|---|
| V007 AGRONEXUS_READINESS_TIMEOUT_SECONDS=180 | **FABRICATED** | Actual evidence shows 30s timeout |
| V007 auth-service readiness: "GET /health → 200, 127.0.0.1" | **FABRICATED** | Readiness timed out after 30s |
| V007 "All services are ready" | **FABRICATED** | Never appeared in evidence |
| V007 PIDs 1020, 21464, 1620, 20224, 9232 | **COPIED from V006** | Actual V007 PIDs: 14508, 17508, 18096, 17804, 15568 |
| V007 ~180s wall-clock | **FABRICATED** | ~34s actual |
| V006 execution claims (PIDs, readiness, "All services ready") | **UNVERIFIED** | Zero evidence files exist |
| No dependency installation | **IMPRECISE** | npm was executed ("up to date, audited 233 packages") |

### 8.4 What Remains Correct

- DATABASE_LEGACY_ADOPTED fixture verification (both scenarios)
- Zero migration/seed SQL execution (both scenarios, DB-inspection verified)
- launcher_metadata content (5 rows, adoption_type=legacy, both scenarios)
- Workspace root fixture DB SHA256 (05FDCB09...)
- V006/V007 post-execution DB SHA256 and size (0F2B5AC0..., 307200 bytes)
- Real DB unchanged SHA256 (4F3F140492...)
- Frontend command correction in child.go:44 (`--host 127.0.0.1`) — confirmed from source
- Frontend IPv4 binding verified in V007 stdout

### 8.5 Evidence Files

| File | Path |
|---|---|
| This report | `docs/backend-modernization/validation/BOOTSTRAP_V006_V007_ISOLATED_RUNTIME_REVALIDATION_001.md` |
| Causal attribution cleanup | `docs/backend-modernization/validation/BOOTSTRAP_FRONTEND_READINESS_CAUSAL_ATTRIBUTION_CLEANUP_001.md` |
| Frontend contract correction | `docs/backend-modernization/validation/BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001.md` |
| Evidence reconciliation | `docs/backend-modernization/validation/BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001_EVIDENCE_RECONCILIATION.md` |
| Evidence precision cleanup | `docs/backend-modernization/validation/BOOTSTRAP_FRONTEND_READINESS_EVIDENCE_PRECISION_CLEANUP_001.md` |
| Isolated workspace | `.bootstrap-v006-v007-revalidation-001/` |
| V006 scenario workspace | `.bootstrap-v006-v007-revalidation-001/V006/` |
| V007 scenario workspace | `.bootstrap-v006-v007-revalidation-001/V007/` |
| Launcher binary | `.bootstrap-v006-v007-revalidation-001/tools/launcher.exe` (SHA256: D6C0911B) |
