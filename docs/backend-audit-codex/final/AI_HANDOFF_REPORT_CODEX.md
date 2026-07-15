# AgriSompu Backend Engineering Audit — Codex Handoff Report

## SECTION A — VERIFIED PROJECT PROFILE

**PROJECT_NAME:** AgriSompu
**PRIMARY_BACKEND_LANGUAGE:** Go 1.25.0
**GO_VERSION:** 1.25.0 (go.mod)
**HTTP_FRAMEWORK:** gin-gonic/gin v1.10.0
**DATABASE:** SQLite 3 (with mattn/go-sqlite3 driver)
**SPATIAL_EXTENSION:** SpatiaLite (available but usage NOT VERIFIED)
**REVERSE_PROXY:** Nginx (single instance, HTTP only)
**ARCHITECTURE_CLASSIFICATION:** MULTIPLE BACKEND SERVICES
**ARCHITECTURE_CLASSIFICATION_CONFIDENCE:** HIGH
**BACKEND_EXECUTABLE_COUNT:** 4
**BACKEND_EXECUTABLES:** auth-service, customer-service, analytics-service, gis-report-service
**DATABASE_OWNERSHIP_MODEL:** Shared SQLite file — all four services access the same `agri-insurance.db` via bind-mount. No per-service data isolation.
**SERVICE_COMMUNICATION_MODEL:** None — no inter-service HTTP or RPC calls. All communication is implicit through the shared database.
**DEPLOYMENT_MODEL:** Docker Compose (single docker-compose.yml deploys all 4 services + Nginx). Manual deployment, no CI/CD.
**AUTHENTICATION_MODEL:** JWT (HS256) with OTP-based second factor. Middleware attached only to auth-service logout route. All other routes are unauthenticated.
**AUTHORIZATION_MODEL:** None at the backend layer. Route-group separation (farmer vs underwriter) exists in routing but is not enforced by middleware.
**OTP_MFA_MODEL:** 6-digit numeric OTP generated with math/rand (not crypto/rand). Stored in plaintext in SQLite. Verified with non-constant-time comparison. No attempt tracking or rate limiting.
**TESTING_MATURITY:** Level 0 — 1 test file (connection_test.go), 17 test symbols, zero integration tests, zero authorization tests.
**CI_CD_MATURITY:** Level 0 — No CI/CD configuration found in repository.
**OBSERVABILITY_MATURITY:** Level 0 — No metrics, no structured logging, no distributed tracing, no request correlation IDs.
**PRODUCTION_READINESS:** Level 1 — Basic health endpoints exist on 3/4 services. No graceful shutdown (3/4 services). No HTTP timeouts. No readiness probes.

**PROJECT_PURPOSE:** AgriSompu is an agricultural insurance software platform managing farmers, land plots (geospatial), insurance policies (various crop plans), claim processing, and PDF reporting. It serves multiple user roles including administrators, underwriters, customers, and farmers. The application processes insurance claims against crop policies, manages policy change/cancellation requests, generates GIS-based field maps and dashboard reports, and provides analytics on policy portfolios. It is designed for single-organization use with farmers and underwriters as the primary user groups.

**VERIFIED_ARCHITECTURE_SUMMARY:** The backend consists of four independently compiled Go service executables sharing a single SQLite database file via bind-mount in Docker Compose. The auth-service manages user authentication (login, OTP verification, JWT issuance, token refresh, logout). The customer-service implements all domain CRUD operations (farmers, policies, claims, notifications, documents). The analytics-service provides read-only dashboard aggregation and policy analytics. The gis-report-service handles GIS field queries and generates PDF reports via external Node.js capture scripts.

All four services follow a consistent handler → service → model layering pattern with direct SQL access (no repository abstraction layer). Services communicate exclusively through the shared SQLite database — there are zero inter-service HTTP/RPC calls. The Nginx reverse proxy routes external HTTP requests to the appropriate service by path prefix on port 80 with no TLS.

The most critical architectural observation is that authentication middleware (JWT validation) is attached to only 1 of 49 backend routes (POST /api/auth/logout). All 40 business-logic routes across customer-service, analytics-service, and gis-report-service are completely unauthenticated. This is a CONFIRMED VULNERABILITY.

**VERIFIED_INSURANCE_DOMAIN_SUMMARY:** The domain model captures a complete agricultural insurance lifecycle. Farmers are registered and associated with geospatial land plots. Insurance policies are bound to these plots with specific crop types, plan types (YP, HIP-W, RP, RA, YA), coverage amounts, and premiums. Policy statuses include draft, active, expired, and cancelled. Farmers can file claims against policies specifying loss types and uploading documents. Claims progress through statuses: submitted, under review, survey assigned, field verification, approved, rejected, paid, withdrawn, closed, reopened, and disputed.

Both policy and claim statuses are stored as free-text strings with zero programmatic state machine enforcement. All 64 possible claim transitions are accepted by the database. Policy change requests and cancellation requests follow an administrative review process but lack formal lifecycle enforcement. Premium and coverage validation rules are not enforced at the application layer.

The database schema uses normalized 3NF design with foreign key constraints declared in migrations. However, only auth-service enables runtime foreign key enforcement via PRAGMA. The three other services do not enable FK enforcement.

---

## SECTION B — AUDIT COVERAGE

**REPOSITORY_ACCESS:** Complete recursive inventory of all files under `backend/`, `database/`, `nginx/`, `frontend/src/services/`, and infrastructure files.
**TOTAL_FILES_INSPECTED:** 213 (repository inventory excluding .git, frontend dependency tree, and audit directories)
**GO_FILES_INSPECTED:** 50 backend Go files classified and inspected
**SQL_FILES_INSPECTED:** 10 migration files + 4 seed files
**CONFIG_FILES_INSPECTED:** docker-compose.yml, nginx/conf.d/agrisompo.conf, .env, 4 Dockerfiles, Vite proxy config
**INFRASTRUCTURE_FILES_INSPECTED:** docker-compose.yml, 4 Dockerfiles, nginx configuration, start scripts
**TEST_FILES_FOUND:** 1 (connection_test.go with 17 test symbols)
**TOTAL_SERVICES:** 4 (SERVICE-001 through SERVICE-004)
**TOTAL_ROUTES:** 49 (47 explicit + 2 Gin static routes)
**TOTAL_MUTATIONS:** 8 (MUT-001 through MUT-008)
**TOTAL_DATABASE_TABLES:** 15 (users, otps, refresh_tokens, farmers, land_plots, policies, claims, claim_documents, notifications, reports, policy_change_requests, policy_cancellation_requests, profile_update_requests, migrations_log, sqlite_sequence)
**TOTAL_DOMAIN_ENTITIES:** 6 (farmer, land_plot, policy, claim, notification, user)
**TOTAL_PARAMETERS_SCORED:** 121
**TOTAL_APPLICABLE_PARAMETERS:** 115
**TOTAL_NA_PARAMETERS:** 6
**TOTAL_IMPROVEMENT_TASKS:** 30
**AUDIT_CONFIDENCE:** HIGH

**UNVERIFIED_AREAS:**
- Registration flow (AUTH-STEP-001 NOT VERIFIED — CreateUserRequest struct exists but was never confirmed called by any handler)
- Frontend JWT storage and handling details
- Client-side authorization enforcement
- SpatiaLite geometric validation
- Production deployment topology
- Backup and recovery procedures
- CI/CD configuration (confirmed absent)
- Third-party dependency vulnerability status

---

## SECTION C — MATURITY RESULTS

**OVERALL_RAW_CURRENT_SCORE:** 1.44/5
**OVERALL_RAW_TARGET_SCORE:** 3.77/5
**OVERALL_TARGET_ATTAINMENT_PERCENTAGE:** 38.25%
**CURRENT_MATURITY_LEVEL:** Level 1 — Initial
**RECOMMENDED_TARGET_LEVEL:** Level 3 — Defined

**CATEGORY_TABLE:**

| Category ID | Category | Parameters | Current Avg | Target Avg | Target Attainment % | Highest Risk | Priority |
|---|---|---|---|---|---|---|---|
| CAT-01 | Backend Architecture | 3 | 2.67 | 4.00 | 66.7% | Shared DB coupling | P6 |
| CAT-02 | Project Structure and Code Organization | 2 | 3.00 | 4.00 | 75.0% | None | P6 |
| CAT-03 | API Design | 3 | 2.00 | 4.00 | 50.0% | Inconsistent contracts | P3 |
| CAT-04 | Input Validation and Sanitization | 3 | 1.67 | 4.00 | 41.7% | Missing XSS prevention | P3 |
| CAT-05 | Error Handling | 4 | 2.00 | 4.00 | 50.0% | Internal error leakage | P4 |
| CAT-06 | Authentication | 7 | 2.29 | 4.00 | 57.1% | Missing JWT middleware | P0 |
| CAT-07 | OTP and MFA Security | 6 | 1.17 | 4.00 | 29.2% | Plaintext OTP storage | P0 |
| CAT-08 | Authorization and Access Control | 4 | 1.25 | 4.00 | 31.3% | BOLA on 27 routes | P0 |
| CAT-09 | Application Security | 2 | 2.50 | 4.00 | 62.5% | No security headers | P1 |
| CAT-10 | Secrets and Configuration | 4 | 1.25 | 4.00 | 31.3% | Hardcoded secrets | P1 |
| CAT-11 | Database Architecture | 4 | 2.25 | 4.00 | 56.3% | Missing indexes | P5 |
| CAT-12 | Database Migrations and Data Lifecycle | 3 | 2.00 | 4.00 | 50.0% | Manual migrations | P3 |
| CAT-13 | Transactions and Data Consistency | 5 | 0.60 | 4.00 | 15.0% | Zero transactions | P2 |
| CAT-14 | Insurance Domain Integrity | 4 | 1.25 | 4.00 | 31.3% | No state enforcement | P2 |
| CAT-15 | Audit Logging | 3 | 0.33 | 4.00 | 8.3% | Complete absence | P4 |
| CAT-16 | Application Logging | 4 | 1.25 | 4.00 | 31.3% | Unstructured logs | P4 |
| CAT-17 | Observability | 3 | 1.00 | 3.00 | 33.3% | No metrics/tracing | P4 |
| CAT-18 | Resilience and Fault Tolerance | 3 | 0.67 | 4.00 | 16.7% | No graceful shutdown | P4 |
| CAT-19 | Go Concurrency | 3 | 1.67 | 4.00 | 41.7% | Shared path races | P2 |
| CAT-20 | Caching | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-21 | Async Processing | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-22 | External Service Integrations | 2 | 1.50 | 4.00 | 37.5% | No timeout on GIS | P4 |
| CAT-23 | Performance Engineering | 2 | 1.00 | 3.00 | 33.3% | No load testing | P5 |
| CAT-24 | Scalability | 2 | 0.50 | 3.00 | 16.7% | Shared SQLite barrier | P6 |
| CAT-25 | Testing | 3 | 0.67 | 4.00 | 16.7% | 1 test file | P3 |
| CAT-26 | CI/CD | 1 | 0.00 | 4.00 | 0.0% | Completely absent | P3 |
| CAT-27 | Containerization | 4 | 1.75 | 4.00 | 43.8% | Secrets in Docker | P1 |
| CAT-28 | Nginx and Reverse Proxy | 3 | 0.67 | 4.00 | 16.7% | No TLS, no security headers | P1 |
| CAT-29 | Health Checks and Service Lifecycle | 3 | 1.33 | 4.00 | 33.3% | No readiness checks | P4 |
| CAT-30 | Dependency Management | 3 | 2.00 | 4.00 | 50.0% | No vulnerability scanning | P5 |
| CAT-31 | Code Quality | 3 | 0.67 | 4.00 | 16.7% | No linting in CI | P3 |
| CAT-32 | Data Privacy | 4 | 1.75 | 4.00 | 43.8% | PII in logs | P1 |
| CAT-33 | Feature Flags | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-34 | Multi-Tenancy | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-35 | Event-Driven Architecture | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-36 | Documentation | 3 | 0.00 | 4.00 | 0.0% | No ADRs, no OpenAPI | P6 |
| CAT-37 | Production Readiness | 3 | 1.33 | 4.00 | 33.3% | No graceful shutdown | P4 |
| CAT-38 | Incident Readiness | 1 | 0.00 | 3.00 | 0.0% | No runbooks | P6 |
| CAT-39 | Cost and Resource Efficiency | 1 | N/A | N/A | N/A | N/A | P6 |
| CAT-40 | Backend Engineering Principles | 8 | 2.00 | 4.00 | 50.0% | No DI, no interfaces | P6 |

---

## SECTION D — VERIFIED CRITICAL FINDINGS

### FINDING-ID: FINDING-SEC-001
**TITLE:** Missing Authentication and Authorization Enables System-Wide BOLA/IDOR
**CLASSIFICATION:** CONFIRMED VULNERABILITY
**SEVERITY:** CRITICAL
**CONFIDENCE:** HIGH
**AFFECTED_SERVICES:** analytics-service (SERVICE-001), customer-service (SERVICE-003), gis-report-service (SERVICE-004)
**AFFECTED_ROUTES:** ROUTE-001 through ROUTE-006, ROUTE-013 through ROUTE-049 (40 unauthenticated routes)
**AFFECTED_MUTATIONS:** MUT-003, MUT-004, MUT-005, MUT-006 (all unsauthenticated mutations)
**REPOSITORY_EVIDENCE:** backend/customer-service/cmd/main.go (no jwtMiddleware), backend/analytics-service/cmd/main.go (no jwtMiddleware), backend/gis-report-service/cmd/main.go (no jwtMiddleware), ANALYSIS-06 (route-by-route auth table), ANALYSIS-07 (BOLA/IDOR analysis)
**ATTACK_OR_FAILURE_PATH:** An attacker sends unauthenticated HTTP requests to any business API endpoint. The request reaches the service handler, which extracts resource IDs from the URL and queries the database without any identity or authorization check.
**BUSINESS_IMPACT:** Total compromise of data confidentiality and integrity. All farmer PII, policy data, claim data, and insurance documents are accessible to any network-level attacker. Claims can be modified or withdrawn, policies can be changed, and sensitive agricultural insurance data can be exfiltrated.
**EXISTING_MITIGATION:** None at the backend layer. Frontend routing may hide UI elements but provides no security boundary.
**MISSING_MITIGATION:** JWT authentication middleware on all business routes; resource ownership verification; role-based authorization.
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-001, BACKEND-CODEX-P0-002, BACKEND-CODEX-P1-003

### FINDING-ID: FINDING-SEC-001 (OTP Storage)
**TITLE:** Plaintext OTP Storage in Database
**CLASSIFICATION:** HIGH-CONFIDENCE SECURITY WEAKNESS
**SEVERITY:** HIGH
**CONFIDENCE:** HIGH
**AFFECTED_SERVICES:** auth-service (SERVICE-002)
**AFFECTED_ROUTES:** ROUTE-007 (login), ROUTE-008 (verify-otp)
**AFFECTED_MUTATIONS:** MUT-001 (OTP generation/verification flow)
**REPOSITORY_EVIDENCE:** backend/auth-service/internal/services/auth_service.go (GenerateOTP inserts code directly), evidence/08-data-privacy-evidence.md PII-020, ANALYSIS-05 (storage design analysis)
**ATTACK_OR_FAILURE_PATH:** Database compromise (SQL injection, file read, backup exposure) reveals all active OTP codes. An attacker with database read access can authenticate as any user by using the current OTP.
**BUSINESS_IMPACT:** Complete bypass of two-factor authentication. Attacker can authenticate as any user, including underwriters with access to approve claims and modify policies.
**EXISTING_MITIGATION:** 5-minute OTP expiry limits exposure window. No SQL injection vulnerability found.
**MISSING_MITIGATION:** OTP hashing with HMAC-SHA-256 before storage; zeroization after verification.
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-003

### FINDING-ID: FINDING-SEC-001 (BOLA/IDOR)
**TITLE:** Broken Object Level Authorization (BOLA/IDOR) on 27 Routes
**CLASSIFICATION:** CONFIRMED VULNERABILITY
**SEVERITY:** CRITICAL
**CONFIDENCE:** HIGH
**AFFECTED_SERVICES:** customer-service (SERVICE-003)
**AFFECTED_ROUTES:** 27 client-controlled domain-ID routes
**AFFECTED_MUTATIONS:** MUT-003, MUT-004, MUT-005, MUT-006
**REPOSITORY_EVIDENCE:** Multiple handler files extract IDs from c.Param or c.Query and pass directly to service layer without ownership checks. evidence/08-data-privacy-evidence.md (32 PII fields at risk).
**ATTACK_OR_FAILURE_PATH:** Authenticated farmer can change URL parameter (e.g., /api/customer/claims/123 → /api/customer/claims/456) to access another farmer's data.
**BUSINESS_IMPACT:** Any authenticated user can read or modify any other user's claims, policies, personal data, and notifications.
**EXISTING_MITIGATION:** None.
**MISSING_MITIGATION:** Ownership middleware comparing resource owner against JWT farmer_id.
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-002

---

## SECTION E — ROUTE AND TRUST SUMMARY

| Metric | Count |
|---|---|
| Total routes | 49 |
| Authenticated routes | 1 (ROUTE-011: POST /api/auth/logout) |
| Routes with auth header read (not validated) | 2 (ROUTE-046, ROUTE-047 — GIS report routes) |
| Completely unauthenticated routes | 46 |
| Client-controlled identifier routes (BOLA risk) | 27 |
| Routes with ownership enforcement | 0 |
| Routes with role authorization enforcement | 0 |

**Trust Boundaries:**
- Browser → Nginx: External traffic enters via reverse proxy (HTTP only, no TLS)
- Nginx → Backend Services: Routes traffic by path prefix to internal ports
- Backend → SQLite: All services share direct filesystem access to agri-insurance.db
- Backend → Filesystem: customer-service writes uploads/, both customer and gis-report write reports/
- Backend → External Process: gis-report-service executes Node.js capture scripts

**Nginx Configuration:** Single `listen 80;` with no TLS, no security headers, no rate limiting, no CORS headers at proxy level. Routes `/api/auth/*` to auth-service:8001, `/api/customer/*` and `/api/underwriter/*` to customer-service:8004, `/api/*` to analytics-service:8082 (with exceptions), `/api/fields/*` and `/api/reports/*` to gis-report-service:8083.

**Service-to-Service Behavior:** No inter-service network calls. All communication is implicit through the shared SQLite database.

---

## SECTION F — INSURANCE DOMAIN INTEGRITY

**VERIFIED_DOMAIN_ENTITIES:**
- User (auth identity, roles)
- Farmer (policy holder, PII)
- LandPlot (geospatial field data)
- Policy (insurance contract with plan type, premium, coverage)
- Claim (loss event with lifecycle)
- Notification (system communication)

**STATEFUL_ENTITIES:**
- Policy (status: draft, active, expired, cancelled)
- Claim (status: submitted, under_review, survey_assigned, field_verification, approved, rejected, paid, withdrawn, closed, reopened, disputed)
- OTP (state: pending, verified, expired)

**DOMAIN_INVARIANT_TABLE:**

| Invariant | Entity | Enforcement | Evidence | Risk if Missing | Related Task |
|---|---|---|---|---|---|
| One active claim per policy-loss_type | Claim | NONE — schema, none — app | INV-SCH-001 | Duplicate claims for same loss | P2-003 |
| Policy premium > 0 | Policy | Schema CHECK | ANALYSIS-08 S5 | Negative premium stored | P2-002 |
| Policy coverage > 0 | Policy | Schema CHECK | ANALYSIS-08 S5 | Negative coverage stored | P2-002 |
| Claim status in allowed set | Claim | Schema CHECK constraint | ANALYSIS-08 S5 | Invalid status enforced at DB level | P2-003 |
| Policy plan_type in allowed set | Policy | Schema CHECK constraint | ANALYSIS-08 S5 | Invalid plan type rejected | P2-002 |
| Non-negative estimated_loss | Claim | NONE — schema, none — app | INV-SCH-003 | Negative loss stored | P2-003 |
| FK farmer_id → farmers(id) | Policy, LandPlot | Schema FK (enforced only by auth-service) | ANALYSIS-08 S5 | Orphaned references possible | P2-004 |

**STATE_TRANSITION_GAPS:**

| Entity | Current State Model | Missing Enforcement | Risk | Related Task |
|---|---|---|---|---|
| Claim | 8 statuses, 64 transitions, zero enforced | All 64 transitions accepted | Claim paid before approval; rejected reopened after closure | BACKEND-CODEX-P2-003 |
| Policy | 4 statuses, ~12 transitions, zero enforced | Active coverage on expired policy; payout on cancelled policy | Financial loss and regulatory violation | BACKEND-CODEX-P2-002 |
| OTP | 3 states (pending/verified/expired) | No explicit invalidation of prior OTPs on new generation | Stale OTPs accumulate | BACKEND-CODEX-P0-003 |

---

## SECTION G — DATA CONSISTENCY SUMMARY

**TOTAL_MUTATIONS:** 8
**MULTI_WRITE_MUTATIONS:** 3 (MUT-003: GenerateTokenPair INSERT+JWT, MUT-008: VerifyOTP+GenerateTokenPair, MUT-001: VerifyOTP select+update)
**TRANSACTION_PROTECTED_MUTATIONS:** 0
**MUTATIONS_REQUIRING_TRANSACTIONS:** 2 (MUT-003, MUT-008)
**MUTATIONS_WITH_IDEMPOTENCY_RISK:** 2 (IDEM-004: claim creation, IDEM-005: policy creation)
**MUTATIONS_WITH_CONCURRENCY_RISK:** 2 (CONC-001: OTP verification TOCTOU, CONC-002/003: report file shared-path race)

**HIGH_RISK_MUTATIONS:**

| Mutation ID | Route | Writes | Transaction | Partial Failure Risk | Concurrency Risk | Related Task |
|---|---|---|---|---|---|---|
| MUT-003 | POST /api/auth/login (internal) | INSERT refresh_tokens + JWT sign | NO | Orphaned refresh token if JWT signing fails | Low (UUID inserts) | P2-001 |
| MUT-008 | POST /api/auth/verify-otp | UPDATE otps + INSERT refresh_tokens + JWT sign | NO | OTP used but no tokens issued | Medium (TOCTOU on OTP) | P2-001 |
| MUT-001 | POST /api/auth/verify-otp | SELECT otps + UPDATE otps | NO | OTP not marked used on crash (acceptable) | Medium (TOCTOU) | P2-001 |
| MUT-004 | POST /api/underwriter/policies | INSERT policies | N/A (single write) | N/A | Low (UUID insert) | P2-005 |

---

## SECTION H — COMPLETE MASTER TASK TABLE

| Position | Task ID | Task | Priority | Category | Current | Target | Priority Value | Security | Data Integrity | Domain | Reliability | Difficulty | Effort | Regression Risk | Hard Prerequisites |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | BACKEND-CODEX-P0-001 | Enforce JWT authentication middleware on protected services | P0 | Authentication | 2 | 4 | 74.3 | CRITICAL | HIGH | HIGH | LOW | MEDIUM | MEDIUM | HIGH | NONE |
| 2 | BACKEND-CODEX-P0-002 | Enforce farmer resource ownership on client-controlled ID routes | P0 | Authorization | 1 | 4 | 79.2 | CRITICAL | CRITICAL | CRITICAL | LOW | MEDIUM | MEDIUM | MEDIUM | P0-001 |
| 3 | BACKEND-CODEX-P0-003 | Protect OTP storage with cryptographic hashing | P0 | OTP/MFA | 1 | 4 | 54.0 | CRITICAL | NONE | HIGH | LOW | LOW | SMALL | LOW | NONE |
| 4 | BACKEND-CODEX-P1-002 | Restrict accepted JWT signing algorithms and validate claims | P1 | Authentication | 3 | 4 | 55.0 | HIGH | LOW | MEDIUM | LOW | MEDIUM | MEDIUM | HIGH | NONE |
| 5 | BACKEND-CODEX-P1-001 | Implement refresh-token lifecycle with rotation | P1 | Authentication | 2 | 4 | 54.0 | HIGH | LOW | MEDIUM | LOW | MEDIUM | MEDIUM | MEDIUM | NONE |
| 6 | BACKEND-CODEX-P1-003 | Implement role-based authorization granularity | P1 | Authorization | 2 | 4 | 67.2 | HIGH | HIGH | HIGH | LOW | MEDIUM | MEDIUM | MEDIUM | P0-001 |
| 7 | BACKEND-CODEX-P1-004 | Add login attempt throttling and account lockout | P1 | Authentication | 0 | 4 | 54.0 | HIGH | LOW | MEDIUM | LOW | MEDIUM | SMALL | MEDIUM | NONE |
| 8 | BACKEND-CODEX-P1-005 | Enforce OTP verification attempt limits and resend controls | P1 | OTP/MFA | 0 | 4 | 54.0 | HIGH | LOW | MEDIUM | LOW | LOW | SMALL | LOW | NONE |
| 9 | BACKEND-CODEX-P2-001 | Protect multi-write mutations with transaction boundaries | P2 | Transactions | 1 | 4 | 61.0 | LOW | HIGH | HIGH | HIGH | MEDIUM | MEDIUM | MEDIUM | NONE |
| 10 | BACKEND-CODEX-P2-004 | Add SQLite write concurrency safety | P2 | Transactions | 1 | 3 | 52.0 | LOW | MEDIUM | MEDIUM | HIGH | LOW | SMALL | LOW | NONE |
| 11 | BACKEND-CODEX-P2-002 | Enforce policy lifecycle state transitions | P2 | Domain Integrity | 1 | 4 | 63.0 | LOW | HIGH | CRITICAL | MEDIUM | MEDIUM | MEDIUM | MEDIUM | NONE |
| 12 | BACKEND-CODEX-P2-003 | Enforce claim lifecycle state transitions | P2 | Domain Integrity | 1 | 4 | 63.0 | LOW | HIGH | CRITICAL | MEDIUM | MEDIUM | MEDIUM | MEDIUM | NONE |
| 13 | BACKEND-CODEX-P2-005 | Implement idempotency for critical mutation endpoints | P2 | Transactions | 1 | 4 | 56.0 | LOW | HIGH | HIGH | MEDIUM | MEDIUM | MEDIUM | LOW | NONE |
| 14 | BACKEND-CODEX-P3-001 | Add integration test infrastructure | P3 | Testing | 0 | 3 | 57.0 | LOW | MEDIUM | MEDIUM | HIGH | MEDIUM | LARGE | LOW | NONE |
| 15 | BACKEND-CODEX-P3-002 | Add unit test coverage for core domain logic | P3 | Testing | 1 | 4 | 55.0 | LOW | MEDIUM | MEDIUM | HIGH | MEDIUM | LARGE | LOW | NONE |
| 16 | BACKEND-CODEX-P3-005 | Add CI quality gates | P3 | CI/CD | 0 | 4 | 55.0 | LOW | MEDIUM | LOW | HIGH | MEDIUM | MEDIUM | LOW | NONE |
| 17 | BACKEND-CODEX-P3-006 | Add migration tooling (golang-migrate or goose) | P3 | Migrations | 2 | 4 | 54.3 | LOW | MEDIUM | LOW | HIGH | LOW | SMALL | MEDIUM | NONE |
| 18 | BACKEND-CODEX-P3-004 | Add migration validation tests | P3 | Migrations | 2 | 3 | 54.0 | LOW | MEDIUM | MEDIUM | HIGH | LOW | SMALL | LOW | P3-006 |
| 19 | BACKEND-CODEX-P3-003 | Add authorization regression tests | P3 | Testing | 0 | 3 | 67.0 | HIGH | MEDIUM | HIGH | MEDIUM | MEDIUM | MEDIUM | LOW | P0-002, P1-003 |
| 20 | BACKEND-CODEX-P3-007 | Add seed data management | P3 | Migrations | 1 | 3 | 46.0 | LOW | LOW | LOW | MEDIUM | LOW | SMALL | LOW | P3-006 |
| 21 | BACKEND-CODEX-P4-001 | Implement immutable security and domain audit logging | P4 | Audit Logging | 0 | 4 | 65.0 | MEDIUM | HIGH | CRITICAL | LOW | MEDIUM | MEDIUM | LOW | NONE |
| 22 | BACKEND-CODEX-P4-002 | Centralize HTTP error mapping | P4 | Error Handling | 2 | 4 | 54.0 | MEDIUM | LOW | LOW | MEDIUM | MEDIUM | MEDIUM | HIGH | NONE |
| 23 | BACKEND-CODEX-P4-003 | Generate and propagate request IDs | P4 | Logging | 0 | 3 | 53.0 | LOW | LOW | LOW | HIGH | LOW | SMALL | LOW | NONE |
| 24 | BACKEND-CODEX-P4-004 | Adopt structured application logging | P4 | Logging | 2 | 4 | 48.0 | LOW | LOW | LOW | HIGH | LOW | MEDIUM | LOW | NONE |
| 25 | BACKEND-CODEX-P4-005 | Add graceful HTTP server shutdown | P4 | Resilience | 1 | 4 | 52.0 | LOW | MEDIUM | LOW | HIGH | LOW | SMALL | LOW | NONE |
| 26 | BACKEND-CODEX-P4-006 | Configure HTTP server timeouts | P4 | Resilience | 1 | 4 | 47.0 | LOW | LOW | LOW | CRITICAL | LOW | SMALL | LOW | NONE |
| 27 | BACKEND-CODEX-P4-007 | Add dependency-aware readiness checks | P4 | Health Checks | 2 | 4 | 51.0 | LOW | LOW | LOW | HIGH | LOW | SMALL | LOW | NONE |
| 28 | BACKEND-CODEX-P5-001 | Add performance testing infrastructure | P5 | Performance | 1 | 3 | 42.0 | LOW | LOW | LOW | MEDIUM | MEDIUM | MEDIUM | LOW | NONE |
| 29 | BACKEND-CODEX-P5-002 | Configure SQLite indexing strategy | P5 | DB Architecture | 2 | 4 | 41.0 | LOW | LOW | LOW | MEDIUM | MEDIUM | MEDIUM | MEDIUM | NONE |
| 30 | BACKEND-CODEX-P6-001 | Service database ownership and API boundaries | P6 | Architecture | 1 | 3 | 53.0 | LOW | MEDIUM | LOW | MEDIUM | HIGH | LARGE | HIGH | NONE |

---

## SECTION I — TOP 20 DECISION CANDIDATES

| Rank | Task ID | Task | Priority Value | Hard Prerequisites Satisfied | Why High Value | Main Risk |
|---|---|---|---:|---|---|---|
| 1 | BACKEND-CODEX-P0-001 | Enforce JWT middleware | 74.3 | Yes (none) | Closes 40 unauthenticated routes; unlocks all auth-dependent tasks | High regression risk (breaking existing flows) |
| 2 | BACKEND-CODEX-P0-002 | Enforce resource ownership | 79.2 | Yes (P0-001 at pos 1) | Closes CONFIRMED BOLA vulnerability on 27 routes | Medium regression risk (ownership queries) |
| 3 | BACKEND-CODEX-P0-003 | Protect OTP storage | 54.0 | Yes (none) | Closes plaintext OTP vulnerability; low effort | Low regression risk |
| 4 | BACKEND-CODEX-P1-002 | Restrict JWT signing algorithms | 55.0 | Yes (none) | Removes HS256 with hardcoded fallback secret | High regression risk (token format change) |
| 5 | BACKEND-CODEX-P1-003 | Implement role-based authorization | 67.2 | Yes (P0-001 at pos 1) | Enables granular permission model; unlocks domain enforcement | Medium regression risk |
| 6 | BACKEND-CODEX-P1-001 | Implement refresh-token rotation | 54.0 | Yes (none) | Closes token-reuse weakness | Medium regression risk |
| 7 | BACKEND-CODEX-P1-005 | Enforce OTP attempt limits | 54.0 | Yes (none) | Prevents OTP brute-force | Low regression risk |
| 8 | BACKEND-CODEX-P1-004 | Add login throttling | 54.0 | Yes (none) | Prevents credential brute-force | Medium regression risk |
| 9 | BACKEND-CODEX-P2-001 | Add transaction boundaries | 61.0 | Yes (none) | Prevents partial-write corruption | Medium regression risk |
| 10 | BACKEND-CODEX-P4-002 | Centralize error mapping | 54.0 | Yes (none) | Removes internal error leakage; high architectural leverage | High regression risk |
| 11 | BACKEND-CODEX-P4-001 | Implement audit logging | 65.0 | Yes (none) | Insurance regulatory requirement | Low regression risk |
| 12 | BACKEND-CODEX-P2-005 | Implement idempotency | 56.0 | Yes (none) | Prevents duplicate claims/policies | Low regression risk |
| 13 | BACKEND-CODEX-P3-005 | Add CI quality gates | 55.0 | Yes (none) | Foundation for all future development quality | Low regression risk |
| 14 | BACKEND-CODEX-P2-002 | Enforce policy state machine | 63.0 | Yes (none) | Insurance domain integrity | Medium regression risk |
| 15 | BACKEND-CODEX-P2-003 | Enforce claim state machine | 63.0 | Yes (none) | Insurance domain integrity | Medium regression risk |
| 16 | BACKEND-CODEX-P3-001 | Add integration tests | 57.0 | Yes (none) | Foundation for safe implementation of all fixes | Low regression risk |
| 17 | BACKEND-CODEX-P4-003 | Generate request IDs | 53.0 | Yes (none) | Enables cross-service debugging | Low regression risk |
| 18 | BACKEND-CODEX-P3-002 | Add unit tests | 55.0 | Yes (none) | Foundation for safe refactoring | Low regression risk |
| 19 | BACKEND-CODEX-P4-005 | Add graceful shutdown | 52.0 | Yes (none) | Prevents in-flight request loss on restart | Low regression risk |
| 20 | BACKEND-CODEX-P2-004 | Add SQLite concurrency safety | 52.0 | Yes (none) | Prevents SQLITE_BUSY errors | Low regression risk |

**TOP_5_FIRST_TASK_CANDIDATES:**

**CANDIDATE_1:**
**TASK_ID:** BACKEND-CODEX-P0-001
**TASK_NAME:** Enforce JWT authentication middleware on all protected services
**WHY_IT_COULD_BE_FIRST:** JWT middleware already exists in auth-service and can be extracted to shared/. No hard prerequisites. Closes 40 unauthenticated routes. Unlocks every downstream authorization task.
**WHY_IT_MIGHT_NOT_BE_FIRST:** High regression risk — existing frontend code may not reliably send Bearer tokens to all routes. All 40 business routes will break until frontend is updated.
**HARD_PREREQUISITES:** NONE
**REGRESSION_RISK:** HIGH
**EXPECTED_IMMEDIATE_VALUE:** All routes require authentication; 40 unprotected endpoints secured.

**CANDIDATE_2:**
**TASK_ID:** BACKEND-CODEX-P0-003
**TASK_NAME:** Protect OTP storage with cryptographic hashing
**WHY_IT_COULD_BE_FIRST:** No hard prerequisites. Low effort (small code change). Low regression risk. Closes a CONFIRMED VULNERABILITY (plaintext OTP). Completely independent of other tasks.
**WHY_IT_MIGHT_NOT_BE_FIRST:** Only addresses auth-service; does not protect the 40 unauthenticated business routes. Other P0 vulnerabilities remain open.
**HARD_PREREQUISITES:** NONE
**REGRESSION_RISK:** LOW
**EXPECTED_IMMEDIATE_VALUE:** OTP plaintext removed from database; offline DB compromise no longer reveals OTPs.

**CANDIDATE_3:**
**TASK_ID:** BACKEND-CODEX-P3-005
**TASK_NAME:** Add CI quality gates
**WHY_IT_COULD_BE_FIRST:** No hard prerequisites. Establishes quality foundation for all subsequent changes. Prevents regression during security fixes.
**WHY_IT_MIGHT_NOT_BE_FIRST:** Does not directly fix any vulnerability. Zero immediate security or data-integrity value. Tests will be minimal at this stage.
**HARD_PREREQUISITES:** NONE
**REGRESSION_RISK:** LOW
**EXPECTED_IMMEDIATE_VALUE:** Automated lint, build, and test on every push.

**CANDIDATE_4:**
**TASK_ID:** BACKEND-CODEX-P3-001
**TASK_NAME:** Add integration test infrastructure
**WHY_IT_COULD_BE_FIRST:** No hard prerequisites. Foundation for safely implementing all security and domain fixes. Enables test-driven approach.
**WHY_IT_MIGHT_NOT_BE_FIRST:** Zero direct security value. Requires significant effort before any fix reaches production.
**HARD_PREREQUISITES:** NONE
**REGRESSION_RISK:** LOW
**EXPECTED_IMMEDIATE_VALUE:** Test database setup; HTTP handler test helpers; foundation for verification.

**CANDIDATE_5:**
**TASK_ID:** BACKEND-CODEX-P4-002
**TASK_NAME:** Centralize HTTP error mapping
**WHY_IT_COULD_BE_FIRST:** No hard prerequisites. High architectural leverage. Removes internal error leakage. Consistent error format benefits all future changes.
**WHY_IT_MIGHT_NOT_BE_FIRST:** High regression risk. Auth middleware changes (P0-001) may conflict with error handling changes. Does not directly fix any CONFIRMED VULNERABILITY.
**HARD_PREREQUISITES:** NONE
**REGRESSION_RISK:** HIGH
**EXPECTED_IMMEDIATE_VALUE:** Consistent JSON error responses; no internal details leaked.

---

## SECTION J — HARD DEPENDENCY CHAINS

**CHAIN_1:**
BACKEND-CODEX-P0-001 (JWT middleware)
→ BACKEND-CODEX-P0-002 (Resource ownership)

**WHY_CHAIN_IS_HARD:** Ownership verification requires JWT farmer_id. Without P0-001, there is no authenticated principal to compare against resource ownership.

**CHAIN_2:**
BACKEND-CODEX-P0-001 (JWT middleware)
→ BACKEND-CODEX-P1-003 (Role-based authorization)

**WHY_CHAIN_IS_HARD:** Role authorization extracts role from JWT claims. Without P0-001, there is no role available in context.

**CHAIN_3:**
BACKEND-CODEX-P0-002 (Resource ownership)
BACKEND-CODEX-P1-003 (Role authorization)
→ BACKEND-CODEX-P3-003 (Authorization regression tests)

**WHY_CHAIN_IS_HARD:** Tests verify implemented authorization. Without P0-002 and P1-003, there is no authorization code to test.

**CHAIN_4:**
BACKEND-CODEX-P3-006 (Migration tooling)
→ BACKEND-CODEX-P3-004 (Migration validation tests)

**WHY_CHAIN_IS_HARD:** Migration validation tests need migration tooling (version tracking, up/down) to test against.

**CHAIN_5:**
BACKEND-CODEX-P3-006 (Migration tooling)
→ BACKEND-CODEX-P3-007 (Seed data management)

**WHY_CHAIN_IS_HARD:** Seed data integration with migration pipeline requires migration tooling.

**SOFT_SEQUENCING_PREFERENCES:**

| Earlier Task | Later Task | Why Preferred But Not Required |
|---|---|---|
| BACKEND-CODEX-P0-003 | BACKEND-CODEX-P1-005 | OTP attempt limits share the same code path as OTP hashing; coordination avoids rework but either can be implemented and verified independently |
| BACKEND-CODEX-P0-001 | BACKEND-CODEX-P2-001 | Transaction boundaries on authenticated routes preferred but not required |
| BACKEND-CODEX-P1-003 | BACKEND-CODEX-P2-002 | Policy enforcement benefits from role authorization |
| BACKEND-CODEX-P1-003 | BACKEND-CODEX-P2-003 | Claim enforcement benefits from role authorization |
| BACKEND-CODEX-P4-002 | BACKEND-CODEX-P4-003 | Request IDs in error responses are cleaner with centralized error handling |
| BACKEND-CODEX-P4-003 | BACKEND-CODEX-P4-004 | Structured logging benefits from request IDs |
| BACKEND-CODEX-P3-001 | BACKEND-CODEX-P3-002 | Unit tests easier with integration test infrastructure |
| BACKEND-CODEX-P3-001 | BACKEND-CODEX-P4-001 | Audit logging changes should be validated with integration tests |
| BACKEND-CODEX-P3-005 | BACKEND-CODEX-P5-001 | Performance testing in CI requires CI pipeline |

---

## SECTION K — PREVIOUS GEMINI AUDIT COMPARISON

**PREVIOUS_AUDIT_OVERALL_ASSESSMENT:** The previous Gemini audit correctly identified the three most critical backend vulnerabilities — missing JWT middleware, BOLA/IDOR on customer routes, and plaintext OTP storage. Its 10-task backlog was directionally correct but insufficient in breadth and depth for an insurance platform. The audit incorrectly classified the architecture as "microservices" (it is MULTIPLE BACKEND SERVICES with shared SQLite), incorrectly recommended bcrypt for OTP hashing (HMAC-SHA-256 is correct), and created false hard dependencies (transactions requiring repository layer). The maturity score of 1.60/5 was inflated due to assuming TLS (score 4 for credential transmission when TLS is absent). The Gemini evaluated only 10 parameters; the Codex audit evaluated 121 parameters, producing a more comprehensive 30-task backlog.

| Previous Major Claim | Codex Conclusion | Agreement | Reason |
|---|---|---|---|
| Architecture is "Microservices" | MULTIPLE BACKEND SERVICES | DISAGREE | Shared SQLite prevents independent deployment |
| JWT middleware missing on business services | Confirmed | AGREE | Both audits verified the same source |
| IDOR/BOLA on 27 routes | Confirmed | AGREE | Both audits identified the same scope |
| OTP stored in plaintext | Confirmed | AGREE | Both audits verified plaintext storage |
| bcrypt recommended for OTP hashing | HMAC-SHA-256 recommended | DISAGREE | bcrypt creates DoS risk for 6-digit OTP |
| Repository layer as transaction prerequisite | Not a prerequisite | DISAGREE | Transactions can be added to service layer directly |
| Audit logging depends on transactions | Not a hard dependency | DISAGREE | Audit entries can be written independently |
| Maturity score 1.60/5 (10 parameters) | 1.44/5 (121 parameters) | DISAGREE | Codex score lower due to broader scope and TLS verification |
| Maturity level: Level 1 | Level 1 — Initial | AGREE | Both classify system at Level 1 |
| First task: JWT middleware | First candidate: JWT middleware | AGREE | Both identify JWT middleware as correct first task |

**PREVIOUS_AUDIT_MISSED_CRITICAL_AREAS:**
- SQLite concurrent write safety (WAL mode, busy timeout only in auth-service)
- Idempotency gaps for duplicate claim/policy creation
- State machine enforcement for claims and policies
- Health check/readiness/liveness separation
- Graceful shutdown in 3 of 4 services
- Migration tooling inadequacy
- Nginx TLS/security headers/rate limiting configuration
- Secrets management (hardcoded JWT fallback, docker-compose exposure)
- Error handling patterns (internal error exposure, missing rows.Err())
- Container security patterns

**PREVIOUS_AUDIT_UNSUPPORTED_OR_OVERSTATED_CLAIMS:**
- "Microservices" classification without verifying independent deployment capability
- bcrypt recommendation for OTP hashing without analyzing DoS risk for 6-digit OTP
- Repository layer listed as hard prerequisite for transactions
- TLS assumed present (credential transmission scored 4)
- 10-parameter evaluation insufficient for 40-category maturity assessment

**PREVIOUS_AUDIT_CORRECT_HIGH_VALUE_FINDINGS:**
- JWT middleware missing on business services (CONFIRMED VULNERABILITY)
- IDOR/BOLA on customer routes (CONFIRMED VULNERABILITY)
- OTP plaintext storage (CONFIRMED VULNERABILITY)
- No transaction boundaries
- No audit logging
- Refresh token rotation absent
- No structured logging

**PRIORITY_CHANGES_FROM_PREVIOUS_AUDIT:**
- OTP hashing: bcrypt → HMAC-SHA-256 with server-side secret
- Transaction dependencies: removed false hard dependency on repository layer
- Audit logging dependencies: removed false hard dependency on transactions
- Repository layer: downgraded from position 6 priority to position 30 (P6)
- Added 20 additional tasks from broadened parameter evaluation (121 vs 10)

---

## SECTION L — DO NOT IMPLEMENT YET

| Technology / Pattern / Practice | Why Not Justified Now | Complexity Cost | Exact Future Trigger |
|---|---|---|---|
| Kubernetes | Docker Compose handles 4 services; no multi-node requirement | Severe — requires orchestration expertise, cluster management, networking overhaul | When single-host Docker cannot handle resource requirements or high-availability is required |
| Kafka | No async processing requirement; all operations synchronous | Severe — requires event infrastructure, schema registry, consumer group management | When claim processing latency requires async decoupling or multiple downstream consumers |
| Redis | No caching requirement demonstrated; SQLite read volume within capacity | Moderate — requires cache invalidation strategy, data consistency model | When dashboard/report query latency exceeds acceptable threshold or SQLite read contention causes performance issues |
| Service Mesh | No inter-service HTTP/RPC calls exist; shared database is the communication mechanism | Severe — requires sidecar injection, mTLS, traffic management | When services are decomposed into independent databases with API-based communication |
| Event Sourcing | No event-driven requirement; current CRUD model sufficient | Severe — requires fundamental data model redesign, event store, projection infrastructure | When audit trail requirements demand complete event history or CQRS is adopted |
| CQRS | No read/write workload imbalance demonstrated | Severe — requires separate read models, synchronization, eventual consistency handling | When query performance degrades due to write workload on shared database |
| Database Sharding | Single SQLite file with no partitioning requirement | Severe — requires application-level sharding logic, routing layer, cross-shard query handling | When single-instance SQLite write capacity is exceeded |
| Multi-Region Deployment | Single-organization deployment with no geographic distribution requirement | Extreme — requires global load balancing, data replication, conflict resolution | When disaster recovery requirements mandate geographic redundancy or users span regions |
| Microservice Expansion | Current 4-service decomposition is already ahead of operational maturity | High — each new service requires independent deployment, monitoring, logging | When a clear bounded context emerges that requires independent data and deployment |
| Distributed Transactions | No cross-service write operations exist (single-writer-per-table pattern) | High — requires saga orchestration, compensation handlers, eventual consistency management | When cross-service write operations are introduced |
| Saga Orchestration | No cross-service write operations exist | High — requires choreography/orchestration infrastructure, compensation logic | When a business transaction spans multiple services with independent databases |
| API Gateway Products | Nginx with path-based routing is sufficient for 4 services | Moderate — requires gateway configuration, rate limiting, auth enforcement migration | When routing rules exceed Nginx's capacity or auth enforcement at gateway is required |

---

## SECTION M — REPOSITORY EVIDENCE INDEX

**EVIDENCE_ID:** EVIDENCE-MANIFEST-001
**FILE:** backend/auth-service/cmd/main.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** main()
**OBSERVATION:** JWT middleware attached only to logout route; no middleware on other routes
**WHY_IT_MATTERS:** Confirms authentication middleware is not applied to business routes
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-022
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-001

**EVIDENCE_ID:** EVIDENCE-MANIFEST-002
**FILE:** backend/customer-service/cmd/main.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** main()
**OBSERVATION:** No jwtMiddleware applied to any route group
**WHY_IT_MATTERS:** All customer and underwriter routes are unauthenticated
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-022
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-001

**EVIDENCE_ID:** EVIDENCE-03
**FILE:** evidence/03-route-security-matrix.md
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** 49-route security matrix
**OBSERVATION:** Auth column shows NONE on 46/49 routes; PARTIAL on 2; YES on 1
**WHY_IT_MATTERS:** Canonical route inventory confirming authentication gap
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-022
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-001

**EVIDENCE_ID:** EVIDENCE-AUTHZ-001
**FILE:** backend/customer-service/internal/handlers/claim_handler.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** GetClaim (ROUTE-021)
**OBSERVATION:** Extracts claim ID from c.Param("id") without ownership check
**WHY_IT_MATTERS:** BOLA vulnerability — any authenticated user can access any claim
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-031, PARAM-032
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-002

**EVIDENCE_ID:** EVIDENCE-AUTHZ-002
**FILE:** backend/customer-service/internal/handlers/policy_handler.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** GetPolicies (ROUTE-025)
**OBSERVATION:** Uses farmerId from query param without JWT verification
**WHY_IT_MATTERS:** Any user can access any farmer's policies by changing query param
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-031, PARAM-032
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-002

**EVIDENCE_ID:** EVIDENCE-OTP-001
**FILE:** backend/auth-service/internal/services/auth_service.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** GenerateOTP
**OBSERVATION:** OTP code stored directly in SQLite without hashing; logged in plaintext
**WHY_IT_MATTERS:** Plaintext OTP storage is a CONFIRMED VULNERABILITY
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_PARAMETER_IDS:** PARAM-024
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-003

**EVIDENCE_ID:** EVIDENCE-OTP-002
**FILE:** backend/auth-service/internal/models/otp.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** GenerateOTP()
**OBSERVATION:** Uses crypto/rand.Read (confirmed in later analysis)
**WHY_IT_MATTERS:** Randomness source is cryptographically sound despite initial math/rand concern
**RELATED_FINDING_IDS:** NONE
**RELATED_PARAMETER_IDS:** PARAM-023
**RELATED_TASK_IDS:** NONE

**EVIDENCE_ID:** EVIDENCE-JWT-001
**FILE:** backend/auth-service/internal/config/config.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** JWT_SECRET default
**OBSERVATION:** Hardcoded fallback JWT secret: "agrisompo-platform-secret-key-minimum-256-bits-length-required"
**WHY_IT_MATTERS:** If environment variable is missing, a known string is used as signing key
**RELATED_FINDING_IDS:** FINDING-SEC-002
**RELATED_PARAMETER_IDS:** PARAM-016, PARAM-035
**RELATED_TASK_IDS:** BACKEND-CODEX-P1-002

**EVIDENCE_ID:** EVIDENCE-JWT-002
**FILE:** backend/auth-service/internal/middleware/jwt_middleware.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** JWTMiddleware
**OBSERVATION:** Validates HS256 signature and exp; does not validate iss/aud/nbf
**WHY_IT_MATTERS:** Missing issuer/audience validation enables token reuse across services
**RELATED_FINDING_IDS:** FINDING-SEC-003
**RELATED_PARAMETER_IDS:** PARAM-017
**RELATED_TASK_IDS:** BACKEND-CODEX-P1-002

**EVIDENCE_ID:** EVIDENCE-TX-001
**FILE:** backend/shared/database/connection_test.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** Test file
**OBSERVATION:** Only file containing Begin/Commit/Rollback — test code, not service code
**WHY_IT_MATTERS:** Zero transactions in production code
**RELATED_FINDING_IDS:** NONE
**RELATED_PARAMETER_IDS:** PARAM-046, PARAM-049
**RELATED_TASK_IDS:** BACKEND-CODEX-P2-001

**EVIDENCE_ID:** EVIDENCE-SHUTDOWN-001
**FILE:** backend/analytics-service/cmd/main.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** main()
**OBSERVATION:** Uses router.Run() with no signal handling, no server.Shutdown()
**WHY_IT_MATTERS:** Service stops without draining in-flight requests
**RELATED_FINDING_IDS:** FINDING-ARCH-003
**RELATED_PARAMETER_IDS:** PARAM-014
**RELATED_TASK_IDS:** BACKEND-CODEX-P4-005

**EVIDENCE_ID:** EVIDENCE-SHUTDOWN-002
**FILE:** backend/auth-service/cmd/main.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** main()
**OBSERVATION:** Uses server.Close() not server.Shutdown() on signal; does not drain in-flight requests
**WHY_IT_MATTERS:** Even the best service lacks graceful HTTP shutdown
**RELATED_FINDING_IDS:** FINDING-ARCH-003
**RELATED_PARAMETER_IDS:** PARAM-014
**RELATED_TASK_IDS:** BACKEND-CODEX-P4-005

**EVIDENCE_ID:** EVIDENCE-DB-001
**FILE:** backend/customer-service/internal/config/database.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** NewDB
**OBSERVATION:** No PRAGMA foreign_keys=ON; no WAL mode; no busy timeout
**WHY_IT_MATTERS:** Customer-service does not enforce foreign keys or handle concurrent writes
**RELATED_FINDING_IDS:** NONE
**RELATED_PARAMETER_IDS:** PARAM-047, PARAM-070
**RELATED_TASK_IDS:** BACKEND-CODEX-P2-004

**EVIDENCE_ID:** EVIDENCE-TLS-001
**FILE:** nginx/conf.d/agrisompo.conf
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** server block
**OBSERVATION:** listen 80; only — no ssl_certificate, no ssl_certificate_key, no listen 443
**WHY_IT_MATTERS:** Credentials and JWT tokens traverse network in plaintext
**RELATED_FINDING_IDS:** FINDING-SEC-007
**RELATED_PARAMETER_IDS:** PARAM-021, PARAM-089
**RELATED_TASK_IDS:** BACKEND-CODEX-P0-001

**EVIDENCE_ID:** EVIDENCE-TEST-001
**FILE:** evidence/06-testing-code-quality-evidence.md
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** Test inventory
**OBSERVATION:** 1 test file, 17 test symbols across the entire repository
**WHY_IT_MATTERS:** Negligible test coverage for an insurance platform
**RELATED_FINDING_IDS:** NONE
**RELATED_PARAMETER_IDS:** PARAM-079, PARAM-080
**RELATED_TASK_IDS:** BACKEND-CODEX-P3-001, BACKEND-CODEX-P3-002

**EVIDENCE_ID:** EVIDENCE-ERROR-001
**FILE:** backend/customer-service/internal/handlers/claim_handler.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** CreateClaim
**OBSERVATION:** Returns c.JSON(500, gin.H{"error": err.Error()}) exposing SQL/database errors
**WHY_IT_MATTERS:** Internal error details exposed to API consumers
**RELATED_FINDING_IDS:** FINDING-ERR-003
**RELATED_PARAMETER_IDS:** PARAM-012
**RELATED_TASK_IDS:** BACKEND-CODEX-P4-002

**EVIDENCE_ID:** EVIDENCE-FILESYSTEM-001
**FILE:** backend/gis-report-service/internal/services/report_service.go
**SYMBOL_ROUTE_TABLE_OR_CONFIG:** GenerateDashboardPDF
**OBSERVATION:** Fixed output path "reports/dashboard_report.pdf"; exec.Command without context/timeout
**WHY_IT_MATTERS:** Shared-path concurrency race; subprocess can hang indefinitely
**RELATED_FINDING_IDS:** FINDING-ARCH-002, FINDING-ARCH-005
**RELATED_PARAMETER_IDS:** PARAM-065, PARAM-073
**RELATED_TASK_IDS:** BACKEND-CODEX-P4-006

---

## SECTION N — INDEPENDENT REVIEW REQUEST

INDEPENDENT_REVIEW_REQUEST:

You are receiving a forensic backend engineering audit of an insurance software repository.

You do not have direct repository access.

The audit was performed through six isolated passes: repository and route reconstruction; authentication, OTP, authorization, and threat analysis; database, mutation, transaction, and insurance domain reconstruction; operational and testing analysis; parameter-level maturity scoring; and final task derivation and prioritization.

Using ONLY the evidence in this report:

1. Evaluate whether the audit methodology appears sufficiently complete.
2. Identify conclusions that remain unsupported by supplied evidence.
3. Independently assess the maturity scoring.
4. Independently assess P0 and P1 classifications.
5. Review all hard task dependencies and challenge dependencies that are not technically mandatory.
6. Compare the TOP_5_FIRST_TASK_CANDIDATES.
7. Select the SINGLE backend task that should be implemented first.
8. Explain why it should be first.
9. Explain why each other candidate should not be first.
10. Confirm whether all hard prerequisites for the selected task are satisfied.
11. Define exact implementation scope.
12. Define explicit out-of-scope changes.
13. Define completion criteria.
14. Define required unit, integration, security, and regression verification.
15. Identify the next task that should follow.
16. Explain whether the previous Gemini audit materially misprioritized the backend roadmap.

Prioritize security, authorization correctness, authentication correctness, data integrity, insurance domain integrity, dependency order, architectural leverage, testability, regression risk, and implementation effort.

Do not prefer a task because it introduces advanced technology or architectural patterns.

If evidence is insufficient to confidently select a first task, state exactly which repository facts must be verified before implementation begins.

END_OF_CODEX_BACKEND_AUDIT_HANDOFF
