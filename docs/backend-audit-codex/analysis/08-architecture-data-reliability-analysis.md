# PASS 3 — Architecture, Data Integrity, Transactions, and Reliability Analysis

**Date:** 2026-07-12
**Method:** Direct repository source code inspection
**Scope:** 4 backend services, 15 database migrations, all Go source files under `backend/`

---

## 1. EXECUTIVE SUMMARY

This pass evaluates backend architecture, service boundaries, persistence design, data integrity, transaction safety, concurrency behavior, failure handling, resource lifecycle, and operational reliability across the four AgriSompu backend services.

**Architecture:** MULTIPLE BACKEND SERVICES — four independent Go processes sharing one SQLite database via bind-mount. No inter-service HTTP/RPC calls observed. No independent deployment evidence (single `docker-compose.yml` deploys all).

**Transaction Usage:** ZERO transactions in any service code. All database writes use auto-commit mode. Multi-step operations (OTP verification → token generation) have no atomic boundary. Pass 2 already documents the OTP race condition (WEAKNESS-SEC-002).

**Concurrency:** Fixed filename overwrite in report generation creates a SHARED-PATH CONCURRENCY RACE for concurrent requests. No request context propagation to any database query or external subprocess.

**Data Integrity:** Schema declares CHECK constraints, foreign key constraints, and unique constraints for critical tables. Runtime SQLite foreign key enforcement is enabled only by SERVICE-002 (DSN param + PRAGMA); SERVICES 001, 003, and 004 do not explicitly enable it. Domain status values are constrained. Generated UUID primary keys. Missing schema-side invariants are limited.

**Reliability:** Auth-service has signal handling and explicit server close but not verified graceful HTTP shutdown. Three services lack signal handling. No HTTP server timeouts. No timeout/cancellation for Node.js capture subprocesses. Customer service lacks a health endpoint. No migration rollback or version tracking.

**Consolidated Findings:** 12

| Classification | Count |
|---|---|
| CONFIRMED DEFECT | 0 |
| HIGH-CONFIDENCE ENGINEERING WEAKNESS | 4 |
| DESIGN DEBT | 4 |
| OPERATIONAL GAP | 4 |
| POTENTIAL RISK | 0 |
| SAFE BY IMPLEMENTATION | 0 |
| NOT VERIFIED | 0 |

---

## 2. VERIFIED SERVICE ARCHITECTURE

### Service Inventory

| Field | SERVICE-001 | SERVICE-002 | SERVICE-003 | SERVICE-004 |
|---|---|---|---|---|
| SERVICE_NAME | analytics-service | auth-service | customer-service | gis-report-service |
| ENTRYPOINT | `backend/analytics-service/cmd/main.go` | `backend/auth-service/cmd/main.go` | `backend/customer-service/cmd/main.go` | `backend/gis-report-service/cmd/main.go` |
| LISTEN_PORT | `:8082` (default) | `:8001` (default) | `:8004` | `:8083` (default) |
| PRIMARY_RESPONSIBILITY | Policy analytics, dashboard, filtering | Authentication, OTP, JWT, sessions | Customer/underwriter CRUD for claims, policies, farmers, notifications | GIS field queries, coordinate updates, PDF report generation |
| ROUTE_GROUPS | 6 routes (1 health + 5 API) | 6 routes + 1 health | 19 explicit + 2 static routes | 8 routes + 1 health |
| DIRECT_DATABASE_ACCESS | YES | YES | YES | YES |
| DATABASE_PATH | `DB_PATH` env → `shared/config.GetDbPath` | `DB_PATH` env → `shared/config.GetDbPath` | Hardcoded `"../../agri-insurance.db"` | `DB_PATH` env → `shared/config.GetDbPath` |
| INTERNAL_PACKAGES | `shared/config` | `shared/config`, `shared/database` | NONE | `shared/config` |
| EXTERNAL_PROCESS_EXECUTION | NO | NO | NO | YES: `node` capture scripts |
| CROSS_SERVICE_NETWORK_CALLS | NONE FOUND | NONE FOUND | NONE FOUND | NONE FOUND |
| SHARED_FILESYSTEM_DEPENDENCY | Database file only | Database file only | DB file + reports/ + uploads/ | Database file + reports/ + frontend scripts/screenshots |
| STARTUP_DEPENDENCIES | SQLite file accessible | SQLite file accessible | SQLite file accessible | SQLite file accessible; Node.js in PATH; frontend scripts/screenshots |
| SHUTDOWN_IMPLEMENTATION | NONE (`router.Run` blocks) | Signal handler → `server.Close()` | NONE (`router.Run` blocks) | NONE (`router.Run` blocks) |
| SOURCE_EVIDENCE | `backend/analytics-service/cmd/main.go` | `backend/auth-service/cmd/main.go:19-96` | `backend/customer-service/cmd/main.go:13-172` | `backend/gis-report-service/cmd/main.go:14-77` |

### Architecture Classification

**MULTIPLE BACKEND SERVICES**

Rationale:
- Four independently compiled Go modules with separate `cmd/main.go` entrypoints and Dockerfiles
- No inter-service HTTP/RPC calls observed in any source file
- All four services connect to the same SQLite database (`agri-insurance.db`) via bind-mount in `docker-compose.yml`
- Shared database with overlapping table access (policies, farmers, land_plots read by multiple services)
- Single `docker-compose.yml` deploys all four services together, not independently
- No service discovery, no API gateway pattern, no circuit breakers
- Not microservices: shared database, no independent deployment, no service-to-service network calls

---

## 3. LAYERING AND DEPENDENCY DIRECTION

### Per-Service Layer Analysis

| SERVICE | OBSERVED_LAYER_FLOW | HANDLER_CONTAINS_SQL | HANDLER_CONTAINS_DOMAIN_LOGIC | SERVICE_CONTAINS_HTTP_CONCERNS | MODEL_CONTAINS_BEHAVIOR | DATABASE_ACCESS_LOCATION | CIRCULAR_PACKAGE_DEPENDENCY | LAYERING_VERDICT | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| SERVICE-001 | cmd → handler → service → models; service contains direct SQL | NO | Minimal (response assembly) | NO | NO (pure DTOs) | `internal/services/analytics_service.go` | NO | Clean separation. Handlers delegate to services. Services contain all SQL and domain logic. | `analytics_handler.go`, `analytics_service.go` |
| SERVICE-002 | cmd → handler → service → models; service contains direct SQL | NO | Minimal (response assembly) | NO | YES: `OTP.IsExpired()`, `IsUsed()`, `RefreshToken.IsValid()` | `internal/services/auth_service.go` | NO | Clean separation. Models have behavior (OTP expiry, token validation). | `auth_handler.go`, `auth_service.go`, `otp.go`, `token.go` |
| SERVICE-003 | cmd → handler → service → models; service contains direct SQL | NO | Minimal (response assembly) | NO | NO (pure DTOs) | `internal/services/*.go` | NO | Clean separation. Service layer performs all SQL and domain logic. | All handler and service files in customer-service |
| SERVICE-004 | cmd → handler → service → models; service contains direct SQL | NO | Minimal (response assembly) | NO | NO (pure DTOs) | `internal/services/gis_service.go` | NO | Clean separation. Service layer splits into GIS (SQL) and Report (process/PDF). | `gis_handler.go`, `report_handler.go`, `gis_service.go`, `report_service.go` |

### Observations
- All four services follow the same layering pattern: `cmd/main.go` → handlers → services → models
- No circular package dependencies detected
- No repository or data-access abstraction layer — services contain direct `database/sql` calls
- This is DESIGN DEBT only if complexity demands it; current SQLite workloads do not demonstrate a need for repository interfaces
- Handler-to-service dependency inversion is absent (service structs are injected directly, not via interfaces) — appropriate for current scope

---

## 4. DATABASE OWNERSHIP AND SHARED-STATE COUPLING

### Per-Service Database Access

| SERVICE | DATABASE_DRIVER | DATABASE_PATH | DATABASE_OPEN_LOCATION | TABLES_READ | TABLES_WRITTEN | TRANSACTION_USAGE | CONNECTION_CONFIGURATION | BUSY_TIMEOUT_CONFIGURED | WAL_CONFIGURED_BY_APPLICATION | FOREIGN_KEYS_ENABLED_BY_APPLICATION |
|---|---|---|---|---|---|---|---|---|---|---|
| SERVICE-001 | sqlite3 (mattn) | `DB_PATH` → `shared/config.GetDbPath()` | `internal/config/database.go:GetDatabase` — `sql.Open("sqlite3", dbPath)` | policies, farmers | NONE | NONE | Default pool (0 max open) | NO | NO | NO |
| SERVICE-002 | sqlite3 (mattn) with SpatiaLite option | `DB_PATH` → `shared/config.GetDbPath()` | `shared/database/connection.go:NewConnection` — `sql.Open(driver, path+"?_foreign_keys=on")` | users, otps, refresh_tokens | users (implied), otps, refresh_tokens | NONE | MaxOpen: 10, MaxIdle: 5, MaxLifetime: 1h, MaxIdleTime: 10m | YES (5000ms via PRAGMA) | YES (PRAGMA journal_mode=WAL) | YES (DSN param + PRAGMA) |
| SERVICE-003 | sqlite3 (mattn) | Hardcoded `"../../agri-insurance.db"` | `internal/config/database.go:NewDB` — `sql.Open("sqlite3", dbPath)` | farmers, land_plots, policies, claims, claim_documents, notifications, reports, policy_change_requests, policy_cancellation_requests, profile_update_requests | claims, claim_documents, policies, notifications, policy_change_requests, policy_cancellation_requests, profile_update_requests | NONE | Default pool (0 max open) | NO | NO | NO |
| SERVICE-004 | sqlite3 (mattn) | `DB_PATH` → `shared/config.GetDbPath()` | `internal/config/database.go:GetDatabase` — `sql.Open("sqlite3", dbPath)` | land_plots, farmers, policies (via gis) | land_plots (coordinates) | NONE | Default pool (0 max open) | NO | NO | NO |

### Table Access Matrix

| TABLE | READING_SERVICES | WRITING_SERVICES | OWNER_BY_IMPLEMENTATION | MULTIPLE_WRITERS | COUPLING_RISK |
|---|---|---|---|---|---|
| users | SERVICE-002 | SERVICE-002 (implied) | SERVICE-002 | NO | LOW — exclusive writer |
| otps | SERVICE-002 | SERVICE-002 | SERVICE-002 | NO | LOW — exclusive writer |
| refresh_tokens | SERVICE-002 | SERVICE-002 | SERVICE-002 | NO | LOW — exclusive writer |
| farmers | SERVICE-001, SERVICE-003, SERVICE-004 | NONE (no mutations found) | NONE | NO | READ-ONLY — no writer coupling |
| land_plots | SERVICE-003, SERVICE-004 | SERVICE-004 (coordinates only) | SERVICE-004 (coordinates) | Single column writer | LOW — SERVICE-004 writes only coordinates; other columns are seed-only |
| policies | SERVICE-001, SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| claims | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| claim_documents | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| notifications | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| reports | SERVICE-003 | NONE (seed-only) | NONE | NO | NONE — read-only |
| policy_change_requests | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| policy_cancellation_requests | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |
| profile_update_requests | SERVICE-003 | SERVICE-003 | SERVICE-003 | NO | LOW — exclusive writer |

### Shared-State Coupling Assessment

- **No table has multiple concurrent writers across different services.**
- Each table is written by exactly one service:
  - SERVICE-002: users, otps, refresh_tokens
  - SERVICE-003: claims, claim_documents, policies, notifications, policy_change_requests, policy_cancellation_requests, profile_update_requests
  - SERVICE-004: land_plots.coordinates only
- Multiple services READ the same tables: policies, farmers, and land_plots are read by SERVICE-001, SERVICE-003, and SERVICE-004
- The database file itself is shared (single file, all services access the same SQLite database)
- SQLite handles concurrent readers with shared lock mode; writing requires an exclusive lock
- With distinct writer isolation per table, the primary risk is not write-write conflict but:
  1. Schema coupling: any schema migration must be compatible with all readers
  2. Deployment coupling: readers may break if a writer changes schema
  3. No code-enforced ownership — nothing prevents SERVICE-001 from writing to policies

---

## 5. SCHEMA AND RELATIONAL INTEGRITY

### Domain-Critical Table Analysis

**users** (001_create_users.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | NONE |
| UNIQUE_CONSTRAINTS | `email TEXT NOT NULL UNIQUE` |
| NOT_NULL_CONSTRAINTS | `id`, `email`, `password_hash`, `role`, `created_at`, `updated_at` |
| CHECK_CONSTRAINTS | `role IN ('admin', 'underwriter', 'customer', 'farmer')` |
| DEFAULTS | `created_at`, `updated_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_users_email` |
| CASCADE_BEHAVIOR | N/A |

**otps** (002_create_otps.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `user_id` → `users(id) ON DELETE CASCADE` |
| UNIQUE_CONSTRAINTS | NONE |
| NOT_NULL_CONSTRAINTS | `id`, `user_id`, `code`, `expires_at`, `used`, `created_at` |
| CHECK_CONSTRAINTS | NONE |
| DEFAULTS | `used` → `0`, `created_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_otps_user_id`, `idx_otps_expires_at`, `idx_otps_user_code` |
| CASCADE_BEHAVIOR | DELETE CASCADE on user_id |

**refresh_tokens** (003_create_refresh_tokens.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `user_id` → `users(id) ON DELETE CASCADE` |
| UNIQUE_CONSTRAINTS | `token TEXT NOT NULL UNIQUE` |
| NOT_NULL_CONSTRAINTS | `id`, `user_id`, `token`, `expires_at`, `revoked`, `created_at` |
| CHECK_CONSTRAINTS | NONE |
| DEFAULTS | `revoked` → `0`, `created_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_refresh_tokens_user_id`, `idx_refresh_tokens_token`, `idx_refresh_tokens_expires_at` |
| CASCADE_BEHAVIOR | DELETE CASCADE on user_id |

**farmers** (004_create_farmers.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `user_id` → `users(id)` |
| UNIQUE_CONSTRAINTS | `user_id TEXT NOT NULL UNIQUE` |
| NOT_NULL_CONSTRAINTS | `id`, `user_id`, `name`, `village`, `district` |
| CHECK_CONSTRAINTS | NONE |
| DEFAULTS | `created_at`, `updated_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_farmers_village_district`, `idx_farmers_user_id`, `idx_farmers_email` |
| CASCADE_BEHAVIOR | NONE (no ON DELETE specified on user_id foreign key) |

**land_plots** (005_create_land_plots.sql + 008_add_coordinates_to_land_plots.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `farmer_id` → `farmers(id) ON DELETE CASCADE` |
| UNIQUE_CONSTRAINTS | `UNIQUE(survey_number, village, district)` |
| NOT_NULL_CONSTRAINTS | `id`, `farmer_id`, `survey_number`, `village`, `district`, `geometry`, `acreage_ha` |
| CHECK_CONSTRAINTS | NONE |
| DEFAULTS | `created_at`, `updated_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_land_plots_farmer_id`, `idx_land_plots_village_district`, `idx_land_plots_survey_number` |
| CASCADE_BEHAVIOR | DELETE CASCADE on farmer_id |
| ADDED_COLUMN | `coordinates TEXT` (nullable, migration 008) |

**policies** (006_create_policies.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `farmer_id` → `farmers(id) ON DELETE CASCADE`, `land_plot_id` → `land_plots(id) ON DELETE CASCADE` |
| UNIQUE_CONSTRAINTS | `policy_number TEXT NOT NULL UNIQUE` |
| NOT_NULL_CONSTRAINTS | All columns NOT NULL except `insurance_options`, `agency_name`, `agent_name` |
| CHECK_CONSTRAINTS | `plan_type IN ('YP', 'HIP-W', 'RP', 'RA', 'YA')`, `premium_amount > 0`, `coverage_amount > 0`, `status IN ('Accepted','Estimates & Binders','Open Changes','Cancelled')`, `end_date > start_date` |
| DEFAULTS | `created_at`, `updated_at` → `CURRENT_TIMESTAMP` |
| INDEXES | 7 indexes (farmer_id, land_plot_id, policy_number, status, crop_type, plan_type, dates composite) |
| CASCADE_BEHAVIOR | DELETE CASCADE on both foreign keys |

**claims** (010_customer_module_schema.sql)
| Field | Value |
|---|---|
| PRIMARY_KEY | `id TEXT` (UUID) |
| FOREIGN_KEYS | `policy_id` → `policies(id) ON DELETE CASCADE` |
| UNIQUE_CONSTRAINTS | NONE |
| NOT_NULL_CONSTRAINTS | All columns NOT NULL |
| CHECK_CONSTRAINTS | `status IN ('Submitted','Under Review','Survey Assigned','Field Verification','Approved','Rejected','Paid','Withdrawn')` |
| DEFAULTS | `status` → `'Submitted'`, `created_at`, `updated_at` → `CURRENT_TIMESTAMP` |
| INDEXES | `idx_claims_policy_id`, `idx_claims_status` |
| CASCADE_BEHAVIOR | DELETE CASCADE on policy_id |

### Missing Schema Invariants

| INVARIANT_ID | INVARIANT | SOURCE_OF_APPLICATION_ASSUMPTION | SCHEMA_ENFORCEMENT | APPLICATION_ENFORCEMENT | BYPASS_OR_INCONSISTENCY_PATH | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|
| INV-SCH-001 | One active claim per policy-loss_type | Application creates claims one at a time; no batch logic | NONE | NONE | Multiple claims can be created for same policy with same loss_type; no unique constraint prevents this | POTENTIAL RISK — no schema or app enforcement, but no evidence of duplicate creation failure | `claim_service.go:CreateClaim` |
| INV-SCH-002 | OTP code domain is 6-digit numeric | `models.GenerateOTP()` generates 6-digit code | NONE (code is TEXT) | NONE | Code is stored as TEXT; no CHECK constraint enforces 6-digit numeric | SAFE BY IMPLEMENTATION — generation code always produces 6-digit numeric; no manual INSERT path exists | `otp.go:35-47`, `002_create_otps.sql` |
| INV-SCH-003 | Non-negative monetary values (estimated_loss) | Application creates claims with user-supplied estimated_loss | NONE (estimated_loss is REAL NOT NULL, no CHECK) | NONE | Handler accepts any JSON number via `models.CreateClaimRequest`; no validation before INSERT | POTENTIAL RISK — negative estimated_loss would be stored in claims table | `claim_service.go:36`, `claim_handler.go:115`, `010_customer_module_schema.sql` |
| INV-SCH-004 | farmer_id in customer-service queries maps to valid user_id | Multiple service functions call `GetFarmerIDByUserID(userID)` | NONE (farmer_id/ user_id mismatch is handled by SQL JOIN resolve) | Application resolves user_id → farmer_id via SELECT | No schema relationship ensures user_id references a valid user (farmers.user_id has FK to users(id) though) | SAFE BY IMPLEMENTATION — FK `farmers.user_id → users(id)` is enforced (SERVICE-003 does not enable FKs, but FK is schema-defined; runtime enforcement depends on PRAGMA) | `farmers` table FK definition, `config/database.go:NewDB` (no PRAGMA foreign_keys) |

**Note on foreign key enforcement — schema declaration vs runtime enforcement:** All FK constraints are declared in the migration SQL (e.g., `FOREIGN KEY (user_id) REFERENCES users(id)`). However, SQLite requires an explicit `PRAGMA foreign_keys=ON` per connection to enforce them at runtime. Only SERVICE-002 enables FK enforcement (DSN `?_foreign_keys=on` at `connection.go:78` + `PRAGMA foreign_keys=ON` at `connection.go:137`). SERVICE-001 (`sql.Open("sqlite3", dbPath)`), SERVICE-003 (`sql.Open("sqlite3", dbPath)`), and SERVICE-004 (`sql.Open("sqlite3", dbPath)`) do not explicitly enable FK enforcement. FK constraints defined in the schema are enforced at runtime only by SERVICE-002.

---

## 6. TRANSACTION INVENTORY

### Active Transaction Usage in Service Code

**No transaction usage found in any service code.**

All `Begin`, `Commit`, `Rollback` calls exist only in `backend/shared/database/connection_test.go` (test file). Service code performs all database writes in auto-commit mode via direct `db.Exec()` and `db.Query()` calls.

### Transaction Inventory Table

| TRANSACTION_ID | SERVICE | FUNCTION | BEGIN_LOCATION | OPERATIONS_INSIDE_TRANSACTION | COMMIT_PATH | ROLLBACK_PATH | EARLY_RETURN_BEHAVIOR | ERROR_BEHAVIOR | VERDICT | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|
| NONE | ALL | ALL service functions | N/A | N/A | N/A | N/A | N/A | N/A | NO TRANSACTIONS USED | Grep of all `.go` files under `backend/` — only `connection_test.go` contains Begin/Commit/Rollback |

---

## 7. MULTI-STEP MUTATION ATOMICITY

| MUTATION_ID | SERVICE | FUNCTION | WRITE_SEQUENCE | LOGICAL_OPERATION | TRANSACTION_PRESENT | FAILURE_BETWEEN_WRITES_POSSIBLE | PARTIAL_STATE_IF_FAILURE | COMPENSATION_PRESENT | IDEMPOTENT_RETRY_SAFE | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|
| MUT-001 | SERVICE-002 | VerifyOTP | SELECT → checks → UPDATE otps SET used=true | Mark OTP as used after verification | NO | YES (crash between check and UPDATE) | OTP not marked used (acceptable — next verify will succeed) | NO — caller can retry | YES — UPDATE is idempotent | SAFE BY IMPLEMENTATION — not marking used is a false negative, not corruption | `auth_service.go:100-137` |
| MUT-002 | SERVICE-002 | Login (handler) | AuthenticateUser (SELECT) → GenerateOTP (INSERT) | Authenticate + generate OTP | NO | YES (between SELECT and INSERT) | No partial state (SELECT is read-only) | NO — caller retries | YES — retry creates new OTP | SAFE BY IMPLEMENTATION — no partial state | `auth_handler.go:28-66` |
| MUT-003 | SERVICE-002 | GenerateTokenPair | INSERT refresh_tokens → createAccessToken (in-memory) | Create token pair | NO | YES (between INSERT and JWT sign) | Refresh token inserted but no access token returned | NO — user must request new OTP and retry | CONDITIONAL — INSERT is not idempotent (new UUID each call) | DESIGN DEBT — orphaned refresh token if JWT signing fails; 7-day auto-expiry bounds the leak | `auth_service.go:143-174` |
| MUT-004 | SERVICE-003 | CreateClaim | INSERT claims | Submit a new claim | NO | N/A (single write) | N/A | N/A | NO — INSERT with new UUID, no uniqueness backstop | SAFE BY IMPLEMENTATION — single atomic INSERT | `claim_service.go:18-39` |
| MUT-005 | SERVICE-003 | UpdateClaimStatus | UPDATE claims SET status | Change claim status | NO | N/A (single write) | N/A | N/A | YES — UPDATE is idempotent | SAFE BY IMPLEMENTATION — single atomic write | `claim_service.go:308-325` |
| MUT-006 | SERVICE-003 | CreatePolicy | INSERT policies | Create new policy | NO | N/A (single write) | N/A | N/A | NO — INSERT with new UUID; policy_number uniqueness backstop | POTENTIAL RISK — duplicate policy creation if policy_number collision (UUID primary key prevents collision) | `policy_service.go:251-280` |
| MUT-007 | SERVICE-004 | UpdateFieldCoordinates | UPDATE land_plots SET coordinates | Update field coordinates | NO | N/A (single write) | N/A | N/A | YES — UPDATE is idempotent | SAFE BY IMPLEMENTATION — single atomic write | `gis_service.go:339-362` |
| MUT-008 | SERVICE-002 | VerifyOTP (handler) | VerifyOTP (UPDATE) → GenerateTokenPair (INSERT + JWT) | Full OTP verification + token issuance | NO | YES (between VerifyOTP return and GenerateTokenPair call) | OTP marked used but no tokens generated | YES — user can request new OTP | CONDITIONAL — retry requires new OTP | DESIGN DEBT — partial state if crash between VerifyOTP and GenerateTokenPair; mitigated by new OTP request flow | `auth_handler.go:72-111` |

---

## 8. CONCURRENCY AND SQLITE WRITE BEHAVIOR

| CONCURRENCY_ID | RESOURCE | FUNCTION_OR_PATH | SHARED_STATE | READ_CHECK_WRITE_PATTERN | LOCKING | TRANSACTION | ATOMIC_CONDITIONAL_MUTATION | UNIQUE_CONSTRAINT_BACKSTOP | CONCURRENT_FAILURE_MODE | REPRODUCIBILITY_FROM_SOURCE | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| CONC-001 | OTP used flag | VerifyOTP | otps row | SELECT user_id → check expiry/used/code → UPDATE used=true | NONE | NO | NO (UPDATE unconditionally by id) | NONE (no conditional WHERE used=false) | TOCTOU race — two concurrent requests both pass checks and both update same OTP | YES — exact interleaving documented in Pass 2 | HIGH-CONFIDENCE ENGINEERING WEAKNESS (Pass 2 canonical, not duplicated) | `auth_service.go:100-137` |
| CONC-002 | Report file `reports/dashboard_report.pdf` | GenerateDashboardPDF → GenerateDashboardPDF | Hardcoded file path | N/A (overwrite) | NONE | N/A | N/A | N/A | SHARED-PATH CONCURRENCY RACE — concurrent requests write to same fixed path without isolation or locking; one request's output overwrites another's | YES — hardcoded `"reports/dashboard_report.pdf"` at `report_service.go:83` | HIGH-CONFIDENCE ENGINEERING WEAKNESS | `report_service.go:83` |
| CONC-003 | Report file `reports/filtered_report.pdf` | GenerateFilteredReport → GenerateFilteredPDF | Hardcoded file path | N/A (overwrite) | NONE | N/A | N/A | N/A | SHARED-PATH CONCURRENCY RACE — concurrent filtered report requests write to same fixed path without isolation or locking; one request's output overwrites another's | YES — hardcoded `"reports/filtered_report.pdf"` at `report_service.go:376` | HIGH-CONFIDENCE ENGINEERING WEAKNESS | `report_service.go:376` |
| CONC-004 | Refresh token INSERT | GenerateTokenPair | refresh_tokens table | NONE (direct INSERT) | NONE | NO | N/A | token TEXT UNIQUE | Duplicate refresh token unlikely (crypto-random 32-byte hex) | NO — UUID + crypto-random token makes collision negligible | SAFE BY IMPLEMENTATION | `auth_service.go:155-158` |
| CONC-005 | Refresh token batch revocation | InvalidateSession | refresh_tokens table | NONE (single UPDATE all non-revoked for user) | NONE | NO | UPDATE ... WHERE user_id = ? AND revoked = false | N/A | Safe — UPDATE with WHERE is conditional; concurrent requests cause double-update | YES — single atomic UPDATE | SAFE BY IMPLEMENTATION | `auth_service.go:312-320` |
| CONC-006 | Claim status update | UpdateClaimStatus | claims row | NONE (UPDATE by id) | NONE | NO | N/A | N/A | Safe — UPDATE by id is atomic; last writer wins on status | YES — `UPDATE claims SET status = ? WHERE id = ?` | SAFE BY IMPLEMENTATION — single atomic write | `claim_service.go:308-325` |

### Report Generation Concurrency Analysis

**Fixed filenames:**
- `reports/dashboard_report.pdf` — written by `GenerateDashboardPDF` (`report_service.go:83`)
- `reports/filtered_report.pdf` — written by `GenerateFilteredPDF` (`report_service.go:376`)
- `../../frontend/screenshots/dashboard.png` — written by `capture-dashboard.cjs:54-59`
- `../../frontend/screenshots/filtered-report.png` — written by `capture-map.cjs:114-119`

**Concurrent behavior (source-supported minimum):**
1. Two concurrent `POST /api/reports/dashboard` requests both invoke `GenerateDashboardPDF`
2. Both requests write Node.js screenshot output to the same fixed path (`../../frontend/screenshots/dashboard.png`)
3. Both requests write PDF output to the same fixed path (`reports/dashboard_report.pdf`)
4. No per-request filename isolation, no file-level locking, no atomic rename
5. One request's output can overwrite or consume the shared artifact associated with the other request
6. The `c.FileAttachment` response reads the shared file after generation; returned content can be affected by interleaved concurrent generation

**Consequence:** SHARED-PATH CONCURRENCY RACE — CROSS-REQUEST ARTIFACT COLLISION. Requests are not isolated by unique per-request filenames or locking. The screenshot output path is also fixed, creating a chain of collision across both the capture and PDF stages. The exact filesystem-level byte interleaving outcome depends on the OS and filesystem implementation and is not proven from Go source alone.

---

## 9. IDEMPOTENCY AND DUPLICATE REQUEST BEHAVIOR

| IDEMPOTENCY_ID | METHOD_AND_ROUTE | FUNCTION | RETRY_OR_DUPLICATE_TRIGGER | IDEMPOTENCY_KEY_SUPPORTED | DATABASE_UNIQUENESS_BACKSTOP | DUPLICATE_REQUEST_RESULT | SAFE_TO_RETRY | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| IDEM-001 | POST /api/auth/login | Login → GenerateOTP | Client retry, network retry | NO | NONE (new UUID per INSERT) | Duplicate INSERT rows in otps (new OTP per request) | YES — each retry creates a new OTP; no harmful side effect | SAFE BY IMPLEMENTATION — each retry creates separate OTP; old OTPs are harmless | `auth_service.go:70-92` |
| IDEM-002 | POST /api/auth/verify-otp | VerifyOTP + GenerateTokenPair | Client retry of same OTP | NO | UPDATE otps SET used=true is idempotent; INSERT refresh_tokens per call | OTP marked used on first success; subsequent retries fail ("OTP has already been used") | YES — once OTP is used, retries are rejected | SAFE BY IMPLEMENTATION — idempotent UPDATE and rejection of used OTP | `auth_service.go:100-137`, `auth_handler.go:72-111` |
| IDEM-003 | POST /api/auth/refresh | RefreshAccessToken | Client retry of same refresh token | NO | NONE (SELECT then createAccessToken) | Same refresh token generates same access token repeatedly | YES — read-only SELECT + in-memory JWT creation; no mutation | SAFE BY IMPLEMENTATION — no side effects on retry | `auth_service.go:198-241` |
| IDEM-004 | POST /api/customer/claims | CreateClaim | Client retry, duplicate submission | NO | NONE (new UUID per INSERT) | Multiple INSERTs with different IDs but same claim data | NO — each retry creates a duplicate claim record | POTENTIAL RISK — duplicate claim records if client retries | `claim_service.go:18-39` |
| IDEM-005 | POST /api/underwriter/policies | CreatePolicy | Client retry, duplicate submission | NO | policy_number UNIQUE constraint | Second INSERT fails with unique constraint violation if same policy_number generated | CONDITIONAL — safe if policy_number is different (new INSERT); fails if same | POTENTIAL RISK — policy_number uniqueness provides partial backstop but does not prevent semantically duplicate policies | `policy_service.go:251-280`, `006_create_policies.sql` |
| IDEM-006 | POST /api/reports/dashboard | GenerateDashboardReport | Client retry, duplicate request | NO | N/A (filesystem write) | Overwrites `reports/dashboard_report.pdf` | YES — serial retry overwrites shared file; no duplicate record created | SAFE BY IMPLEMENTATION — no duplicate creation; same fixed path is reused | `report_service.go:83` |
| IDEM-007 | POST /api/fields/:id/coordinates | UpdateFieldCoordinates | Client retry, duplicate submission | NO | NONE (single UPDATE by id) | Repeated UPDATE with same coordinates — idempotent | YES — UPDATE is idempotent | SAFE BY IMPLEMENTATION — idempotent UPDATE | `gis_service.go:339-362` |
| IDEM-008 | PUT /api/underwriter/claims/:id/status | UpdateClaimStatus | Client retry, duplicate submission | NO | NONE (single UPDATE by id) | Repeated UPDATE with same status — idempotent | YES — UPDATE is idempotent | SAFE BY IMPLEMENTATION — idempotent UPDATE | `claim_service.go:308-325` |

---

## 10. ERROR HANDLING AND FAILURE PROPAGATION

| ERROR_ID | SERVICE | FUNCTION | ERROR_SOURCE | CURRENT_HANDLING | FAILURE_CONSEQUENCE | CALLER_OBSERVABILITY | DATA_INTEGRITY_IMPACT | PROCESS_AVAILABILITY_IMPACT | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|
| ERR-001 | ALL | Multiple service functions | RowsAffected() after Exec | Error from RowsAffected() is returned as the function error | Query may have succeeded but caller receives error | Caller sees generic error message | NONE — query already executed | NONE | HIGH-CONFIDENCE ENGINEERING WEAKNESS — error handling pattern masks success/failure ambiguity | `claim_service.go:139-144,321-326`, `notification_service.go:71-75`, `policy_service.go:301-305` |
| ERR-002 | SERVICE-003 | All customer service database functions | Row iteration errors | `rows.Next()` loop followed by `rows.Close()` but NO `rows.Err()` check | Silent iteration failure — partial result set returned as complete | Caller receives potentially incomplete data as successful response | POTENTIAL — partial data returned as complete | NONE | HIGH-CONFIDENCE ENGINEERING WEAKNESS — silent data truncation risk | `claim_service.go:75-195,241-299`, `farmer_service.go:77`, `policy_service.go:52,219,334,353`, `notification_service.go:44`, `report_service.go:45`, `claim_document_service.go:76` |
| ERR-003 | SERVICE-001, SERVICE-003, SERVICE-004 | Multiple handlers | Internal errors (DB failures, logic errors) | `c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})` | Internal error details exposed to API caller | Caller sees database or implementation details | NONE | NONE | HIGH-CONFIDENCE ENGINEERING WEAKNESS — internal error leakage in HTTP responses | `claim_handler.go:99,173,182`, `policy_handler.go:90,147,175,199,225`, `farmer_handler.go:65`, `dashboard_handler.go:35`, `report_handler.go:43,58` |

### Consolidated Error Patterns

**Pattern A — Missing rows.Err() after rows.Next() loop (ERR-002):**
Affects all row-iteration functions in SERVICE-003 (customer-service): `claim_service.go`, `farmer_service.go`, `policy_service.go`, `notification_service.go`, `report_service.go`, `claim_document_service.go`. No `rows.Err()` call after any `rows.Next()` loop. If a row iteration fails mid-stream (e.g., scan error), the loop exits early and the partial result is returned as if complete.

Note: SERVICE-001 (analytics_service.go:133) and SERVICE-004 (gis_service.go:78,333) correctly call `rows.Err()`. This is a SERVICE-003 pattern gap.

**Pattern B — RowsAffected error masking (ERR-001):**
In `claim_service.go:139-144` and similar: `result.RowsAffected()` error is returned as the function error, but the original `Exec` may have succeeded. The caller cannot distinguish between "query failed" and "rows affected check failed."

**Pattern C — Internal error exposure (ERR-003):**
Multiple handlers across SERVICES 001, 003, and 004 return raw `err.Error()` in HTTP 500 responses. Example: `c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})`. This exposes SQL errors, implementation details, and internal paths to API consumers.

---

## 11. RESOURCE LIFECYCLE AND CLEANUP

| RESOURCE_ID | RESOURCE_TYPE | CREATION_SITE | CLEANUP_SITE | CLEANUP_GUARANTEED | UNBOUNDED_ACCUMULATION_POSSIBLE | LEAK_OR_STALE_RESOURCE_PATH | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|
| RSRC-001 | `sql.DB` | SERVICE-001 `config.GetDatabase` | `defer db.Close()` in `cmd/main.go:28` | YES | NO | N/A | SAFE BY IMPLEMENTATION | `analytics-service/cmd/main.go:28` |
| RSRC-002 | `sql.DB` | SERVICE-002 `database.NewConnection` | `defer dbConnection.Close()` in `cmd/main.go:31` | YES | NO | N/A | SAFE BY IMPLEMENTATION | `auth-service/cmd/main.go:31` |
| RSRC-003 | `sql.DB` | SERVICE-003 `config.NewDB` | NONE — no `defer db.Close()` in `cmd/main.go` | NO | NO (process exit cleans up) | Database connection left open until process exit | OPERATIONAL GAP — deferred close absent; no runtime leak (process-level cleanup) | `customer-service/cmd/main.go:13-19` |
| RSRC-004 | `sql.DB` | SERVICE-004 `config.GetDatabase` | `defer db.Close()` in `cmd/main.go:28` | YES | NO | N/A | SAFE BY IMPLEMENTATION | `gis-report-service/cmd/main.go:28` |
| RSRC-005 | `sql.Rows` | All service query functions | `defer rows.Close()` | YES (deferred in every row iteration) | NO | N/A | SAFE BY IMPLEMENTATION — all rows.Next() functions have deferred Close | All service files |
| RSRC-006 | Report file `reports/dashboard_report.pdf` | `GenerateDashboardPDF` | NONE — file persists on disk | N/A — design choice to keep report | YES — fixed filename prevents accumulation | Fixed filename: `reports/dashboard_report.pdf` | SAFE BY IMPLEMENTATION — overwrite by next generation; single file at any time | `report_service.go:83` |
| RSRC-007 | Report file `reports/filtered_report.pdf` | `GenerateFilteredPDF` | NONE — file persists on disk | N/A — design choice to keep report | YES — fixed filename prevents accumulation | Fixed filename: `reports/filtered_report.pdf` | SAFE BY IMPLEMENTATION — overwrite by next generation; single file at any time | `report_service.go:376` |
| RSRC-008 | Upload directory `uploads/claims` | `EnsureUploadDirectory` (startup) | NONE — file uploads accumulate | NO — no cleanup mechanism | YES — uploaded documents accumulate indefinitely on disk | `uploads/claims/` directory | OPERATIONAL GAP — no retention/cleanup policy for uploaded claim documents | `claim_document_service.go:93-99` |
| RSRC-009 | Subprocess (Node.js) | `exec.Command` in `GenerateDashboardPDF` and `GenerateFilteredPDF` | NONE — no subprocess lifecycle management | NO — no kill-on-timeout or cancellation | N/A | Subprocess runs until completion or hang | HIGH-CONFIDENCE ENGINEERING WEAKNESS — no subprocess timeout or cancellation | `report_service.go:22-26,95-102` |
| RSRC-010 | Screenshot file `screenshots/dashboard.png` | Node capture script | NONE — file persists on disk | N/A — overwritten each call | NO — fixed filename prevents accumulation | Fixed path `../../frontend/screenshots/dashboard.png` | SAFE BY IMPLEMENTATION — overwrite behavior | `report_service.go:83` references img path |

---

## 12. TIMEOUTS, CANCELLATION, AND EXTERNAL PROCESS EXECUTION

| OPERATION_ID | SERVICE | CALL_SITE | OPERATION | REQUEST_CONTEXT_PROPAGATED | TIMEOUT_CONFIGURED | CANCELLATION_PROPAGATED | SUBPROCESS_KILL_BOUNDARY | FAILURE_IF_OPERATION_HANGS | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|
| OP-001 | SERVICE-004 | `report_service.go:22-26` | `exec.Command("node", "../../frontend/scripts/capture-dashboard.cjs", token)` | NO — request context not passed | NO — `exec.Command` (not `CommandContext`) | NO | NONE — no timeout, no context cancellation | Subprocess hangs indefinitely; goroutine blocked; no response to client | HIGH-CONFIDENCE ENGINEERING WEAKNESS | `report_service.go:22-26` |
| OP-002 | SERVICE-004 | `report_service.go:95-102` | `exec.Command("node", "../../frontend/scripts/capture-map.cjs", token, district, crop, farmer)` | NO — request context not passed | NO — `exec.Command` (not `CommandContext`) | NO | NONE — no timeout, no context cancellation | Subprocess hangs indefinitely; goroutine blocked; no response to client | HIGH-CONFIDENCE ENGINEERING WEAKNESS | `report_service.go:95-102` |
| OP-003 | ALL | All service files | `db.QueryRow(...)`, `db.Exec(...)`, `db.Query(...)` | NO — `QueryContext`/`ExecContext` not used anywhere | NO — no context-based database calls | NO — request cancellation does not cancel database operation | N/A | Database operation runs to completion regardless of client disconnect | DESIGN DEBT — no request-scoped database context | All service Go files |
| OP-004 | SERVICE-002 | `auth_service.go:247-289` | `jwt.ParseWithClaims` — JWT validation | NO — no context | NO | NO | N/A | JWT parsing completes synchronously | SAFE BY IMPLEMENTATION — synchronous in-memory operation | `auth_service.go:247-289` |

---

## 13. STARTUP, SHUTDOWN, AND PROCESS RELIABILITY

| SERVICE | STARTUP_FAILURE_HANDLING | DEPENDENCY_VALIDATION | HTTP_SERVER_TIMEOUTS | SIGNAL_HANDLING | GRACEFUL_SHUTDOWN | DATABASE_CLOSE | IN_FLIGHT_REQUEST_DRAINING | VERDICT | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| SERVICE-001 | `log.Fatalf` on DB failure; `log.Fatalf` on server failure | DB Ping only | NONE — `router.Run` has no timeouts | NONE | NONE — `router.Run` blocks until failure | `defer db.Close()` | NONE — no server.Shutdown | OPERATIONAL GAP — no graceful shutdown | `analytics-service/cmd/main.go:26-28,54-55` |
| SERVICE-002 | `log.Fatalf` on DB failure; `log.Fatalf` on server error | DB Ping through HealthCheck | NONE — `http.Server` has no ReadTimeout/WriteTimeout/IdleTimeout | YES — `signal.Notify` for SIGINT/SIGTERM | `server.Close()` on signal | `defer dbConnection.Close()` | NONE — uses `server.Close()` not `server.Shutdown()` | DESIGN DEBT — signal handler present but uses `Close()` (hard close) not `Shutdown()` (graceful drain) | `auth-service/cmd/main.go:76-93` |
| SERVICE-003 | `log.Fatal` on DB failure | DB Ping only (from sql.Open) | NONE — `router.Run` has no timeouts | NONE | NONE — `router.Run` blocks until failure | NONE — no `defer db.Close()` | NONE | OPERATIONAL GAP — no graceful shutdown, no DB close | `customer-service/cmd/main.go:13-19,172` |
| SERVICE-004 | `log.Fatalf` on DB failure; `log.Fatalf` on server error | DB Ping only | NONE — `router.Run` has no timeouts | NONE | NONE — `router.Run` blocks until failure | `defer db.Close()` | NONE | OPERATIONAL GAP — no graceful shutdown | `gis-report-service/cmd/main.go:26-28,74-75` |

### Startup/Shutdown Observations

- Only SERVICE-002 (auth-service) implements signal handling and explicit server close (`server.Close()`), not verified graceful HTTP shutdown
- SERVICE-002 uses `server.Close()` which forcefully closes connections without draining in-flight requests — `server.Shutdown()` would provide graceful draining; none of the four services has source-verified graceful HTTP shutdown using `server.Shutdown()` or equivalent draining behavior
- SERVICE-003 does not `defer db.Close()` — database connection is closed only by process exit
- All services use `router.Run()` from Gin, which internally creates an `http.Server` with no timeouts configured
- `log.Fatalf` on startup failure is acceptable for a service that cannot function without its database
- No service validates external dependencies at startup beyond database ping

---

## 14. CONFIGURATION AND ENVIRONMENT HANDLING

| CONFIG_ID | NAME | SERVICE | SOURCE | DEFAULT | REQUIRED | VALIDATED | SECRET_OR_SENSITIVE | FAILURE_IF_MISSING | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| CFG-001 | DB_PATH | SERVICE-001,002,004 | `shared/config.GetDbPath()` via `.env` or env | `"agri-insurance.db"` | NO | NO — default used if missing | NO | Falls back to default; relative-to-project-root resolution | `shared/config/env.go:90-110` |
| CFG-002 | DB_PATH | SERVICE-003 | Hardcoded string in `cmd/main.go` | `"../../agri-insurance.db"` | YES | NO — hardcoded path is always used | NO | Fails at `sql.Open` time (Fatal error) | `customer-service/cmd/main.go:15` |
| CFG-003 | JWT_SECRET | SERVICE-002 | `shared/config.GetEnv("JWT_SECRET", hardcoded-default)` | `"agrisompo-platform-secret-key-minimum-256-bits-length-required"` | NO | NO | YES — hardcoded default is a secret | Falls back to hardcoded default | `auth-service/internal/config/config.go:25` |
| CFG-004 | AUTH_SERVICE_PORT | SERVICE-002 | `shared/config.GetEnv("AUTH_SERVICE_PORT", "8001")` | `"8001"` | NO | NO | NO | Falls back to default | `auth-service/internal/config/config.go:26` |
| CFG-005 | ANALYTICS_SERVICE_PORT | SERVICE-001 | `shared/config.GetEnv("ANALYTICS_SERVICE_PORT", "8082")` | `"8082"` | NO | NO | NO | Falls back to default | `analytics-service/cmd/main.go:51` |
| CFG-006 | GIS_SERVICE_PORT | SERVICE-004 | `shared/config.GetEnv("GIS_SERVICE_PORT", "8083")` | `"8083"` | NO | NO | NO | Falls back to default | `gis-report-service/cmd/main.go:71` |
| CFG-007 | CUST_SERVICE_PORT | SERVICE-003 | Hardcoded in `router.Run(":8004")` | `"8004"` | YES | NO | NO | Always `:8004` — no configurable port | `customer-service/cmd/main.go:172` |
| CFG-008 | GIN_MODE | ALL | Environment variable | `"debug"` (Gin default) | NO | NO | NO | Gin defaults to debug mode | `.env:14` |
| CFG-009 | CORS origins | SERVICE-003 | Hardcoded in `cors.Config` | `["http://localhost:3000","http://localhost:3001","http://127.0.0.1:3000","http://127.0.0.1:3001"]` | YES | NO | NO | Fixed list — no env override | `customer-service/cmd/main.go:24-29` |
| CFG-010 | CORS origins | SERVICE-001,002,004 | Hardcoded `*` in custom middleware | `"*"` | HARDCODED | NO | NO | Always `*` — cannot restrict per environment | `analytics-service/cmd/main.go:62`, `auth-service/cmd/main.go:102`, `gis-report-service/cmd/main.go:82` |

### Configuration Findings

- **JWT_SECRET with hardcoded default (CFG-003):** The default secret `"agrisompo-platform-secret-key-minimum-256-bits-length-required"` is hardcoded in source and would be used if the environment variable is not set. In production deployment, this must be overridden via environment variable. The Docker Compose file does not set `JWT_SECRET`. This is not a Pass 2 finding duplication — it is a configuration/operations concern rather than an authentication enforcement concern. However, note that in the current Compose topology, all services share the same environment, so the same JWT_SECRET would be used.
- **Hardcoded DB path in SERVICE-003 (CFG-002):** Unlike other services, customer-service hardcodes the database path as a relative path `"../../agri-insurance.db"`, making it dependent on the working directory. Docker Compose sets `working_dir: /app/backend/customer-service` which resolves this.
- **Non-configurable port (CFG-007):** SERVICE-003 port is hardcoded at `:8004` with no environment variable override.

---

## 15. LOGGING AND OBSERVABILITY FOUNDATIONS

| OBSERVABILITY_CAPABILITY | STATE | IMPLEMENTATION | OPERATIONAL_CONSEQUENCE | CLASSIFICATION | SOURCE_EVIDENCE |
|---|---|---|---|---|---|
| Structured logging | ABSENT | Standard `log` package with `Printf`/`Println`; Gin's default logger produces unstructured text | No machine-parseable logs; grep-dependent debugging | DESIGN DEBT | All `cmd/main.go` and service files |
| Request correlation / Request IDs | ABSENT | No request ID middleware; no trace ID propagation | Cannot correlate log lines to individual requests across or within services | OPERATIONAL GAP | grep for request-id, trace, correlation in all Go files — none found |
| Service identification in logs | PRESENT | Services include service name in startup messages and health responses | Adequate for distinguishing which service generated a log | SAFE BY IMPLEMENTATION | `auth-service/cmd/main.go:22,88,95`, health responses include `"service"` field |
| Error context in logs | PARTIAL | Some errors logged with `log.Printf` including context; many errors returned to client without server-side logging | Debugging requires reproducing client-facing errors | DESIGN DEBT | SERVICE-002 logs generously; SERVICE-003 logs minimally (mostly via Gin) |
| Sensitive data logging | PRESENT | OTP codes logged in plaintext to console (POC design) | OTP exposure in log files | HIGH-CONFIDENCE ENGINEERING WEAKNESS (Pass 2 canonical — not duplicated) | `auth_service.go:90` |
| Request payload logging | ABSENT | No request payload logging except Gin's default access log | Limited ability to audit requests | DESIGN DEBT | grep for request body logging — none found |
| Metrics | ABSENT | No metrics collection, no Prometheus/OpenTelemetry | No performance monitoring, no SLI/SLO tracking | DESIGN DEBT | grep for metric, prometheus, otel — none found |
| Distributed tracing | ABSENT | No tracing instrumentation | Cannot trace requests across service boundaries | DESIGN DEBT | grep for trace, span — none found |
| Audit event logging | ABSENT | No explicit audit log for security-relevant events (logins, OTP verification, claim mutations) | No audit trail for security incidents | OPERATIONAL GAP | grep for audit in all Go files — none found |

---

## 16. HEALTH AND READINESS SEMANTICS

| SERVICE | HEALTH_ROUTE | CHECKS_PROCESS_LIVENESS | CHECKS_DATABASE_CONNECTIVITY | CHECKS_REQUIRED_DIRECTORY | CHECKS_EXTERNAL_PROCESS_DEPENDENCY | CHECKS_DOWNSTREAM_SERVICE | STATUS_CODE_BEHAVIOR | VERDICT | SOURCE_EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| SERVICE-001 | `GET /health` | YES — returns 200 if handler responds | NO — returns static `{"status":"healthy"}` without DB ping | NO | NO | NO | Always 200 | BASIC LIVENESS ONLY | `analytics_handler.go:80-84` |
| SERVICE-002 | `GET /health` | YES — returns 200 if handler responds | NO — returns static response without DB ping | NO | NO | NO | Always 200 | BASIC LIVENESS ONLY | `auth_handler.go:197-202` |
| SERVICE-003 | **NO HEALTH ROUTE** | N/A | N/A | N/A | N/A | N/A | N/A | OPERATIONAL GAP — no health endpoint registered | `customer-service/cmd/main.go:74-170` (all routes, no /health) |
| SERVICE-004 | `GET /health` | YES — returns 200 if handler responds | NO — returns static response without DB ping | NO | NO | NO | Always 200 | BASIC LIVENESS ONLY | `gis_handler.go:112-116` |

### Health/Readiness Assessment

- All three health endpoints return a hardcoded `{"status":"healthy"}` JSON response with no runtime checks
- No endpoint distinguishes liveness from readiness
- No endpoint checks database connectivity, directory availability, or external process status
- SERVICE-003 (customer-service) has no health endpoint at all
- The repository has no readiness probe mechanism

---

## 17. MIGRATION, SEED, AND RECOVERY RELIABILITY

| CAPABILITY | STATE | DETAILS | SOURCE_EVIDENCE |
|---|---|---|---|
| MIGRATION_EXECUTION_MECHANISM | Manual | No automated migration runner; SQL files must be executed manually or via `init-database.ps1` (working tree change) | No Go migration runner; `database/migrations/` contains `.sql` files only |
| MIGRATION_ORDERING | Filename prefix | Migrations numbered `001` through `010`; order determined by filename sort | `001_create_users.sql` through `010_customer_module_schema.sql` |
| MIGRATION_VERSION_TRACKING | ABSENT | No migration version table; no `schema_migrations` or equivalent | grep for migration_table, schema_version — none found |
| REPEAT_EXECUTION_BEHAVIOR | Mixed | `001_create_users.sql` uses `DROP TABLE IF EXISTS` then `CREATE TABLE` (destructive). Most use `CREATE TABLE IF NOT EXISTS`. `009_populate_coordinates.sql` is non-idempotent (hardcoded UPDATEs). `008_add_coordinates_to_land_plots.sql` uses `ALTER TABLE ADD COLUMN` (fails on second run). | Migration SQL files |
| PARTIAL_MIGRATION_FAILURE_BEHAVIOR | Unspecified | No transaction wrapping around migration sets; no recovery instructions | No Go runner, no transaction per file |
| ROLLBACK_MECHANISM | ABSENT | No rollback scripts or mechanism | grep for rollback, down — none found |
| SEED_IDEMPOTENCY | YES | `customer_module_seed.sql` uses `BEGIN TRANSACTION` + `DELETE FROM ...` before inserts | `customer_module_seed.sql:6-9` |
| BACKUP_MECHANISM | NOT VERIFIED | No backup scripts, no SQLite backup commands, no `VACUUM INTO` usage found in repository | grep for backup, dump, VACUUM — none found |
| RESTORE_MECHANISM | NOT VERIFIED | No restore scripts or recovery documentation | grep for restore — none found |

### Migration Observations

- The repository has no automated migration runner — migrations are `.sql` files intended for manual execution
- `001_create_users.sql` is destructive on repeat (`DROP TABLE IF EXISTS`), losing all data
- `008_add_coordinates_to_land_plots.sql` uses `ALTER TABLE` which will fail on second execution
- `009_populate_coordinates.sql` re-executes hardcoded UPDATE statements (idempotent — same values written)
- Seed files wrap data in transactions, making them atomic per-file
- No `schema_migrations` table or equivalent version tracking exists
- The `init-database.ps1` is a working-tree change not tracked in the audit scope
- **Backup/recovery capability is not evidenced in the repository** — this does not imply organizational backups do not exist

---

## 18. PASS 2 OVERLAP AND NON-DUPLICATION MAP

| PASS 3 Finding | Overlaps Pass 2 Finding | Nature of Overlap | Action Taken |
|---|---|---|---|
| CONC-001 (OTP race) | WEAKNESS-SEC-002 | Direct overlap — OTP race condition | REFERENCED but NOT DUPLICATED. Verified canonical Pass 2 classification is upheld. |
| CFG-003 (JWT secret default) | ROOT-SEC-001 (authentication enforcement) | Adjacent but distinct — configuration handling vs middleware attachment | NOT DUPLICATED. Configuration finding is about secret management, not authentication enforcement. |
| OTP plaintext logging | WEAKNESS-SEC-001 (plaintext OTP storage) | Related — OTP exposure | NOT DUPLICATED. Referenced as Note in observability section (15). Logging of OTP is a separate dimension from storage. |
| ERR-003 (error exposure) | None | No overlap | Independent finding. |
| ERR-002 (missing rows.Err) | None | No overlap | Independent finding. |

**No Pass 2 security findings were duplicated in Pass 3.**

---

## 19. CONSOLIDATED PASS 3 FINDINGS

### FINDING-ARCH-001: Shared SQLite Database Without Writer Isolation

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-001 |
| ROOT_CAUSE | Architecture decision to share one SQLite database file across all four services via bind-mount |
| TITLE | Shared SQLite Database Without Code-Enforced Writer Ownership |
| CATEGORY | Architecture / Data Ownership |
| CLASSIFICATION | DESIGN DEBT |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-001, SERVICE-002, SERVICE-003, SERVICE-004 |
| AFFECTED_FUNCTIONS_OR_PATHS | All service database access paths; `docker-compose.yml` (shared DB volume mount) |
| TRIGGER_CONDITION | Any migration that changes a table schema read or written by a different service; any service writing to a table nominally owned by another service |
| SOURCE_SUPPORTED_CONSEQUENCE | Schema changes require coordination across all four services. No code-enforced ownership prevents SERVICE-001 (intended read-only for policies) from writing to policies table. Service startup order matters for migrations. |
| REMEDIATION_BOUNDARY | Database ownership boundary — either (a) assign each table to exactly one writer service and enforce via middleware or service boundary, or (b) migrate to per-service databases with read replicas for cross-service queries |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of data corruption from concurrent writes (no evidence of multiple services writing same table concurrently) |
| SOURCE_EVIDENCE | `docker-compose.yml:13,28,45,61` (each service mounts `./agri-insurance.db`); SERVICE-001 reads policies/farmers but has no write prevention; `analytics_service.go:GetFilteredPolicies` reads policies |
| VERDICT | DESIGN DEBT — Shared database introduces coupling that prevents independent service evolution. Currently mitigated by de-facto writer isolation (each table written by one service). |

### FINDING-ARCH-002: Shared-Path Concurrency Race in Concurrent Report Generation

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-002 |
| ROOT_CAUSE | Report service uses hardcoded filenames `reports/dashboard_report.pdf` and `reports/filtered_report.pdf` for all requests |
| TITLE | Shared-Path Concurrency Race in PDF Report Generation |
| CATEGORY | Concurrency / Data Integrity |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-004 |
| AFFECTED_FUNCTIONS_OR_PATHS | `GenerateDashboardPDF` (`report_service.go:83`), `GenerateFilteredPDF` (`report_service.go:376`), `GenerateDashboardReport` (`report_handler.go:63`), `GenerateFilteredReport` (`report_handler.go:47`) |
| TRIGGER_CONDITION | Two or more concurrent `POST /api/reports/dashboard` or `POST /api/reports/filter` requests |
| SOURCE_SUPPORTED_CONSEQUENCE | SHARED-PATH CONCURRENCY RACE — concurrent requests use shared fixed screenshot/output paths without per-request isolation or locking. One request can overwrite or consume shared artifacts associated with another request. The `c.FileAttachment` response reads the shared file after generation so returned report content can be affected by concurrent generation. The Node screenshot path is also fixed (`../../frontend/screenshots/dashboard.png`, `filtered-report.png`), creating a CROSS-REQUEST ARTIFACT COLLISION across both capture and PDF stages. |
| REMEDIATION_BOUNDARY | Report output path — use unique filenames per request (e.g., UUID-based) and either return the file directly or clean up after response |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of deterministic overwrite ordering or guaranteed PDF byte interleaving — the exact filesystem-level outcome depends on OS/filesystem behavior not proven from Go source |
| SOURCE_EVIDENCE | `report_service.go:83`: `return pdf.OutputFileAndClose("reports/dashboard_report.pdf")`; `report_service.go:376`: `return pdf.OutputFileAndClose("reports/filtered_report.pdf")`; `report_handler.go:63`: `c.FileAttachment("reports/filtered_report.pdf")`; `capture-dashboard.cjs:54-59`: fixed `dashboard.png` path; `capture-map.cjs:114-119`: fixed `filtered-report.png` path |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS — SHARED-PATH CONCURRENCY RACE. Requests are not isolated by unique per-request filenames or locking. One request can overwrite or consume shared artifacts of another request. OUTPUT CONTAMINATION RISK. |

### FINDING-ARCH-003: Missing Graceful Shutdown in Three of Four Services

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-003 |
| ROOT_CAUSE | Three services use `router.Run()` which blocks on `http.ListenAndServe` without signal handling; SERVICE-002 has signal handling and `server.Close()` but no service uses `server.Shutdown()` or equivalent draining behavior |
| TITLE | Missing Graceful Shutdown Implementation in Three Backend Services |
| CATEGORY | Process Reliability |
| CLASSIFICATION | OPERATIONAL GAP |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-001, SERVICE-003, SERVICE-004 (SERVICE-002 has partial implementation) |
| AFFECTED_FUNCTIONS_OR_PATHS | `main()` in `analytics-service/cmd/main.go:54`, `customer-service/cmd/main.go:172`, `gis-report-service/cmd/main.go:74` |
| TRIGGER_CONDITION | SIGTERM/SIGINT during service operation (deployment restart, scaling, shutdown) |
| SOURCE_SUPPORTED_CONSEQUENCE | Forceful termination may truncate in-progress database writes (SQLite WAL mitigates this). In-flight HTTP responses are interrupted. Open database connections are closed by OS process exit. SERVICE-003 also lacks `defer db.Close()`. |
| REMEDIATION_BOUNDARY | Signal handling — add `signal.Notify` + `http.Server.Shutdown()` pattern (with timeout) to all three services |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of data corruption — SQLite WAL mode (where enabled) provides crash recovery |
| SOURCE_EVIDENCE | SERVICE-001: `analytics-service/cmd/main.go:54` — `router.Run(":" + port)`; SERVICE-003: `customer-service/cmd/main.go:172` — `router.Run(":8004")`; SERVICE-004: `gis-report-service/cmd/main.go:74` — `router.Run(":" + port)` |
| VERDICT | OPERATIONAL GAP — Graceful shutdown absent in all four services. SERVICE-002 has signal handling and `server.Close()`, but `server.Close()` does not provide verified graceful in-flight request draining. None of the four services uses `server.Shutdown()` or equivalent draining behavior. |

### FINDING-ARCH-004: Missing rows.Err() After Row Iteration in Customer Service

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-004 |
| ROOT_CAUSE | Customer-service row-iteration functions omit `rows.Err()` check after `rows.Next()` loop |
| TITLE | Silent Data Truncation Risk from Missing rows.Err() Checks |
| CATEGORY | Error Handling / Data Integrity |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 |
| AFFECTED_FUNCTIONS_OR_PATHS | `ClaimService.GetClaimsByPolicy`, `GetClaimsByFarmer`, `GetClaimDocuments`, `GetAllClaims`; `FarmerService.GetLandPlots`; `PolicyService.GetPoliciesByFarmer`, `GetAllPolicies`, `GetAllFarmers`, `GetPlotsByFarmer`; `NotificationService.GetNotifications`; `ReportService.GetReportsByFarmer`; `ClaimDocumentService.GetDocuments` |
| TRIGGER_CONDITION | Database error during row iteration (e.g., scan error, disk I/O error, connection failure) |
| SOURCE_SUPPORTED_CONSEQUENCE | If `rows.Next()` returns false due to an iteration error (not end-of-rows), the partial result set is returned to the caller without indication of failure. The caller processes incomplete data as a successful response. |
| REMEDIATION_BOUNDARY | Add `if err := rows.Err(); err != nil { return ..., err }` after each `rows.Next()` loop in all SERVICE-003 query functions |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No evidence that this has caused data loss in production; consequence is conditional on iteration failure |
| SOURCE_EVIDENCE | All `rows.Next()` loops in SERVICE-003 (15 loops) lack `rows.Err()` call. Compare with SERVICE-001 (`analytics_service.go:133`: `if err = rows.Err(); err != nil {`) and SERVICE-004 (`gis_service.go:78,333`: same pattern). |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS — Pattern gap in SERVICE-003. Other services correctly implement `rows.Err()` checks. |

### FINDING-ARCH-005: Missing Timeout and Cancellation for External Subprocesses

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-005 |
| ROOT_CAUSE | Report service uses `exec.Command` (not `exec.CommandContext`) to invoke Node.js capture scripts without timeout or cancellation |
| TITLE | Absent Timeout and Cancellation for Node.js PDF Capture Subprocesses |
| CATEGORY | Process Reliability / External Integration |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-004 |
| AFFECTED_FUNCTIONS_OR_PATHS | `ReportService.GenerateDashboardPDF` (`report_service.go:22-26`), `ReportService.GenerateFilteredPDF` (`report_service.go:95-102`) |
| TRIGGER_CONDITION | Node.js capture subprocess hangs (infinite loop, deadlock, resource wait) |
| SOURCE_SUPPORTED_CONSEQUENCE | `exec.Command` is used without request context or timeout. `CombinedOutput()` waits for process completion. If the child process does not terminate, the calling request goroutine remains blocked and the HTTP response is never returned. Repeated stuck subprocess executions can consume process resources and prevent other requests from being served. |
| REMEDIATION_BOUNDARY | Replace `exec.Command` with `exec.CommandContext` with a configurable timeout; propagate HTTP request context to subprocess; add deadline cancellation |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No timing window or probability claimed; no evidence of production hang |
| SOURCE_EVIDENCE | `report_service.go:22-26`: `cmd := exec.Command("node", "../../frontend/scripts/capture-dashboard.cjs", token)`; `report_service.go:95-102`: `cmd := exec.Command("node", "../../frontend/scripts/capture-map.cjs", token, district, crop, farmer)`; No context, timeout, or cancellation in either call |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS — External subprocess has no timeout or cancellation mechanism. Subprocess hang would block the handler indefinitely. |

### FINDING-ARCH-006: Absent HTTP Server Timeout Configuration on All Services

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-006 |
| ROOT_CAUSE | No service configures `ReadTimeout`, `WriteTimeout`, or `IdleTimeout` on its HTTP server |
| TITLE | Missing HTTP Server Timeout Configuration on All Backend Services |
| CATEGORY | Operational Reliability |
| CLASSIFICATION | OPERATIONAL GAP |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-001, SERVICE-002, SERVICE-003, SERVICE-004 |
| AFFECTED_FUNCTIONS_OR_PATHS | All `http.Server` constructions and `router.Run()` calls |
| TRIGGER_CONDITION | Slow client connection, resource-exhaustion attack, long-running request |
| SOURCE_SUPPORTED_CONSEQUENCE | Without `ReadTimeout`, a slow client can hold a connection open indefinitely. Without `WriteTimeout`, a slow client receiving a large response can block the goroutine. Without `IdleTimeout`, keep-alive connections accumulate. Gin's `router.Run()` creates a server with default Go timeouts (all zero = no timeout). |
| REMEDIATION_BOUNDARY | Configure `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` on each service's `http.Server` (SERVICE-002 already constructs an explicit `http.Server`) |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No connection count, throughput, or resource exhaustion duration claimed |
| SOURCE_EVIDENCE | SERVICE-002: `auth-service/cmd/main.go:71-74` — `http.Server{}` with no timeout fields; SERVICE-001/003/004 use `router.Run()` which creates a server with zero timeouts |
| VERDICT | OPERATIONAL GAP — No HTTP server timeouts configured. SERVICE-002 constructs an explicit `http.Server` making this trivially addressable. |

### FINDING-ARCH-007: Missing Health Endpoint on Customer Service

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-007 |
| ROOT_CAUSE | No `/health` route registered in customer-service |
| TITLE | Customer Service Lacks Health Check Endpoint |
| CATEGORY | Observability / Operations |
| CLASSIFICATION | OPERATIONAL GAP |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 |
| AFFECTED_FUNCTIONS_OR_PATHS | `customer-service/cmd/main.go` — all route registrations (lines 74-170) |
| TRIGGER_CONDITION | Load balancer, orchestrator, or monitoring system needs to check customer-service health |
| SOURCE_SUPPORTED_CONSEQUENCE | No health endpoint means orchestrator/load balancer cannot determine if customer-service is alive. All other three services have `/health` endpoints. Nginx health checks cannot target SERVICE-003. |
| REMEDIATION_BOUNDARY | Add `router.GET("/health", handler.Health)` in customer-service main.go |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of production deployment topology or orchestrator |
| SOURCE_EVIDENCE | All routes listed at `customer-service/cmd/main.go:74-170` include no `/health` registration. Compare with SERVICE-001 (`analytics-service/cmd/main.go:43`), SERVICE-002 (`auth-service/cmd/main.go:68`), SERVICE-004 (`gis-report-service/cmd/main.go:50`) |
| VERDICT | OPERATIONAL GAP — SERVICE-003 is the only service without a `/health` endpoint |

### FINDING-ARCH-008: Generic Error Exposure in HTTP 500 Responses

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-008 |
| ROOT_CAUSE | Multiple handlers return raw `err.Error()` in HTTP 500 response bodies |
| TITLE | Internal Error Details Exposed in HTTP Error Responses |
| CATEGORY | Error Handling / Information Disclosure |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-001, SERVICE-003, SERVICE-004 |
| AFFECTED_FUNCTIONS_OR_PATHS | Multiple handler functions across all three services |
| TRIGGER_CONDITION | Any database or runtime error in a handler that returns `gin.H{"error": err.Error()}` |
| SOURCE_SUPPORTED_CONSEQUENCE | Internal error messages (SQL errors, file paths, implementation details) are returned to API callers. An attacker or user receives diagnostic information that is not intended for external consumption. Example: `"error": "failed to scan field: sql: Scan error on column index 3"` exposes database internal structure. |
| REMEDIATION_BOUNDARY | Replace `err.Error()` with generic error messages in HTTP responses; log the full error server-side; return only operation-appropriate messages |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of exploitability or specific attack vector |
| SOURCE_EVIDENCE | Representative: `claim_handler.go:99`: `c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})`; `policy_handler.go:90,147,175,199,225`: same pattern; `farmer_handler.go:65`: same; `dashboard_handler.go:35`: same; `report_handler.go:43,58`: same |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS — Multiple handlers expose raw error messages to API consumers |

### FINDING-ARCH-009: Missing Migration Version Tracking and Rollback Capability

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-009 |
| ROOT_CAUSE | No migration runner, version tracking table, or rollback scripts exist in the repository |
| TITLE | Absent Migration Version Tracking and Rollback Mechanism |
| CATEGORY | Operations / Database Reliability |
| CLASSIFICATION | OPERATIONAL GAP |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | ALL (shared database) |
| AFFECTED_FUNCTIONS_OR_PATHS | `database/migrations/*.sql` |
| TRIGGER_CONDITION | Migration must be applied or reverted in a controlled environment |
| SOURCE_SUPPORTED_CONSEQUENCE | Without version tracking, the same migration set may be applied twice to a database causing errors (ALTER TABLE ADD COLUMN on second run) or data loss (DROP TABLE IF EXISTS). Without rollback scripts, there is no documented way to revert a migration. Migration execution is manual. |
| REMEDIATION_BOUNDARY | Implement a migration runner with version tracking table (`schema_migrations`) and per-migration rollback scripts |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of production outage or data loss |
| SOURCE_EVIDENCE | No `schema_migrations` table or equivalent; `008_add_coordinates_to_land_plots.sql` uses `ALTER TABLE` (fails on repeat); `001_create_users.sql` uses `DROP TABLE IF EXISTS` (destructive); no rollback `.sql` files exist |
| VERDICT | OPERATIONAL GAP — Manual migration execution without version tracking or rollback capability |

### FINDING-ARCH-010: Absence of Idempotency Controls for POST Creation

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-010 |
| ROOT_CAUSE | POST create endpoints lack idempotency keys and most lack uniqueness backstops beyond generated UUID primary keys |
| TITLE | Missing Idempotency Controls on POST Creation Endpoints |
| CATEGORY | Data Integrity |
| CLASSIFICATION | DESIGN DEBT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 |
| AFFECTED_FUNCTIONS_OR_PATHS | `CreateClaim` (ROUTE-022), `CreatePolicy` (ROUTE-032), `CreateChangeRequest` (ROUTE-027), `CreateCancellationRequest` (ROUTE-028), `UpdateProfileRequest` (ROUTE-024), `UploadDocument` (ROUTE-015) |
| TRIGGER_CONDITION | Client retry of a POST request after timeout or network error |
| SOURCE_SUPPORTED_CONSEQUENCE | Retried POST requests create duplicate records (claims, policies, change requests, etc.) with different UUIDs but semantically identical data. `CreatePolicy` benefits from `policy_number UNIQUE` constraint, but the policy_number generation may produce different values on retry. Other creates have no uniqueness backstop. |
| REMEDIATION_BOUNDARY | Add idempotency key support (client-supplied `Idempotency-Key` header with deduplication) or application-level uniqueness enforcement |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of duplicate creation frequency or impact magnitude |
| SOURCE_EVIDENCE | `claim_service.go:36`: INSERT with new UUID; no uniqueness check before insert; `policy_service.go:251-280`: INSERT with new UUID and generated policy_number |
| VERDICT | DESIGN DEBT — Idempotency is absent on creation endpoints. `CreatePolicy` has partial protection via `policy_number UNIQUE`. |

### FINDING-ARCH-011: Unstructured Logging Without Request Correlation

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-011 |
| ROOT_CAUSE | All services use Go's standard `log` package (unstructured text) with no request ID propagation or structured output |
| TITLE | Unstructured Logging Without Request Correlation Across Services |
| CATEGORY | Observability |
| CLASSIFICATION | DESIGN DEBT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | ALL |
| AFFECTED_FUNCTIONS_OR_PATHS | All `log.Printf` and `log.Println` calls across all services; Gin's default logger |
| TRIGGER_CONDITION | Debugging, incident response, or audit across multiple services |
| SOURCE_SUPPORTED_CONSEQUENCE | Four services produce unstructured, non-correlated log output. A user workflow may generate separate HTTP requests to multiple services (e.g., login to auth-service, then claim creation via customer-service), but no backend service-to-service request chain was observed. Lack of request/correlation IDs makes per-request and multi-event operational correlation harder. No request ID is propagated within or across services. |
| REMEDIATION_BOUNDARY | Implement structured logging with request ID propagation (context-based) across all services |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of operational incident or debugging difficulty |
| SOURCE_EVIDENCE | All service `cmd/main.go` files use `log.Printf`/`log.Println`; no structured logging library (zerolog, slog, logrus) imported; no request ID middleware |
| VERDICT | DESIGN DEBT — Standard library logging without structure or correlation |

### FINDING-ARCH-012: No Request Context Propagation in Database Queries

| Field | Value |
|---|---|
| FINDING_ID | FINDING-ARCH-012 |
| ROOT_CAUSE | All database queries use `db.Query`, `db.QueryRow`, `db.Exec` without request context; no `QueryContext`/`ExecContext` usage |
| TITLE | Absent Request Context Propagation in Database Operations |
| CATEGORY | Resource Management / Cancellation |
| CLASSIFICATION | DESIGN DEBT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | ALL |
| AFFECTED_FUNCTIONS_OR_PATHS | All `db.Query`, `db.QueryRow`, `db.Exec` calls across all service files |
| TRIGGER_CONDITION | Client disconnects while a database query is in progress |
| SOURCE_SUPPORTED_CONSEQUENCE | Database queries continue executing even after the requesting client disconnects. The query result is discarded but the database work is already done. For long-running queries, this wastes database resources. No query cancellation on request context timeout. |
| REMEDIATION_BOUNDARY | Propagate HTTP request context (`c.Request.Context()`) through service layer to `QueryContext`/`ExecContext` |
| PASS_2_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of resource exhaustion or production impact |
| SOURCE_EVIDENCE | All database calls use non-context versions: `s.db.Query(...)`, `s.db.QueryRow(...)`, `s.db.Exec(...)` — no `Context` suffix calls found |
| VERDICT | DESIGN DEBT — Request-scoped cancellation does not reach database operations |

---

## 20. SAFE OR NOT-VERIFIED AREAS

### Safe by Implementation

| Area | Rationale | Source Evidence |
|---|---|---|
| SQL injection | All SQL queries use parameterized placeholders (`?`); no string concatenation of user input into SQL | All service Go files — all database calls use `?` placeholders |
| Path traversal (report files) | Report output paths are hardcoded; user-controlled values are passed as exec.Command arguments, not file path components | `report_service.go:22-26,95-102,83,376` (Pass 2 confirmed SAFE-SEC-001) |
| Single-writer per table | Each table is written by exactly one service; no concurrent write-write conflicts across services | Table Access Matrix (Section 4) |
| Resource leak (sql.Rows) | All row iteration functions defer `rows.Close()` | All service files — `defer rows.Close()` present in every iteration |
| Resource leak (sql.DB) | Three of four services defer `db.Close();` SERVICE-003 has no `defer` but process exit handles cleanup | Entrypoint files |
| Authentication password checking | Password comparison uses model method with bcrypt; no plaintext password storage | `auth_service.go:56` calls `user.CheckPassword(password)`; users table stores `password_hash` |
| JWT signing method validation | `ValidateToken` checks `token.Method != jwt.SigningMethodHS256` | `auth_service.go:250-251` |

### Not Verified

| Area | Reason |
|---|---|
| Production deployment topology | No CI/CD configuration, no production manifest, no Kubernetes manifests found in repository |
| Production user count or throughput | No load testing results, benchmark evidence, or production observability data |
| Backup/recovery procedures | No backup scripts, `VACUUM INTO` usage, or recovery documentation found |
| CI/CD pipeline | No `.github/workflows`, GitLab CI, or equivalent found |
| Production web server configuration | Nginx config exists but environment-specific production tuning cannot be assessed |
| Frontend secret handling | Outside scope of backend audit |
