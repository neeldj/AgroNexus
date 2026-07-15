# Detailed Backend Audit

### PARAMETER: Separation of Concerns

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-ARCH-001                                                                                  |
| Category        | Backend Architecture                                                                            |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 2                                                                                               |
| Target Score    | 4                                                                                               |
| Gap             | 2                                                                                               |
| Status          | WEAK                                                                                            |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `backend/customer-service/internal/services/policy_service.go:PolicyService` — Service injects `*sql.DB` directly rather than a repository interface.
* `backend/customer-service/internal/handlers/policy_handler.go:PolicyHandler` — Handler correctly separates from service logic, but data access leaks into the service domain.

**Files inspected:**

* `backend/customer-service/internal/services/policy_service.go`
* `backend/customer-service/internal/handlers/policy_handler.go`

**Current implementation:**
The architecture splits Handlers and Services, but lacks a Repository Layer. Services interact directly with raw SQL strings and `*sql.DB` connections.

**Why this score:**
While some separation exists (Handlers vs Services), the absence of a Data Access / Repository layer violates dependency inversion, tightly coupling business logic to SQLite syntax and preventing true unit testing of services via mocking.

**What is missing:**
A distinct repository interface layer isolating database logic from business domain logic.

**Recommended action:**
Extract SQL queries into distinct Repository structs. Inject Repository interfaces into Services.

**Dependencies:**

* NONE

**Estimated complexity:**
MEDIUM

### PARAMETER: Backend Authorization (IDOR/BOLA Prevention)

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-AUTHZ-001                                                                                 |
| Category        | Authorization and Access Control                                                                |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 1                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 4                                                                                               |
| Status          | CRITICAL                                                                                        |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | CRITICAL                                                                                        |

**Evidence:**

* `backend/customer-service/internal/handlers/policy_handler.go:GetPolicies` — Relies entirely on `farmerId := c.Query("farmerId")` without JWT token ownership validation.
* `backend/customer-service/internal/handlers/policy_handler.go:GetPolicy` — Uses `id := c.Param("id")` and returns the resource directly without checking if it belongs to the logged-in user.
* `backend/customer-service/cmd/main.go:main` — Does not mount any JWT middleware for `/api/customer` routes.

**Files inspected:**

* `backend/customer-service/internal/handlers/policy_handler.go`
* `backend/customer-service/cmd/main.go`

**Current implementation:**
The customer service completely lacks endpoint protection and resource ownership validation. It blindly trusts query parameters and path IDs.

**Why this score:**
Any user can query any other user's policies, claims, or personal information by changing the IDs in the URL. This is a severe Insecure Direct Object Reference (IDOR) vulnerability.

**What is missing:**
JWT Middleware on all private routes, and explicit Resource Ownership validation in the handlers or services.

**Recommended action:**
Implement centralized JWT validation middleware in customer-service. Enforce that the requested resource belongs to the `user_id` stored in the JWT context.

**Dependencies:**

* PARAM-AUTHN-001

**Estimated complexity:**
MEDIUM

### PARAMETER: JWT Validation and Architecture

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-AUTHN-001                                                                                 |
| Category        | Authentication                                                                                  |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 2                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 3                                                                                               |
| Status          | WEAK                                                                                            |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `backend/auth-service/internal/services/auth_service.go:ValidateToken` — Parses standard claims but does not enforce `iss` (Issuer) or `aud` (Audience).
* `backend/auth-service/internal/services/auth_service.go:RefreshAccessToken` — Token is validated against database, but the existing refresh token is reused rather than rotated.

**Files inspected:**

* `backend/auth-service/internal/services/auth_service.go`
* `backend/auth-service/internal/middleware/jwt_middleware.go`

**Current implementation:**
Basic JWT validation exists in auth-service, parsing `exp` and `iat`. Missing critical security claims (Issuer, Audience, Subject). Refresh tokens are persistent and reused upon token refresh.

**Why this score:**
Reusing refresh tokens indefinitely increases the window of compromise if a token is stolen. Missing Issuer/Audience validations opens the system up to token confusion attacks.

**What is missing:**
Refresh token rotation, token reuse detection, Issuer validation, and Audience validation.

**Recommended action:**
Implement Refresh Token Rotation (issue a new refresh token and invalidate the old one upon use). Add `iss` and `aud` claim validation.

**Dependencies:**

* NONE

**Estimated complexity:**
MEDIUM

### PARAMETER: Secure OTP Randomness and Storage

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-OTP-001                                                                                   |
| Category        | OTP and MFA Security                                                                            |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 1                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 4                                                                                               |
| Status          | CRITICAL                                                                                        |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `database/migrations/002_create_otps.sql` — `code TEXT NOT NULL`.
* `backend/auth-service/internal/services/auth_service.go:GenerateOTP` — Plaintext `code` is inserted directly into the database.

**Files inspected:**

* `database/migrations/002_create_otps.sql`
* `backend/auth-service/internal/services/auth_service.go`

**Current implementation:**
6-digit OTP codes are stored in plain text in the database.

**Why this score:**
Storing OTPs in plaintext is identical to storing passwords in plaintext. Anyone with database access can bypass 2FA for any user.

**What is missing:**
Cryptographic hashing of OTP values before persistence.

**Recommended action:**
Hash OTP codes using bcrypt before storing them in the database, and use `bcrypt.CompareHashAndPassword` during verification.

**Dependencies:**

* NONE

**Estimated complexity:**
EASY

### PARAMETER: OTP Single-Use and Brute-Force Prevention

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-OTP-002                                                                                   |
| Category        | OTP and MFA Security                                                                            |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 1                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 4                                                                                               |
| Status          | CRITICAL                                                                                        |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `backend/auth-service/internal/services/auth_service.go:VerifyOTP` — The OTP is only marked as used `UPDATE otps SET used = true` *after* a successful code match. A failed attempt does not invalidate the token.

**Files inspected:**

* `backend/auth-service/internal/services/auth_service.go`

**Current implementation:**
OTP verification fails silently on a bad guess, leaving the OTP valid and active for the remainder of its 5-minute lifespan.

**Why this score:**
This allows an attacker to script unlimited guesses (brute force) against a user's 6-digit OTP within the 5-minute window. Rate limiting is also completely absent.

**What is missing:**
Attempt limits (e.g. max 3 attempts) or strict single-use semantics (invalidating the OTP on the first incorrect guess), combined with API rate limiting.

**Recommended action:**
Implement an attempt counter in the `otps` table. Lock or invalidate the OTP after 3 failed attempts. Add IP and User-level rate limiting on the `/verify-otp` route.

**Dependencies:**

* NONE

**Estimated complexity:**
MEDIUM

### PARAMETER: Transaction Boundaries and Data Consistency

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-DB-001                                                                                    |
| Category        | Transactions and Data Consistency                                                               |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 1                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 4                                                                                               |
| Status          | CRITICAL                                                                                        |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `backend/shared/database/connection.go:Begin` — Transaction support exists in the database wrapper.
* `backend/customer-service/internal/services/*.go` — No usage of `tx.Begin()` found across the entire application domain layer.

**Files inspected:**

* `backend/shared/database/connection.go`
* `backend/customer-service/internal/services/policy_service.go`
* `backend/customer-service/internal/services/claim_service.go`

**Current implementation:**
The application does not use SQL transactions for business operations.

**Why this score:**
Any operation requiring multiple writes (e.g., creating a claim and uploading claim documents, or updating a farmer profile and logging an audit event) is susceptible to partial failure, leading to orphaned records and corrupt system state.

**What is missing:**
Atomic transaction boundaries wrapped around multi-step mutation logic.

**Recommended action:**
Inject transactional context into the repository layer. Ensure business operations spanning multiple table inserts/updates are wrapped in `BEGIN`, `COMMIT`, and `ROLLBACK` blocks.

**Dependencies:**

* PARAM-ARCH-001

**Estimated complexity:**
HARD

### PARAMETER: Server-Side Input Validation

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-API-001                                                                                   |
| Category        | API Design                                                                                      |
| Suitability     | HIGHLY RECOMMENDED                                                                              |
| Current Score   | 3                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 2                                                                                               |
| Status          | ACCEPTABLE                                                                                      |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | MEDIUM                                                                                          |

**Evidence:**

* `backend/auth-service/internal/models/user.go` — Uses `binding:"required,email"`, `binding:"required,min=8"`.
* `backend/customer-service/internal/models/policy.go` — Uses `binding:"required"`.

**Files inspected:**

* `backend/auth-service/internal/models/user.go`
* `backend/customer-service/internal/models/policy.go`

**Current implementation:**
Basic Gin structural binding is utilized for verifying the presence of required fields and basic formats.

**Why this score:**
Acceptable foundational validation, but domain-specific constraints (e.g. valid Date ranges, valid Status transitions, cross-field rules) are missing or manually coded. The score reflects strong baseline use of Gin's validator, but missing deeper layer validation.

**What is missing:**
Custom validator rules for business constraints (like valid Policy Types or strictly UTC dates).

**Recommended action:**
Extend Gin structural validation with custom tags for domain specific requirements, and enforce strict date formats.

**Dependencies:**

* NONE

**Estimated complexity:**
EASY

### PARAMETER: Audit Logging

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-OBS-001                                                                                   |
| Category        | Audit Logging                                                                                   |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 0                                                                                               |
| Target Score    | 4                                                                                               |
| Gap             | 4                                                                                               |
| Status          | MISSING                                                                                         |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | HIGH                                                                                            |

**Evidence:**

* `database/migrations/*` — No audit tables present.
* `backend/customer-service/*` — No tracking of actor actions during mutation requests.

**Files inspected:**

* `database/migrations/`
* `backend/customer-service/`

**Current implementation:**
The system relies exclusively on basic `updated_at` timestamps for tracking state changes.

**Why this score:**
For an insurance backend, a history of who altered a policy, when it was altered, and what the previous state was, is legally and operationally critical. The complete lack of audit trails is a severe deficiency.

**What is missing:**
An immutable audit log tracking Actor, Action, Resource, Timestamp, and Before/After states.

**Recommended action:**
Introduce an `audit_events` table and a centralized logging mechanism/middleware to record all mutable actions (POST, PUT, DELETE) executed against critical resources (policies, claims).

**Dependencies:**

* PARAM-DB-001

**Estimated complexity:**
MEDIUM

### PARAMETER: Structured Application Logging

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-OBS-002                                                                                   |
| Category        | Application Logging                                                                             |
| Suitability     | HIGHLY RECOMMENDED                                                                              |
| Current Score   | 1                                                                                               |
| Target Score    | 4                                                                                               |
| Gap             | 3                                                                                               |
| Status          | WEAK                                                                                            |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | MEDIUM                                                                                          |

**Evidence:**

* `backend/auth-service/internal/handlers/auth_handler.go:44` — Uses `log.Printf("❌ Authentication failed: %v", err)`.
* `backend/shared/database/connection.go:109` — Uses `log.Printf(...)`.

**Files inspected:**

* `backend/auth-service/internal/handlers/auth_handler.go`
* `backend/shared/database/connection.go`

**Current implementation:**
The system uses Go's standard library `log` package to output unstructured, console-friendly text logs.

**Why this score:**
Unstructured logs are difficult to index, query, or monitor in modern log aggregation systems. Missing Correlation IDs makes distributed tracing across the 4 services impossible.

**What is missing:**
JSON structured logging and Request/Correlation ID propagation.

**Recommended action:**
Adopt a structured logging framework like `zap` or `zerolog`. Implement a middleware to generate and inject correlation IDs into log contexts for every incoming request.

**Dependencies:**

* NONE

**Estimated complexity:**
EASY

### PARAMETER: Parameterized Queries and SQL Injection

| Field           | Result                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------- |
| Parameter ID    | PARAM-SEC-001                                                                                   |
| Category        | Application Security                                                                            |
| Suitability     | CRITICAL                                                                                        |
| Current Score   | 4                                                                                               |
| Target Score    | 5                                                                                               |
| Gap             | 1                                                                                               |
| Status          | STRONG                                                                                          |
| Confidence      | HIGH                                                                                            |
| Risk If Ignored | NONE                                                                                            |

**Evidence:**

* `backend/auth-service/internal/services/auth_service.go:GenerateOTP` — Uses `as.db.Exec("INSERT INTO otps ... VALUES (?, ?, ...)", ...)` preventing injection.
* `backend/shared/database/connection_test.go` — Uses `db.QueryRow("SELECT id FROM ... WHERE id = ?", id)`.

**Files inspected:**

* `backend/auth-service/internal/services/auth_service.go`

**Current implementation:**
The backend consistently utilizes Go's `database/sql` parameterized query features (`?` placeholders).

**Why this score:**
This is the correct approach to prevent SQL injection. It scores 4 instead of 5 because there is no static analysis enforcement to prevent regressions, but the current state is fundamentally secure.

**What is missing:**
Static analysis rules enforcing parameterized query usage.

**Recommended action:**
Maintain current practices. Add automated code scanning (e.g. `gosec`) to CI pipelines to guarantee ongoing compliance.

**Dependencies:**

* NONE

**Estimated complexity:**
EASY
