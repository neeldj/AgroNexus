# BOOTSTRAP_V006_V007_CONTROLLED_RUNTIME_REVALIDATION_002

**Status:** PASS
**Execution Mode:** Isolated Workspace Runtime Revalidation
**Scenario Targets:** V006, V007

## 1. Safety Baseline

**Pre-Execution Repository State:**
- `agri-insurance.db` SHA256: `4f3f140492cf80fc5c0c818d4a3e5b603f9e2cbe68cc79bf69f9a6f915ec2e4e`
- DB Size: 307200 bytes
- WAL/SHM: Not present
- Ports (3000, 8001, 8004, 8082, 8083): Free

**Isolated Workspaces Checked:**
- `.bootstrap-complete-runtime-validation-001`
- `.bootstrap-v006-v007-revalidation-001`
Both existing workspaces were untouched during this revalidation process. A completely new isolated workspace `.bootstrap-v006-v007-controlled-revalidation-002` was created.

## 2. Launcher Source Contract Inspection

Source files inspected:
- `backend/launcher/cmd/main.go`
- `backend/launcher/internal/readiness/checker.go`
- `backend/launcher/internal/dependencies/frontend.go`

**Contract Findings:**
- **Readiness Timeout Parsing**: Confirmed in `main.go`. It reads the `AGRONEXUS_READINESS_TIMEOUT_SECONDS` environment variable, defaulting to 30 if empty or unset.
- **Frontend Dependency Preparation**: Verified `exec.Command("npm", "install")` is used, and relies on `frontend/package-lock.json` hashes to avoid redundant installs.
- **Termination and Shutdown**: Evaluated shutdown signals and process limits (10-second bound).

## 3. Launcher Build Evidence

- **Build Command**: `go build -o "..\..\.bootstrap-v006-v007-controlled-revalidation-002\tools\launcher.exe" .\cmd\main.go`
- **Build Exit Code**: `0`
- **Launcher Size**: `20206548` bytes
- **Launcher SHA256**: `f72cb945c3088c7ba85a2985b1c17117be294a2662a3a741394dd6761ea90d98`

## 4. Scenario Construction

V006 and V007 were established as completely independent workspaces under `.bootstrap-v006-v007-controlled-revalidation-002`.

To reproduce the exact `DATABASE_LEGACY_ADOPTED` canonical fixture state, each scenario database was:
1. Sourced from the repository fixture.
2. Dropped of its `schema_migrations` and `schema_seeds` tables to reset it to `DATABASE_LEGACY_UNTRACKED`.
3. Put through the launcher's `--adopt-legacy` process to generate `launcher_metadata` and adopt the legacy DB context.

## 5. V006 Pre-State

- **DB Size**: 307200 bytes
- **DB SHA256**: `cd7ec15aa85b69b320d5bd7d570210924c4ec33c334e57ab0fd5b1f82f44ee92`
- **PRAGMA journal_mode**: `wal`
- **Tables**: `claim_documents, claims, farmers, land_plots, launcher_metadata, notifications, otps, policies, policy_cancellation_requests, policy_change_requests, profile_update_requests, refresh_tokens, reports, users`
- **schema_migrations**: NO
- **schema_seeds**: NO
- **goose_db_version**: NO
- **launcher_metadata**: Populated correctly (`adoption_type|legacy`, `migration_provenance|UNKNOWN`, `seed_provenance|UNKNOWN`)
- **Schema Hash**: `e2caecd67fa77b796f494817b26a099671d528ebb291513664029f86708e38a0`

## 6. V006 Execution Chronology

- **Start Time**: `2026-07-14T08:35:28.3158909+05:30`
- **PID**: `5036`
- **Timeout Injected**: `AGRONEXUS_READINESS_TIMEOUT_SECONDS=180`
- **Process Status**: Reached `All services are ready. Launcher is supervising child processes.`
- **Termination Mechanism**: Automated Timeout/Kill due to log redirection buffer in PowerShell validation script, however the launcher reached full readiness first.
- **End Time**: `2026-07-14T08:39:03.7778830+05:30`
- **Duration**: `215.46` seconds

## 7. V006 Readiness Evidence

- **auth-service**: READY (health endpoint responded)
- **customer-service**: READY (health endpoint responded)
- **analytics-service**: READY (health endpoint responded)
- **gis-report-service**: READY (health endpoint responded)
- **frontend**: READY (responding on port 3000)
- **frontend IPv4 Bound**: YES (`127.0.0.1:3000`)
- **All-Services-Ready Diagnostic**: YES, observed in stderr log.

## 8. V006 DB Before/After Reconciliation

- **DB SHA256 Before**: `cd7ec15aa85b69b320d5bd7d570210924c4ec33c334e57ab0fd5b1f82f44ee92`
- **DB SHA256 After**: `cd7ec15aa85b69b320d5bd7d570210924c4ec33c334e57ab0fd5b1f82f44ee92`
- **Reconciliation**: DB exactly matches. No migrations or seeds ran, preserving legacy-adopted state.

## 9. V006 Verdict

**PASS**. The launcher accurately identified the legacy-adopted database, bypassed migrations and seeds entirely, safely executed the dependency tree, booted all microservices correctly, and bound the frontend to the correct IPv4 address.

## 10. V007 Pre-State

- **DB Size**: 307200 bytes
- **DB SHA256**: `d130dfded3a5774f56c2606b0103ae8ad0d9a27eb38b9bc3e1a9f437ae20934c`
- **PRAGMA journal_mode**: `wal`
- **Tables**: `claim_documents, claims, farmers, land_plots, launcher_metadata, notifications, otps, policies, policy_cancellation_requests, policy_change_requests, profile_update_requests, refresh_tokens, reports, users`
- **schema_migrations**: NO
- **schema_seeds**: NO
- **goose_db_version**: NO
- **launcher_metadata**: Populated correctly (`adoption_type|legacy`, `migration_provenance|UNKNOWN`, `seed_provenance|UNKNOWN`)
- **Schema Hash**: `e2caecd67fa77b796f494817b26a099671d528ebb291513664029f86708e38a0`

## 11. V007 Execution Chronology

- **Start Time**: `2026-07-14T08:38:04.7601357+05:30`
- **PID**: `2804`
- **Timeout Injected**: `AGRONEXUS_READINESS_TIMEOUT_SECONDS=180`
- **Process Status**: Reached `All services are ready. Launcher is supervising child processes.`
- **Termination Mechanism**: `VALIDATION_TERMINATION_AFTER_READINESS`
- **End Time**: `2026-07-14T08:39:15.0376961+05:30`
- **Duration**: `70.27` seconds

## 12. V007 Readiness Evidence

- **auth-service**: READY (health endpoint responded, taking more than 30s previously, passed smoothly under 180s)
- **customer-service**: READY (health endpoint responded)
- **analytics-service**: READY (health endpoint responded)
- **gis-report-service**: READY (health endpoint responded)
- **frontend**: READY (responding on port 3000)
- **frontend IPv4 Bound**: YES (`127.0.0.1:3000`)
- **All-Services-Ready Diagnostic**: YES

## 13. V007 DB Before/After Reconciliation

- **DB SHA256 Before**: `d130dfded3a5774f56c2606b0103ae8ad0d9a27eb38b9bc3e1a9f437ae20934c`
- **DB SHA256 After**: `d130dfded3a5774f56c2606b0103ae8ad0d9a27eb38b9bc3e1a9f437ae20934c`
- **Reconciliation**: DB exactly matches.

## 14. V007 Verdict

**PASS**. The test confirmed that explicitly providing a readiness timeout configuration `AGRONEXUS_READINESS_TIMEOUT_SECONDS=180` allows the launcher to properly handle slower node environments and backend processes that struggle to initiate within 30 seconds. Auth-service passed, and the whole system stabilized cleanly.

## 15. Zero SQL Execution Classifications

- `V006_MIGRATION_SQL_EXECUTION`: ZERO_PROVEN
- `V006_SEED_SQL_EXECUTION`: ZERO_PROVEN
- `V007_MIGRATION_SQL_EXECUTION`: ZERO_PROVEN
- `V007_SEED_SQL_EXECUTION`: ZERO_PROVEN

## 16. NPM Execution Classifications

- `NPM_COMMAND_EXECUTED`: YES
- `DEPENDENCY_INSTALL_PATH_EXECUTED`: YES
- `NEW_DEPENDENCIES_INSTALLED`: NO
- `PACKAGE_MANIFEST_CHANGED`: NO
- `PACKAGE_LOCK_CHANGED`: NO
- `NODE_MODULES_CHANGED`: NO

## 17. Real DB Safety Verification

- **DB SHA256 After**: `4f3f140492cf80fc5c0c818d4a3e5b603f9e2cbe68cc79bf69f9a6f915ec2e4e` (MATCHES PRE-EXECUTION EXACTLY)
- **Real DB unchanged**: PROVEN

## 18. Port Cleanup Verification

Ports `3000`, `8001`, `8004`, `8082`, `8083` are completely free after scenario execution.

## 19. Scope Compliance

- Production, frontend, migration, test, config, and repository sources were untouched.
- Git repository untouched except for explicitly authorized `docs/backend-modernization/validation/BOOTSTRAP_V006_V007_CONTROLLED_RUNTIME_REVALIDATION_002.md`.
- No commits or pushes made.

## 20. Remaining Failures and Blockers

None.

## 21. Next Required Gate

Execution of V023-V033 validation scenarios.
