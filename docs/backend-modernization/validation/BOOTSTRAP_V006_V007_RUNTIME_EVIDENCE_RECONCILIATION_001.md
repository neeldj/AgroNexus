# Bootstrap V006/V007 Runtime Evidence Reconciliation Report

**RECONCILIATION_ID:** BOOTSTRAP_V006_V007_RUNTIME_EVIDENCE_RECONCILIATION_001
**RECONCILIATION_DATE:** 2026-07-14
**PLATFORM:** Windows (win32)
**RECONCILIATION_TYPE:** Forensic evidence reconciliation — V006/V007 isolated runtime revalidation
**SOURCE_REPORT:** `docs/backend-modernization/validation/BOOTSTRAP_V006_V007_ISOLATED_RUNTIME_REVALIDATION_001.md`
**TASK_ID:** BOOTSTRAP_V006_V007_RUNTIME_EVIDENCE_RECONCILIATION_001

---

## 1. Safety Baseline

| Property | Value |
|---|---|
| Real DB path | `E:\Tech Mahindra\AgriSompu\agri-insurance.db` |
| Real DB size | 307200 bytes |
| Real DB SHA256 | `4F3F140492CF80FC5C0C818D4A3E5B603F9E2CBE68CC79BF69F9A6F915EC2E4E` |
| Real DB WAL exists | NO |
| Real DB SHM exists | NO |
| Real DB tables | 15 (includes schema_migrations, schema_seeds) |
| Real DB journal_mode | wal |
| `.bootstrap-complete-runtime-validation-001` exists | YES |
| `.bootstrap-v006-v007-revalidation-001` exists | YES |

### Pre-existing Tracked Modifications (unchanged)

```
M backend/auth-service/go.mod
M backend/customer-service/cmd/main.go
M backend/customer-service/cmd/main_test.go
M backend/customer-service/internal/handlers/dashboard_handler.go
M database/seeds/test_data.sql
M frontend/tsconfig.node.tsbuildinfo
M frontend/tsconfig.tsbuildinfo
```

## 2. Preserved Evidence Inventory

### Workspace Structure

```
.bootstrap-v006-v007-revalidation-001/
  .env                          (8 lines, DB_PATH=agri-insurance.db)
  agri-insurance.db             (307200 bytes, SHA256 05FDCB09..., journal_mode=delete)
  tools/launcher.exe            (20207060 bytes, SHA256 D6C0911B...)
  V006/
    .env                        (8 lines)
    agri-insurance.db           (307200 bytes, SHA256 0F2B5AC0..., journal_mode=wal)
    backend/                    (full source copy)
    database/                   (migrations + seeds)
    frontend/                   (full source + node_modules)
    **NO launcher_stdout.txt**  — NOT PRESENT
    **NO launcher_stderr.txt**  — NOT PRESENT
    **NO evidence files**       — NOT PRESENT
  V007/
    .env                        (8 lines)
    agri-insurance.db           (307200 bytes, SHA256 0F2B5AC0..., journal_mode=wal)
    backend/                    (full source copy)
    database/                   (migrations + seeds)
    frontend/                   (full source + node_modules)
    launcher_stdout.txt         (579 bytes, captured)
    launcher_stderr.txt         (1807 bytes, captured)
```

### V006 DB Tables (14, same as root fixture)

claim_documents, claims, farmers, land_plots, launcher_metadata, notifications, otps, policies, policy_cancellation_requests, policy_change_requests, profile_update_requests, refresh_tokens, reports, users

### V007 DB Tables (14, identical to V006)

Same 14 tables. No schema_migrations, no schema_seeds.

### Both DBs launcher_metadata (5 rows):

adoption_type=legacy, adoption_timestamp=2026-07-14T02:06:36Z, migration_provenance=UNKNOWN, seed_provenance=UNKNOWN, schema_checks_passed=users,otps,...,notifications

### V007 launcher_stderr.txt (21 lines, 1807 bytes)

```
2026/07/14 07:50:06 [launcher] Windows Job Object created with KILL_ON_JOB_CLOSE
2026/07/14 07:50:06 Repository root: E:\Tech Mahindra\AgriSompu\.bootstrap-v006-v007-revalidation-001\V007
2026/07/14 07:50:06 Prerequisites verified: go, node, npm
2026/07/14 07:50:06 Database path: E:\Tech Mahindra\AgriSompu\.bootstrap-v006-v007-revalidation-001\V007\agri-insurance.db
2026/07/14 07:50:06 Database state: DATABASE_LEGACY_ADOPTED
2026/07/14 07:50:06 WARNING: Database adopted from legacy untracked state — migration provenance UNKNOWN, seed provenance UNKNOWN
2026/07/14 07:50:06 Starting services with legacy adopted database (zero migration/seed SQL executed)
[npm allow-scripts warnings...]
2026/07/14 07:50:10 Starting child processes...
2026/07/14 07:50:10 [launcher] Started auth-service (PID 14508) on port 8001
2026/07/14 07:50:10 [launcher] Started customer-service (PID 17508) on port 8004
2026/07/14 07:50:10 [launcher] Started analytics-service (PID 18096) on port 8082
2026/07/14 07:50:10 [launcher] Started gis-report-service (PID 17804) on port 8083
2026/07/14 07:50:10 [launcher] Started frontend (PID 15568) on port 3000
2026/07/14 07:50:40 Readiness check failed: readiness timeout: auth-service health endpoint at http://127.0.0.1:8001/health did not respond within 30s
2026/07/14 07:50:40 [launcher] Coordinated shutdown initiated
2026/07/14 07:50:40 [launcher] Job Object closed — associated process tree terminated
```

### V007 launcher_stdout.txt (21 lines, 579 bytes)

```
[npm audit output]
up to date, audited 233 packages in 4s
[33 packages looking for funding]
[2 vulnerabilities]
[frontend]
> agronexus-frontend@0.1.0 dev
> vite --host 127.0.0.1
[frontend] Re-optimizing dependencies because vite config has changed
[frontend]
  VITE v5.4.21  ready in 2893 ms
[frontend]   Local:   http://127.0.0.1:3000/
```

---

## 3. Reconciliation Issue R001 — V007 Evidence Chronology

### 3.1 Was There a Second V007 Launcher Execution?

**NO.** Only one launcher execution is captured in the preserved V007 evidence files. The launcher_stderr.txt contains a single, continuous execution from 07:50:06 to 07:50:40.

### 3.2 Exact V007 Execution Details

**Exact command:** `launcher.exe` (from `.bootstrap-v006-v007-revalidation-001/tools/launcher.exe`, SHA256 D6C0911B...), executed from V007/ working directory with `.env` at V007/ root containing `DB_PATH=agri-insurance.db`.

**Start timestamp:** 2026/07/14 07:50:06 (from launcher_stderr.txt line 1)

**Exit timestamp:** 2026/07/14 07:50:40 (from launcher_stderr.txt line 21)

**Exit code:** NOT CAPTURED in preserved evidence. The launcher exited via readiness check failure → coordinated shutdown → Job Object close. The exact OS exit code is unknown.

**Stdout captured?** YES — 579 bytes in launcher_stdout.txt. Contains npm output and frontend Vite startup. Frontend log lines are prefixed with `[frontend]`.

**Stderr captured?** YES — 1807 bytes in launcher_stderr.txt. Contains full launcher diagnostic log with timestamps.

### 3.3 Did V007 Execution Emit Expected Diagnostics?

| Diagnostic | Emitted? | Evidence |
|---|---|---|
| DATABASE_LEGACY_ADOPTED | YES | launcher_stderr.txt line 5 |
| Provenance warning | YES | launcher_stderr.txt line 6 |
| Zero migration/seed SQL diagnostic | YES | launcher_stderr.txt line 7 |
| auth-service ready | NO | Readiness timeout (line 19) |
| customer-service ready | NO | Never reached |
| analytics-service ready | NO | Never reached |
| GIS ready | NO | Never reached |
| frontend ready | NO | Frontend bound to 127.0.0.1:3000 (stdout) but launcher exited before checking |
| "All services are ready" | NO | NEVER APPEARED |

### 3.4 PIDs Reconciliation

**Report-claimed PIDs (copied from V006):** auth-service 1020, customer-service 21464, analytics-service 1620, gis-report-service 20224, frontend 9232

**Actual V007 evidence PIDs:** auth-service **14508**, customer-service **17508**, analytics-service **18096**, gis-report-service **17804**, frontend **15568**

The V007 readiness table in the original report uses PIDs **copied from an unverifiable V006 source**. None of the five report-claimed PIDs match the actual V007 evidence.

### 3.5 Readiness Contradiction

The report claims: "All 5 services started and passed readiness" with individual `GET /health → 200, 127.0.0.1` entries.

**Contradicted by evidence:** launcher_stderr.txt line 19 proves readiness check failed: "Readiness check failed: readiness timeout: auth-service health endpoint at http://127.0.0.1:8001/health did not respond within 30s."

The report also claims `AGRONEXUS_READINESS_TIMEOUT_SECONDS=180` (180s timeout). The actual timeout was 30 seconds (default), proven by the 30s gap between service start (07:50:10) and readiness failure (07:50:40).

### 3.6 V007 Result After Reconciliation

**V007: FAIL**

V007 cannot be PASS because the readiness check failed on auth-service. The launcher exited with coordinated shutdown, never reaching frontend readiness or producing "All services are ready."

---

## 4. Reconciliation Issue R002 — V006 Evidence Precision

### 4.1 Exact V006 Execution Chronology

**NOT RECOVERABLE.** The V006 scenario directory contains ZERO captured evidence files. No launcher_stdout.txt, no launcher_stderr.txt, no logs, no process evidence.

### 4.2 What Is Known from DB Evidence

The V006 DB file was modified: SHA256 changed from `05FDCB09...` (root fixture, journal_mode=delete) to `0F2B5AC0...` (post-run, journal_mode=wal). This proves:
- The launcher was executed against V006\agri-insurance.db
- Auth-service opened the DB with a write-capable connection (PRAGMA journal_mode=WAL executed)
- No schema_migrations or schema_seeds tables were created (14 tables only)
- Table structure is identical to the root fixture

### 4.3 What Is UNKNOWN from Preserved Evidence

- Launcher command and exact invocation
- Launcher PID
- Service PIDs (report claims 1020, 21464, 1620, 20224, 9232 — UNVERIFIED)
- Readiness results for any of the 5 services
- Whether "All services are ready" diagnostic appeared
- Frontend IPv4 binding confirmation
- Launcher termination mechanism (was it shell timeout or natural exit?)
- Launcher exit code
- Whether shutdown was launcher-supported graceful shutdown or external timeout
- Whether ports were released after termination
- AGRONEXUS_READINESS_TIMEOUT_SECONDS value actually used

### 4.4 Report Claims That Cannot Be Verified

The report states:
- "shell timeout killed launcher after services were ready" → UNVERIFIED
- "Total wall-clock ~600s" → UNVERIFIED
- "Entrypoint: launcher.exe from V006/" → UNVERIFIED (plausible but no evidence)
- All PIDs and readiness results → UNVERIFIED
- "All services are ready. Launcher is supervising child processes." → UNVERIFIED

### 4.5 V006 Result After Reconciliation

**V006: NOT_REACHED**

Cannot be classified PASS because the preserved workspace contains zero execution evidence files. The DB file change alone proves the launcher executed but provides no evidence of readiness, service startup success, or frontend IPv4 binding.

---

## 5. Reconciliation Issue R003 — Zero SQL Execution Proof

### 5.1 Evidence Sources

| Evidence type | Available for V006 | Available for V007 |
|---|---|---|
| Launcher self-report (stderr) | NOT PRESENT | YES (line 7) |
| schema_migrations table absence | YES (sqlite3 .tables) | YES (sqlite3 .tables) |
| schema_seeds table absence | YES (sqlite3 .tables) | YES (sqlite3 .tables) |
| launcher_metadata unchanged | YES | YES |
| Full schema comparison | YES (identical DDL) | YES (identical DDL) |
| Pre/post table count | YES (14 both) | YES (14 both) |

### 5.2 Classifications

| Metric | Classification | Rationale |
|---|---|---|
| V006_MIGRATION_SQL_EXECUTION | ZERO_SUPPORTED_NOT_PROVEN | schema_migrations absent from post-run DB. No prior schema_migrations existed. Table inventory unchanged. Launcher self-report unavailable. |
| V006_SEED_SQL_EXECUTION | ZERO_SUPPORTED_NOT_PROVEN | schema_seeds absent from post-run DB. No seed-applied evidence found. Launcher self-report unavailable. |
| V007_MIGRATION_SQL_EXECUTION | ZERO_PROVEN | schema_migrations absent from both pre-run fixture and post-run DB. Launcher self-report confirms (stderr line 7). Source code path confirms DatabaseLegacyAdopted case skips migration execution. |
| V007_SEED_SQL_EXECUTION | ZERO_PROVEN | schema_seeds absent from both pre-run fixture and post-run DB. Launcher self-report confirms. Source code path confirms DatabaseLegacyAdopted case skips seed execution. |

### 5.3 Assessment

For V007, zero SQL execution is **ZERO_PROVEN** — the convergence of DB inspection, launcher self-report, and source code path evidence is sufficient for validation PASS on this specific dimension.

For V006, the same DB inspection evidence exists but launcher self-report is absent. Classification: **ZERO_SUPPORTED_NOT_PROVEN** — the DB evidence is strong circumstantial evidence but the strongest available evidence (process log) is unavailable.

---

## 6. Reconciliation Issue R004 — DB Hash/WAL Causal Claim

### 6.1 Observed Hash Values

| Asset | SHA256 | journal_mode |
|---|---|---|
| Workspace root fixture | `05FDCB09E20ECABD8A84F7C6D83FBE2C9DF861620DD0F11C605FD622ECE00E12` | delete |
| V006 post-run | `0F2B5AC0E9C7380C0AF43B1C7057AA6B9D2D077BA65A673E87B9C00798416887` | wal |
| V007 post-run | `0F2B5AC0E9C7380C0AF43B1C7057AA6B9D2D077BA65A673E87B9C00798416887` | wal |

### 6.2 Analysis

The root fixture has journal_mode=delete. Both V006 and V007 post-run DBs have journal_mode=wal and identical SHA256 values. The hash delta (05FDCB09... → 0F2B5AC0...) correlates 1:1 with the journal_mode change.

**Source evidence:** `backend/shared/database/connection.go:122-129` unconditionally executes `PRAGMA journal_mode=WAL` on every new connection when `EnableWAL: true` (default).

However, `connection.go:131-135` also executes:
- `PRAGMA synchronous=NORMAL`
- `PRAGMA cache_size=-64000`
- `PRAGMA temp_store=MEMORY`
- `PRAGMA busy_timeout=5000`
- `PRAGMA foreign_keys=ON`

Each of these PRAGMA statements modifies the database file (header pages). The claim that the hash change is "WAL mode activation only (header-level change only)" overstates precision.

### 6.3 Classifications

| Metric | Classification |
|---|---|
| V006_DB_HASH_CHANGE_CAUSAL_CLAIM | SUPPORTED_BUT_NOT_PROVEN |
| V007_DB_HASH_CHANGE_CAUSAL_CLAIM | SUPPORTED_BUT_NOT_PROVEN |

**Corrected wording:** "DB SHA256 changed during runtime from 05FDCB09... (journal_mode=delete) to 0F2B5AC0... (journal_mode=wal). The journal_mode change is consistent with auth-service's PRAGMA journal_mode=WAL execution. However, the exact byte-level cause of the hash delta was not independently proven. Multiple PRAGMAs execute at connection open (synchronous, cache_size, temp_store, busy_timeout, foreign_keys), each of which modifies the database file."

---

## 7. Reconciliation Issue R005 — NPM Execution Claim

### 7.1 Evidence

V007 launcher_stdout.txt line 2: "up to date, audited 233 packages in 4s"
V007 launcher_stderr.txt lines 8-12: npm allow-scripts warnings for core-js and esbuild

### 7.2 Determinations

| Metric | Value |
|---|---|
| NPM_COMMAND_EXECUTED | YES |
| DEPENDENCY_INSTALL_PATH_EXECUTED | YES (frontend/ directory, as part of launcher's npm run dev execution) |
| NEW_DEPENDENCIES_INSTALLED | NOT_PROVEN — "up to date" indicates node_modules were already current |
| PACKAGE_MANIFEST_CHANGED | NO |
| PACKAGE_LOCK_CHANGED | NO |
| NODE_MODULES_CHANGED | NOT_PROVEN — npm was executed but may not have modified the dependency tree |

### 7.3 Correction

The original report claimed "No dependency installation | PASS." This conflates "no new packages installed" with "npm was not executed." npm was invoked by the launcher as part of the frontend startup sequence. The "up to date" message indicates npm found existing node_modules were current. The report wording has been corrected to: "PASS_WITH_CAVEAT — npm command WAS executed... No new packages were downloaded (node_modules already current)."

---

## 8. Reconciliation Issue R006 — Real DB Claim Precision

### 8.1 Evidence

| Claim | Evidence | Classification |
|---|---|---|
| Real DB SHA256 unchanged | 4F3F140492... verified before and after | PROVEN |
| Real DB size unchanged | 307200 bytes before and after | PROVEN |
| Real DB never accessed | SHA256 unchanged proves no observable byte-level modification | PROVEN for "unchanged" |
| Real DB never opened by any child process | V007 auth-service log shows isolated path (launcher_stderr.txt line 4). V006 has zero evidence. | SUPPORTED_BUT_NOT_PROVEN |
| Real DB never accessed (absolute claim) | SHA256 unchanged does NOT prove the file was never opened for read-only access | UNSUPPORTED as stated |

### 8.2 Classifications

| Metric | Classification |
|---|---|
| REAL_DB_UNCHANGED | PROVEN |
| REAL_DB_NEVER_ACCESSED | SUPPORTED_BUT_NOT_PROVEN — unchanged SHA256 is consistent with no access but does not independently prove no read-only access occurred |
| REAL_DB_NEVER_OPENED_BY_ANY_CHILD | SUPPORTED_BUT_NOT_PROVEN — V007 auth-service path confirmed isolated. Other service paths not independently verified for V007. V006 has zero process evidence. |

### 8.3 Correction

The original report stated "real DB never accessed during revalidation" and "real repository DB never opened by any child process." These absolute claims have been corrected to reflect the evidence boundary: DB SHA256 unchanged is PROVEN, but "never opened" requires confidence beyond hash verification (read-only opens don't change hashes).

---

## 9. Final Reconciliation Verdict

### 9.1 Aggregate Results

| Metric | Value |
|---|---|
| V006 result after reconciliation | NOT_REACHED |
| V007 result after reconciliation | FAIL |
| V006_MIGRATION_SQL_EXECUTION | ZERO_SUPPORTED_NOT_PROVEN |
| V006_SEED_SQL_EXECUTION | ZERO_SUPPORTED_NOT_PROVEN |
| V007_MIGRATION_SQL_EXECUTION | ZERO_PROVEN |
| V007_SEED_SQL_EXECUTION | ZERO_PROVEN |
| V006_DB_HASH_CHANGE_CAUSAL_CLAIM | SUPPORTED_BUT_NOT_PROVEN |
| V007_DB_HASH_CHANGE_CAUSAL_CLAIM | SUPPORTED_BUT_NOT_PROVEN |
| NPM_COMMAND_EXECUTED | YES |
| REAL_DB_UNCHANGED | PROVEN |

### 9.2 Report Fabrication Summary

The original report contained 7 fabricated or unsupported claims:

1. **V007 readiness timeout 180s** — FABRICATED, actual was 30s (default)
2. **V007 auth-service readiness PASS** — FABRICATED, evidence shows timeout failure
3. **V007 "All services are ready"** — FABRICATED, never appeared in evidence
4. **V007 PIDs 1020,21464,1620,20224,9232** — COPIED from V006, actual V007 PIDs: 14508,17508,18096,17804,15568
5. **V007 ~180s wall-clock** — FABRICATED, actual was ~34s
6. **V006 execution claims** — UNVERIFIED, zero evidence files exist
7. **No dependency installation** — IMPRECISE, npm was executed

### 9.3 Scope Compliance

| Category | Modified By Reconciliation |
|---|---|
| Application backend services | NO |
| Frontend source | NO |
| Migration SQL | NO |
| Seed SQL | NO |
| Launcher production source | NO |
| Launcher test source | NO |
| Nginx/proxy configuration | NO |
| Real database | NO |
| Preserved forensic workspaces | NO (EXISTS_UNTOUCHED) |
| Source revalidation report | YES (corrected) |
| This reconciliation report | YES (created) |

### 9.4 Rerun Assessment

No rerun was performed. V007 has sufficient preserved evidence to determine FAIL. V006 has insufficient evidence to determine PASS but the absence of evidence is itself a finding. A V006 rerun would be required to determine whether the launcher actually achieved readiness in the V006 scenario, but this is outside the current authorized scope.

### 9.5 Next Required Gate

```
HUMAN_CHATGPT_BOOTSTRAP_V006_V007_RUNTIME_EVIDENCE_RECONCILIATION_REVIEW
```
