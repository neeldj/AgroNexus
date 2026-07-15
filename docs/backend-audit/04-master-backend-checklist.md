# Master Backend Improvement Checklist

## [ ] BACKEND-P0-001 — Enforce Resource Ownership (IDOR Prevention)

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P0                                                                    |
| Category               | Authorization and Access Control                                      |
| Related Parameter IDs  | PARAM-AUTHZ-001                                                       |
| Current Score          | 1                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | CRITICAL                                                              |
| Difficulty             | MEDIUM                                                                |
| Effort                 | MEDIUM                                                                |
| Security Impact        | CRITICAL                                                              |
| Data Integrity Impact  | CRITICAL                                                              |
| Reliability Impact     | NONE                                                                  |
| Maintainability Impact | MEDIUM                                                                |

**Why it matters:**
Without resource ownership checks, an attacker or malicious user can read, modify, or cancel policies and claims belonging to other farmers simply by changing IDs in the API requests. This constitutes a severe Insecure Direct Object Reference (IDOR/BOLA) vulnerability that instantly compromises tenant isolation.

**Exact project problem:**
`GetPolicies` and `GetPolicy` handlers blindly extract `farmerId` from query parameters and `id` from path variables without cross-referencing ownership against the currently authenticated token subject.

**Evidence:**

* `backend/customer-service/internal/handlers/policy_handler.go:GetPolicies` — Trusts `farmerId` query parameter directly.
* `backend/customer-service/internal/handlers/policy_handler.go:GetPolicy` — Trusts path `id` directly.

**Affected components:**

* customer-service handlers
* gis-report-service handlers

**Prerequisites:**

* BACKEND-P1-001

**Dependent tasks:**

* NONE

**Recommended implementation position:**
2

**Completion criteria:**

* [ ] Handler uses JWT context `user_id` instead of query parameter for identification.
* [ ] Ownership checks explicitly confirm resource `farmer_id` matches JWT `user_id` before returning details.
* [ ] Underwriter and Admin routes employ strict RBAC middleware.

**Recommended verification:**

* Integration tests attempting to access Policy A using a JWT minted for Farmer B must fail with 403 Forbidden.

## [ ] BACKEND-P0-002 — Add Cryptographic Hashing to OTP Storage

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P0                                                                    |
| Category               | OTP and MFA Security                                                  |
| Related Parameter IDs  | PARAM-OTP-001                                                         |
| Current Score          | 1                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | CRITICAL                                                              |
| Difficulty             | EASY                                                                  |
| Effort                 | SMALL                                                                 |
| Security Impact        | CRITICAL                                                              |
| Data Integrity Impact  | NONE                                                                  |
| Reliability Impact     | NONE                                                                  |
| Maintainability Impact | LOW                                                                   |

**Why it matters:**
OTPs provide a second layer of authentication, but if they are stored in plaintext, anyone with database access (or exploiting a separate database read vulnerability) can read the active 6-digit pin and instantly bypass 2FA authentication for any victim.

**Exact project problem:**
The generated OTP code is inserted as a plain string into the `otps` table.

**Evidence:**

* `database/migrations/002_create_otps.sql` — Plaintext text field for code.
* `backend/auth-service/internal/services/auth_service.go:GenerateOTP` — Direct insert of plaintext string.

**Affected components:**

* auth-service

**Prerequisites:**

* NONE

**Dependent tasks:**

* NONE

**Recommended implementation position:**
3

**Completion criteria:**

* [ ] OTP codes are hashed via bcrypt prior to DB insertion.
* [ ] Verification utilizes `bcrypt.CompareHashAndPassword`.

**Recommended verification:**

* Database inspection ensuring `otps.code` contains a bcrypt hash, not a 6-digit number.

## [ ] BACKEND-P0-003 — Enforce OTP Single-Use and Rate Limiting

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P0                                                                    |
| Category               | OTP and MFA Security                                                  |
| Related Parameter IDs  | PARAM-OTP-002                                                         |
| Current Score          | 1                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | CRITICAL                                                              |
| Difficulty             | MEDIUM                                                                |
| Effort                 | MEDIUM                                                                |
| Security Impact        | CRITICAL                                                              |
| Data Integrity Impact  | NONE                                                                  |
| Reliability Impact     | NONE                                                                  |
| Maintainability Impact | LOW                                                                   |

**Why it matters:**
Six-digit numeric OTPs possess a small keyspace (1,000,000 possibilities). Without single-use invalidation on failed guesses or strict rate limiting, an attacker can trivially brute-force the correct code within the 5-minute validity window.

**Exact project problem:**
The verification handler leaves the OTP valid if a guess is incorrect, only marking it used upon a successful match.

**Evidence:**

* `backend/auth-service/internal/services/auth_service.go:VerifyOTP` — `UPDATE otps SET used = true` occurs after successful matching logic.

**Affected components:**

* auth-service

**Prerequisites:**

* NONE

**Dependent tasks:**

* NONE

**Recommended implementation position:**
4

**Completion criteria:**

* [ ] Failed attempts are tracked in the database or cache.
* [ ] The OTP is permanently invalidated after 3 failed attempts.
* [ ] IP and User rate limiting is enforced on the `/verify-otp` route.

**Recommended verification:**

* Security testing verifying 429 Too Many Requests or automatic OTP invalidation upon the 4th incorrect guess.

## [ ] BACKEND-P1-001 — Secure APIs with JWT Middleware

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P1                                                                    |
| Category               | Authentication                                                        |
| Related Parameter IDs  | PARAM-AUTHN-001                                                       |
| Current Score          | 2                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | CRITICAL                                                              |
| Difficulty             | EASY                                                                  |
| Effort                 | MEDIUM                                                                |
| Security Impact        | CRITICAL                                                              |
| Data Integrity Impact  | HIGH                                                                  |
| Reliability Impact     | NONE                                                                  |
| Maintainability Impact | HIGH                                                                  |

**Why it matters:**
An unauthenticated API gateway exposes the core business domain logic and user data directly to the public internet, rendering all internal application protections moot.

**Exact project problem:**
The `customer-service`, `gis-report-service`, and `analytics-service` fail to employ any authentication middleware on their exposed HTTP handlers.

**Evidence:**

* `backend/customer-service/cmd/main.go:main` — Missing `router.Use(jwtMiddleware)` across API groups.

**Affected components:**

* customer-service
* gis-report-service
* analytics-service

**Prerequisites:**

* NONE

**Dependent tasks:**

* BACKEND-P0-001

**Recommended implementation position:**
1

**Completion criteria:**

* [ ] Shared JWT middleware is extracted and imported by all services.
* [ ] All private API routes return 401 Unauthorized if a valid token is missing.

**Recommended verification:**

* Curl request to `/api/customer/policies` without headers returns 401.

## [ ] BACKEND-P1-002 — Implement Refresh Token Rotation

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P1                                                                    |
| Category               | Authentication                                                        |
| Related Parameter IDs  | PARAM-AUTHN-001                                                       |
| Current Score          | 2                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | HIGHLY RECOMMENDED                                                    |
| Difficulty             | MEDIUM                                                                |
| Effort                 | MEDIUM                                                                |
| Security Impact        | HIGH                                                                  |
| Data Integrity Impact  | NONE                                                                  |
| Reliability Impact     | NONE                                                                  |
| Maintainability Impact | LOW                                                                   |

**Why it matters:**
Long-lived persistent refresh tokens become permanent backdoors if stolen. Refresh token rotation guarantees that a token is invalidated immediately upon use, and detects theft if an older token is presented.

**Exact project problem:**
`RefreshAccessToken` returns the exact same refresh token string, extending its life without cycling the credential.

**Evidence:**

* `backend/auth-service/internal/services/auth_service.go:RefreshAccessToken` — Token is reused on refresh.

**Affected components:**

* auth-service

**Prerequisites:**

* NONE

**Dependent tasks:**

* NONE

**Recommended implementation position:**
5

**Completion criteria:**

* [ ] Refreshing a token generates a new refresh token.
* [ ] The old refresh token is marked as revoked in the database.
* [ ] Reusing a revoked token triggers a revocation of all tokens in the token family.

**Recommended verification:**

* API testing verifying a second use of an already used refresh token deletes all active sessions for that user.

## [ ] BACKEND-P1-003 — Extract Data Access into Repository Layer

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P1                                                                    |
| Category               | Backend Architecture                                                  |
| Related Parameter IDs  | PARAM-ARCH-001                                                        |
| Current Score          | 2                                                                     |
| Target Score           | 4                                                                     |
| Suitability            | HIGHLY RECOMMENDED                                                    |
| Difficulty             | HARD                                                                  |
| Effort                 | LARGE                                                                 |
| Security Impact        | LOW                                                                   |
| Data Integrity Impact  | LOW                                                                   |
| Reliability Impact     | MEDIUM                                                                |
| Maintainability Impact | CRITICAL                                                              |

**Why it matters:**
Mixing SQL strings and `*sql.DB` access directly inside domain services prevents robust unit testing (as SQLite must be spun up) and makes future migrations (e.g., to PostgreSQL) exceptionally painful.

**Exact project problem:**
Services directly inject and query the SQLite database instead of depending on an abstract repository interface.

**Evidence:**

* `backend/customer-service/internal/services/policy_service.go:PolicyService` — `db *sql.DB` is a struct property.

**Affected components:**

* customer-service
* auth-service
* gis-report-service

**Prerequisites:**

* NONE

**Dependent tasks:**

* BACKEND-P2-001

**Recommended implementation position:**
6

**Completion criteria:**

* [ ] Repository interfaces defined for `PolicyRepository`, `ClaimRepository`, etc.
* [ ] SQLite implementations cleanly extracted into separate structs.
* [ ] Services solely rely on interfaces.

**Recommended verification:**

* Code inspection verifying no SQL queries exist in `_service.go` files.

## [ ] BACKEND-P2-001 — Implement Transaction Boundaries

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P2                                                                    |
| Category               | Transactions and Data Consistency                                     |
| Related Parameter IDs  | PARAM-DB-001                                                          |
| Current Score          | 1                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | CRITICAL                                                              |
| Difficulty             | HARD                                                                  |
| Effort                 | LARGE                                                                 |
| Security Impact        | LOW                                                                   |
| Data Integrity Impact  | CRITICAL                                                              |
| Reliability Impact     | HIGH                                                                  |
| Maintainability Impact | HIGH                                                                  |

**Why it matters:**
Without ACID transaction boundaries, complex domain operations like "Approve Policy Change Request" (which requires updating a request table, updating a policy table, and generating a notification) will leave the database corrupt if it crashes midway through.

**Exact project problem:**
No `tx.Begin()` boundaries are defined in the service layer for composite write operations.

**Evidence:**

* `backend/customer-service/internal/services/policy_service.go` — Lacks transaction management.

**Affected components:**

* customer-service

**Prerequisites:**

* BACKEND-P1-003

**Dependent tasks:**

* NONE

**Recommended implementation position:**
7

**Completion criteria:**

* [ ] Transaction context propagation is added to the repository layer.
* [ ] Multi-write operations use `BEGIN`, `COMMIT`, and `ROLLBACK`.

**Recommended verification:**

* Unit tests triggering a failure on the second step of a multi-write process and verifying the first write was successfully rolled back.

## [ ] BACKEND-P3-001 — Enhance Server-Side Validation

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P3                                                                    |
| Category               | API Design                                                            |
| Related Parameter IDs  | PARAM-API-001                                                         |
| Current Score          | 3                                                                     |
| Target Score           | 5                                                                     |
| Suitability            | RECOMMENDED                                                           |
| Difficulty             | EASY                                                                  |
| Effort                 | MEDIUM                                                                |
| Security Impact        | MEDIUM                                                                |
| Data Integrity Impact  | HIGH                                                                  |
| Reliability Impact     | LOW                                                                   |
| Maintainability Impact | MEDIUM                                                                |

**Why it matters:**
Relying solely on structural string validation allows logically flawed data into the database (e.g., negative coverage amounts, expired end dates, invalid crop statuses).

**Exact project problem:**
Gin binding validator enforces presence, but not business logic or domain constraints.

**Evidence:**

* `backend/customer-service/internal/models/policy.go` — Uses generic `binding:"required"` for amounts and dates.

**Affected components:**

* All request DTOs

**Prerequisites:**

* NONE

**Dependent tasks:**

* NONE

**Recommended implementation position:**
8

**Completion criteria:**

* [ ] Custom Gin validators added for dates (`start_date < end_date`).
* [ ] Custom validators added for enums and positive floats.

**Recommended verification:**

* API testing verifying HTTP 400 Bad Request on mathematically impossible coverage amounts.

## [ ] BACKEND-P4-001 — Implement Immutable Audit Logging

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P4                                                                    |
| Category               | Audit Logging                                                         |
| Related Parameter IDs  | PARAM-OBS-001                                                         |
| Current Score          | 0                                                                     |
| Target Score           | 4                                                                     |
| Suitability            | HIGHLY RECOMMENDED                                                    |
| Difficulty             | MEDIUM                                                                |
| Effort                 | MEDIUM                                                                |
| Security Impact        | HIGH                                                                  |
| Data Integrity Impact  | HIGH                                                                  |
| Reliability Impact     | LOW                                                                   |
| Maintainability Impact | MEDIUM                                                                |

**Why it matters:**
Financial and insurance applications legally require a tamper-evident log of who made which changes and when, especially when underwriting decisions are altered or claims are approved.

**Exact project problem:**
No tracking of resource changes exists beyond a generic `updated_at` timestamp.

**Evidence:**

* `database/migrations/` — Absence of audit tables.

**Affected components:**

* customer-service database schema
* customer-service handlers/services

**Prerequisites:**

* BACKEND-P2-001

**Dependent tasks:**

* NONE

**Recommended implementation position:**
9

**Completion criteria:**

* [ ] `audit_logs` table created.
* [ ] All mutating handlers log the Actor ID, Action Type, Resource ID, and JSON Before/After states.

**Recommended verification:**

* Database inspection ensuring successful logging of a policy update.

## [ ] BACKEND-P4-002 — Adopt Structured JSON Logging and Tracing

| Field                  | Result                                                                |
| ---------------------- | --------------------------------------------------------------------- |
| Priority               | P4                                                                    |
| Category               | Application Logging                                                   |
| Related Parameter IDs  | PARAM-OBS-002                                                         |
| Current Score          | 1                                                                     |
| Target Score           | 4                                                                     |
| Suitability            | RECOMMENDED                                                           |
| Difficulty             | EASY                                                                  |
| Effort                 | LARGE                                                                 |
| Security Impact        | LOW                                                                   |
| Data Integrity Impact  | LOW                                                                   |
| Reliability Impact     | HIGH                                                                  |
| Maintainability Impact | HIGH                                                                  |

**Why it matters:**
Microservices cannot be debugged effectively without correlation IDs linking requests across service boundaries and structured logs that can be ingested by monitoring systems.

**Exact project problem:**
`log.Printf` is used exclusively, dropping rich context and making parsing impossible.

**Evidence:**

* `backend/auth-service/internal/handlers/auth_handler.go` — `log.Printf("❌ Authentication failed: %v", err)`.

**Affected components:**

* All services

**Prerequisites:**

* NONE

**Dependent tasks:**

* NONE

**Recommended implementation position:**
10

**Completion criteria:**

* [ ] Replace `log` with a structured logger (`zap` or `zerolog`).
* [ ] Add Correlation-ID extraction/injection middleware to all routes.

**Recommended verification:**

* Review console output to verify JSON lines containing `trace_id` and structured keys.
