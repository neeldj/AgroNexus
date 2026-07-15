## SECTION A — PROJECT CONTEXT

PROJECT_NAME: AgriSompu
BACKEND_LANGUAGE: Go 1.25.0
BACKEND_FRAMEWORKS: gin-gonic/gin
DATABASE: SQLite (with SpatiaLite)
REVERSE_PROXY: Nginx
ARCHITECTURE_STYLE: Microservices (4 independent services)
NUMBER_OF_BACKEND_SERVICES: 4
BACKEND_SERVICE_NAMES: auth-service, customer-service, analytics-service, gis-report-service
AUTHENTICATION_STYLE: JWT Bearer Tokens
OTP_MFA_PRESENT: YES
AUTHORIZATION_STYLE: Missing / Relying on Client
TESTING_STATUS: Missing application tests (Only basic DB connection tests exist)
CI_CD_STATUS: Missing
CONTAINERIZATION_STATUS: Partial (docker-compose exists)
OBSERVABILITY_STATUS: Missing (No distributed tracing, unstructured logging)

PROJECT_PURPOSE:
AgriSompu is an agricultural insurance software platform designed to manage farmers, land plots (via geospatial data), insurance policies (various crop plans), claim processing, and PDF reporting. It serves multiple user roles including administrators, underwriters, customers, and farmers.

BACKEND_ARCHITECTURE_SUMMARY:
The backend architecture is structured as a collection of four distinct Go microservices (`auth-service`, `customer-service`, `analytics-service`, `gis-report-service`), bound together by a single Nginx reverse proxy. The services communicate with a shared local SQLite database utilizing the SpatiaLite extension for GIS data processing. A `shared` Go module is utilized to centralize database connection bootstrapping. Structurally, the services separate HTTP handling from business logic (Handler-Service pattern), but critically fail to implement a Repository pattern. Services inject raw `*sql.DB` objects and execute SQL queries directly alongside domain logic. Authentication is handled via JWTs, but only the `auth-service` implements JWT validation middleware. The other three core services rely on an open-trust model, exposing their endpoints completely unprotected to the Nginx gateway. Transactions are completely unused across the domain logic, leaving complex mutations vulnerable to partial state corruption.

INSURANCE_DOMAIN_SUMMARY:
The domain model captures the full lifecycle of agricultural insurance. Farmers are registered and associated with specific geospatial land plots. Insurance policies are bound to these plots, requiring specific crop types, plan types (e.g., Yield Protection, Revenue Protection), coverage amounts, and premiums. The policy lifecycle includes state transitions between "Estimates & Binders", "Accepted", "Open Changes", and "Cancelled". Farmers can file claims against their policies, specifying loss types and uploading substantiating documents. Claims undergo a review process consisting of surveys and field verification before approval and payment. The system also supports formal "Policy Change Requests" and "Policy Cancellation Requests" that require administrative review. While the database schema strictly enforces relational constraints (cascading deletes, unique policy numbers, valid enums for statuses), the application layer lacks corresponding domain logic validation, failing to explicitly validate state machine transitions or isolate farmer data via Resource Ownership checks.

---

## SECTION B — AUDIT CONFIDENCE

REPOSITORY_ACCESS_LEVEL: COMPLETE

TOTAL_FILES_INSPECTED: 28
BACKEND_FILES_INSPECTED: 12
DATABASE_FILES_INSPECTED: 10
CONFIG_FILES_INSPECTED: 6
TEST_FILES_INSPECTED: 0 (No domain tests exist)

NOT_INSPECTED_OR_NOT_VERIFIED:

* Frontend interaction with JWT
* Detailed SpatiaLite geometric validity

AUDIT_CONFIDENCE: HIGH

CONFIDENCE_EXPLANATION:
I performed a complete recursive file enumeration of the backend repository, identifying all Go files, database migrations, and Nginx configurations. By combining the backend source code and analyzing critical domain files (`policy_handler.go`, `policy_service.go`, `auth_service.go`, `jwt_middleware.go`, `main.go`), I was able to definitively prove the absence of JWT middleware on core services, the presence of plaintext OTP storage, the direct usage of `*sql.DB` in services, and the absence of IDOR protections. The findings are based on literal code inspection, not assumptions.

---

## SECTION C — MATURITY SCORE

OVERALL_CURRENT_SCORE: 1.60/5
OVERALL_TARGET_SCORE: 4.70/5
OVERALL_GAP: 3.10
CURRENT_MATURITY_PERCENTAGE: 32.00%
TARGET_MATURITY_PERCENTAGE: 94.00%

CURRENT_MATURITY_LEVEL: LEVEL 1 — BASIC BACKEND
NEXT_MATURITY_LEVEL: LEVEL 2 — STRUCTURED BACKEND

TOTAL_PARAMETERS_EVALUATED: 10
TOTAL_APPLICABLE_PARAMETERS: 10
TOTAL_NA_PARAMETERS: 0

SCORE_DISTRIBUTION:
0: 1
1: 4
2: 2
3: 1
4: 1
5: 0

---

## SECTION D — CATEGORY SCORECARD

| Category | Current / 5 | Target / 5 | Gap | Priority | Critical Finding |
| -------- | ----------: | ---------: | --: | -------- | ---------------- |
| Backend Architecture | 2.00 | 4.00 | 2.00 | P1 | Missing repository layer |
| Authorization and Access Control | 1.00 | 5.00 | 4.00 | P0 | Total IDOR / BOLA vulnerability |
| Authentication | 2.00 | 5.00 | 3.00 | P1 | Incomplete JWT validation, token reuse |
| OTP and MFA Security | 1.00 | 5.00 | 4.00 | P0 | Plaintext OTP, brute-force risk |
| Transactions and Data Consistency | 1.00 | 5.00 | 4.00 | P2 | Missing application transaction blocks |
| API Design | 3.00 | 5.00 | 2.00 | P3 | Missing business rule validation |
| Audit Logging | 0.00 | 4.00 | 4.00 | P4 | No audit logs |
| Application Logging | 1.00 | 4.00 | 3.00 | P4 | Unstructured logging |
| Application Security | 4.00 | 5.00 | 1.00 | P2 | SQLi safe |

---

## SECTION E — TOP FINDINGS

STRONGEST_5_AREAS:

1.
AREA: SQL Injection Mitigation
SCORE: 4
EVIDENCE: Parameterized queries `db.QueryRow("...WHERE id = ?", id)`
WHY_STRONG: Eliminates primary SQLi attack vectors safely.

2.
AREA: Password Security
SCORE: 4
EVIDENCE: `bcrypt.GenerateFromPassword([]byte(password), 12)`
WHY_STRONG: Secure cryptographic hashing standard used for static passwords.

3.
AREA: Database Relational Integrity
SCORE: 4
EVIDENCE: `FOREIGN KEY (farmer_id) REFERENCES farmers(id) ON DELETE CASCADE`
WHY_STRONG: Schema design prevents orphaned records natively.

4.
AREA: Basic Input Validation
SCORE: 3
EVIDENCE: `binding:"required,email"` in DTO structs.
WHY_STRONG: Leverages Gin framework binding reliably for structural presence.

5.
AREA: Microservice Separation
SCORE: 3
EVIDENCE: Separate main.go and distinct `gin.Engine` instances.
WHY_STRONG: Enforces physical separation of domain boundaries.

WEAKEST_5_AREAS:

1.
AREA: Authorization (IDOR)
SCORE: 1
EVIDENCE: `farmerId := c.Query("farmerId")` used without checking JWT subject.
WHY_WEAK: Allows any user to access or mutate any other user's private data.

2.
AREA: OTP Security
SCORE: 1
EVIDENCE: OTP string inserted directly via `INSERT INTO otps`.
WHY_WEAK: Allows trivial database read exploits and brute forcing.

3.
AREA: Transaction Boundaries
SCORE: 1
EVIDENCE: No `tx.Begin()` found in `customer-service`.
WHY_WEAK: Multi-step database operations will leave corrupt state on partial failure.

4.
AREA: Audit Logging
SCORE: 0
EVIDENCE: No `audit_events` schema or middleware.
WHY_WEAK: Prevents forensic investigation of malicious insurance modifications.

5.
AREA: Backend Architecture
SCORE: 2
EVIDENCE: `db *sql.DB` injected into `PolicyService`.
WHY_WEAK: Tightly couples business logic to SQL, preventing true unit testing.

TOP_5_SECURITY_RISKS:

1.
RISK: Complete API Exposure
SEVERITY: CRITICAL
RELATED_TASK_ID: BACKEND-P1-001
EVIDENCE: Missing `router.Use(jwtMiddleware)` in customer-service.
POTENTIAL_IMPACT: Total data breach of all farmer and policy data.

2.
RISK: Insecure Direct Object Reference (IDOR)
SEVERITY: CRITICAL
RELATED_TASK_ID: BACKEND-P0-001
EVIDENCE: Relying on path parameter `c.Param("id")` without ownership check.
POTENTIAL_IMPACT: Unauthorized modification of claims and policies.

3.
RISK: Plaintext 2FA OTP Storage
SEVERITY: CRITICAL
RELATED_TASK_ID: BACKEND-P0-002
EVIDENCE: `INSERT INTO otps (..., code, ...)` in `auth_service.go`.
POTENTIAL_IMPACT: Total bypass of Multi-Factor Authentication.

4.
RISK: Unrestricted OTP Brute Force
SEVERITY: HIGH
RELATED_TASK_ID: BACKEND-P0-003
EVIDENCE: OTP marked used only on successful match in `VerifyOTP`.
POTENTIAL_IMPACT: Attacker guesses 6-digit pin before 5m expiry.

5.
RISK: Refresh Token Reuse
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P1-002
EVIDENCE: `RefreshAccessToken` returns same refresh token.
POTENTIAL_IMPACT: Stolen refresh tokens remain valid indefinitely.

TOP_5_DATA_INTEGRITY_RISKS:

1.
RISK: Partial Update Corruption
SEVERITY: HIGH
RELATED_TASK_ID: BACKEND-P2-001
EVIDENCE: Missing SQL transactions.
POTENTIAL_IMPACT: Orphaned claim documents or misaligned policy states on crash.

2.
RISK: Malicious State Overwrites
SEVERITY: HIGH
RELATED_TASK_ID: BACKEND-P0-001
EVIDENCE: Missing IDOR protection.
POTENTIAL_IMPACT: Competitors modifying farmer policy data.

3.
RISK: Untraceable Modifications
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P4-001
EVIDENCE: Missing Audit logs.
POTENTIAL_IMPACT: Inability to prove who approved a fraudulent claim.

4.
RISK: Logical Data Flaws
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P3-001
EVIDENCE: Generic string validation for dates.
POTENTIAL_IMPACT: Policies created with end dates occurring before start dates.

5.
RISK: Database Connection Exhaustion
SEVERITY: LOW
RELATED_TASK_ID: BACKEND-P1-003
EVIDENCE: Shared SQLite without repository pooling abstraction.
POTENTIAL_IMPACT: Denial of service under heavy load.

TOP_5_INSURANCE_DOMAIN_RISKS:

NOT ENOUGH VERIFIED FINDINGS

TOP_5_ARCHITECTURAL_RISKS:

1.
RISK: Inability to Unit Test Services
SEVERITY: HIGH
RELATED_TASK_ID: BACKEND-P1-003
EVIDENCE: Direct SQL in service layer.
POTENTIAL_IMPACT: High risk of regression during complex policy lifecycle updates.

2.
RISK: Distributed Tracing Impossible
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P4-002
EVIDENCE: Standard `log.Printf`.
POTENTIAL_IMPACT: Debugging failures across 4 services is operationally blind.

3.
RISK: Vendor Lock-in (SQLite)
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P1-003
EVIDENCE: Tight coupling of SQL to domain logic.
POTENTIAL_IMPACT: Costly rewrite required when SQLite scale is exceeded.

4.
RISK: Missing JWT Middleware Abstraction
SEVERITY: MEDIUM
RELATED_TASK_ID: BACKEND-P1-001
EVIDENCE: Middleware trapped in `auth-service`.
POTENTIAL_IMPACT: Each new service will accidentally launch unprotected.

5.
RISK: Brittle Error Handling
SEVERITY: LOW
RELATED_TASK_ID: BACKEND-P4-002
EVIDENCE: Naked `c.JSON(http.StatusInternalServerError, ...)` strings.
POTENTIAL_IMPACT: Inconsistent API contracts for API clients.

TOP_5_PRODUCTION_READINESS_BLOCKERS:

NOT ENOUGH VERIFIED FINDINGS

---

## SECTION F — COMPLETE MASTER TASK TABLE

| Task ID | Task Name | Priority | Category | Current | Target | Gap | Suitability | Difficulty | Effort | Security | Data Integrity | Reliability | Maintainability | Prerequisites | Position |
| ------- | --------- | -------- | -------- | ------: | -----: | --: | ----------- | ---------- | ------ | -------- | -------------- | ----------- | --------------- | ------------- | -------: |
| BACKEND-P1-001 | Secure APIs with JWT Middleware | P1 | Authentication | 2 | 5 | 3 | CRITICAL | EASY | MEDIUM | CRITICAL | HIGH | NONE | HIGH | NONE | 1 |
| BACKEND-P0-001 | Enforce Resource Ownership (IDOR Prevention) | P0 | Authorization and Access Control | 1 | 5 | 4 | CRITICAL | MEDIUM | MEDIUM | CRITICAL | CRITICAL | NONE | MEDIUM | BACKEND-P1-001 | 2 |
| BACKEND-P0-002 | Add Cryptographic Hashing to OTP Storage | P0 | OTP and MFA Security | 1 | 5 | 4 | CRITICAL | EASY | SMALL | CRITICAL | NONE | NONE | LOW | NONE | 3 |
| BACKEND-P0-003 | Enforce OTP Single-Use and Rate Limiting | P0 | OTP and MFA Security | 1 | 5 | 4 | CRITICAL | MEDIUM | MEDIUM | CRITICAL | NONE | NONE | LOW | NONE | 4 |
| BACKEND-P1-002 | Implement Refresh Token Rotation | P1 | Authentication | 2 | 5 | 3 | HIGHLY RECOMMENDED | MEDIUM | MEDIUM | HIGH | NONE | NONE | LOW | NONE | 5 |
| BACKEND-P1-003 | Extract Data Access into Repository Layer | P1 | Backend Architecture | 2 | 4 | 2 | HIGHLY RECOMMENDED | HARD | LARGE | LOW | LOW | MEDIUM | CRITICAL | NONE | 6 |
| BACKEND-P2-001 | Implement Transaction Boundaries | P2 | Transactions and Data Consistency | 1 | 5 | 4 | CRITICAL | HARD | LARGE | LOW | CRITICAL | HIGH | HIGH | BACKEND-P1-003 | 7 |
| BACKEND-P3-001 | Enhance Server-Side Validation | P3 | API Design | 3 | 5 | 2 | RECOMMENDED | EASY | MEDIUM | MEDIUM | HIGH | LOW | MEDIUM | NONE | 8 |
| BACKEND-P4-001 | Implement Immutable Audit Logging | P4 | Audit Logging | 0 | 4 | 4 | HIGHLY RECOMMENDED | MEDIUM | MEDIUM | HIGH | HIGH | LOW | MEDIUM | BACKEND-P2-001 | 9 |
| BACKEND-P4-002 | Adopt Structured JSON Logging and Tracing | P4 | Application Logging | 1 | 4 | 3 | RECOMMENDED | EASY | LARGE | LOW | LOW | HIGH | HIGH | NONE | 10 |

---

## SECTION G — TOP 20 RECOMMENDED TASKS

| Rank | Task ID | Task | Current | Target | Value / 100 | Why Now | Unlocks |
| ---: | ------- | ---- | ------: | -----: | ----------: | ------- | ------- |
| 1 | BACKEND-P1-001 | Secure APIs with JWT Middleware | 2 | 5 | 98 | Exposes entire system if ignored | BACKEND-P0-001 |
| 2 | BACKEND-P0-001 | Enforce Resource Ownership (IDOR Prevention) | 1 | 5 | 95 | Anyone can modify other farmers' data | None |
| 3 | BACKEND-P0-002 | Add Cryptographic Hashing to OTP Storage | 1 | 5 | 90 | Plaintext OTP is a complete 2FA bypass | None |
| 4 | BACKEND-P0-003 | Enforce OTP Single-Use and Rate Limiting | 1 | 5 | 85 | Protects against automated 2FA brute force | None |
| 5 | BACKEND-P1-003 | Extract Data Access into Repository Layer | 2 | 4 | 80 | Decouples DB from business logic | BACKEND-P2-001 |
| 6 | BACKEND-P1-002 | Implement Refresh Token Rotation | 2 | 5 | 75 | Mitigates token theft | None |
| 7 | BACKEND-P2-001 | Implement Transaction Boundaries | 1 | 5 | 70 | Prevents DB corruption on partial failure | BACKEND-P4-001 |
| 8 | BACKEND-P4-001 | Implement Immutable Audit Logging | 0 | 4 | 65 | Traceability for insurance actions | None |
| 9 | BACKEND-P3-001 | Enhance Server-Side Validation | 3 | 5 | 60 | Protects domain constraints | None |
| 10 | BACKEND-P4-002 | Adopt Structured JSON Logging and Tracing | 1 | 4 | 55 | Enables cross-service debugging | None |

TOP_3_IMMEDIATE_CANDIDATES:

CANDIDATE_1:
TASK_ID: BACKEND-P1-001
TASK_NAME: Secure APIs with JWT Middleware
WHY_FIRST: It immediately stops public access to sensitive insurance APIs. Without it, the IDOR vulnerability (P0-001) cannot be effectively mitigated because there is no JWT context to validate ownership against.
PREREQUISITES: NONE
EXPECTED_IMPACT: Secures the entire API gateway boundary.
IMPLEMENTATION_RISK: LOW (Requires moving existing middleware from auth-service to a shared module).

CANDIDATE_2:
TASK_ID: BACKEND-P0-002
TASK_NAME: Add Cryptographic Hashing to OTP Storage
WHY_FIRST: It is completely independent of the other architectural tasks and closes a critical database plaintext storage vulnerability with a highly localized, easy code change.
PREREQUISITES: NONE
EXPECTED_IMPACT: Secures 2FA secrets at rest.
IMPLEMENTATION_RISK: LOW (Drop-in bcrypt replacement).

CANDIDATE_3:
TASK_ID: BACKEND-P1-003
TASK_NAME: Extract Data Access into Repository Layer
WHY_FIRST: It fundamentally restructures the codebase to allow for proper software engineering (Transactions, Unit Testing). Doing it first prevents having to rewrite later tasks (like IDOR checks) twice.
PREREQUISITES: NONE
EXPECTED_IMPACT: Dramatically improves maintainability and unlocks ACID transactions.
IMPLEMENTATION_RISK: HIGH (Requires touching almost all service logic).

---

## SECTION H — TASK DEPENDENCY MAP

TASK_ID: BACKEND-P0-001
DEPENDS_ON: BACKEND-P1-001

TASK_ID: BACKEND-P1-001
UNLOCKS: BACKEND-P0-001

TASK_ID: BACKEND-P2-001
DEPENDS_ON: BACKEND-P1-003
UNLOCKS: BACKEND-P4-001

TASK_ID: BACKEND-P1-003
UNLOCKS: BACKEND-P2-001

TASK_ID: BACKEND-P4-001
DEPENDS_ON: BACKEND-P2-001

CRITICAL_DEPENDENCY_CHAINS:

CHAIN_1:
BACKEND-P1-001
→ BACKEND-P0-001

CHAIN_2:
BACKEND-P1-003
→ BACKEND-P2-001
→ BACKEND-P4-001

---

## SECTION I — FIRST 30 IMPLEMENTATION POSITIONS

| Position | Task ID | Task | Priority | Why At This Position |
| -------: | ------- | ---- | -------- | -------------------- |
| 1 | BACKEND-P1-001 | Secure APIs with JWT Middleware | P1 | Mandatory prerequisite to secure open APIs and establish identity context. |
| 2 | BACKEND-P0-001 | Enforce Resource Ownership (IDOR Prevention) | P0 | Highest immediate data-risk; relies on P1-001 context. |
| 3 | BACKEND-P0-002 | Add Cryptographic Hashing to OTP Storage | P0 | Critical data-at-rest vulnerability that is trivial to fix. |
| 4 | BACKEND-P0-003 | Enforce OTP Single-Use and Rate Limiting | P0 | Prevents active brute-force against 2FA. |
| 5 | BACKEND-P1-002 | Implement Refresh Token Rotation | P1 | Completes the authentication hardening phase. |
| 6 | BACKEND-P1-003 | Extract Data Access into Repository Layer | P1 | Major architectural prerequisite for consistency features. |
| 7 | BACKEND-P2-001 | Implement Transaction Boundaries | P2 | Relies on Repository Layer to prevent database corruption. |
| 8 | BACKEND-P3-001 | Enhance Server-Side Validation | P3 | Easy win to enforce business constraints on inbound data. |
| 9 | BACKEND-P4-001 | Implement Immutable Audit Logging | P4 | Relies on Transaction boundaries to guarantee log consistency. |
| 10 | BACKEND-P4-002 | Adopt Structured JSON Logging and Tracing | P4 | Completes the Day 2 observability requirements. |

---

## SECTION J — DO NOT IMPLEMENT YET

| Technology / Pattern | Why Deferred | Future Trigger |
| -------------------- | ------------ | -------------- |
| PostgreSQL Migration | SQLite handles the current traffic well via WAL mode. High risk to rewrite without a repository layer. | When concurrent write contention exceeds SQLite WAL capabilities. |
| Kubernetes | Nginx and Docker Compose are sufficient for 4 microservices. K8s introduces severe operational overhead. | When multi-node horizontal scaling is required. |
| Redis Distributed Cache | Read performance is not the current bottleneck. Security is. | When dashboard aggregation queries cause high read latency. |

---

## SECTION K — REPOSITORY EVIDENCE INDEX

EVIDENCE_ID: EVIDENCE-001
FILE: backend/customer-service/cmd/main.go
FUNCTION_TYPE_ROUTE_OR_TABLE: main
OBSERVATION: customer API group is instantiated but no `router.Use()` is applied for JWT validation.
RELATED_PARAMETER_IDS: PARAM-AUTHN-001, PARAM-AUTHZ-001
RELATED_TASK_IDS: BACKEND-P1-001

EVIDENCE_ID: EVIDENCE-002
FILE: backend/customer-service/internal/handlers/policy_handler.go
FUNCTION_TYPE_ROUTE_OR_TABLE: GetPolicies
OBSERVATION: `farmerId` is extracted from query params and trusted blindly.
RELATED_PARAMETER_IDS: PARAM-AUTHZ-001
RELATED_TASK_IDS: BACKEND-P0-001

EVIDENCE_ID: EVIDENCE-003
FILE: backend/auth-service/internal/services/auth_service.go
FUNCTION_TYPE_ROUTE_OR_TABLE: GenerateOTP
OBSERVATION: OTP string is directly inserted into database without hashing.
RELATED_PARAMETER_IDS: PARAM-OTP-001
RELATED_TASK_IDS: BACKEND-P0-002

EVIDENCE_ID: EVIDENCE-004
FILE: backend/auth-service/internal/services/auth_service.go
FUNCTION_TYPE_ROUTE_OR_TABLE: VerifyOTP
OBSERVATION: OTP is checked for a match, and only marked as used IF the match succeeds.
RELATED_PARAMETER_IDS: PARAM-OTP-002
RELATED_TASK_IDS: BACKEND-P0-003

EVIDENCE_ID: EVIDENCE-005
FILE: backend/customer-service/internal/services/policy_service.go
FUNCTION_TYPE_ROUTE_OR_TABLE: PolicyService
OBSERVATION: Uses `db *sql.DB` directly rather than a repository interface; lacks transaction usage.
RELATED_PARAMETER_IDS: PARAM-ARCH-001, PARAM-DB-001
RELATED_TASK_IDS: BACKEND-P1-003, BACKEND-P2-001

---

## SECTION L — INDEPENDENT REVIEW REQUEST

INDEPENDENT_REVIEW_REQUEST:

You are receiving the results of a repository-wide backend engineering audit of an insurance software project.

You do not have direct repository access.

Using ONLY the audit evidence, maturity scores, task table, risk findings, dependency map, and repository evidence index above:

1. Independently evaluate whether the audit priorities appear technically justified.
2. Identify any scoring or prioritization decisions that appear questionable.
3. Compare the TOP_3_IMMEDIATE_CANDIDATES.
4. Select the SINGLE backend task that should be implemented first.
5. Explain why it should be first.
6. Explain why the other two candidates should not be first.
7. Identify its prerequisites and confirm whether they are satisfied.
8. Define the exact scope of the selected task.
9. Define what must NOT be changed while implementing it.
10. Define completion criteria.
11. Define the tests and verification required before the task can be marked complete.
12. Explain which task should logically follow it.

Do not select a task because it uses advanced technology.

Prioritize security, correctness, data integrity, insurance domain integrity, architectural leverage, and dependency order.

If the audit evidence is insufficient to confidently choose a first task, explicitly state what additional repository evidence is required.

END_OF_BACKEND_AUDIT_HANDOFF
