# Pass 6 — Master Improvement Backlog

## Metadata

| Field | Value |
|-------|-------|
| **Audit Pass** | Pass 6 — Task Derivation |
| **Total Tasks** | 30 |
| **P0 Tasks** | 3 |
| **P1 Tasks** | 5 |
| **P2 Tasks** | 5 |
| **P3 Tasks** | 7 |
| **P4 Tasks** | 7 |
| **P5 Tasks** | 2 |
| **P6 Tasks** | 1 |
| **Date** | 2026-07-13 |

---

## TASK COUNT ADVERSARIAL REVIEW

After first derivation, 30 tasks exist. This exceeds the 25-task minimum threshold, so a second derivation review was not required. Each task was verified to represent one coherent backend capability, correctly mapped to parameter IDs, and derived from confirmed evidence gaps rather than artificial splitting.

---

## [ ] BACKEND-CODEX-P0-001 — Enforce JWT authentication middleware on all protected services

**TASK_ID:** BACKEND-CODEX-P0-001
**PRIORITY:** P0
**CATEGORY:** Authentication (CAT-06)
**RELATED_PARAMETER_IDS:** PARAM-022
**RELATED_FINDING_IDS:** FINDING-SEC-001, FINDING-SEC-008
**RELATED_ROUTE_IDS:** ROUTE-001 through ROUTE-006, ROUTE-013 through ROUTE-049
**RELATED_MUTATION_IDS:** MUT-003, MUT-004, MUT-005, MUT-006
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** JWT middleware is attached only to ROUTE-011 (POST /api/auth/logout) in auth-service. The customer-service, analytics-service, and gis-report-service have no authentication middleware on any route. All 40 business-logic routes are unauthenticated.

**TARGET_STATE:** Every route that accesses protected resources has JWTMiddleware (or equivalent) attached at the router-group level. Auth middleware is extracted to shared/ for reuse across all services.

**SECURITY_IMPACT:** CRITICAL
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** HIGH

**WHY_THIS_TASK_EXISTS:** All four services share a go.mod and the JWT validation logic already exists in auth-service/internal/middleware/jwt_middleware.go. The middleware is structurally reusable but is not imported or applied in customer-service, analytics-service, or gis-report-service cmd/main.go. This is a CONFIRMED VULNERABILITY (FINDING-SEC-001): unauthenticated access to all PII, claims, policies, and insurance operations.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-09 Section 3: Route matrix shows NONE auth on 40/49 routes
- ANALYSIS-06: Authorization reconstruction confirms zero middleware on business services
- backend/auth-service/internal/middleware/jwt_middleware.go: Existing JWT middleware
- backend/customer-service/cmd/main.go: No router.Use(jwtMiddleware)

**CURRENT_TO_TARGET_GAP:** From JWT middleware on 1 route to enforced authentication on all 40 protected routes.
**IMPLEMENTATION_BOUNDARY:** Extract JWT middleware to shared module; apply to customer-service, analytics-service, gis-report-service router groups.
**OUT_OF_SCOPE:** Authorization checks (ownership, role granularity). Token generation changes.
**COMPLETION_CRITERIA:** All 40 routes return 401 without valid token; middleware code lives in shared/ module.
**VERIFICATION_REQUIRED:** Integration tests for each route group confirming 401 on missing/invalid token; unit tests for middleware.

---

## [ ] BACKEND-CODEX-P0-002 — Enforce farmer resource ownership on all client-controlled ID routes

**TASK_ID:** BACKEND-CODEX-P0-002
**PRIORITY:** P0
**CATEGORY:** Authorization and Access Control (CAT-08)
**RELATED_PARAMETER_IDS:** PARAM-031, PARAM-032
**RELATED_FINDING_IDS:** FINDING-SEC-001 (CONFIRMED VULNERABILITY)
**RELATED_ROUTE_IDS:** 27 client-controlled domain-ID routes (ROUTE-013, ROUTE-015, ROUTE-017, ROUTE-021, ROUTE-023, ROUTE-026-030, ROUTE-033-034, ROUTE-036, ROUTE-038, ROUTE-042, ROUTE-045, ROUTE-004)
**RELATED_MUTATION_IDS:** MUT-003, MUT-004, MUT-005, MUT-006
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** 27 routes accept client-controlled resource IDs (path params, query params) without verifying that the authenticated user owns the requested resource. A farmer can read or modify any other farmer's data by changing an ID in the URL.

**TARGET_STATE:** Every route accepting a domain resource ID verifies that the resource belongs to the authenticated user (farmer_id from JWT matches resource owner).

**SECURITY_IMPACT:** CRITICAL
**DATA_INTEGRITY_IMPACT:** CRITICAL
**INSURANCE_DOMAIN_IMPACT:** CRITICAL
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** FINDING-SEC-001 confirms system-wide BOLA/IDOR on 27 routes. All 32 PII fields are exposed. An authenticated farmer can access claims, policies, plots, and notifications belonging to any other farmer by changing the URL ID. Without ownership enforcement, there is no data isolation between farmers.

**REPOSITORY_EVIDENCE:**
- FINDING-SEC-001: CONFIRMED VULNERABILITY with 27 affected routes
- evidence/08-data-privacy-evidence.md: 32 PII fields at risk
- ANALYSIS-06: Route-by-route authorization table with zero ownership checks
- ANALYSIS-07 Section G: BOLA/IDOR analysis with attack path

**CURRENT_TO_TARGET_GAP:** From zero ownership checks on 27 routes to enforced ownership on every domain-ID route.
**IMPLEMENTATION_BOUNDARY:** Ownership middleware that extracts resource ID from path, looks up owner in DB, compares with JWT farmer_id.
**OUT_OF_SCOPE:** Role-based authorization. Rate limiting on enumeration attempts.
**COMPLETION_CRITERIA:** All 27 client-controlled ID routes enforce ownership; integration tests confirm BOLA prevention.
**VERIFICATION_REQUIRED:** Route-by-route integration tests; attempted cross-farmer access returns 403; existing authorized flows continue working.

---

## [ ] BACKEND-CODEX-P0-003 — Protect OTP storage with cryptographic hashing

**TASK_ID:** BACKEND-CODEX-P0-003
**PRIORITY:** P0
**CATEGORY:** OTP and MFA Security (CAT-07)
**RELATED_PARAMETER_IDS:** PARAM-024
**RELATED_FINDING_IDS:** FINDING-SEC-001 (OTP plaintext storage)
**RELATED_ROUTE_IDS:** ROUTE-007, ROUTE-008
**RELATED_MUTATION_IDS:** MUT-001
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** OTP values are stored in plaintext in the `otps` table. Anyone with database read access can observe current OTP values and authenticate as any user. No hashing, no encryption-at-rest.

**TARGET_STATE:** OTP is hashed with a keyed HMAC-SHA-256 using a server-side secret before storage. OTP values are zeroed after verification. The verification cost is low (no bcrypt DoS risk).

**SECURITY_IMPACT:** CRITICAL
**DATA_INTEGRITY_IMPACT:** NONE
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** CONFIRMED VULNERABILITY (FINDING-SEC-001): plaintext OTP in database. The recommended design (HMAC-SHA-256 with server-side secret) resists offline database compromise, avoids bcrypt verification DoS risk, and maintains low verification latency. The 6-digit OTP has only ~19.9 bits of entropy, making keyed hashing essential.

**REPOSITORY_EVIDENCE:**
- evidence/08-data-privacy-evidence.md PII-020: OTP found in plaintext
- ANALYSIS-05 Part E: OTP storage design analysis with HMAC-SHA-256 recommendation
- backend/auth-service/internal/services/auth_service.go: GenerateOTP/VerifyOTP

**CURRENT_TO_TARGET_GAP:** From plaintext OTP storage to HMAC-SHA-256 keyed hashing with zeroization.
**IMPLEMENTATION_BOUNDARY:** Hash OTP before INSERT; verify with constant-time HMAC comparison; zeroize after successful verification.
**OUT_OF_SCOPE:** Rate limiting, MFA enforcement, OTP resend controls.
**COMPLETION_CRITERIA:** No OTP plaintext in database queries; HMAC-SHA-256 verification works; existing verification flow unchanged.
**VERIFICATION_REQUIRED:** Unit tests for hash/verify; integration test for login flow; database inspection confirms no plaintext.

---

## [ ] BACKEND-CODEX-P1-001 — Implement refresh-token lifecycle with rotation

**TASK_ID:** BACKEND-CODEX-P1-001
**PRIORITY:** P1
**CATEGORY:** Authentication (CAT-06)
**RELATED_PARAMETER_IDS:** PARAM-018, PARAM-019
**RELATED_FINDING_IDS:** FINDING-SEC-004, FINDING-SEC-005
**RELATED_ROUTE_IDS:** ROUTE-007, ROUTE-009, ROUTE-011
**RELATED_MUTATION_IDS:** MUT-001
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Refresh tokens are issued but not rotated on use. A compromised refresh token remains valid until explicit logout or 7-day expiry. No session management exists beyond token validity.

**TARGET_STATE:** Refresh tokens are rotated on each use (old token invalidated, new token issued). Server-side session registry enables force-logout and concurrent session limits.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** Current refresh tokens do not rotate (ANALYSIS-09 Section 9). If a refresh token is compromised, an attacker maintains persistent access. No session registry prevents incident-response revocation of all user sessions.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-09 Section 9: Refresh token rotation absent
- ANALYSIS-04 Part C: Refresh token lifecycle documented as non-rotating
- backend/auth-service/internal/services/auth_service.go: RefreshAccessToken

**CURRENT_TO_TARGET_GAP:** From non-rotating refresh tokens to rotation with session registry.
**IMPLEMENTATION_BOUNDARY:** Update RefreshAccessToken to issue new refresh token, revoke old; add session registry table.
**OUT_OF_SCOPE:** Sliding session support; step-up authentication.
**COMPLETION_CRITERIA:** Refresh token rotation on each use; session registry with revocation; concurrent session limit configurable.
**VERIFICATION_REQUIRED:** Unit tests for rotation; integration test for refresh flow; logout invalidates all sessions.

---

## [ ] BACKEND-CODEX-P1-002 — Restrict accepted JWT signing algorithms and validate required claims

**TASK_ID:** BACKEND-CODEX-P1-002
**PRIORITY:** P1
**CATEGORY:** Authentication (CAT-06)
**RELATED_PARAMETER_IDS:** PARAM-016, PARAM-017
**RELATED_FINDING_IDS:** FINDING-SEC-002, FINDING-SEC-003
**RELATED_ROUTE_IDS:** All authenticated routes
**RELATED_MUTATION_IDS:** MUT-001
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** HS256 is used with a hardcoded fallback secret. No iss/aud claim validation. No key rotation mechanism. Clock skew tolerance is not configured.

**TARGET_STATE:** RS256 or ES256 signing with public/private key pair. Issuer and audience claims validated. Configurable clock skew tolerance. Key rotation supported.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** HIGH

**WHY_THIS_TASK_EXISTS:** HS256 with a shared static secret means any service that knows the secret can forge tokens. No iss/aud claims enables token reuse across environments. The hardcoded fallback secret in config.go is a HIGH-CONFIDENCE SECURITY WEAKNESS.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-09 Section 9: JWT validation uses HS256; no iss/aud
- ANALYSIS-04 Part C: JWT forensics table shows missing iss/aud/nbf
- backend/auth-service/internal/config/config.go: Hardcoded JWT fallback secret
- backend/auth-service/internal/middleware/jwt_middleware.go: Current validation

**CURRENT_TO_TARGET_GAP:** From HS256 with no iss/aud to RS256 with full claim validation.
**IMPLEMENTATION_BOUNDARY:** Add RS256 key pair; update token generation and validation; add iss/aud checks.
**OUT_OF_SCOPE:** Token revocation list; refresh token changes.
**COMPLETION_CRITERIA:** RS256 signing validated; iss/aud enforced; key rotation works; existing tokens gracefully handled.
**VERIFICATION_REQUIRED:** Unit tests for signing/validation; integration test showing RS256 tokens accepted, HS256 tokens rejected.

---

## [ ] BACKEND-CODEX-P1-003 — Implement role-based authorization granularity

**TASK_ID:** BACKEND-CODEX-P1-003
**PRIORITY:** P1
**CATEGORY:** Authorization and Access Control (CAT-08)
**RELATED_PARAMETER_IDS:** PARAM-029, PARAM-030
**RELATED_FINDING_IDS:** FINDING-AUTHZ-001, FINDING-AUTHZ-002
**RELATED_ROUTE_IDS:** ROUTE-013 through ROUTE-039
**RELATED_MUTATION_IDS:** MUT-003, MUT-004, MUT-005, MUT-006
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Authorization is at route-group level (farmer vs underwriter routes). No per-route permission granularity. No permission model beyond role membership.

**TARGET_STATE:** Permission-based model with role-permission mapping. Per-route authorization enforced in middleware. Sensitive operations (claim approval, payout) require specific permissions.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** Coarse role-group authorization allows any farmer to access all farmer routes and any underwriter to access all underwriter routes. Sensitive operations (claim status changes, policy modifications) have no additional authorization.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-06: Role capability matrix shows all roles unconstrained
- ANALYSIS-09 Section 3: Route matrix shows same auth level within each group
- VALIDATION-P2-RECON CONTROL-C: Three separate remediation boundaries confirmed

**CURRENT_TO_TARGET_GAP:** From route-group role checks to granular permission-based authorization.
**IMPLEMENTATION_BOUNDARY:** Define permission constants; create role-permission mapping; enforce via middleware.
**OUT_OF_SCOPE:** Resource ownership checks (BACKEND-CODEX-P0-002).
**COMPLETION_CRITERIA:** Permission constants defined; role-permission table created; middleware enforces per-route permissions.
**VERIFICATION_REQUIRED:** Unit tests for permission checking; integration tests for route authorization scenarios.

---

## [ ] BACKEND-CODEX-P1-004 — Add login attempt throttling and account lockout

**TASK_ID:** BACKEND-CODEX-P1-004
**PRIORITY:** P1
**CATEGORY:** Authentication (CAT-06)
**RELATED_PARAMETER_IDS:** PARAM-026
**RELATED_FINDING_IDS:** FINDING-SEC-010, FINDING-SEC-011
**RELATED_ROUTE_IDS:** ROUTE-007
**RELATED_MUTATION_IDS:** MUT-001
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Login endpoint has no rate limiting or attempt tracking. An attacker can brute-force passwords or OTP codes without restriction.

**TARGET_STATE:** Login endpoint has per-IP and per-account rate limiting. Account lockout after N failed attempts. Exponential backoff for repeated failures.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** MEDIUM
**EFFORT:** SMALL
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** evidence/09-supporting-verifications.md confirms Nginx rate limiting absent. No application-level rate limiting found. Combined with plaintext OTP storage and weak OTP entropy (19.9 bits), brute-force of login/OTP endpoints is feasible.

**REPOSITORY_EVIDENCE:**
- evidence/09-supporting-verifications.md Section C: Nginx rate limiting absent
- ANALYSIS-04 Part B: Brute-force protection NOT VERIFIED
- ANALYSIS-07: Unrestricted Resource Consumption identified as HIGH-CONFIDENCE SECURITY WEAKNESS

**CURRENT_TO_TARGET_GAP:** From zero rate limiting to per-IP and per-account throttling with lockout.
**IMPLEMENTATION_BOUNDARY:** Token-bucket rate limiter middleware; account lockout tracking in database.
**OUT_OF_SCOPE:** OTP-specific rate limiting (see P1-005).
**COMPLETION_CRITERIA:** Login rate limited; account locked after N failures; lockout timeout enforced.
**VERIFICATION_REQUIRED:** Integration tests for rate limiting; lockout behavior verified.

---

## [ ] BACKEND-CODEX-P1-005 — Enforce OTP verification attempt limits and resend controls

**TASK_ID:** BACKEND-CODEX-P1-005
**PRIORITY:** P1
**CATEGORY:** OTP and MFA Security (CAT-07)
**RELATED_PARAMETER_IDS:** PARAM-026, PARAM-027
**RELATED_FINDING_IDS:** FINDING-SEC-010, FINDING-SEC-011, FINDING-SEC-012
**RELATED_ROUTE_IDS:** ROUTE-007, ROUTE-008
**RELATED_MUTATION_IDS:** MUT-001
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No attempt limits on OTP verification. No resend cooldown. No constant-time comparison for OTP verification.

**TARGET_STATE:** Max 3-5 verification attempts per OTP before invalidation. Resend cooldown of 30-60 seconds. Constant-time comparison using crypto/subtle.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** OTP is stored plaintext (P0-003) with no attempt tracking. The 6-digit OTP (10^6 combinations) can be brute-forced within the 5-minute validity window at even modest request rates. No constant-time comparison enables timing side-channel attacks.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-05: OTP state machine shows no attempt counter, no resend limit
- ANALYSIS-07: Unrestricted OTP brute force identified
- backend/auth-service/internal/services/auth_service.go:VerifyOTP - non-constant-time string comparison

**CURRENT_TO_TARGET_GAP:** From unlimited OTP attempts to max attempts, resend cooldown, and constant-time comparison.
**IMPLEMENTATION_BOUNDARY:** Add attempt counter to OTP record; check before verification; add resend cooldown.
**OUT_OF_SCOPE:** MFA enrollment; step-up authentication.
**COMPLETION_CRITERIA:** Max 3 attempts per OTP triggers invalidation; resend cooldown enforced; constant-time comparison used.
**VERIFICATION_REQUIRED:** Unit tests for attempt tracking; integration tests for lockout behavior.

---

## [ ] BACKEND-CODEX-P2-001 — Protect verified multi-write mutations with transaction boundaries

**TASK_ID:** BACKEND-CODEX-P2-001
**PRIORITY:** P2
**CATEGORY:** Transactions and Data Consistency (CAT-13)
**RELATED_PARAMETER_IDS:** PARAM-046, PARAM-049
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** ROUTE-007, ROUTE-008, ROUTE-022, ROUTE-027, ROUTE-028
**RELATED_MUTATION_IDS:** MUT-001, MUT-003, MUT-008
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Zero explicit database transactions exist. Eight multi-step mutations execute in auto-commit mode. Partial failures leave inconsistent state (e.g., OTP marked used but no tokens issued).

**TARGET_STATE:** All multi-step mutations (MUT-001, MUT-003, MUT-008) are wrapped in explicit transactions with deferred rollback on error.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 6 confirms zero transactions. MUT-003 (GenerateTokenPair) has orphaned refresh tokens. MUT-008 (VerifyOTP+GenerateTokenPair) has OTP used but no tokens. Insurance domain mutations (claims, policies) currently have single-write patterns, but the OTP/token flow has confirmed partial-state risk.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 6: Zero transactions in any service code
- ANALYSIS-08 Section 7: MUT-001 through MUT-008 analysis
- backend/auth-service/internal/services/auth_service.go:VerifyOTP and GenerateTokenPair

**CURRENT_TO_TARGET_GAP:** From zero transactions to explicit transaction boundaries on multi-write mutations.
**IMPLEMENTATION_BOUNDARY:** Add tx.Begin/tx.Commit/tx.Rollback to VerifyOTP+GenerateTokenPair flow.
**OUT_OF_SCOPE:** Cross-service distributed transactions; full application-wide transaction coverage.
**COMPLETION_CRITERIA:** Multi-step mutations atomic; partial failure rolls back; existing flows continue working.
**VERIFICATION_REQUIRED:** Integration tests simulating partial failure; unit tests for transaction boundaries.

---

## [ ] BACKEND-CODEX-P2-002 — Enforce policy lifecycle state transitions

**TASK_ID:** BACKEND-CODEX-P2-002
**PRIORITY:** P2
**CATEGORY:** Insurance Domain Integrity (CAT-14)
**RELATED_PARAMETER_IDS:** PARAM-052
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** ROUTE-032, ROUTE-033, ROUTE-027, ROUTE-028
**RELATED_MUTATION_IDS:** MUT-004, MUT-005
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Policy status is a free-text string (draft, active, expired, cancelled). Zero programmatic state machine enforcement. Any transition is accepted by the database.

**TARGET_STATE:** Policy state machine with defined transitions and guard functions. Illegal transitions rejected with 422 error.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** CRITICAL
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** evidence/05-domain-lifecycle-evidence.md confirms 4 policy statuses with zero business-rule checks. Without enforcement, policies can transition to invalid states (e.g., active coverage on expired policy, payout on cancelled policy).

**REPOSITORY_EVIDENCE:**
- evidence/05-domain-lifecycle-evidence.md Section C: 4 statuses, zero business rule checks
- backend/customer-service/internal/services/policy_service.go: UpdatePolicy
- ANALYSIS-08 Section 5: policies table CHECK constraints

**CURRENT_TO_TARGET_GAP:** From string-based status with no enforcement to deterministic state machine.
**IMPLEMENTATION_BOUNDARY:** Define allowed transitions in Go; implement guard functions; reject illegal transitions.
**OUT_OF_SCOPE:** Premium calculation validation; coverage consistency checks.
**COMPLETION_CRITERIA:** Policy state machine implemented; illegal transitions rejected; legal transitions verified.
**VERIFICATION_REQUIRED:** Unit tests for all allowed/forbidden transitions; integration tests for policy update flow.

---

## [ ] BACKEND-CODEX-P2-003 — Enforce claim lifecycle state transitions

**TASK_ID:** BACKEND-CODEX-P2-003
**PRIORITY:** P2
**CATEGORY:** Insurance Domain Integrity (CAT-14)
**RELATED_PARAMETER_IDS:** PARAM-051
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** ROUTE-029, ROUTE-036
**RELATED_MUTATION_IDS:** MUT-005, MUT-006
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Claims have 8 status values (submitted, under_review, approved, rejected, paid, closed, reopened, disputed) stored as a free-text string. All 64 possible transitions are accepted.

**TARGET_STATE:** Claim state machine with defined allowed transitions. Illegal transitions rejected. Domain events emitted on status change.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** CRITICAL
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** evidence/05-domain-lifecycle-evidence.md confirms 8 claim statuses with zero transition enforcement. Claims can be paid before approval, or reopened after closure, with no application-layer safeguards.

**REPOSITORY_EVIDENCE:**
- evidence/05-domain-lifecycle-evidence.md Section A: 8 statuses, 64 transitions, zero enforcement
- backend/customer-service/internal/services/claim_service.go: UpdateClaimStatus
- ANALYSIS-08 Section 5: claims table CHECK constraint (status IN list)

**CURRENT_TO_TARGET_GAP:** From unconstrained claim status transitions to enforced state machine.
**IMPLEMENTATION_BOUNDARY:** Define claim state machine; implement transition guards; emit domain events.
**OUT_OF_SCOPE:** Domain event persistence; audit logging integration.
**COMPLETION_CRITERIA:** Claim transitions enforced; illegal payment-before-approval prevented; tests cover all transitions.
**VERIFICATION_REQUIRED:** Unit tests for all allowed/forbidden transitions; integration tests for claim status updates.

---

## [ ] BACKEND-CODEX-P2-004 — Add SQLite write concurrency safety (WAL mode, busy timeout, retry)

**TASK_ID:** BACKEND-CODEX-P2-004
**PRIORITY:** P2
**CATEGORY:** Transactions and Data Consistency (CAT-13)
**RELATED_PARAMETER_IDS:** PARAM-047, PARAM-070
**RELATED_FINDING_IDS:** CONC-001 through CONC-006
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Only auth-service enables WAL mode and busy timeout. Three other services use default SQLite configuration with no WAL mode, no busy timeout, risking SQLITE_BUSY errors under concurrent load.

**TARGET_STATE:** All four services enable WAL mode, set busy_timeout >= 5000ms, and implement retry logic for SQLITE_BUSY.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 4 shows only auth-service configures WAL and busy timeout. With all four services sharing the same SQLite file, concurrent writes from any service can fail with SQLITE_BUSY. The shared database file with multiple writers makes this a concrete reliability risk.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 4: Connection configuration table shows only SERVICE-002 configures WAL/busy timeout
- ANALYSIS-08 Section 8: CONC-001 through CONC-006 documented
- backend/shared/database/connection.go: Auth-service configuration
- backend/customer-service/internal/config/database.go: No WAL/no busy timeout

**CURRENT_TO_TARGET_GAP:** From single-service WAL to all services with WAL mode, busy timeout, and retry.
**IMPLEMENTATION_BOUNDARY:** Add PRAGMA journal_mode=WAL and PRAGMA busy_timeout=5000 to each service's DB initialization.
**OUT_OF_SCOPE:** Connection pooling changes; distributed SQLite.
**COMPLETION_CRITERIA:** All services enable WAL mode and busy timeout; SQLITE_BUSY errors handled with retry.
**VERIFICATION_REQUIRED:** Integration tests with concurrent write contention; verify WAL mode active.

---

## [ ] BACKEND-CODEX-P2-005 — Implement idempotency for critical mutation endpoints

**TASK_ID:** BACKEND-CODEX-P2-005
**PRIORITY:** P2
**CATEGORY:** Transactions and Data Consistency (CAT-13)
**RELATED_PARAMETER_IDS:** PARAM-048
**RELATED_FINDING_IDS:** IDEM-001 through IDEM-008
**RELATED_ROUTE_IDS:** ROUTE-022, ROUTE-027, ROUTE-028, ROUTE-032
**RELATED_MUTATION_IDS:** MUT-003, MUT-004
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Zero idempotency controls exist. Duplicate requests can create duplicate claims or policies. IDEM-004 (claim creation) and IDEM-005 (policy creation) are confirmed risks.

**TARGET_STATE:** Idempotency key support on all POST/PUT mutation endpoints. Duplicate requests return 409 Conflict with original result.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 9 identifies 8 idempotency gaps. Claim creation (IDEM-004) has no uniqueness backstop — duplicate client requests create duplicate claims. Policy creation (IDEM-005) has partial backstop via policy_number UNIQUE constraint but no semantic deduplication.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 9: IDEM-001 through IDEM-008
- backend/customer-service/internal/services/claim_service.go: CreateClaim
- backend/customer-service/internal/services/policy_service.go: CreatePolicy

**CURRENT_TO_TARGET_GAP:** From zero idempotency to idempotency-key-based deduplication on mutation endpoints.
**IMPLEMENTATION_BOUNDARY:** Add Idempotency-Key header middleware; store keys with TTL; reject duplicates.
**OUT_OF_SCOPE:** Transaction integration for atomic check+write.
**COMPLETION_CRITERIA:** Idempotency middleware works; duplicate claim creation prevented; existing flows unaffected.
**VERIFICATION_REQUIRED:** Integration tests with duplicate requests; unit tests for idempotency key lifecycle.

---

## [ ] BACKEND-CODEX-P3-001 — Add integration test infrastructure

**TASK_ID:** BACKEND-CODEX-P3-001
**PRIORITY:** P3
**CATEGORY:** Testing (CAT-25)
**RELATED_PARAMETER_IDS:** PARAM-080, PARAM-081
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Zero integration tests exist. Only 17 test symbols in one test file (connection_test.go). No HTTP endpoint tests, no database integration tests.

**TARGET_STATE:** Integration test suite with test database, HTTP handler tests for critical flows, and database integration tests.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** CRITICAL
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** MEDIUM
**EFFORT:** LARGE
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** evidence/06-testing-code-quality-evidence.md confirms 1 test file. Without integration tests, the security and domain-integrity fixes from P0-P2 tasks cannot be verified. Integration test infrastructure is a prerequisite for safely implementing any production change.

**REPOSITORY_EVIDENCE:**
- evidence/06-testing-code-quality-evidence.md: 17 test symbols, 1 test file
- evidence/01-repository-inventory.md: Test file inventory
- backend/shared/database/connection_test.go: Only existing test

**CURRENT_TO_TARGET_GAP:** From 1 test file to comprehensive integration test suite with test database.
**IMPLEMENTATION_BOUNDARY:** Add test database helper; write HTTP handler tests for critical flows; add test seed data.
**OUT_OF_SCOPE:** Unit test coverage for all services; CI pipeline integration.
**COMPLETION_CRITERIA:** Integration test suite runs; covers critical auth, claim, policy flows; test DB isolation works.
**VERIFICATION_REQUIRED:** Test suite passes; test database isolation verified.

---

## [ ] BACKEND-CODEX-P3-002 — Add unit test coverage for core domain logic

**TASK_ID:** BACKEND-CODEX-P3-002
**PRIORITY:** P3
**CATEGORY:** Testing (CAT-25)
**RELATED_PARAMETER_IDS:** PARAM-079
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Near-zero unit test coverage. Only connection_test.go exists. Core domain logic (state machines, validation, authorization) has zero unit tests.

**TARGET_STATE:** Core domain logic has >50% line coverage with table-driven tests. Coverage reported in CI.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** CRITICAL
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** MEDIUM
**EFFORT:** LARGE
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** With 0.3 tests per Go source file, the codebase cannot safely evolve. Domain state machines (P2-002, P2-003), authorization logic (P0-002, P1-003), and authentication changes (P0-001) require unit test coverage for safe implementation.

**REPOSITORY_EVIDENCE:**
- evidence/06-testing-code-quality-evidence.md: Test inventory
- evidence/09-supporting-verifications.md Section B: 1 benchmark found
- All service source files: Zero test files except connection_test.go

**CURRENT_TO_TARGET_GAP:** From near-zero coverage to >50% coverage on domain logic.
**IMPLEMENTATION_BOUNDARY:** Add table-driven tests for state machines, validation, service layer logic.
**OUT_OF_SCOPE:** Full codebase coverage; UI tests.
**COMPLETION_CRITERIA:** Core domain packages have >50% line coverage; tests run in CI.
**VERIFICATION_REQUIRED:** go test -cover reports >50% for tested packages.

---

## [ ] BACKEND-CODEX-P3-003 — Add authorization regression tests

**TASK_ID:** BACKEND-CODEX-P3-003
**PRIORITY:** P3
**CATEGORY:** Testing (CAT-25)
**RELATED_PARAMETER_IDS:** PARAM-032
**RELATED_FINDING_IDS:** FINDING-SEC-001
**RELATED_ROUTE_IDS:** 27 client-controlled domain-ID routes
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No authorization tests exist. After implementing P0-001 (JWT middleware) and P0-002 (ownership checks), there are no regression tests to prevent re-introduction of BOLA vulnerabilities.

**TARGET_STATE:** Authorization test suite covering: unauthenticated access rejected, cross-farmer access rejected, role-based access enforced, ownership checks verified.

**SECURITY_IMPACT:** HIGH
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** HIGH
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** The confirmed BOLA vulnerability (FINDING-SEC-001) affects 27 routes. After fixing, regression tests must verify that ownership checks remain in place for all 27 routes. Without these tests, future code changes could silently reintroduce the vulnerability.

**REPOSITORY_EVIDENCE:**
- FINDING-SEC-001: CONFIRMED VULNERABILITY
- ANALYSIS-06: Route-by-route authorization table
- ANALYSIS-07 Section G: BOLA/IDOR attack path

**CURRENT_TO_TARGET_GAP:** From zero authorization tests to comprehensive regression suite.
**IMPLEMENTATION_BOUNDARY:** Write test cases for each route group; test positive and negative authorization scenarios.
**OUT_OF_SCOPE:** Penetration testing; fuzzy testing.
**COMPLETION_CRITERIA:** Authorization tests cover all 27 affected routes; CI blocks regression.
**VERIFICATION_REQUIRED:** All authorization tests pass; negative tests confirm 403.

---

## [ ] BACKEND-CODEX-P3-004 — Add migration validation tests

**TASK_ID:** BACKEND-CODEX-P3-004
**PRIORITY:** P3
**CATEGORY:** Database Migrations and Data Lifecycle (CAT-12)
**RELATED_PARAMETER_IDS:** PARAM-043, PARAM-044
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Migrations are manual SQL files without version tracking. No automated migration testing exists.

**TARGET_STATE:** Migration tests verify up/down migration correctness, idempotency, and data preservation.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** MEDIUM
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 17 confirms manual migrations with no version tracking or rollback. With transaction and domain changes coming, migration safety is a prerequisite for reliable schema evolution.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 17: Migration reliability analysis
- database/migrations/: SQL migration files

**CURRENT_TO_TARGET_GAP:** From manual migration testing to automated migration validation.
**IMPLEMENTATION_BOUNDARY:** Write test that applies all up migrations, then all down migrations; verify schema state.
**OUT_OF_SCOPE:** Migration tooling (golang-migrate/goose) - separate task.
**COMPLETION_CRITERIA:** Migration tests run in CI; verify up+down migration cycle.
**VERIFICATION_REQUIRED:** Test passes with clean database; test passes with pre-existing data.

---

## [ ] BACKEND-CODEX-P3-005 — Add CI quality gates

**TASK_ID:** BACKEND-CODEX-P3-005
**PRIORITY:** P3
**CATEGORY:** CI/CD (CAT-26)
**RELATED_PARAMETER_IDS:** PARAM-082
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No CI/CD pipeline exists. No automated builds, tests, or quality gates.

**TARGET_STATE:** GitHub Actions (or equivalent) pipeline: lint → build → test → containerize. Quality gates for test pass rate and lint compliance.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** evidence/09 confirms complete CI/CD absence. No quality gates means broken code can be deployed to production without automated checks.

**REPOSITORY_EVIDENCE:**
- evidence/09-supporting-verifications.md Section E: CI/CD CONFIRMED_ABSENCE
- evidence/00-evidence-manifest.md: CI/CD NOT VERIFIED

**CURRENT_TO_TARGET_GAP:** From zero CI/CD to automated lint-build-test pipeline.
**IMPLEMENTATION_BOUNDARY:** Add GitHub Actions workflow; lint, build, test, containerize steps.
**OUT_OF_SCOPE:** Automated deployment; CD pipeline.
**COMPLETION_CRITERIA:** CI pipeline runs on push; lint passes; tests pass; container builds.
**VERIFICATION_REQUIRED:** CI run succeeds; quality gates block failures.

---

## [ ] BACKEND-CODEX-P3-006 — Add migration tooling (golang-migrate or goose)

**TASK_ID:** BACKEND-CODEX-P3-006
**PRIORITY:** P3
**CATEGORY:** Database Migrations and Data Lifecycle (CAT-12)
**RELATED_PARAMETER_IDS:** PARAM-043
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** SQL migration files exist but are applied manually. No version tracking in database. No rollback procedures.

**TARGET_STATE:** Automated migration tool (golang-migrate or goose) with version tracking, up/down commands, and transactional execution.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** Manual migrations cause environment drift and prevent reliable rollbacks. With schema changes required for state machines (P2-002, P2-003) and audit logging (P4-001), automated migration tooling is necessary.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 17: Migration, seed, and recovery reliability
- database/migrations/: SQL migration files

**CURRENT_TO_TARGET_GAP:** From manual migrations to automated version-tracked migrations.
**IMPLEMENTATION_BOUNDARY:** Integrate golang-migrate; create tracking table; create down migrations.
**OUT_OF_SCOPE:** Seed data management; backup/recovery automation.
**COMPLETION_CRITERIA:** Migrations run via tool; version tracking works; up/down tested.
**VERIFICATION_REQUIRED:** Migration tests (P3-004) pass with tool-based execution.

---

## [ ] BACKEND-CODEX-P3-007 — Add seed data management

**TASK_ID:** BACKEND-CODEX-P3-007
**PRIORITY:** P3
**CATEGORY:** Database Migrations and Data Lifecycle (CAT-12)
**RELATED_PARAMETER_IDS:** PARAM-045
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No seed data management. Default data (admin users, roles, reference data) must be inserted manually for new environments.

**TARGET_STATE:** Automated seed scripts with idempotent execution, integrated with migration pipeline.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** New environments require manual data setup. Test environments need repeatable seed data. Integration tests (P3-001) require seeded reference data.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 17: Seed data analysis
- database/seeds/: Loose SQL seed files

**CURRENT_TO_TARGET_GAP:** From manual seed to automated idempotent seed management.
**IMPLEMENTATION_BOUNDARY:** Create seed package with idempotent inserts; integrate with migration pipeline.
**OUT_OF_SCOPE:** Environment-specific seed variants.
**COMPLETION_CRITERIA:** Seeds run automatically; idempotent on re-run; test environments populated.
**VERIFICATION_REQUIRED:** Seed run twice produces same state; integration tests use seeded data.

---

## [ ] BACKEND-CODEX-P4-001 — Implement immutable security and domain audit logging

**TASK_ID:** BACKEND-CODEX-P4-001
**PRIORITY:** P4
**CATEGORY:** Audit Logging (CAT-15)
**RELATED_PARAMETER_IDS:** PARAM-055, PARAM-056, PARAM-057
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** MUT-003, MUT-004, MUT-005, MUT-006
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No audit logging exists. No record of who created/modified/deleted claims, policies, or farmers. No tamper-evident storage.

**TARGET_STATE:** Audit logging for all entity mutations with user attribution, before/after values, and immutable storage.

**SECURITY_IMPACT:** MEDIUM
**DATA_INTEGRITY_IMPACT:** HIGH
**INSURANCE_DOMAIN_IMPACT:** CRITICAL
**RELIABILITY_IMPACT:** LOW
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** evidence/09 Section A confirms complete absence of audit logging. Insurance domain requires audit trail for regulatory compliance (claims approval, policy changes, payouts). Without audit logging, fraud detection and dispute resolution are impossible.

**REPOSITORY_EVIDENCE:**
- evidence/09-supporting-verifications.md Section A: Audit logging CONFIRMED_ABSENCE
- evidence/05-domain-lifecycle-evidence.md: No domain event logging
- ANALYSIS-08 Section 15: Audit logging noted absent

**CURRENT_TO_TARGET_GAP:** From zero audit logging to immutable audit trail for all entity mutations.
**IMPLEMENTATION_BOUNDARY:** Add audit_entries table; implement audit middleware; capture before/after values.
**OUT_OF_SCOPE:** Tamper-evident cryptographic chaining; auditor-only access.
**COMPLETION_CRITERIA:** Audit entries created for all entity mutations; user attribution works; entries are immutable.
**VERIFICATION_REQUIRED:** Integration tests verify audit entries created; manual DB inspection confirms immutability.

---

## [ ] BACKEND-CODEX-P4-002 — Centralize HTTP error mapping

**TASK_ID:** BACKEND-CODEX-P4-002
**PRIORITY:** P4
**CATEGORY:** Error Handling (CAT-05)
**RELATED_PARAMETER_IDS:** PARAM-012, PARAM-013
**RELATED_FINDING_IDS:** FINDING-ERR-001, FINDING-ERR-003
**RELATED_ROUTE_IDS:** All 49 routes
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No centralized error handler. Error responses vary by service. Internal error details exposed in HTTP 500 responses. No error classification taxonomy.

**TARGET_STATE:** Centralized error handling middleware with typed error hierarchy. Consistent JSON error responses. No internal details in production errors.

**SECURITY_IMPACT:** MEDIUM
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** HIGH

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 ERR-003 confirms internal error details exposed in HTTP responses. ANALYSIS-09 Section 10 shows inconsistent error shapes. Centralized error handling is foundational for client experience and security (no information leakage).

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 10: ERR-001 through ERR-003
- ANALYSIS-09 Section 10: Error response matrix
- Multiple handler files: c.JSON with raw err.Error()

**CURRENT_TO_TARGET_GAP:** From inline error handling to centralized middleware with typed errors.
**IMPLEMENTATION_BOUNDARY:** Define error types; implement error middleware; map errors to HTTP codes.
**OUT_OF_SCOPE:** Structured logging integration; panic recovery customization.
**COMPLETION_CRITERIA:** All errors return consistent JSON; no internal details leaked; error types mapped correctly.
**VERIFICATION_REQUIRED:** Integration tests for error scenarios; unit tests for error type mapping.

---

## [ ] BACKEND-CODEX-P4-003 — Generate and propagate request IDs

**TASK_ID:** BACKEND-CODEX-P4-003
**PRIORITY:** P4
**CATEGORY:** Application Logging (CAT-16)
**RELATED_PARAMETER_IDS:** PARAM-061
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** All 49 routes
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No request tracing. No correlation ID across services. Logs from different services cannot be correlated.

**TARGET_STATE:** Correlation ID generated per request, propagated via context across all service boundaries, included in all log entries.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** Cross-service debugging is currently impossible. With 4 services sharing a database but no request tracking, production incident response requires guessing which service caused what.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 15: Request tracing absent
- evidence/09-supporting-verifications.md Section B: No correlation ID

**CURRENT_TO_TARGET_GAP:** From zero correlation IDs to request-scoped tracing across services.
**IMPLEMENTATION_BOUNDARY:** Add correlation ID middleware; propagate via context.
**OUT_OF_SCOPE:** Distributed tracing (OpenTelemetry); metrics.
**COMPLETION_CRITERIA:** Each request has unique correlation ID; ID propagated across internal calls; ID in logs.
**VERIFICATION_REQUIRED:** Integration test confirms request ID generation; log inspection shows IDs.

---

## [ ] BACKEND-CODEX-P4-004 — Adopt structured application logging

**TASK_ID:** BACKEND-CODEX-P4-004
**PRIORITY:** P4
**CATEGORY:** Application Logging (CAT-16)
**RELATED_PARAMETER_IDS:** PARAM-058, PARAM-059
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** All logging uses Go's standard log.Printf. No structured fields, no log levels, no JSON output. Production logs contain verbose output indistinguishable from errors.

**TARGET_STATE:** Structured JSON logging with zerolog or zap. Log levels (debug/info/warn/error) used consistently. Configurable minimum log level.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** LOW
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 15 confirms unstructured logging with no levels. Production debugging and incident response require structured logs that can be filtered, searched, and analyzed.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 15: Unstructured logging confirmed
- All service files: log.Printf usage

**CURRENT_TO_TARGET_GAP:** From unstructured log.Printf to structured JSON logging with levels.
**IMPLEMENTATION_BOUNDARY:** Integrate zerolog/zap; replace log.Printf calls; add level configuration.
**OUT_OF_SCOPE:** Log aggregation service; sensitive data redaction.
**COMPLETION_CRITERIA:** All services log structured JSON; log levels used; configurable per environment.
**VERIFICATION_REQUIRED:** Log output format verified; level filtering works.

---

## [ ] BACKEND-CODEX-P4-005 — Add graceful HTTP server shutdown

**TASK_ID:** BACKEND-CODEX-P4-005
**PRIORITY:** P4
**CATEGORY:** Resilience and Fault Tolerance (CAT-18)
**RELATED_PARAMETER_IDS:** PARAM-014
**RELATED_FINDING_IDS:** FINDING-ARCH-003
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Only auth-service has signal handling (uses server.Close(), not Shutdown()). Three services have no shutdown handling at all — router.Run blocks until failure.

**TARGET_STATE:** All four services implement signal handling with server.Shutdown() for in-flight request draining.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** MEDIUM
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 13 confirms no service has verified graceful HTTP shutdown. SERVICE-002 uses Close() (hard close), not Shutdown() (graceful drain). In-flight requests are aborted on service stop, potentially leaving partial writes.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 13: Startup/shutdown per service
- backend/auth-service/cmd/main.go: Uses server.Close(), not Shutdown()
- backend/analytics-service/cmd/main.go: No shutdown
- backend/customer-service/cmd/main.go: No shutdown
- backend/gis-report-service/cmd/main.go: No shutdown

**CURRENT_TO_TARGET_GAP:** From zero graceful shutdown to signal-handled Shutdown in all services.
**IMPLEMENTATION_BOUNDARY:** Add signal.Notify; implement server.Shutdown() with timeout; add to all four services.
**OUT_OF_SCOPE:** Readiness probes; dependency-aware shutdown ordering.
**COMPLETION_CRITERIA:** All services shut down gracefully; in-flight requests complete; SIGTERM/SIGINT handled.
**VERIFICATION_REQUIRED:** Integration tests for shutdown behavior; concurrent request completion during shutdown.

---

## [ ] BACKEND-CODEX-P4-006 — Configure HTTP server timeouts

**TASK_ID:** BACKEND-CODEX-P4-006
**PRIORITY:** P4
**CATEGORY:** Resilience and Fault Tolerance (CAT-18)
**RELATED_PARAMETER_IDS:** PARAM-065
**RELATED_FINDING_IDS:** FINDING-ARCH-005, FINDING-ARCH-006
**RELATED_ROUTE_IDS:** ROUTE-047, ROUTE-048, ROUTE-049
**RELATED_MUTATION_IDS:** MUT-008
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** No HTTP server timeouts configured. GIS binary execution has no timeout (OP-001). No request-level timeout for long-running operations.

**TARGET_STATE:** HTTP server ReadTimeout, WriteTimeout, IdleTimeout configured. Context-based timeout for GIS binary execution.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** CRITICAL
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 OP-001/OP-002 confirm GIS subprocess execution without timeout, allowing indefinite process hangs. ANALYSIS-08 FINDING-ARCH-006 confirms no HTTP server timeouts on any service.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 12: OP-001 through OP-004
- All service cmd/main.go: router.Run with no timeouts
- backend/gis-report-service/internal/services/report_service.go: exec.Command without context

**CURRENT_TO_TARGET_GAP:** From zero HTTP timeouts to configured timeouts on all services.
**IMPLEMENTATION_BOUNDARY:** Configure http.Server timeouts; add context.WithTimeout for GIS execution.
**OUT_OF_SCOPE:** Retry logic; circuit breakers.
**COMPLETION_CRITERIA:** HTTP timeouts configured; GIS execution has timeout; timeout behavior logged.
**VERIFICATION_REQUIRED:** Integration tests for timeout behavior; config timeout values documented.

---

## [ ] BACKEND-CODEX-P4-007 — Add dependency-aware readiness checks

**TASK_ID:** BACKEND-CODEX-P4-007
**PRIORITY:** P4
**CATEGORY:** Health Checks and Service Lifecycle (CAT-29)
**RELATED_PARAMETER_IDS:** PARAM-063
**RELATED_FINDING_IDS:** FINDING-ARCH-007
**RELATED_ROUTE_IDS:** All /health routes
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Basic GET /health endpoints return 200 when process is alive. No readiness checks for dependency availability. Customer-service lacks a health endpoint. No /ready endpoint.

**TARGET_STATE:** Separate liveness (/healthz) and readiness (/ready) endpoints. Readiness checks database connectivity and critical dependencies.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** HIGH
**ARCHITECTURAL_LEVERAGE:** HIGH
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** MEDIUM

**DIFFICULTY:** LOW
**EFFORT:** SMALL
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 16 confirms no readiness probes. Customer-service has no health endpoint (FINDING-ARCH-007). Orchestrator cannot distinguish alive from ready, causing traffic routing to unhealthy instances.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 16: Health/readiness per service
- backend/analytics-service/cmd/main.go: Has /health
- backend/customer-service/cmd/main.go: No health endpoint
- backend/gis-report-service/cmd/main.go: Has /health

**CURRENT_TO_TARGET_GAP:** From basic liveness to separate liveness+readiness with dependency probes.
**IMPLEMENTATION_BOUNDARY:** Add /ready endpoint to each service; add DB connectivity check; add health endpoint to customer-service.
**OUT_OF_SCOPE:** Docker HEALTHCHECK; container orchestration integration.
**COMPLETION_CRITERIA:** All services have /healthz and /ready; readiness reflects DB status; customer-service has health endpoint.
**VERIFICATION_REQUIRED:** Integration tests for health/ready; DB failure causes /ready to return 503.

---

## [ ] BACKEND-CODEX-P5-001 — Add performance testing infrastructure

**TASK_ID:** BACKEND-CODEX-P5-001
**PRIORITY:** P5
**CATEGORY:** Performance Engineering (CAT-23)
**RELATED_PARAMETER_IDS:** PARAM-075
**RELATED_FINDING_IDS:** NONE
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** One benchmark test exists. No load testing tooling. No performance regression detection.

**TARGET_STATE:** Load testing with k6 for critical flows. Performance baselines established. CI performance gates.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** MEDIUM
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** LOW

**WHY_THIS_TASK_EXISTS:** evidence/09 confirms minimal performance testing. Without load testing, the impact of SQLite concurrency changes (P2-004) and auth middleware (P0-001) on latency is unknown.

**REPOSITORY_EVIDENCE:**
- evidence/09-supporting-verifications.md Section B: 1 benchmark test
- ANALYSIS-08 Section 5: No query performance analysis

**CURRENT_TO_TARGET_GAP:** From 1 benchmark to repeatable load testing with baselines.
**IMPLEMENTATION_BOUNDARY:** Add k6 test scripts; establish latency baselines; add to CI.
**OUT_OF_SCOPE:** Profiling; query optimization.
**COMPLETION_CRITERIA:** Load tests run; baselines documented; CI contains performance regression check.
**VERIFICATION_REQUIRED:** Load test passes; baseline thresholds defined.

---

## [ ] BACKEND-CODEX-P5-002 — Configure SQLite indexing strategy

**TASK_ID:** BACKEND-CODEX-P5-002
**PRIORITY:** P5
**CATEGORY:** Database Architecture (CAT-11)
**RELATED_PARAMETER_IDS:** PARAM-040
**RELATED_FINDING_IDS:** INV-SCH-001 through INV-SCH-004
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Primary key indexes exist (automatic in SQLite). No strategic secondary indexes for query patterns. No EXPLAIN QUERY PLAN analysis.

**TARGET_STATE:** Strategic indexes on foreign keys and frequent query patterns. EXPLAIN QUERY PLAN analysis documented. Index usage monitored.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** LOW
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** LOW
**TESTABILITY_LEVERAGE:** LOW
**MAINTAINABILITY_IMPACT:** LOW

**DIFFICULTY:** MEDIUM
**EFFORT:** MEDIUM
**REGRESSION_RISK:** MEDIUM

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 5 reports no secondary index analysis. With all four services querying the shared database, unindexed queries degrade all service performance as data grows.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 5: Missing secondary indexes
- INV-SCH-001 through INV-SCH-004: Schema invariant gaps

**CURRENT_TO_TARGET_GAP:** From automatic PK indexes only to strategic indexing based on query patterns.
**IMPLEMENTATION_BOUNDARY:** Analyze frequent queries; add secondary indexes; document in migration.
**OUT_OF_SCOPE:** Query rewriting; schema changes beyond indexes.
**COMPLETION_CRITERIA:** Secondary indexes added for frequent query patterns; EXPLAIN QUERY PLAN documented.
**VERIFICATION_REQUIRED:** Query plan shows index usage; migration tests verify index creation.

---

## [ ] BACKEND-CODEX-P6-001 — Introduce centralized HTTP error mapping

**TASK_ID:** BACKEND-CODEX-P6-001
**PRIORITY:** P6
**CATEGORY:** Backend Architecture (CAT-01)
**RELATED_PARAMETER_IDS:** PARAM-001, PARAM-042, PARAM-077
**RELATED_FINDING_IDS:** FINDING-ARCH-001, FINDING-ARCH-002
**RELATED_ROUTE_IDS:** NONE
**RELATED_MUTATION_IDS:** NONE
**RELATED_INVARIANT_IDS:** NONE

**CURRENT_STATE:** Four services share a single SQLite database with no inter-service API contracts. Services are coupled at the database level, preventing independent deployment.

**TARGET_STATE:** Per-service database ownership with defined API contracts for cross-service queries. Independent deployment capability.

**SECURITY_IMPACT:** LOW
**DATA_INTEGRITY_IMPACT:** MEDIUM
**INSURANCE_DOMAIN_IMPACT:** LOW
**RELIABILITY_IMPACT:** MEDIUM
**ARCHITECTURAL_LEVERAGE:** CRITICAL
**TESTABILITY_LEVERAGE:** HIGH
**MAINTAINABILITY_IMPACT:** HIGH

**DIFFICULTY:** HIGH
**EFFORT:** LARGE
**REGRESSION_RISK:** HIGH

**WHY_THIS_TASK_EXISTS:** ANALYSIS-08 Section 4 confirms all four services share a single SQLite file. This prevents independent schema evolution, independent deployment, and horizontal scaling. While not blocking current functionality, it is the single largest architectural barrier to future growth.

**REPOSITORY_EVIDENCE:**
- ANALYSIS-08 Section 2: Architecture classification as MULTIPLE BACKEND SERVICES with shared DB
- ANALYSIS-08 Section 4: Table access matrix showing shared read access
- evidence/00-evidence-manifest.md: Service entrypoints with shared DB path

**CURRENT_TO_TARGET_GAP:** From shared SQLite to independent data ownership with API boundaries.
**IMPLEMENTATION_BOUNDARY:** Extract shared DB dependencies; introduce HTTP/gRPC for cross-service queries.
**OUT_OF_SCOPE:** Full microservice migration; service mesh; container orchestration.
**COMPLETION_CRITERIA:** Each service owns its data; cross-service queries use API calls; independent deployment possible.
**VERIFICATION_REQUIRED:** Integration tests verify cross-service data access via API; no direct DB cross-service queries remain.
