# Pass 5 � Full Parameter Audit

## Metadata

| Field | Value |
|-------|-------|
| **Audit Pass** | Pass 5 � Parameter-Level Maturity Scoring |
| **Total Parameters** | 121 |
| **Scoring Categories** | 34 scored + 6 N/A |
| **Evidence Baseline** | Canonical artifacts: 00-evidence-manifest.md, 04-input-validation-matrix.md, 05-domain-lifecycle-evidence.md, 06-testing-code-quality-evidence.md, 07-container-quality-evidence.md, 08-data-privacy-evidence.md, 09-supporting-verifications.md; Analysis artifacts: 08-architecture-data-reliability-analysis.md, 09-api-contract-integration-analysis.md, 10-pass-5a-evidence-coverage-reconciliation.md |
| **Validation Artifacts** | pass-5a-validation.md, pass-5b-validation.md |
| **Corrections Applied** | CORRECTION-P5A-CONSISTENCY-001, CORRECTION-P5B-CONSISTENCY-001, CORRECTION-P5B-CONSISTENCY-002; Pass 5A source-truth corrections: CORRECTION-P5-SCORE-001 (PARAM-021), CORRECTION-P5-SCORE-002 (PARAM-089) |
| **Score Range** | 0 � 5 (N/A for non-justified categories) |
| **Confidence Classification** | HIGH, MEDIUM, LOW |
| **Date** | 2026-07-13 |

## Parameter Format Legend

Each parameter entry contains:

- **PARAMETER_ID**: Unique parameter identifier
- **CATEGORY_ID / CATEGORY_NAME**: Category taxonomy mapping
- **SUITABILITY**: Whether the parameter is scored (score) or marked N/A
- **CURRENT_SCORE**: 0�5 or N/A or NOT VERIFIED
- **TARGET_SCORE**: Desired maturity level
- **GAP**: TARGET_SCORE � CURRENT_SCORE (or N/A)
- **STATUS**: open / closed / na
- **CONFIDENCE**: HIGH / MEDIUM / LOW
- **RISK_IF_IGNORED**: Concise risk statement
- **EVIDENCE**: Source artifact references
- **RELATED_ROUTES**: Route ID references
- **RELATED_MUTATIONS**: Mutation ID references
- **RELATED_FINDINGS**: Finding ID references
- **CURRENT_IMPLEMENTATION**: Summary of how it stands today (~100w)
- **WHY_THIS_SCORE**: Justification for the current score (~100w)
- **MISSING_CAPABILITIES**: Specific gaps
- **RECOMMENDED_DIRECTION**: Path to target (~100w)
- **DEPENDENCIES**: Hard prerequisites for improvement


## PARAM-001: Service Boundary Clarity

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-001 |
| **CATEGORY_ID** | CAT-01 |
| **CATEGORY_NAME** | Backend Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Ambiguous service boundaries cause cross-service data coupling and make independent deployment or scaling impossible |
| **EVIDENCE** | ANALYSIS-08 Section 2: 4-service architecture; Section 4: shared SQLite coupling; evidence/00-evidence-manifest.md: service entrypoints |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | FINDING-ARCH-001, FINDING-ARCH-002 |

**CURRENT_IMPLEMENTATION**: Four Go service executables (analytics, auth, customer, gis-report) each with its own cmd/main.go and shared go.mod. Services communicate indirectly through a shared SQLite database rather than through defined API contracts. The customer-service owns the core tables (claims, policies, farmers); other services read the same SQLite file directly. This architectural coupling means a schema change in customer-service can break analytics or gis-report without any compile-time detection.

**WHY_THIS_SCORE**: The decomposition into separate binaries demonstrates intentional separation of concerns, which justifies a baseline 3. However, the shared-SQLite coupling documented in ANALYSIS-08 Section 4 prevents reaching 4. There is no inter-service communication contract, no API gateway, and no service mesh. Score 3 reflects a system that has been decomposed at the process level but not at the data-coupling level.

**MISSING_CAPABILITIES**: Defined inter-service API contracts; independent data stores per service; schema versioning across services; service-level integration tests; deployment isolation.

**RECOMMENDED_DIRECTION**: Extract shared database access behind service-internal repositories, then introduce HTTP or gRPC boundaries for cross-service queries. Deploy each service in isolation with its own SQLite instance and replicate only necessary data via API calls.

**DEPENDENCIES**: HARD: CAT-03 (API Design) for contract-first approach; CAT-11 (Database Architecture) for per-service data ownership.

## PARAM-002: Layer Separation and Dependency Direction

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-002 |
| **CATEGORY_ID** | CAT-01 |
| **CATEGORY_NAME** | Backend Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Direct handler-to-repository imports create tight coupling and prevent testability through interface mocking |
| **EVIDENCE** | ANALYSIS-08 Section 3; evidence/00-evidence-manifest.md |
| **RELATED_ROUTES** | Customer routes ROUTE-013 through ROUTE-039 |
| **RELATED_MUTATIONS** | MUT-003, MUT-004 |
| **RELATED_FINDINGS** | FINDING-ARCH-003 |

**CURRENT_IMPLEMENTATION**: Services follow handler -> service -> repository pattern generally. Some handlers directly call repositories or access global DB handles. No enforced dependency inversion. ANALYSIS-08 confirms layer violations in customer-service where handler packages import repository packages directly rather than through interfaces.

**WHY_THIS_SCORE**: Established layering pattern (3) but enforcement gaps prevent score 4. Direct repository imports create tight coupling to implementation. The use of global DB handles in handlers makes unit testing harder and creates implicit dependencies on the database layer at compile time.

**MISSING_CAPABILITIES**: Interface-based dependency injection; linter-enforced layer rules; dependency graph validation in CI.

**RECOMMENDED_DIRECTION**: Introduce repository interfaces in handler packages; wire via constructor injection; add go-kis-fvw dependency check in CI to enforce layer boundaries.

**DEPENDENCIES**: HARD: CAT-31 (Code Quality) for lint rules and CI enforcement.

## PARAM-003: Architecture Documentation Accuracy

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-003 |
| **CATEGORY_ID** | CAT-01 |
| **CATEGORY_NAME** | Backend Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Undocumented architecture degrades over time as tribal knowledge is lost; new contributors cannot reason about system design |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section F; ANALYSIS-08 Section 2 |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-ARCH-004 |

**CURRENT_IMPLEMENTATION**: No formal architecture documentation exists beyond audit artifacts. No C4 diagrams, no ADRs, no architecture decision records. The evidence manifest serves as partial documentation but was created during audit, not during development. The only system-level understanding requires reading all four service main.go files and tracing route registrations.

**WHY_THIS_SCORE**: Some implicit architecture knowledge exists in code structure but is not documented externally. Score 2 reflects undocumented architecture that relies on code-as-truth without any written guidance for new team members or deployment operators.

**MISSING_CAPABILITIES**: C4 model diagrams; ADRs for key decisions (service decomposition, SQLite choice, shared DB); deployment architecture docs.

**RECOMMENDED_DIRECTION**: Create lightweight ADRs for each architectural decision; maintain C4 context and container diagrams in repo. Start with a system-context diagram showing services, external integrations, and data flows.

**DEPENDENCIES**: HARD: CAT-36 (Documentation).

## PARAM-004: Module Boundary Integrity

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-004 |
| **CATEGORY_ID** | CAT-02 |
| **CATEGORY_NAME** | Project Structure and Code Organization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Cross-module type sharing through shared/ creates implicit coupling that can lead to circular dependencies at scale |
| **EVIDENCE** | evidence/00-evidence-manifest.md; ANALYSIS-08 Section 2 |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | MUT-001, MUT-002 |
| **RELATED_FINDINGS** | FINDING-ARCH-005 |

**CURRENT_IMPLEMENTATION**: Five Go modules exist (shared, auth-service, customer-service, analytics-service, gis-report-service). Shared module contains common types used across services. Module boundaries prevent circular dependencies at compile time. Customer-service holds most domain types. Shared module includes DTOs and utility types.

**WHY_THIS_SCORE**: Module structure follows standard Go monorepo conventions (3). Cross-module type sharing through shared/ creates implicit coupling but is compile-safe. Score 4 would require domain-oriented module organization with explicit bounded contexts.

**MISSING_CAPABILITIES**: Domain-oriented module packaging; bounded-context separation within customer-service; internal packages for private types.

**RECOMMENDED_DIRECTION**: Reorganize customer-service into domain-oriented internal packages; limit shared/ to truly cross-cutting types; introduce internal/ package convention for private implementation details.

**DEPENDENCIES**: SOFT: CAT-01 (Backend Architecture).

## PARAM-005: Naming and File Organization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-005 |
| **CATEGORY_ID** | CAT-02 |
| **CATEGORY_NAME** | Project Structure and Code Organization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Inconsistent naming hinders readability and slows onboarding for new developers |
| **EVIDENCE** | evidence/00-evidence-manifest.md (50 Go files classified) |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | None |
| **RELATED_FINDINGS** | None |

**CURRENT_IMPLEMENTATION**: Files follow Go conventions: snake_case filenames, camelCase identifiers, package-oriented directory layout. Handler files in handlers/, models in models/, repositories in repository/. Import ordering is ad-hoc across services.

**WHY_THIS_SCORE**: Convention consistency is good (3). Score 4 would require strict naming linting enforcement and standardized file header templates. The current state is readable but relies on developer discipline rather than automated enforcement.

**MISSING_CAPABILITIES**: Automated naming convention linting; standardized file headers; consistent import ordering.

**RECOMMENDED_DIRECTION**: Add gofmt/gofumpt to CI; enforce import grouping; add file header templates with package description and ownership.

**DEPENDENCIES**: SOFT: CAT-31 (Code Quality).

## PARAM-006: RESTful Resource Naming

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-006 |
| **CATEGORY_ID** | CAT-03 |
| **CATEGORY_NAME** | API Design |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Inconsistent API naming creates confusion for frontend clients and prevents tooling generation from API specs |
| **EVIDENCE** | ANALYSIS-09 Section 3 (ROUTE-001 to ROUTE-049); evidence/04-input-validation-matrix.md |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | MUT-003, MUT-004, MUT-007 |
| **RELATED_FINDINGS** | FINDING-API-001 |

**CURRENT_IMPLEMENTATION**: Routes generally follow REST conventions: /api/claims, /api/policies, /api/farmers. Mixed conventions exist (PUT for partial updates, some /api/v1/ prefixes). ANALYSIS-09 catalogs 49 routes with consistent plural noun patterns. Auth routes use /api/login, /api/verify-otp. Customer routes group under /api/customer.

**WHY_THIS_SCORE**: Mostly RESTful with minor inconsistencies (3). Score 4 would require full REST compliance including proper HTTP method usage for all operations and consistent version prefix across all services.

**MISSING_CAPABILITIES**: Consistent use of PATCH for partial updates; uniform version prefix decision; HATEOAS links.

**RECOMMENDED_DIRECTION**: Adopt consistent version prefix (/api/v1/ across all services); use PATCH for partial updates; document API contract in OpenAPI 3.0 spec.

**DEPENDENCIES**: SOFT: CAT-36 (Documentation) for OpenAPI spec.


## PARAM-007: Consistent Response Format

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-007 |
| **CATEGORY_ID** | CAT-03 |
| **CATEGORY_NAME** | API Design |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Frontend clients must implement per-endpoint response parsing, increasing maintenance cost and bug surface |
| **EVIDENCE** | ANALYSIS-09 Section 7 (response contract analysis), Section 10 (error response matrix) |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | MUT-003, MUT-004 |
| **RELATED_FINDINGS** | FINDING-API-002 |

**CURRENT_IMPLEMENTATION**: No standard envelope structure for API responses. Some endpoints return raw models, others return wrapped objects. Error responses vary by service: auth-service returns structured JSON errors, customer-service returns plain errors, gis-report returns mixed formats. Paginated responses lack a uniform structure across endpoints.

**WHY_THIS_SCORE**: The lack of a consistent response envelope across services (2) creates coupling for frontend clients that must handle multiple response shapes. Score 4 requires uniform Envelope{data, error, meta} structure.

**MISSING_CAPABILITIES**: Standard JSON envelope; consistent error response schema; uniform pagination structure.

**RECOMMENDED_DIRECTION**: Define a single response envelope type in shared/; enforce in all handlers via response middleware; standardize pagination metadata (page, pageSize, total).

**DEPENDENCIES**: HARD: CAT-05 (Error Handling).

## PARAM-008: API Versioning Strategy

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-008 |
| **CATEGORY_ID** | CAT-03 |
| **CATEGORY_NAME** | API Design |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without versioning, breaking API changes cannot be introduced without breaking existing clients |
| **EVIDENCE** | ANALYSIS-09 Section 3 |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | None |
| **RELATED_FINDINGS** | FINDING-API-003 |

**CURRENT_IMPLEMENTATION**: No consistent API versioning. auth-service uses no version prefix. Some customer-service routes use /api/v1/ but not consistently. No deprecation policy, no sunset headers, no version negotiation. Breaking changes would be undetectable until a client fails.

**WHY_THIS_SCORE**: Ad-hoc version presence without strategy (1). Score 3 requires consistent version prefix and documented version policy. The current approach makes it impossible to introduce API evolution safely.

**MISSING_CAPABILITIES**: Uniform version prefix; deprecation policy; sunset header on deprecated endpoints.

**RECOMMENDED_DIRECTION**: Adopt /api/v1/ as uniform prefix across all services; maintain backward-compatible evolution; add deprecation header support.

**DEPENDENCIES**: None.

## PARAM-009: Route-Level Input Validation Coverage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-009 |
| **CATEGORY_ID** | CAT-04 |
| **CATEGORY_NAME** | Input Validation and Sanitization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Missing validation on 14 routes allows malformed or malicious data to reach business logic and database |
| **EVIDENCE** | evidence/04-input-validation-matrix.md (49 routes: 15 VERIFIED, 8 PARTIAL, 14 ABSENT, 12 NO_CLIENT_INPUT) |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | FINDING-VAL-001, FINDING-VAL-002 |

**CURRENT_IMPLEMENTATION**: INPUT VALIDATION MATRIX shows that of 37 routes expecting client input, only 15 (41%) have verified validation. 14 routes (38%) have zero validation. The remaining 8 have partial validation (one field validated but others not). Absent validation is concentrated in customer-service underwriter routes and analytics-service.

**WHY_THIS_SCORE**: 41% validation coverage with 38% completely absent (2). Score 4 requires >90% coverage with validated schemas. The PARTIAL and VERIFIED routes show capability exists but has not been systematically applied.

**MISSING_CAPABILITIES**: Validation on 14 ABSENT routes; complete validation on 8 PARTIAL routes; automated contract testing.

**RECOMMENDED_DIRECTION**: Implement Gin binding validation on all ABSENT routes; add validation middleware that enforces per-route schemas; validate request bodies with go-playground/validator tags.

**DEPENDENCIES**: HARD: CAT-03 (API Design) for clear contracts.

## PARAM-010: Structured Binding Validation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-010 |
| **CATEGORY_ID** | CAT-04 |
| **CATEGORY_NAME** | Input Validation and Sanitization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Binding struct mismatches cause silent data corruption or panic at runtime when request body shape diverges from struct definition |
| **EVIDENCE** | evidence/04-input-validation-matrix.md (binding struct analysis) |
| **RELATED_ROUTES** | ROUTE-027, ROUTE-028 (binding struct mismatches) |
| **RELATED_MUTATIONS** | MUT-003, MUT-004 |
| **RELATED_FINDINGS** | FINDING-VAL-003 |

**CURRENT_IMPLEMENTATION**: Go struct binding tags (json:, binding:) are used inconsistently. Two binding-struct mismatches found (ROUTE-027, ROUTE-028) where the binding struct does not match the route's actual request body. Some structs lack required field validators. No automated verification that binding structs match route request bodies.

**WHY_THIS_SCORE**: Binding tags are partially used (2) but consistency is low and mismatches exist. Score 4 requires complete binding struct coverage with validated tags and automated mismatch detection.

**MISSING_CAPABILITIES**: Consistent binding tags across all 37 input routes; automated binding-struct tests against route contracts.

**RECOMMENDED_DIRECTION**: Audit all binding structs against request bodies; add Go struct tag linter; generate binding schemas from OpenAPI spec.

**DEPENDENCIES**: HARD: CAT-03 (API Design) for contract definitions.

## PARAM-011: Sanitization for Stored Data

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-011 |
| **CATEGORY_ID** | CAT-04 |
| **CATEGORY_NAME** | Input Validation and Sanitization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Stored XSS attacks are possible when stored text fields are rendered in web contexts without encoding |
| **EVIDENCE** | evidence/04-input-validation-matrix.md; ANALYSIS-08 Section 5 |
| **RELATED_ROUTES** | ROUTE-026 (claim create), ROUTE-033 (policy create), ROUTE-038 (farmer create) |
| **RELATED_MUTATIONS** | MUT-003, MUT-004 |
| **RELATED_FINDINGS** | FINDING-VAL-004 |

**CURRENT_IMPLEMENTATION**: No evidence of output encoding or stored-data sanitization. Text fields (claim descriptions, policy notes, farmer names) are stored as raw strings. SQL injection is prevented by parameterized queries (golang sql package), but no XSS prevention for stored HTML-capable data.

**WHY_THIS_SCORE**: SQL injection is structurally prevented by parameterized queries (1). No XSS, no HTML encoding, no output sanitization. Score 3 requires at minimum contextual output encoding for user-facing text fields.

**MISSING_CAPABILITIES**: Output encoding for HTML contexts; Content-Security-Policy headers; stored-data sanitization for user-facing fields.

**RECOMMENDED_DIRECTION**: Add contextual auto-escaping for text fields rendered in any web context; implement CSP headers to provide defense in depth.

**DEPENDENCIES**: SOFT: CAT-09 (Application Security).

## PARAM-012: Centralized Error Handling Pattern

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-012 |
| **CATEGORY_ID** | CAT-05 |
| **CATEGORY_NAME** | Error Handling |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Inconsistent error responses force clients to parse unstructured errors, increasing integration bugs |
| **EVIDENCE** | ANALYSIS-08 Section 10 (Error Handling and Failure Propagation); ANALYSIS-09 Section 10 (Error response matrix) |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | FINDING-ERR-001 |

**CURRENT_IMPLEMENTATION**: No middleware-based centralized error handler exists. Each service handles errors inline within handler functions. Auth-service has a partial error format helper. Customer-service returns unstructured errors. No unified error type across services. Error responses range from 500 with empty body to structured JSON.

**WHY_THIS_SCORE**: Inline error handling with no centralization (2) leads to inconsistent responses. Score 4 requires middleware-captured errors with uniform formatting and structured logging.

**MISSING_CAPABILITIES**: Centralized error handling middleware; typed error hierarchy; error-to-response mapper.

**RECOMMENDED_DIRECTION**: Implement error middleware in each service; define shared ErrorResponse type; map error types to HTTP status codes centrally.

**DEPENDENCIES**: HARD: CAT-03 (API Design) for response format.


## PARAM-013: Error Classification and Wrapping

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-013 |
| **CATEGORY_ID** | CAT-05 |
| **CATEGORY_NAME** | Error Handling |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Bare error returns lose stack context, making production debugging significantly harder |
| **EVIDENCE** | ANALYSIS-08 Section 10 (Patterns A-C) |
| **RELATED_ROUTES** | ROUTE-001 through ROUTE-049 |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | FINDING-ERR-002 |

**CURRENT_IMPLEMENTATION**: Go errors are returned without consistent classification. ANALYSIS-08 identifies three error patterns: Pattern A (wrapped errors with context), Pattern B (bare err return), Pattern C (logged + returned). Pattern A is minimal; Patterns B and C predominate. No sentinel errors or error types for domain-specific failures.

**WHY_THIS_SCORE**: Inconsistent wrapping (2). Score 4 requires typed domain errors with classification taxonomy. Pattern A shows the team knows how to wrap errors but has not applied the practice consistently across all services.

**MISSING_CAPABILITIES**: Error classification taxonomy (not-found, validation, conflict, internal); sentinel errors for domain cases; error unwrapping at boundaries.

**RECOMMENDED_DIRECTION**: Define domain error types in shared/; use %w for wrapping; classify errors at boundary for HTTP status mapping.

**DEPENDENCIES**: HARD: PARAM-012 (centralized handling).

## PARAM-014: Panic Recovery

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-014 |
| **CATEGORY_ID** | CAT-05 |
| **CATEGORY_NAME** | Error Handling |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Panics that bypass recovery middleware leave open connections and produce opaque 500 responses |
| **EVIDENCE** | ANALYSIS-08 Section 10; code search for gin.Recovery() |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-ERR-003 |

**CURRENT_IMPLEMENTATION**: All services use Gin's built-in Recovery middleware which catches panics and returns 500. No custom recovery with structured logging or graceful connection cleanup. Panic recovery is at the Gin framework level with default log output to stderr.

**WHY_THIS_SCORE**: Gin's recovery middleware prevents server crashes (3). Score 4 requires custom recovery that logs stack traces with structured logging, closes open resources, and returns structured error responses with correlation IDs.

**MISSING_CAPABILITIES**: Custom panic recovery middleware; stack trace logging; resource cleanup in recovery path.

**RECOMMENDED_DIRECTION**: Implement custom recovery middleware wrapping Gin's with structured logging, connection cleanup hooks, and correlation ID injection.

**DEPENDENCIES**: SOFT: PARAM-012, CAT-16 (Application Logging).

## PARAM-015: Downstream Failure Propagation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-015 |
| **CATEGORY_ID** | CAT-05 |
| **CATEGORY_NAME** | Error Handling |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | External GIS binary with no timeout can hang indefinitely, consuming resources and blocking the request goroutine |
| **EVIDENCE** | ANALYSIS-08 Section 12 (Timeouts, Cancellation) |
| **RELATED_ROUTES** | ROUTE-047, ROUTE-048, ROUTE-049 (GIS routes) |
| **RELATED_MUTATIONS** | MUT-008 |
| **RELATED_FINDINGS** | FINDING-OP-001 |

**CURRENT_IMPLEMENTATION**: No evidence of graceful handling of downstream service failures. In gis-report-service, external GIS binary execution has no timeout by default (ANALYSIS-08 OP-001). HTTP clients to external services lack configurable timeout and retry. Downstream failures propagate as 500 errors without circuit-breaking.

**WHY_THIS_SCORE**: No timeout management for external operations (1). Score 3 requires configurable timeouts and basic retry for idempotent operations. The GIS binary execution is a particular risk as it can block indefinitely.

**MISSING_CAPABILITIES**: Configurable timeouts for all external calls; retry policy for transient failures; circuit breaking for persistent failures.

**RECOMMENDED_DIRECTION**: Add configurable timeouts to all external call sites; implement exponential backoff retry for GIS pipeline; add context-based cancellation propagation.

**DEPENDENCIES**: SOFT: CAT-22 (External Integrations).

## PARAM-016: JWT Token Generation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-016 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | HS256 with a shared static secret prevents safe key rotation and increases impact of secret compromise |
| **EVIDENCE** | ANALYSIS-09 Section 9 (auth token contract trace); evidence/08-data-privacy-evidence.md PII-017 |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-002 |

**CURRENT_IMPLEMENTATION**: JWT tokens are generated in auth-service using golang-jwt library. Claims include farmer_id, role, exp, iat, and sub. Signing uses HS256 (shared secret). Secret is loaded from environment variable. Token generation is centralized in a single function.

**WHY_THIS_SCORE**: Standard JWT library with reasonable claims (3). Score 4 would require RS256 with proper key rotation and shorter default expiry. HS256 means any service that knows the secret can forge tokens.

**MISSING_CAPABILITIES**: RS256/ES256 signing; automated key rotation; configurable token expiry per context; jti claim for replay prevention.

**RECOMMENDED_DIRECTION**: Migrate to RS256 with public/private key pair; implement key rotation; add jti claim; enforce shorter expiry for high-risk operations.

**DEPENDENCIES**: HARD: CAT-10 (Secrets) for key management infrastructure.

## PARAM-017: JWT Token Validation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-017 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Missing iss/aud validation allows token reuse across different services or environments |
| **EVIDENCE** | ANALYSIS-09 Section 9; evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | All authenticated routes |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-003 |

**CURRENT_IMPLEMENTATION**: Tokens are validated via middleware that parses and verifies the JWT signature on every authenticated request. Expiry (exp) is checked. Role claim is extracted. Validation is centralized in auth-service middleware. The middleware extracts farmer_id into Gin context.

**WHY_THIS_SCORE**: Centralized validation with signature verification and exp check (3). Score 4 requires issuer (iss) and audience (aud) validation, clock skew tolerance, and token revocation list for logout support.

**MISSING_CAPABILITIES**: Issuer/audience validation; token revocation mechanism; clock skew tolerance.

**RECOMMENDED_DIRECTION**: Add iss/aud claim validation; implement a token revocation list for logout; add configurable clock skew tolerance.

**DEPENDENCIES**: SOFT: PARAM-016, CAT-07 (OTP) for revocation integration.

## PARAM-018: Token Expiry and Refresh

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-018 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Long-lived tokens without refresh mechanism increase the window of risk from token theft |
| **EVIDENCE** | ANALYSIS-09 Section 9 |
| **RELATED_ROUTES** | ROUTE-001 (login) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-004 |

**CURRENT_IMPLEMENTATION**: Long-lived JWT tokens without refresh token mechanism. No refresh token endpoint exists. Token expiry is set at generation with no way to extend session without re-authentication. No sliding session support. Users must re-login after token expiry.

**WHY_THIS_SCORE**: Fixed single-token design with no refresh mechanism (2). Score 4 requires short-lived access tokens with long-lived refresh tokens and secure rotation. Current design forces a trade-off between security (short expiry) and UX (frequent re-login).

**MISSING_CAPABILITIES**: Refresh token endpoint; refresh token rotation; sliding session support; secure refresh token storage.

**RECOMMENDED_DIRECTION**: Implement refresh token flow: short-lived access token (15 min) + long-lived refresh token (7 days) with rotation on each use.

**DEPENDENCIES**: HARD: PARAM-016, PARAM-017 for base JWT infrastructure.


## PARAM-019: Session Management

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-019 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | No server-side session invalidation means compromised tokens remain valid until natural expiry |
| **EVIDENCE** | ANALYSIS-09 Section 9; evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | ROUTE-001 (login) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-005 |

**CURRENT_IMPLEMENTATION**: No server-side session management. Authentication is entirely token-based with no session store. Logout is not implemented � token remains valid until expiry. No way to invalidate active sessions server-side. Password change does not invalidate existing sessions.

**WHY_THIS_SCORE**: No session management at all (1). Score 3 requires basic session tracking with server-side invalidation capability. The inability to revoke sessions is a significant gap for security incident response.

**MISSING_CAPABILITIES**: Server-side session registry; logout endpoint; session invalidation on password change; concurrent session limit.

**RECOMMENDED_DIRECTION**: Add session registry in auth-service database; implement logout endpoint for session deletion; limit concurrent sessions per user.

**DEPENDENCIES**: HARD: CAT-11 (Database Architecture) for session store.

## PARAM-020: Password Storage Hashing

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-020 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 5 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Default bcrypt cost (10) is increasingly insufficient against GPU-accelerated cracking as hardware improves |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (PII-017 JWT token, PII-018 password hash); ANALYSIS-09 Section 9 |
| **RELATED_ROUTES** | ROUTE-001 (login) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-006 |

**CURRENT_IMPLEMENTATION**: Passwords are hashed using bcrypt (confirmed in auth-service source). Salt is built into bcrypt. No plaintext password storage found. Cost factor is at Go default (10). No password complexity enforcement at registration.

**WHY_THIS_SCORE**: bcrypt with default cost (3). Score 5 requires bcrypt cost >= 12 (or migrate to argon2id), plus password complexity enforcement, plus breach detection. Current implementation meets minimum security standards but does not follow modern recommendations.

**MISSING_CAPABILITIES**: Configurable bcrypt cost >= 12; password complexity rules; breached-password check; account lockout after failed attempts.

**RECOMMENDED_DIRECTION**: Increase bcrypt cost to 12; add password strength validation; integrate with haveibeenpwned API via k-anonymity model.

**DEPENDENCIES**: None.

## PARAM-021: Credential Transmission Security

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-021 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 5 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Credentials transmitted in plaintext over HTTP are exposed to interception on any network between client and server |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (TLS/SSL CONFIRMED_ABSENCE); repository nginx/conf.d/agrisompo.conf (listen 80 only, no ssl_certificate directives) |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-007 |

**CURRENT_IMPLEMENTATION**: Credentials are transmitted over plain HTTP. The audited Nginx configuration (nginx/conf.d/agrisompo.conf) listens only on port 80 with no ssl_certificate, no ssl_certificate_key, and no listen 443 ssl directive. JWT tokens are placed in Authorization Bearer headers (standard placement). No credentials in URL parameters confirmed. No TLS termination is configured in the repository-scoped infrastructure.

**WHY_THIS_SCORE**: No TLS at any audited layer (1). Credentials and JWT tokens traverse the network in plaintext. Bearer header placement and absence of URL-parameter credentials represent minimal structural hygiene but do not protect against passive interception. Score 5 requires full TLS with HSTS, certificate pinning, and enforced protocol minimums. The prior score of 4 assumed TLS termination that does not exist in the repository source or canonical evidence.

**MISSING_CAPABILITIES**: TLS termination at any layer; HTTPS enforcement; HSTS header; certificate management infrastructure; protocol version enforcement.

**RECOMMENDED_DIRECTION**: Configure TLS termination with ssl_certificate and ssl_certificate_key in Nginx; redirect HTTP to HTTPS; add HSTS header; enforce TLS 1.3 minimum.

**DEPENDENCIES**: HARD: CAT-28 (Nginx configuration) for TLS termination setup.

## PARAM-022: Authentication Middleware Coverage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-022 |
| **CATEGORY_ID** | CAT-06 |
| **CATEGORY_NAME** | Authentication |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Middleware that checks authentication but not authorization allows authenticated users to access any route within their route group |
| **EVIDENCE** | ANALYSIS-09 Section 3 (route auth matrix); evidence/00-evidence-manifest.md |
| **RELATED_ROUTES** | All authenticated routes |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-008 |

**CURRENT_IMPLEMENTATION**: Each service has auth middleware applied to protected routes. The evidence manifest (00-evidence-manifest.md) and ROUTE tables in ANALYSIS-09 Section 3 document which routes are authenticated. Middleware is consistently applied to authenticated routes. Role is extracted from JWT and available in Gin context.

**WHY_THIS_SCORE**: Consistent middleware application on designated auth-required routes (3). Score 4 requires middleware that also validates route-specific permissions beyond authentication. Current middleware authenticates identity but does not authorize access.

**MISSING_CAPABILITIES**: Per-route permission validation in middleware; route-role matrix enforced at middleware level; unauthenticated route audit.

**RECOMMENDED_DIRECTION**: Extend middleware to validate route-role permissions; add route whitelist/blacklist in middleware config; create route-permission matrix.

**DEPENDENCIES**: HARD: CAT-08 (Authorization).

## PARAM-023: OTP Generation Randomness

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-023 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | math/rand is predictable; an attacker who observes multiple OTP values can predict future values and bypass authentication |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (PII-020 OTP); ANALYSIS-09 Section 9 |
| **RELATED_ROUTES** | ROUTE-001 (login) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-009 |

**CURRENT_IMPLEMENTATION**: OTP is generated using Go's math/rand (not crypto/rand). This is a cryptographically significant weakness. math/rand is predictable if seed is known. OTP length appears to be 6 digits numeric.

**WHY_THIS_SCORE**: Use of math/rand instead of crypto/rand (2) makes OTP potentially predictable. Score 4 requires crypto/rand with at least 6 alphanumeric characters. The use of math/rand for security-sensitive generation is a well-known anti-pattern.

**MISSING_CAPABILITIES**: Cryptographic randomness (crypto/rand); configurable OTP length; alphanumeric OTP support.

**RECOMMENDED_DIRECTION**: Replace math/rand with crypto/rand; increase minimum entropy; add configuration for OTP length and character set.

**DEPENDENCIES**: None.

## PARAM-024: OTP Storage Security

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-024 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Plaintext OTP storage allows anyone with database read access to observe current OTP values and authenticate as any user |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (PII-020 OTP found in auth-service DB as plaintext) |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-001 (CONFIRMED VULNERABILITY) |

**CURRENT_IMPLEMENTATION**: OTP values are stored in plaintext in the auth-service SQLite database. No hashing, no encryption-at-rest. This is a CONFIRMED VULNERABILITY (FINDING-SEC-001). Anyone with database access can read current OTP values and authenticate as any user.

**WHY_THIS_SCORE**: Plaintext OTP storage (1) is a critical security gap. Score 4 requires OTP hashed with bcrypt or similar before storage, with plaintext zeroed after verification. This is the highest-severity finding in the audit.

**MISSING_CAPABILITIES**: OTP hashing before storage; zeroization after verification; short TTL enforcement.

**RECOMMENDED_DIRECTION**: Hash OTP with bcrypt before storage; delete verified OTPs immediately; implement OTP reuse prevention.

**DEPENDENCIES**: HARD: PARAM-020 (password hashing infrastructure can be shared for OTP hashing).


## PARAM-025: OTP Expiry Enforcement

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-025 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Expired OTPs accumulate in the database and could be replayed if expiry check logic has a flaw |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md; FINDING-SEC-001 |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-001 |

**CURRENT_IMPLEMENTATION**: OTP expiry is set at creation time (typically 5-10 minutes). Expiry is checked server-side during verification. However, expired OTPs are not actively cleaned from the database, allowing accumulation.

**WHY_THIS_SCORE**: Server-side expiry check exists (2) but no cleanup mechanism. Score 4 requires short default expiry (5 min max), plus automated TTL-based cleanup. Accumulated expired OTPs increase the database size and potential attack surface.

**MISSING_CAPABILITIES**: Automated expired OTP cleanup; configurable TTL per OTP purpose; minimum TTL floor.

**RECOMMENDED_DIRECTION**: Add periodic cleanup goroutine for expired OTPs; make TTL configurable per context; enforce maximum TTL.

**DEPENDENCIES**: SOFT: PARAM-024 for storage integrity.

## PARAM-026: OTP Rate Limiting

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-026 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Unrestricted OTP endpoints enable brute-force attacks and SMS pumping (financial abuse of SMS delivery costs) |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (Nginx rate limiting absent) |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-010, FINDING-SEC-011 |

**CURRENT_IMPLEMENTATION**: No rate limiting is applied to OTP generation or verification endpoints. An attacker can request unlimited OTPs or attempt unlimited brute-force verifications. No per-phone, per-IP, or per-account throttling.

**WHY_THIS_SCORE**: Complete absence of rate limiting (0) allows brute-force OTP attacks and SMS pumping. Score 4 requires per-IP and per-phone rate limits with exponential backoff. Combined with plaintext OTP storage, this creates an exploitable authentication bypass path.

**MISSING_CAPABILITIES**: Per-IP rate limiting on OTP endpoints; per-phone-number cooldown; verification attempt limits with account lockout.

**RECOMMENDED_DIRECTION**: Implement token-bucket rate limiter on OTP endpoints; add per-phone cooldown; lock account after N failed verifications.

**DEPENDENCIES**: SOFT: CAT-09 (Application Security).

## PARAM-027: OTP Verification Logic

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-027 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Non-constant-time comparison enables timing attacks; no attempt tracking allows unlimited guesses |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | ROUTE-002 (verify-otp) |
| **RELATED_MUTATIONS** | MUT-001 |
| **RELATED_FINDINGS** | FINDING-SEC-012 |

**CURRENT_IMPLEMENTATION**: OTP verification compares user-supplied OTP against stored plaintext. No constant-time comparison. Timing attack is theoretically possible. Verification succeeds on first match. No attempt tracking.

**WHY_THIS_SCORE**: Basic verification exists (2) but lacks constant-time comparison and attempt tracking. Score 4 requires constant-time comparison, max attempt count, and temporary lockout.

**MISSING_CAPABILITIES**: Constant-time comparison; per-OTP max verification attempts; temporary lockout on abuse.

**RECOMMENDED_DIRECTION**: Use crypto/subtle for constant-time comparison; max 3 attempts per OTP before invalidation.

**DEPENDENCIES**: HARD: PARAM-024 (storage security).

## PARAM-028: MFA Enforcement

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-028 |
| **CATEGORY_ID** | CAT-07 |
| **CATEGORY_NAME** | OTP and MFA Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Privileged accounts (underwriters) have no MFA requirement beyond single OTP step, increasing account takeover risk |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md; evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | ROUTE-001 (login), ROUTE-031 through ROUTE-039 (underwriter routes) |
| **RELATED_MUTATIONS** | MUT-001, MUT-005, MUT-006 |
| **RELATED_FINDINGS** | FINDING-SEC-013 |

**CURRENT_IMPLEMENTATION**: No MFA beyond OTP-based login. No privileged-account MFA enforcement. No step-up authentication for sensitive operations (claim approval, payout processing). OTP is only used for login verification, not as ongoing MFA.

**WHY_THIS_SCORE**: No MFA at all beyond login OTP (0). Score 3 requires optional MFA enrollment for privileged roles. Underwriter operations (claim approval, payout) should require step-up authentication.

**MISSING_CAPABILITIES**: MFA enrollment UI; step-up authentication for high-risk operations; TOTP support in addition to SMS OTP.

**RECOMMENDED_DIRECTION**: Implement TOTP-based MFA with enrollment; require MFA for underwriter role operations; add step-up auth for sensitive mutations.

**DEPENDENCIES**: HARD: PARAM-024 for OTP infrastructure; CAT-08 for role-based authorization.

## PARAM-029: Role-Based Access Control Model

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-029 |
| **CATEGORY_ID** | CAT-08 |
| **CATEGORY_NAME** | Authorization and Access Control |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Route-group-level role checks without granular permissions allow any farmer to access any farmer-role route regardless of intent |
| **EVIDENCE** | ANALYSIS-09 Section 3 (customer ROUTE-013-030 vs underwriter ROUTE-031-039); evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | ROUTE-013 through ROUTE-039 |
| **RELATED_MUTATIONS** | MUT-003, MUT-004, MUT-005, MUT-006 |
| **RELATED_FINDINGS** | FINDING-AUTHZ-001 |

**CURRENT_IMPLEMENTATION**: Two roles exist � farmer (customer) and underwriter � distinguished by Gin route groups. Role is extracted from JWT claims. Authorization is enforced at route-group level rather than at individual route level with granular permissions. No permission model beyond role membership.

**WHY_THIS_SCORE**: Route-group level role separation (2). Score 4 requires granular permission model with resource-level checks. The coarse role model means any authenticated farmer can access all customer routes, even those that should require additional verification.

**MISSING_CAPABILITIES**: Permission-based model (not just role); role-permission mapping table; route-permission matrix enforced in middleware.

**RECOMMENDED_DIRECTION**: Define permission constants; create role-permission mapping table; enforce via middleware that checks required permission for each route.

**DEPENDENCIES**: HARD: PARAM-022 (auth middleware).

## PARAM-030: Route-Level Authorization Granularity

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-030 |
| **CATEGORY_ID** | CAT-08 |
| **CATEGORY_NAME** | Authorization and Access Control |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | All routes within a group have identical authorization, preventing differentiated access for sensitive operations |
| **EVIDENCE** | ANALYSIS-09 Section 3 (route matrix); evidence/04-input-validation-matrix.md |
| **RELATED_ROUTES** | ROUTE-013 through ROUTE-039 |
| **RELATED_MUTATIONS** | MUT-003, MUT-004, MUT-005, MUT-006 |
| **RELATED_FINDINGS** | FINDING-AUTHZ-002 |

**CURRENT_IMPLEMENTATION**: Authorization is at route-group granularity: /customer/* requires farmer role, /underwriter/* requires underwriter role. Individual routes within a group inherit group-level auth. No route has more granular authorization checks. A GET /api/claims and DELETE /api/claims/:id have the same authorization.

**WHY_THIS_SCORE**: Route-group authorization (2) treats all routes in a group identically. Score 4 requires per-route authorization rules with custom checks. This prevents implementing read-only vs read-write or owner-only vs admin access patterns.

**MISSING_CAPABILITIES**: Per-route authorization rules; method-level authorization (GET vs POST vs DELETE); attribute-based conditions.

**RECOMMENDED_DIRECTION**: Add per-route authorization annotations; implement route-authorization mapper in middleware factory.

**DEPENDENCIES**: HARD: PARAM-029 (RBAC model).


## PARAM-031: Resource Ownership Checks

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-031 |
| **CATEGORY_ID** | CAT-08 |
| **CATEGORY_NAME** | Authorization and Access Control |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | A farmer can access any other farmer's claims, policies, and personal data by changing the resource ID in the URL |
| **EVIDENCE** | FINDING-SEC-001 (BOLA); evidence/08-data-privacy-evidence.md |
| **RELATED_ROUTES** | 27 client-controlled domain-ID routes |
| **RELATED_MUTATIONS** | MUT-003, MUT-004, MUT-005, MUT-006 |
| **RELATED_FINDINGS** | FINDING-SEC-001 (CONFIRMED VULNERABILITY) |

**CURRENT_IMPLEMENTATION**: 27 client-controlled domain-ID routes exist without ownership verification (FINDING-SEC-001, BOLA/BLAC). A farmer authenticated as user 5 can access claim /api/claims/123 belonging to another farmer by changing the claim ID in the URL. No authorization check verifies that the claim ID belongs to the authenticated farmer.

**WHY_THIS_SCORE**: Confirmed BOLA vulnerability with 27 affected routes (1). Score 4 requires ownership checks on all domain-ID routes. This is the most impactful authorization gap in the system, affecting all customer data.

**MISSING_CAPABILITIES**: Ownership middleware that verifies resource belongs to authenticated user; user-resource mapping table; access control list pattern.

**RECOMMENDED_DIRECTION**: Implement ownership middleware extracting resource ID from path, looking up owner, comparing with JWT farmer_id.

**DEPENDENCIES**: HARD: PARAM-029 (RBAC model).

## PARAM-032: BOLA/BLAC Prevention

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-032 |
| **CATEGORY_ID** | CAT-08 |
| **CATEGORY_NAME** | Authorization and Access Control |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 5 |
| **GAP** | 5 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without BOLA prevention, all 32 PII fields across 27 routes are exposed to unauthorized access |
| **EVIDENCE** | FINDING-SEC-001; evidence/08-data-privacy-evidence.md (all 32 PII fields at risk) |
| **RELATED_ROUTES** | 27 client-controlled domain-ID routes |
| **RELATED_MUTATIONS** | MUT-003, MUT-004, MUT-005, MUT-006 |
| **RELATED_FINDINGS** | FINDING-SEC-001 (CONFIRMED VULNERABILITY) |

**CURRENT_IMPLEMENTATION**: No preventive controls against broken object-level authorization. 27 routes accept client-controlled resource IDs without server-side ownership verification. The OTP plaintext storage finding compounds this � even if authentication is bypassed, OTPs are readable.

**WHY_THIS_SCORE**: Confirmed vulnerability with no controls (0). Score 5 requires comprehensive access control: ownership verification + audit logging + rate limiting on enumeration attempts. The gap between current (0) and target (5) is the largest in this audit.

**MISSING_CAPABILITIES**: Ownership verification middleware; audit trail for access attempts; rate limiting on domain-ID routes; penetration testing validation.

**RECOMMENDED_DIRECTION**: Implement multi-layer defense: ownership middleware + audit logging + rate limiting + regular OWASP Top 10 testing.

**DEPENDENCIES**: HARD: PARAM-031 (ownership checks) + CAT-15 (Audit Logging).

## PARAM-033: Injection Prevention

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-033 |
| **CATEGORY_ID** | CAT-09 |
| **CATEGORY_NAME** | Application Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | While SQL injection is prevented, command injection in GIS binary execution and stored XSS remain exploitable |
| **EVIDENCE** | ANALYSIS-08 Section 5 (parameterized queries confirmed); evidence/04-input-validation-matrix.md |
| **RELATED_ROUTES** | ROUTE-047, ROUTE-048, ROUTE-049 (GIS routes); ROUTE-026, ROUTE-033 (text input routes) |
| **RELATED_MUTATIONS** | MUT-008 (GIS), MUT-003, MUT-004 (text mutations) |
| **RELATED_FINDINGS** | FINDING-OP-001, FINDING-VAL-004 |

**CURRENT_IMPLEMENTATION**: SQL injection is structurally prevented by Go's database/sql parameterized query support. All queries use ? placeholders. No raw string concatenation for SQL queries found. XSS prevention is absent (no output encoding). External GIS binary execution does not validate arguments.

**WHY_THIS_SCORE**: Parameterized queries prevent SQL injection (3). Score 4 requires XSS prevention, command injection prevention for GIS binary execution, and LDAP/XML injection prevention.

**MISSING_CAPABILITIES**: Output encoding/XSS prevention; command injection validation for external GIS binary; Content-Type validation for file uploads.

**RECOMMENDED_DIRECTION**: Add contextual output encoding; validate arguments to external GIS binary; implement upload validation middleware.

**DEPENDENCIES**: SOFT: PARAM-011 (sanitization).

## PARAM-034: Security Headers and CORS

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-034 |
| **CATEGORY_ID** | CAT-09 |
| **CATEGORY_NAME** | Application Security |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Missing security headers enable clickjacking, MIME-type sniffing, and XSS attacks in browser contexts |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (Nginx config audit) |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-SEC-014 |

**CURRENT_IMPLEMENTATION**: Nginx config (evidence/09 Section C) shows no security headers: no Content-Security-Policy, no X-Frame-Options, no X-Content-Type-Options, no Strict-Transport-Security. CORS configuration was not found.

**WHY_THIS_SCORE**: Missing essential security headers (2). Score 4 requires full OWASP-recommended header set with proper CORS whitelist. The absence of CSP is particularly concerning given the lack of output encoding (PARAM-011).

**MISSING_CAPABILITIES**: Content-Security-Policy; X-Frame-Options; X-Content-Type-Options; Strict-Transport-Security; proper CORS origin validation.

**RECOMMENDED_DIRECTION**: Add security headers in Nginx; implement CORS middleware with whitelist; test with securityheaders.com.

**DEPENDENCIES**: HARD: CAT-28 (Nginx configuration).

## PARAM-035: Secret Storage Mechanism

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-035 |
| **CATEGORY_ID** | CAT-10 |
| **CATEGORY_NAME** | Secrets and Configuration |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Plaintext secrets in docker-compose are exposed to anyone with repository access and are a common CI/CD attack vector |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (JWT_SECRET in docker-compose env); evidence/09-supporting-verifications.md |
| **RELATED_ROUTES** | All authenticated routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-SEC-015, FINDING-CONF-001 |

**CURRENT_IMPLEMENTATION**: Secrets are passed as environment variables in docker-compose files (plaintext). JWT_SECRET, DB credentials, OTP config are in plaintext environment sections. No secrets management service (Vault, AWS Secrets Manager, etc.). No encryption at rest for stored secrets.

**WHY_THIS_SCORE**: Plaintext env var secrets (1). Score 4 requires external secrets manager with encrypted storage and rotation. The docker-compose file containing secrets is checked into version control.

**MISSING_CAPABILITIES**: Vault or cloud secrets manager; secret rotation policy; encrypted secret storage; audit trail for secret access.

**RECOMMENDED_DIRECTION**: Integrate HashiCorp Vault or cloud-native secrets manager; remove secrets from docker-compose env; implement rotation.

**DEPENDENCIES**: HARD: CAT-27 (Containerization).

## PARAM-036: Configuration Externalization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-036 |
| **CATEGORY_ID** | CAT-10 |
| **CATEGORY_NAME** | Secrets and Configuration |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Hardcoded defaults and missing startup validation cause silent misconfiguration in production deployments |
| **EVIDENCE** | ANALYSIS-08 Section 14 (Configuration and Environment Handling) |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-CONF-002 |

**CURRENT_IMPLEMENTATION**: Configuration is loaded from environment variables in each service's main.go. Some hardcoded defaults exist. No configuration validation at startup. No typed configuration structure shared across services.

**WHY_THIS_SCORE**: Environment-based config without validation (2). Score 4 requires validated, typed configuration with sane defaults and startup validation. Configuration drift between services is possible since each service parses its own environment variables independently.

**MISSING_CAPABILITIES**: Shared config type in go.mod; startup config validation; config file fallback for local development; config documentation.

**RECOMMENDED_DIRECTION**: Define shared Config struct with validation tags; validate on startup; support TOML/YAML fallback; document all config vars.

**DEPENDENCIES**: SOFT: CAT-02 (Project Structure).


## PARAM-037: Environment Separation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-037 |
| **CATEGORY_ID** | CAT-10 |
| **CATEGORY_NAME** | Secrets and Configuration |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Running production with development configuration (or vice versa) can cause data loss or security exposure |
| **EVIDENCE** | evidence/07-container-quality-evidence.md; ANALYSIS-08 Section 14 |
| **RELATED_ROUTES** | All 49 routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-CONF-003 |

**CURRENT_IMPLEMENTATION**: No clear separation between development, staging, and production configurations. Docker-compose uses single environment file. No .env.production, .env.staging distinction. No warnings when running in development mode with production-like secrets.

**WHY_THIS_SCORE**: Single environment configuration (2). Score 4 requires distinct configuration sets per environment with validation guards. The current approach increases the risk of accidental production misconfiguration.

**MISSING_CAPABILITIES**: Per-environment config files; environment validation guard; environment-specific Docker compose overlays.

**RECOMMENDED_DIRECTION**: Create .env.{development,staging,production} files; add startup guard checking for production environment and requiring confirmation.

**DEPENDENCIES**: SOFT: PARAM-036 (config externalization).

## PARAM-038: Secrets in Docker Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-038 |
| **CATEGORY_ID** | CAT-10 |
| **CATEGORY_NAME** | Secrets and Configuration |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Secrets committed to version control in docker-compose are exposed to all developers with repo access and in CI logs |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (CA-001 through CA-005, Docker compose) |
| **RELATED_ROUTES** | All authenticated routes |
| **RELATED_MUTATIONS** | All 8 mutations |
| **RELATED_FINDINGS** | FINDING-SEC-015, FINDING-CONF-001 |

**CURRENT_IMPLEMENTATION**: JWT_SECRET and other sensitive values are hardcoded in docker-compose environment sections. No Docker secrets, no .env file separation for secrets, no secret build args management. Secrets are visible in docker-compose.yml in version control.

**WHY_THIS_SCORE**: Hardcoded secrets in docker-compose in version control (0). Score 4 requires Docker secrets or external secret injection. This is a critical configuration security gap.

**MISSING_CAPABILITIES**: Docker secrets support; secrets excluded from version control; build-time vs runtime secret separation.

**RECOMMENDED_DIRECTION**: Remove secrets from docker-compose; use Docker secrets or env_file with .gitignore; inject via orchestrator.

**DEPENDENCIES**: HARD: PARAM-035 (secret storage) + CAT-27 (Containerization).


## PARAM-039: Schema Normalization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-039 |
| **CATEGORY_ID** | CAT-11 |
| **CATEGORY_NAME** | Database Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Schema drift accumulates without documented denormalization policy, leading to inconsistent design decisions |
| **EVIDENCE** | ANALYSIS-08 Section 5 (schema analysis) |
| **RELATED_ROUTES** | ROUTE-013-039 (customer + underwriter routes) |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Database schema is normalized to 3NF for core entities (farmers, claims, policies, users). ANALYSIS-08 Section 5 confirms proper primary keys, foreign key relationships, and atomic columns. Some denormalization exists for performance in reports.

**WHY_THIS_SCORE**: Good normalization with minor denormalization (3). Score 4 requires documented denormalization policy with explicit trade-off analysis.

**MISSING_CAPABILITIES**: Documented denormalization policy; schema migration documentation; entity-relationship diagram.

**RECOMMENDED_DIRECTION**: Document denormalization decisions; maintain ER diagram in repo; review schema for further normalization opportunities.

**DEPENDENCIES**: CAT-12 Database Migrations.

## PARAM-040: Indexing Strategy

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-040 |
| **CATEGORY_ID** | CAT-11 |
| **CATEGORY_NAME** | Database Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Missing indexes cause query performance degradation as data volume grows, leading to slow API responses |
| **EVIDENCE** | ANALYSIS-08 Section 5 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | INV-SCH-001 through 004 |

**CURRENT_IMPLEMENTATION**: Primary key indexes exist (automatic in SQLite). No evidence of strategic secondary indexes for query patterns. No index analysis or query plan review. ANALYTICS-08 Section 5 flags INV-SCH-001 through 004 for missing constraints.

**WHY_THIS_SCORE**: Automatic PK indexes only (2). Score 4 requires strategic index design based on query patterns and EXPLAIN QUERY PLAN analysis.

**MISSING_CAPABILITIES**: Secondary indexes on foreign keys; composite indexes for common query patterns; index usage monitoring.

**RECOMMENDED_DIRECTION**: Analyze slow queries; add strategic indexes; monitor query plans; add index migration scripts.

**DEPENDENCIES**: CAT-23 Performance Engineering.

## PARAM-041: Referential Integrity

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-041 |
| **CATEGORY_ID** | CAT-11 |
| **CATEGORY_NAME** | Database Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Orphaned rows accumulate from missing FK constraints, causing data integrity failures in reporting and claims processing |
| **EVIDENCE** | ANALYSIS-08 Section 5 (INV-SCH-001 through 004) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | INV-SCH-001 through 004 |

**CURRENT_IMPLEMENTATION**: SQLite foreign key constraints are enabled via PRAGMA foreign_keys = ON. Schema has declared foreign keys. ANALYSIS-08 finds 4 schema-level invariant gaps (INV-SCH-001 through 004) where missing constraints could lead to orphaned rows.

**WHY_THIS_SCORE**: Foreign keys enabled with minor gaps (3). Score 4 requires zero missing constraints and documented cascade rules.

**MISSING_CAPABILITIES**: 4 missing invariants per ANALYSIS-08; documented cascade behavior on all FKs; cascade testing.

**RECOMMENDED_DIRECTION**: Add missing foreign key constraints; document cascade rules per table; add constraint violation tests.

**DEPENDENCIES**: CAT-12 Database Migrations.

## PARAM-042: Shared Database Ownership

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-042 |
| **CATEGORY_ID** | CAT-11 |
| **CATEGORY_NAME** | Database Architecture |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Uncontrolled cross-service writes cause data corruption and make schema changes dangerous without full-service coordination |
| **EVIDENCE** | ANALYSIS-08 Section 4 (table access matrix) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: All four services share a single SQLite database file. ANALYSIS-08 Section 4 documents the table access matrix: customer-service owns core tables, but analytics-service reads them directly, gis-report-service reads them, auth-service stores its own tables in the same file. No access isolation.

**WHY_THIS_SCORE**: Fully shared database with no ownership boundaries (1). Score 3 requires documented ownership with read/write responsibilities.

**MISSING_CAPABILITIES**: Per-service table ownership documentation; write-access isolation; read-replica pattern for reporting.

**RECOMMENDED_DIRECTION**: Document table ownership matrix; restrict write access to owning service; separate analytics to read-only views.

**DEPENDENCIES**: HARD: CAT-01 Backend Architecture.

## PARAM-043: Migration Tooling and Process

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-043 |
| **CATEGORY_ID** | CAT-12 |
| **CATEGORY_NAME** | Database Migrations and Data Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Manual migrations without versioning cause environment drift and prevent reliable rollbacks |
| **EVIDENCE** | ANALYSIS-08 Section 17 (Migration, Seed, and Recovery Reliability) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: SQL migration files exist (CREATE TABLE IF NOT EXISTS statements). Migration execution is manual. No migration tool like golang-migrate or goose. No version tracking in database. No rollback procedures. ANALYSIS-08 confirms no automated migration pipeline.

**WHY_THIS_SCORE**: Manual SQL files without versioning (2). Score 4 requires automated migration tool with up/down versions and tracking table.

**MISSING_CAPABILITIES**: Migration tool integration; version tracking table; down migrations; automated migration execution on startup.

**RECOMMENDED_DIRECTION**: Integrate golang-migrate or goose; create down migrations for all existing up migrations; add tracking table.

**DEPENDENCIES**: None.

## PARAM-044: Migration Idempotency

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-044 |
| **CATEGORY_ID** | CAT-12 |
| **CATEGORY_NAME** | Database Migrations and Data Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Without version tracking, migrations replay on every startup causing unnecessary load and potential errors |
| **EVIDENCE** | ANALYSIS-08 Section 17 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Current migrations use IF NOT EXISTS / IF EXISTS clauses making them idempotent. But without version tracking, replaying all migrations on every startup is wasteful. Migration order is implicit in filename prefix.

**WHY_THIS_SCORE**: IF NOT EXISTS provides idempotency (3). Score 4 requires version-tracked idempotent migrations with transactional execution.

**MISSING_CAPABILITIES**: Version tracking; transactional migration execution; duplicate prevention via checksums.

**RECOMMENDED_DIRECTION**: Add version tracking to migration execution; wrap each migration in transaction; add checksum verification.

**DEPENDENCIES**: PARAM-043 (migration tooling).

## PARAM-045: Seed Data Management

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-045 |
| **CATEGORY_ID** | CAT-12 |
| **CATEGORY_NAME** | Database Migrations and Data Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Each new environment requires manual data setup, causing configuration drift and setup delays |
| **EVIDENCE** | ANALYSIS-08 Section 17 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No seed data management exists. Default data (admin users, roles, reference data) is not programmatically seeded. Manual insertion is required for new environments. No repeatable seed process.

**WHY_THIS_SCORE**: No seed data process (1). Score 3 requires automated seed scripts with idempotent execution.

**MISSING_CAPABILITIES**: Seed data scripts; seed execution ordering; environment-specific seed variants.

**RECOMMENDED_DIRECTION**: Create seed package with idempotent inserts; integrate with migration pipeline; add environment seed variants.

**DEPENDENCIES**: PARAM-043 (migration tooling).

## PARAM-046: Transaction Atomicity for Multi-Step Mutations

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-046 |
| **CATEGORY_ID** | CAT-13 |
| **CATEGORY_NAME** | Transactions and Data Consistency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Partial mutations leave the database in inconsistent states, corrupting claims and policy data irreversibly |
| **EVIDENCE** | ANALYSIS-08 Section 6 (Transaction Inventory: ZERO) and Section 7 (MUT-001 through MUT-008) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Zero explicit database transactions found in any service code (ANALYSIS-08 Section 6). Eight multi-step mutations (MUT-001 through MUT-008) are identified that should be transactional but are not. Each mutation executes sequential SQL statements without tx.Begin/tx.Commit/tx.Rollback.

**WHY_THIS_SCORE**: Zero transactions despite 8 identified multi-step mutations requiring them (1). Score 4 requires tx.Begin/tx.Commit/tx.Rollback on all multi-step mutations.

**MISSING_CAPABILITIES**: Transaction boundaries on MUT-001 through MUT-008; error rollback for partial failures; timeout on long-running transactions.

**RECOMMENDED_DIRECTION**: Wrap each multi-step mutation in explicit transactions; add deferred rollback on error; set SQLite busy timeout.

**DEPENDENCIES**: HARD: CAT-19 Go Concurrency for safe SQLite concurrent access.

## PARAM-047: SQLite Write Concurrency Handling

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-047 |
| **CATEGORY_ID** | CAT-13 |
| **CATEGORY_NAME** | Transactions and Data Consistency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Concurrent writes cause SQLITE_BUSY errors and data loss under moderate load |
| **EVIDENCE** | ANALYSIS-08 Section 8 (Concurrency and SQLite Write Behavior, CONC-001 through CONC-006) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | CONC-001 through CONC-006 |

**CURRENT_IMPLEMENTATION**: SQLite serializes all writes at the database level (single writer lock). Multiple goroutines/services write to the same SQLite file simultaneously. No WAL mode configuration confirmed. No busy timeout configuration. ANALYSIS-08 finds CONC-001 through CONC-006 as concurrency risks.

**WHY_THIS_SCORE**: Default SQLite with no concurrency tuning and confirmed risks (1). Score 3 requires WAL mode, busy timeout, and retry logic for SQLITE_BUSY.

**MISSING_CAPABILITIES**: WAL mode enablement; PRAGMA busy_timeout; retry logic for SQLITE_BUSY errors; write queue pattern.

**RECOMMENDED_DIRECTION**: Enable WAL mode; set busy_timeout to 5000ms; implement retry with backoff for SQLITE_BUSY.

**DEPENDENCIES**: HARD: PARAM-046 (transaction atomicity).

## PARAM-048: Idempotency for Critical Mutations

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-048 |
| **CATEGORY_ID** | CAT-13 |
| **CATEGORY_NAME** | Transactions and Data Consistency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Duplicate requests create duplicate claims or policies, causing financial and legal liability |
| **EVIDENCE** | ANALYSIS-08 Section 9 (IDEM-001 through IDEM-008) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | IDEM-001 through IDEM-008 |

**CURRENT_IMPLEMENTATION**: No idempotency keys or deduplication mechanisms exist. ANALYSIS-08 identifies 8 idempotency gaps (IDEM-001 through IDEM-008). Claims submission, policy creation, payment processing all lack idempotency. Duplicate requests could create duplicate claims or policies.

**WHY_THIS_SCORE**: Zero idempotency controls despite 8 identified gaps (1). Score 4 requires idempotency keys on all mutation endpoints with at-least-once semantics.

**MISSING_CAPABILITIES**: Idempotency key header on POST/PUT; idempotency cache with TTL; duplicate detection before insert.

**RECOMMENDED_DIRECTION**: Implement idempotency middleware; store idempotency keys with expiry; reject duplicate keys with 409 Conflict.

**DEPENDENCIES**: PARAM-046 (transactions) for atomic idempotency check + write.

## PARAM-049: Rollback Handling for Partial Failures

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-049 |
| **CATEGORY_ID** | CAT-13 |
| **CATEGORY_NAME** | Transactions and Data Consistency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Failed multi-step operations leave permanent partial writes, making the database inconsistent without manual repair |
| **EVIDENCE** | ANALYSIS-08 Section 7 (MUT-001 through MUT-008) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | MUT-001 through MUT-008 |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No rollback mechanisms exist anywhere in the codebase. Multi-step mutations execute statements sequentially. If statement 3 of 5 fails, statements 1-2 remain committed. Partial failures leave the database in inconsistent states.

**WHY_THIS_SCORE**: Zero rollback capability despite multi-step mutations (0). Score 4 requires proper transaction rollback for all multi-step operations.

**MISSING_CAPABILITIES**: Transaction rollback on any step failure; compensation actions for non-transactional steps; rollback testing.

**RECOMMENDED_DIRECTION**: Implement tx.Rollback on deferred basis; test partial failure scenarios; add compensation logic for external side effects.

**DEPENDENCIES**: HARD: PARAM-046 (transactions).

## PARAM-050: Cross-Service Transactional Integrity

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-050 |
| **CATEGORY_ID** | CAT-13 |
| **CATEGORY_NAME** | Transactions and Data Consistency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 2 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Cross-service operations can leave data in inconsistent states with no reconciliation mechanism |
| **EVIDENCE** | ANALYSIS-08 Section 4 (shared DB), Section 6 (no transactions) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Cross-service operations use the shared SQLite database without any distributed transaction mechanism. Each service operates independently on the same file. No saga pattern, no 2PC, no eventual consistency reconciliation.

**WHY_THIS_SCORE**: No cross-service integrity mechanisms (0). Score 2 requires at minimum documented inconsistency risk and manual reconciliation procedure.

**MISSING_CAPABILITIES**: Distributed transaction or saga pattern; reconciliation job for inconsistent states; documented cross-service operation risks.

**RECOMMENDED_DIRECTION**: Document cross-service integrity risks; consider saga pattern for critical multi-service operations; add reconciliation cron.

**DEPENDENCIES**: HARD: PARAM-046 + PARAM-047.

## PARAM-051: Claim Lifecycle State Machine

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-051 |
| **CATEGORY_ID** | CAT-14 |
| **CATEGORY_NAME** | Insurance Domain Integrity |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Claims can transition to any status arbitrarily, enabling payment of unapproved claims or bypassing review |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md Section A (8 statuses, 64 transitions, zero enforcement) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Claims have 8 status values (submitted, under_review, approved, rejected, paid, closed, reopened, disputed). The status is stored as a string in the claims table. There is zero programmatic state machine enforcement. All 64 possible transitions are accepted by the database. Updating status via UPDATE claims SET status = ? WHERE id = ? accepts any value.

**WHY_THIS_SCORE**: Open string field with no transition enforcement (1). Score 4 requires state machine with defined transitions and guards per transition.

**MISSING_CAPABILITIES**: State machine struct; allowed transition table; transition guard functions; illegal transition rejection.

**RECOMMENDED_DIRECTION**: Implement deterministic state machine in Go; define allowed transitions; reject illegal transitions with 422 error.

**DEPENDENCIES**: CAT-13 Transactions for atomic status updates.

## PARAM-052: Policy Lifecycle Enforcement

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-052 |
| **CATEGORY_ID** | CAT-14 |
| **CATEGORY_NAME** | Insurance Domain Integrity |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Policies can transition to invalid states, allowing active coverage on expired policies or payouts on cancelled ones |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md Section C (4 statuses, 4 entrypoints, zero business rule checks) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Policies have 4 status values (draft, active, expired, cancelled). Status is stored as a string. No business rule checks exist in Go code before status transitions. Premium calculation, coverage validation, and policy effective date logic are not enforced at the application layer.

**WHY_THIS_SCORE**: String-based status with no business rule enforcement (1). Score 4 requires state machine with premium/coverage validation guards.

**MISSING_CAPABILITIES**: Policy state machine; premium calculation validation; coverage consistency checks; date-based validity enforcement.

**RECOMMENDED_DIRECTION**: Implement policy state machine with validation hooks; add premium calculation service; add coverage validation rules.

**DEPENDENCIES**: PARAM-051 (state machine infrastructure).

## PARAM-053: Premium and Coverage Consistency

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-053 |
| **CATEGORY_ID** | CAT-14 |
| **CATEGORY_NAME** | Insurance Domain Integrity |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 3 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Premium-coverage ratio misalignment leads to underwriting losses or unfair pricing |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md Section D (findings) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Premium values and coverage details are stored as numbers in the policies table. Basic validation exists (premium > 0). No cross-field validation (coverage amount vs premium ratio). No actuarial consistency checks.

**WHY_THIS_SCORE**: Basic field-level validation (2). Score 3 requires business-rule validation for premium/coverage relationships.

**MISSING_CAPABILITIES**: Premium-coverage ratio validation; actuarial consistency checks; reinsurance threshold enforcement.

**RECOMMENDED_DIRECTION**: Add domain validation service for premium/coverage relationships; implement configurable business rules.

**DEPENDENCIES**: PARAM-052 (policy lifecycle).

## PARAM-054: Domain Event Logging

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-054 |
| **CATEGORY_ID** | CAT-14 |
| **CATEGORY_NAME** | Insurance Domain Integrity |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | No audit trail for domain state changes makes regulatory compliance and dispute resolution impossible |
| **EVIDENCE** | evidence/05-domain-lifecycle-evidence.md Section D; evidence/09-supporting-verifications.md Section A |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No domain event logging exists. Claim status changes, policy modifications, premium adjustments are not recorded as domain events. There is no audit trail for who changed what and when at the domain level.

**WHY_THIS_SCORE**: No domain event logging (1). Score 3 requires recording domain events for all status/entity changes.

**MISSING_CAPABILITIES**: Domain event publisher; event storage; who-changed-what-when logging.

**RECOMMENDED_DIRECTION**: Implement domain event pattern; persist events to domain_events table; expose event history API for compliance.

**DEPENDENCIES**: CAT-15 Audit Logging.

## PARAM-055: Audit Trail Completeness

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-055 |
| **CATEGORY_ID** | CAT-15 |
| **CATEGORY_NAME** | Audit Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | No audit trail for entity mutations makes fraud detection, compliance audits, and dispute resolution impossible |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section A (CONFIRMED_ABSENCE); evidence/05-domain-lifecycle-evidence.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No audit logging exists anywhere in the codebase (evidence/09 Section A: CONFIRMED_ABSENCE). There is no record of who created/modified/deleted claims, policies, or farmers. No timestamp tracking for entity mutations beyond basic created_at/updated_at columns.

**WHY_THIS_SCORE**: Confirmed complete absence of audit logging (1). Score 4 requires comprehensive audit trail for all entity mutations.

**MISSING_CAPABILITIES**: Entity change tracking; user attribution for all mutations; before/after value capture; audit query API.

**RECOMMENDED_DIRECTION**: Implement audit middleware that captures entity mutations; store in audit_entries table; provide audit query endpoint for compliance.

**DEPENDENCIES**: CAT-16 Application Logging.

## PARAM-056: Tamper-Evident Audit Storage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-056 |
| **CATEGORY_ID** | CAT-15 |
| **CATEGORY_NAME** | Audit Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Audit records can be silently modified or deleted, destroying evidentiary value |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section A |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Since no audit logging exists, there is no tamper-evident storage. Even if audit were added, the current SQLite setup provides no append-only or cryptographic chaining for audit records.

**WHY_THIS_SCORE**: No audit storage at all (0). Score 3 requires append-only audit table with basic integrity verification.

**MISSING_CAPABILITIES**: Append-only audit table; cryptographic hash chaining; regular integrity verification; write-once storage.

**RECOMMENDED_DIRECTION**: Implement hash-chained audit entries; use SQLite immutable flag; add periodic integrity check.

**DEPENDENCIES**: PARAM-055 (audit trail).

## PARAM-057: Audit Log Access Control

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-057 |
| **CATEGORY_ID** | CAT-15 |
| **CATEGORY_NAME** | Audit Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Audit logs accessible to all users allow malicious actors to cover their tracks |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section A |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No audit logs exist, therefore no access controls on audit logs. When implemented, audit queries would need restricted access to authorized personnel only.

**WHY_THIS_SCORE**: No audit access controls because no audit exists (0). Score 3 requires auditor-only access with read-only permission.

**MISSING_CAPABILITIES**: Audit log read permissions; auditor role; audit-only API endpoint with strict access.

**RECOMMENDED_DIRECTION**: Add auditor role; restrict audit API to auditor role; implement audit log read-only access pattern.

**DEPENDENCIES**: CAT-08 Authorization.

## PARAM-058: Structured Logging Adoption

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-058 |
| **CATEGORY_ID** | CAT-16 |
| **CATEGORY_NAME** | Application Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Plain text logs are difficult to parse, search, and analyze in production incident response |
| **EVIDENCE** | ANALYSIS-08 Section 15 (Logging and Observability Foundations) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Logging uses Go's standard log package. No structured logging library (zerolog, zap, logrus) is used. Logs are plain text with fmt.Sprintf formatting. No JSON output, no key-value pairs. Auth-service logs are slightly more structured than other services.

**WHY_THIS_SCORE**: Plain text logging with standard library (2). Score 4 requires structured JSON logging with key-value fields and log levels.

**MISSING_CAPABILITIES**: Structured logging library; JSON output; key-value fields; log level parameterization.

**RECOMMENDED_DIRECTION**: Migrate to zerolog or zap; implement JSON output with service name, request ID, duration fields; add log level configuration.

**DEPENDENCIES**: None.

## PARAM-059: Log Level Discipline

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-059 |
| **CATEGORY_ID** | CAT-16 |
| **CATEGORY_NAME** | Application Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | No log level distinction floods production logs with debug output and buries critical errors |
| **EVIDENCE** | ANALYSIS-08 Section 15 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No log level differentiation. All logging uses log.Printf. No debug/info/warn/error distinction. Production logs contain verbose debug output. Error logging is indistinguishable from informational logging. No log level configuration at startup.

**WHY_THIS_SCORE**: Single-level logging (1). Score 4 requires proper log level usage with configuration.

**MISSING_CAPABILITIES**: Log level constants; level-filtered output; configurable minimum log level; level-appropriate log calls.

**RECOMMENDED_DIRECTION**: Add log level enum; implement level-filtered logger; use appropriate levels throughout; configure per environment.

**DEPENDENCIES**: PARAM-058 (structured logging).

## PARAM-060: Sensitive Data in Logs

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-060 |
| **CATEGORY_ID** | CAT-16 |
| **CATEGORY_NAME** | Application Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 5 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | OTP values and JWT tokens in logs expose authentication secrets to anyone with log access |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (3 critical log exposures in auth-service); ANALYSIS-08 Section 15 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: evidence/08-data-privacy-evidence.md identifies 3 critical log exposures in auth-service source code where sensitive data (OTP values, JWT tokens, personal data) is logged. No log redact/sanitize mechanism exists. No log review policy.

**WHY_THIS_SCORE**: Confirmed plaintext sensitive data in logs (2). Score 5 requires automatic PII redaction in log output, log review process, and log access controls.

**MISSING_CAPABILITIES**: Log redaction middleware; PII pattern detection in log output; periodic log review; log access control.

**RECOMMENDED_DIRECTION**: Implement log redactor that masks PII fields; add log review to deployment process; restrict log access to authorized personnel.

**DEPENDENCIES**: HARD: CAT-32 Data Privacy for PII field inventory.

## PARAM-061: Request Tracing in Logs

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-061 |
| **CATEGORY_ID** | CAT-16 |
| **CATEGORY_NAME** | Application Logging |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Cross-service request flows cannot be debugged; operations team cannot trace a user request across services |
| **EVIDENCE** | ANALYSIS-08 Section 15 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No request tracing across services. No correlation ID. A single request traversing multiple services cannot be tracked. No X-Request-ID header propagation. Logs from different services are not connectable.

**WHY_THIS_SCORE**: No request tracing (0). Score 3 requires correlation ID generation and propagation via context.

**MISSING_CAPABILITIES**: Correlation ID middleware; header propagation across service calls; trace ID in all log entries.

**RECOMMENDED_DIRECTION**: Implement correlation ID middleware; propagate via context across all service boundaries; include trace ID in all logs.

**DEPENDENCIES**: PARAM-058 (structured logging) for trace ID field.

## PARAM-062: Metrics Collection

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-062 |
| **CATEGORY_ID** | CAT-17 |
| **CATEGORY_NAME** | Observability |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | No metrics means performance regressions go undetected until user-reported outages |
| **EVIDENCE** | ANALYSIS-08 Section 15; evidence/09-supporting-verifications.md Section B |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No metrics instrumentation exists. No Prometheus metrics, no OpenTelemetry, no Go runtime metrics exposed. One benchmark test exists (evidence/09 Section B) but is not integrated into monitoring. No dashboards, no alerting.

**WHY_THIS_SCORE**: No metrics instrumentation (1). Score 3 requires basic Go runtime metrics and request-rate monitoring.

**MISSING_CAPABILITIES**: Prometheus metrics endpoint; request counter, duration, error rate metrics; Go runtime metrics; basic dashboard.

**RECOMMENDED_DIRECTION**: Add Prometheus client; expose /metrics endpoint; instrument request count/duration/errors per route.

**DEPENDENCIES**: CAT-16 Application Logging.

## PARAM-063: Health Check Endpoints

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-063 |
| **CATEGORY_ID** | CAT-17 |
| **CATEGORY_NAME** | Observability |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Orchestrator cannot distinguish between process-alive and genuinely-ready, causing traffic routing to unhealthy instances |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (Nginx); ANALYSIS-08 Section 16 (Health and Readiness) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Basic GET /health endpoints exist in some services. Liveness checks are superficial (return 200 if process is running). No readiness checks for dependency availability. No /ready endpoint with dependency probes. Docker HEALTHCHECK is absent in all Dockerfiles.

**WHY_THIS_SCORE**: Basic liveness check without readiness (2). Score 4 requires separate liveness and readiness endpoints with dependency verification.

**MISSING_CAPABILITIES**: Readiness endpoint with dependency probes; database connectivity check; external dependency health aggregation.

**RECOMMENDED_DIRECTION**: Implement /ready endpoint checking DB connectivity; separate liveness (process) from readiness (dependencies); add HEALTHCHECK to Dockerfiles.

**DEPENDENCIES**: CAT-27 Containerization for Docker HEALTHCHECK.

## PARAM-064: Distributed Tracing

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-064 |
| **CATEGORY_ID** | CAT-17 |
| **CATEGORY_NAME** | Observability |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 2 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Bottlenecks in cross-service flows are invisible; root cause analysis for latency is guesswork |
| **EVIDENCE** | ANALYSIS-08 Section 15; evidence/09-supporting-verifications.md Section B |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No distributed tracing implementation. No OpenTelemetry SDK integration. No trace context propagation. Cross-service request flows cannot be traced.

**WHY_THIS_SCORE**: No tracing at all (0). Score 2 requires OpenTelemetry SDK integration with basic trace export.

**MISSING_CAPABILITIES**: OpenTelemetry instrumentation; trace context propagation; trace export to backend; sampling configuration.

**RECOMMENDED_DIRECTION**: Integrate OpenTelemetry Go SDK; instrument HTTP handlers and clients; export traces to Jaeger or similar.

**DEPENDENCIES**: PARAM-061 (request tracing) for correlation ID foundation.

## PARAM-065: Timeout Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-065 |
| **CATEGORY_ID** | CAT-18 |
| **CATEGORY_NAME** | Resilience and Fault Tolerance |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | GIS binary execution without timeout can hang indefinitely, consuming resources and blocking the process |
| **EVIDENCE** | ANALYSIS-08 Section 12 (OP-001 through OP-004) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | OP-001 through OP-004 |

**CURRENT_IMPLEMENTATION**: No timeout configuration for most operations. GIS binary execution in gis-report-service has no timeout (OP-001). HTTP clients lack configurable timeout. Database operations use default driver timeout. Only Gin's default request timeout provides any boundary.

**WHY_THIS_SCORE**: Minimal timeout coverage with confirmed gaps (1). Score 4 requires explicit timeouts on all external operations.

**MISSING_CAPABILITIES**: GIS execution timeout; HTTP client timeout; DB query timeout; context-based deadline propagation.

**RECOMMENDED_DIRECTION**: Add configurable timeouts for all external calls; use context.WithTimeout for all operations; propagate context through call chain.

**DEPENDENCIES**: CAT-19 Go Concurrency for context propagation.

## PARAM-066: Retry Logic

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-066 |
| **CATEGORY_ID** | CAT-18 |
| **CATEGORY_NAME** | Resilience and Fault Tolerance |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Transient failures cause complete operation failures rather than transparent recovery |
| **EVIDENCE** | ANALYSIS-08 Section 12 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No retry logic exists for transient failures. Database write conflicts, external API failures, GIS binary execution errors are not retried. Single failure causes complete operation failure.

**WHY_THIS_SCORE**: No retry capability (1). Score 3 requires exponential backoff retry for idempotent operations.

**MISSING_CAPABILITIES**: Retry middleware; exponential backoff; jitter; retry budget/limit.

**RECOMMENDED_DIRECTION**: Implement retry with exponential backoff for idempotent operations; add configurable max retries and backoff base.

**DEPENDENCIES**: PARAM-065 (timeouts).

## PARAM-067: Graceful Degradation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-067 |
| **CATEGORY_ID** | CAT-18 |
| **CATEGORY_NAME** | Resilience and Fault Tolerance |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Downstream dependency failures cause complete service unavailability instead of degraded responses |
| **EVIDENCE** | ANALYSIS-08 Section 10, 12 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No graceful degradation mechanisms. When downstream dependencies fail (database, GIS binary, external API), the entire request fails with no fallback. No circuit breaker, no fallback cache, no degraded mode.

**WHY_THIS_SCORE**: No degradation mechanisms (0). Score 3 requires basic fallback responses for non-critical dependencies.

**MISSING_CAPABILITIES**: Circuit breaker pattern; fallback cache for read operations; degraded mode indicators in API responses.

**RECOMMENDED_DIRECTION**: Implement circuit breaker for GIS binary and external APIs; add local cache fallback for reference data.

**DEPENDENCIES**: PARAM-066 (retry logic).

## PARAM-068: Goroutine Lifecycle Management

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-068 |
| **CATEGORY_ID** | CAT-19 |
| **CATEGORY_NAME** | Go Concurrency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Unmanaged goroutines leak resources and cause unpredictable shutdown behavior |
| **EVIDENCE** | ANALYSIS-08 Sections 8, 13 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Goroutines are spawned in several services without consistent lifecycle management. WaitGroups are used in some places but not universally. No errgroup pattern for goroutine error collection. No guaranteed goroutine completion during shutdown.

**WHY_THIS_SCORE**: Goroutines used with partial lifecycle management (2). Score 4 requires errgroup, guaranteed completion, and shutdown coordination.

**MISSING_CAPABILITIES**: errgroup pattern for coordinated goroutines; goroutine completion tracking; shutdown hook for goroutine cleanup.

**RECOMMENDED_DIRECTION**: Use errgroup for related goroutines; add shutdown hooks for goroutine cleanup; implement goroutine panics recovery.

**DEPENDENCIES**: CAT-29 Health Checks for shutdown coordination.

## PARAM-069: Shared State Synchronization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-069 |
| **CATEGORY_ID** | CAT-19 |
| **CATEGORY_NAME** | Go Concurrency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Data races on shared in-memory state cause corrupt cache data and non-deterministic bugs |
| **EVIDENCE** | ANALYSIS-08 Sections 8 (CONC-001-006), 11 (RSRC-001-010) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | CONC-001 through 006, RSRC-001 through 010 |

**CURRENT_IMPLEMENTATION**: Shared state (in-memory caches, global DB handles) is accessed without synchronization. ANALYSIS-08 identifies concurrency risks in analytics-service report generation and customer-service concurrent claim operations. No mutex, no sync.Map, no atomic operations for in-memory state.

**WHY_THIS_SCORE**: Shared state without synchronization (2). Score 4 requires mutex-protected shared state with documented thread-safety.

**MISSING_CAPABILITIES**: Mutex on shared in-memory state; thread-safe data structure usage; race condition tests with -race flag.

**RECOMMENDED_DIRECTION**: Add sync.RWMutex to shared state; use sync.Map for concurrent maps; run tests with -race flag in CI.

**DEPENDENCIES**: CAT-31 Code Quality for race detection in CI.

## PARAM-070: SQLite Concurrent Access Safety

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-070 |
| **CATEGORY_ID** | CAT-19 |
| **CATEGORY_NAME** | Go Concurrency |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Concurrent SQLite writes from multiple goroutines cause data corruption and silent write failures |
| **EVIDENCE** | ANALYSIS-08 Section 8 (CONC-001-006) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | CONC-001 through 006 |

**CURRENT_IMPLEMENTATION**: Multiple goroutines and service processes access the same SQLite file. SQLite locks the entire file during writes. No WAL mode, no busy timeout, no retry for SQLITE_BUSY. Concurrent write attempts cause immediate failures.

**WHY_THIS_SCORE**: Unsafe concurrent SQLite access with confirmed risks (1). Score 4 requires WAL mode, busy timeout, connection pooling, and retry.

**MISSING_CAPABILITIES**: WAL mode configuration; busy timeout > 0; SQLite connection pool; write queue with backpressure.

**RECOMMENDED_DIRECTION**: Enable WAL mode; set busy_timeout to 5000ms; implement connection pool; add write queue pattern for high-contention tables.

**DEPENDENCIES**: HARD: PARAM-047 (SQLite concurrency).

## PARAM-071: Caching Strategy

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-071 |
| **CATEGORY_ID** | CAT-20 |
| **CATEGORY_NAME** | Caching |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | N/A -- category not currently justified |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-20: NOT_CURRENTLY_JUSTIFIED_CATEGORY) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No caching layer exists. In-memory state exists in some services but is not designed as a cache layer. No Redis, no in-memory cache library, no CDN for static assets. Given the current SQLite-based architecture with direct read patterns, caching has not been identified as a current requirement.

**WHY_THIS_SCORE**: Category is not currently justified for the system. The application has not demonstrated scaling needs that require a caching layer. Marked N/A. No score applied.

**MISSING_CAPABILITIES**: N/A -- category not justified at current maturity level.

**RECOMMENDED_DIRECTION**: Revisit when read throughput exceeds SQLite capacity or latency requirements demand sub-millisecond responses.

**DEPENDENCIES**: None.

## PARAM-072: Async Job Processing

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-072 |
| **CATEGORY_ID** | CAT-21 |
| **CATEGORY_NAME** | Async Processing |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | N/A -- category not currently justified |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-21: NOT_CURRENTLY_JUSTIFIED_CATEGORY) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No async job processing infrastructure exists. No message queue, no job scheduler, no background worker pattern. The current architecture processes all operations synchronously within HTTP request lifecycle. GIS report generation is synchronous despite being long-running.

**WHY_THIS_SCORE**: Category is not currently justified. The system's workload patterns (low-throughput insurance operations) have not demonstrated a need for async processing. Marked N/A.

**MISSING_CAPABILITIES**: N/A.

**RECOMMENDED_DIRECTION**: If GIS report generation latency becomes problematic, introduce async job queue first for that workflow.

**DEPENDENCIES**: None.

## PARAM-073: External API Client Robustness

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-073 |
| **CATEGORY_ID** | CAT-22 |
| **CATEGORY_NAME** | External Service Integrations |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | GIS binary hardcoded path and missing timeout cause deployment failures and silent execution errors |
| **EVIDENCE** | ANALYSIS-08 Section 12 (OP-001 through OP-004) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | OP-001 through OP-004 |

**CURRENT_IMPLEMENTATION**: External integrations include GIS binary execution and potential third-party API calls. Clients use default http.Client with no timeout, no retry, no circuit breaker. GIS binary path is hardcoded. No response validation for external data.

**WHY_THIS_SCORE**: External API clients with no robustness measures (2). Score 4 requires documented clients with timeout, retry, response validation, and error classification.

**MISSING_CAPABILITIES**: Configurable HTTP client; response schema validation; error classification for external failures; client documentation.

**RECOMMENDED_DIRECTION**: Create typed external API clients with timeout, retry, and response validation; document integration contracts.

**DEPENDENCIES**: CAT-18 Resilience for timeout/retry patterns.

## PARAM-074: Integration Test Coverage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-074 |
| **CATEGORY_ID** | CAT-22 |
| **CATEGORY_NAME** | External Service Integrations |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | External integration breakages go undetected until production incidents |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md; evidence/09-supporting-verifications.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No integration tests for external service boundaries. No mock servers for external APIs. GIS binary is invoked in production-like conditions only. No contract tests for third-party integrations.

**WHY_THIS_SCORE**: No external integration tests (1). Score 3 requires contract tests for each external integration with mocked endpoints.

**MISSING_CAPABILITIES**: External API mock servers; integration test suite; contract tests against external API specs.

**RECOMMENDED_DIRECTION**: Add mock server for each external integration; write contract tests; integrate into CI pipeline.

**DEPENDENCIES**: CAT-25 Testing.

## PARAM-075: Performance Testing Infrastructure

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-075 |
| **CATEGORY_ID** | CAT-23 |
| **CATEGORY_NAME** | Performance Engineering |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | LOW |
| **RISK_IF_IGNORED** | Performance regressions go undetected, causing production slowdowns under load |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section B (1 benchmark found) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: One benchmark test exists in the codebase (evidence/09 Section B). No load testing tooling (k6, vegeta, wrk). No performance regression testing. No CI performance gates.

**WHY_THIS_SCORE**: Minimal benchmark without load testing infrastructure (1). Score 3 requires repeatable load testing with baseline thresholds.

**MISSING_CAPABILITIES**: Load testing scripts; performance baseline; CI performance regression check; capacity planning documentation.

**RECOMMENDED_DIRECTION**: Add k6 load tests for critical flows; establish baseline metrics; add performance regression check in CI.

**DEPENDENCIES**: CAT-26 CI/CD for automation.

## PARAM-076: Database Query Performance

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-076 |
| **CATEGORY_ID** | CAT-23 |
| **CATEGORY_NAME** | Performance Engineering |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | LOW |
| **RISK_IF_IGNORED** | Slow queries degrade all service performance as data volume grows, with no visibility into bottlenecks |
| **EVIDENCE** | ANALYSIS-08 Section 5; evidence/09-supporting-verifications.md Section B |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No query performance analysis exists. No EXPLAIN QUERY PLAN usage. No slow query log. No index analysis. The shared SQLite database with multiple services creates compounding performance issues.

**WHY_THIS_SCORE**: No query performance analysis (1). Score 3 requires EXPLAIN QUERY PLAN analysis for critical queries and slow query logging.

**MISSING_CAPABILITIES**: EXPLAIN QUERY PLAN usage; slow query logging; query optimization for frequent access patterns; N+1 query detection.

**RECOMMENDED_DIRECTION**: Profile critical queries with EXPLAIN QUERY PLAN; add slow query logging; optimize identified bottlenecks.

**DEPENDENCIES**: PARAM-040 (indexing).

## PARAM-077: Horizontal Scaling Readiness

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-077 |
| **CATEGORY_ID** | CAT-24 |
| **CATEGORY_NAME** | Scalability |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Architecture cannot scale beyond single-instance capacity; any traffic growth causes outage |
| **EVIDENCE** | ANALYSIS-08 Sections 4, 8 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: The shared SQLite architecture prevents horizontal scaling. Multiple service instances cannot write to the same SQLite file. Stateful design (local SQLite file) couples service instance to storage. No load-balancing configuration. No stateless design patterns.

**WHY_THIS_SCORE**: Architecture prevents horizontal scaling entirely (0). Score 3 requires at least stateless service design with externalized state.

**MISSING_CAPABILITIES**: Stateless service instances; externalized state storage; load-balanced deployment; session affinity configuration if needed.

**RECOMMENDED_DIRECTION**: Externalize SQLite to network-accessible storage; make services stateless; add load balancer configuration.

**DEPENDENCIES**: HARD: CAT-01 Backend Architecture.

## PARAM-078: Stateless Service Design

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-078 |
| **CATEGORY_ID** | CAT-24 |
| **CATEGORY_NAME** | Scalability |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Local file storage couples instances to their filesystem, preventing rolling restarts and horizontal scaling |
| **EVIDENCE** | ANALYSIS-08 Sections 4, 11 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Services are not fully stateless. Local file storage (SQLite, GIS report files, uploaded images) couples instances to their local filesystem. In-memory caches create instance-local state that is lost on restart.

**WHY_THIS_SCORE**: Instance-coupled state (1). Score 4 requires fully stateless design with externalized all persistent state.

**MISSING_CAPABILITIES**: Externalized file storage; shared-nothing architecture; instance redundancy without state loss.

**RECOMMENDED_DIRECTION**: Move file storage to S3-compatible object store; externalize SQLite; remove instance-local state.

**DEPENDENCIES**: HARD: PARAM-077 (horizontal scaling).

## PARAM-079: Unit Test Coverage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-079 |
| **CATEGORY_ID** | CAT-25 |
| **CATEGORY_NAME** | Testing |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Minimal test coverage means regressions are caught only in production |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md (17 test symbols, 1 test file) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Only one Go test file exists (connection_test.go with 17 test symbols). Only testify is available as test dependency. 49 Go source files across 4 services yield a test ratio of ~0.3 tests per source file. No table-driven tests, no test suites beyond basic asserts.

**WHY_THIS_SCORE**: Minimal unit test coverage across codebase (1). Score 4 requires >60% line coverage with table-driven tests and test suites.

**MISSING_CAPABILITIES**: Comprehensive unit tests per service; table-driven tests; test coverage reporting; coverage thresholds in CI.

**RECOMMENDED_DIRECTION**: Add unit tests for core domain logic; implement table-driven tests; add coverage reporting; set minimum coverage threshold.

**DEPENDENCIES**: CAT-31 Code Quality.

## PARAM-080: Integration Test Coverage

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-080 |
| **CATEGORY_ID** | CAT-25 |
| **CATEGORY_NAME** | Testing |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | No integration tests means cross-component workflows cannot be verified before deployment |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No integration tests exist. The 17 existing test symbols are isolated unit tests. No HTTP endpoint tests, no database integration tests, no end-to-end workflow tests.

**WHY_THIS_SCORE**: Zero integration tests (0). Score 3 requires integration tests for critical workflows with database and HTTP testing.

**MISSING_CAPABILITIES**: HTTP handler integration tests; database integration tests; test fixtures for common scenarios; workflow-level tests.

**RECOMMENDED_DIRECTION**: Add integration test suite with test database; write HTTP tests for critical routes; add database seed fixtures.

**DEPENDENCIES**: PARAM-079 (unit test foundation).

## PARAM-081: Test Isolation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-081 |
| **CATEGORY_ID** | CAT-25 |
| **CATEGORY_NAME** | Testing |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Tests sharing state produce non-deterministic results and false passes/failures |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md (connection_test.go uses SQLite temp isolation) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: The one existing test file uses SQLite in-memory database for isolation. No test data management across tests. No test cleanup patterns. Parallel test execution safety is not assessed.

**WHY_THIS_SCORE**: Basic per-test isolation exists in one file (1). Score 4 requires fully isolated test execution with setup/teardown and parallel safety.

**MISSING_CAPABILITIES**: Test suite setup/teardown; per-test data cleanup; parallel test safety; test fixtures management.

**RECOMMENDED_DIRECTION**: Implement test suite pattern with setup/teardown; use test fixtures for repeatable data; ensure parallel test safety.

**DEPENDENCIES**: PARAM-080 (integration tests).

## PARAM-082: CI/CD Pipeline

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-082 |
| **CATEGORY_ID** | CAT-26 |
| **CATEGORY_NAME** | CI/CD |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | No automated build, test, or deployment leads to manual errors, inconsistent artifacts, and inability to deploy frequently |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section E (CONFIRMED_ABSENCE) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No CI/CD pipeline exists. evidence/09 Section E confirms complete absence of CI/CD configuration. No GitHub Actions, no GitLab CI, no Jenkins. No automated build, test, or deployment steps. All deployments are manual. No build artifacts, no container registry integration.

**WHY_THIS_SCORE**: Confirmed zero CI/CD automation (0). Score 4 requires automated build, test, and deploy pipeline with quality gates.

**MISSING_CAPABILITIES**: CI server configuration; automated build; automated test execution; automated deployment; quality gates.

**RECOMMENDED_DIRECTION**: Implement GitHub Actions pipeline: build ? lint ? test ? containerize ? deploy. Add quality gates for test coverage and lint.

**DEPENDENCIES**: HARD: CAT-27 Containerization for image build.

## PARAM-083: Dockerfile Quality

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-083 |
| **CATEGORY_ID** | CAT-27 |
| **CATEGORY_NAME** | Containerization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without .dockerignore and pinned base images, builds are non-reproducible and include unnecessary files |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (CA-001 through CA-005) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: All 5 Dockerfiles (CA-001 through CA-005) use multi-stage builds with golang:alpine builder and distroless runtime. This is a good pattern. However, analysis reveals no .dockerignore, inconsistent base image tagging (:latest used), no layer caching optimization, and no image vulnerability scanning.

**WHY_THIS_SCORE**: Multi-stage build pattern exists but lacks optimization and security scanning (2). Score 4 requires optimized layers, pinned base images, .dockerignore, and vulnerability scanning.

**MISSING_CAPABILITIES**: .dockerignore; pinned base image digests; layer caching optimization; image vulnerability scanning in build.

**RECOMMENDED_DIRECTION**: Add .dockerignore; pin base images to SHA256 digests; optimize layer ordering for cache; add Trivy scanning.

**DEPENDENCIES**: CAT-26 CI/CD for automated scanning.

## PARAM-084: Docker Security Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-084 |
| **CATEGORY_ID** | CAT-27 |
| **CATEGORY_NAME** | Containerization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Containers running as root with full privileges increase blast radius of any container compromise |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (cross-cutting findings) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Dockerfiles and docker-compose show critical security gaps: no non-root USER directive (containers run as root), no read-only root filesystem, no capability dropping (cap_drop), no seccomp/apparmor profiles. Services run with full container privileges.

**WHY_THIS_SCORE**: Containers run with default (root) privileges and no security hardening (1). Score 4 requires non-root user, read-only rootfs, dropped capabilities, and security context configuration.

**MISSING_CAPABILITIES**: Non-root USER in Dockerfile; read-only root filesystem; cap_drop: ALL; securityContext in compose; seccomp profile.

**RECOMMENDED_DIRECTION**: Add non-root user to Dockerfiles; set read-only rootfs; drop all capabilities except needed; add seccomp profile.

**DEPENDENCIES**: PARAM-083 (Dockerfile quality).

## PARAM-085: Docker Compose Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-085 |
| **CATEGORY_ID** | CAT-27 |
| **CATEGORY_NAME** | Containerization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | No resource limits risk noisy-neighbor issues; no healthchecks cause startup race conditions; secrets in env vars expose credentials |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (6-service docker-compose analysis) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Docker compose defines 6 services. All use hardcoded environment variables (including secrets). No resource limits (memory, CPU). No healthcheck configuration. No depends_on with health condition. No network isolation (all services on same network). Shared volume for SQLite creates coupling.

**WHY_THIS_SCORE**: Basic compose with hardcoded config and no resource management (2). Score 4 requires resource limits, health-based dependency ordering, secrets management, and network segmentation.

**MISSING_CAPABILITIES**: Memory/CPU limits; healthcheck directives; health-based depends_on; secret injection not env vars; network segmentation.

**RECOMMENDED_DIRECTION**: Add resource limits per service; implement HEALTHCHECK; use depends_on with condition: service_healthy; segment networks.

**DEPENDENCIES**: PARAM-084 (Docker security) + PARAM-035 (secrets).

## PARAM-086: Container Image Optimization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-086 |
| **CATEGORY_ID** | CAT-27 |
| **CATEGORY_NAME** | Containerization |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 3 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Bloated GIS image increases storage cost, transfer time, and deployment latency |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (CA-001 through CA-005) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Multi-stage builds produce small runtime images (distroless nonroot). However, gis-report-service image includes full GIS runtime (~1GB+). No image size monitoring. No layer squashing. No base image minimization audit.

**WHY_THIS_SCORE**: Multi-stage builds with bloated GIS image (2). Score 3 would require image size optimization for all services and size budget.

**MISSING_CAPABILITIES**: GIS image size optimization; layer squashing; image size budget; automated size regression check.

**RECOMMENDED_DIRECTION**: Optimize GIS Dockerfile; consider Alpine-based GIS runtime; set image size budget; add size check in CI.

**DEPENDENCIES**: PARAM-083 (Dockerfile quality).

## PARAM-087: Nginx Security Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-087 |
| **CATEGORY_ID** | CAT-28 |
| **CATEGORY_NAME** | Nginx and Reverse Proxy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Missing security headers allow clickjacking, MIME sniffing, and downgrade attacks |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (9-item Nginx config audit) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: evidence/09 Section C provides a detailed 9-item Nginx config audit. Key gaps: no security headers (CSP, HSTS, X-Frame-Options), no request rate limiting, no client body size limit for file uploads, no HTTP/2 enforcement, no geo/IP restrictions for admin endpoints. TLS termination is present.

**WHY_THIS_SCORE**: TLS present but security hardening largely absent (2). Score 4 requires full OWASP-recommended header set, rate limiting, body size limits, and HTTP/2.

**MISSING_CAPABILITIES**: CSP/HSTS/X-Frame-Options headers; rate limiting zones; client_max_body_size; HTTP/2 support; geo restrictions for admin.

**RECOMMENDED_DIRECTION**: Add all OWASP-recommended security headers; configure rate limiting per route; set body size limits; enable HTTP/2.

**DEPENDENCIES**: None.

## PARAM-088: Nginx Rate Limiting

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-088 |
| **CATEGORY_ID** | CAT-28 |
| **CATEGORY_NAME** | Nginx and Reverse Proxy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | No rate limiting at proxy level leaves API endpoints unprotected against brute-force and DoS attacks |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C; PARAM-026 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No rate limiting configured at Nginx level. No limit_req_zone, no limit_conn_zone. This compounds the application-level rate limiting absence (PARAM-026 for OTP). API endpoints are unprotected against brute-force attacks and DoS.

**WHY_THIS_SCORE**: Zero rate limiting at proxy level (0). Score 4 requires per-IP and per-route rate limiting with burst configuration.

**MISSING_CAPABILITIES**: limit_req_zone per IP; limit_conn_zone per route; burst configuration; rate limit headers (X-RateLimit-*).

**RECOMMENDED_DIRECTION**: Configure Nginx rate limiting zones; apply to OTP, auth, and claim endpoints; add rate limit response headers.

**DEPENDENCIES**: HARD: PARAM-026 (OTP rate limiting) for complementary app-level control.

## PARAM-089: TLS Termination Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-089 |
| **CATEGORY_ID** | CAT-28 |
| **CATEGORY_NAME** | Nginx and Reverse Proxy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | All traffic is transmitted in plaintext HTTP; no confidentiality or integrity protection at the transport layer |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section C (TLS/SSL CONFIRMED_ABSENCE); repository nginx/conf.d/agrisompo.conf (listen 80 only); nginx/nginx.conf (no TLS directives) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: TLS termination is completely absent from the repository-scoped Nginx configuration. The sole server block in nginx/conf.d/agrisompo.conf listens on port 80 with no ssl_certificate, no ssl_certificate_key, and no listen 443 ssl directive. Nginx nginx.conf contains no TLS-related configuration. No certificate files, no HSTS, no OCSP stapling, no protocol version enforcement exist anywhere in the repository.

**WHY_THIS_SCORE**: Complete absence of TLS termination (0). No HTTPS, no certificate, no encryption-in-transit. Score 4 requires TLS termination with proper certificate management, protocol enforcement, and HSTS. The prior score of 2 assumed TLS existed in an unhardened state; repository evidence shows TLS does not exist at all.

**MISSING_CAPABILITIES**: TLS termination; ssl_certificate and ssl_certificate_key; HTTPS redirect; HSTS header; protocol version enforcement; certificate renewal automation.

**RECOMMENDED_DIRECTION**: Configure TLS termination in Nginx with ssl_certificate and ssl_certificate_key; add HTTP-to-HTTPS redirect; enforce TLS 1.3; add HSTS; set up automated certificate renewal.

**DEPENDENCIES**: PARAM-087 (Nginx security config).

## PARAM-090: Liveness Probe Implementation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-090 |
| **CATEGORY_ID** | CAT-29 |
| **CATEGORY_NAME** | Health Checks and Service Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without liveness probes, deadlocked or stuck services continue receiving traffic indefinitely |
| **EVIDENCE** | ANALYSIS-08 Section 16 (Health and Readiness) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Basic GET /health endpoints exist in some services returning 200 if process is running. No Docker HEALTHCHECK in any Dockerfile. No liveness-specific probe behavior (no crash-on-deadlock, no internal health state management).

**WHY_THIS_SCORE**: Basic health endpoint but no Docker HEALTHCHECK (2). Score 4 requires HEALTHCHECK in all Dockerfiles with configurable interval and retries.

**MISSING_CAPABILITIES**: Docker HEALTHCHECK directive; liveness-specific behavior; deadlock detection; configurable probe parameters.

**RECOMMENDED_DIRECTION**: Add HEALTHCHECK to all Dockerfiles; implement liveness handler that checks goroutine health; configure probe parameters.

**DEPENDENCIES**: CAT-27 Containerization for Docker HEALTHCHECK.

## PARAM-091: Readiness Probe

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-091 |
| **CATEGORY_ID** | CAT-29 |
| **CATEGORY_NAME** | Health Checks and Service Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Services accept traffic before dependencies are ready, causing request failures and startup cascading errors |
| **EVIDENCE** | ANALYSIS-08 Section 16 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No /ready endpoint exists. No readiness-specific probe. No dependency check before declaring service ready. Services accept traffic immediately at startup without confirming database connectivity or dependency availability.

**WHY_THIS_SCORE**: No readiness probe at all (1). Score 4 requires /ready endpoint that checks all dependencies before returning 200.

**MISSING_CAPABILITIES**: /ready endpoint; database connectivity check; dependency health aggregation; startup delay configuration.

**RECOMMENDED_DIRECTION**: Implement /ready handler checking DB connectivity and critical dependencies; separate from /liveness.

**DEPENDENCIES**: PARAM-090 (liveness).

## PARAM-092: Shutdown Lifecycle Management

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-092 |
| **CATEGORY_ID** | CAT-29 |
| **CATEGORY_NAME** | Health Checks and Service Lifecycle |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Immediate termination loses in-flight requests and corrupts database connections |
| **EVIDENCE** | ANALYSIS-08 Section 13 (Startup, Shutdown, Process Reliability) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: ANALYSIS-08 Section 13 documents per-service shutdown behavior. No graceful shutdown is implemented. Services use default os.Signal handling without draining active requests, closing database connections, or cleaning up resources before exit. SIGTERM causes immediate termination.

**WHY_THIS_SCORE**: No graceful shutdown (1). Score 4 requires graceful shutdown with configurable timeout, connection draining, and cleanup.

**MISSING_CAPABILITIES**: os.Signal handler for SIGTERM/SIGINT; context cancellation for in-flight requests; database connection drain; cleanup timeout.

**RECOMMENDED_DIRECTION**: Implement graceful shutdown with signal handling; drain active requests via context; close DB connections; set shutdown timeout.

**DEPENDENCIES**: HARD: CAT-19 Go Concurrency for context propagation.

## PARAM-093: Dependency Version Pinning

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-093 |
| **CATEGORY_ID** | CAT-30 |
| **CATEGORY_NAME** | Dependency Management |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without automated update checks, known-vulnerability dependencies may remain undetected for extended periods |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section D (5 go.mod files, all version-pinned) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: All 5 go.mod files have version-pinned dependencies (go.sum present). Go modules use semantic versioning. Dependencies are vendored (vendor directory). This provides reproducible builds at the Go module level.

**WHY_THIS_SCORE**: Version-pinned with go.sum and vendor (3). Score 4 requires automated update checking (Dependabot/Renovate) and update policy.

**MISSING_CAPABILITIES**: Automated dependency update checking; update policy (schedule, review process); vulnerability alerts for outdated deps.

**RECOMMENDED_DIRECTION**: Enable Dependabot or Renovate; configure weekly update schedule; add dependency update review process.

**DEPENDENCIES**: CAT-26 CI/CD for automated PR creation.

## PARAM-094: Vulnerability Scanning

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-094 |
| **CATEGORY_ID** | CAT-30 |
| **CATEGORY_NAME** | Dependency Management |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Undiscovered vulnerabilities in dependencies or container images expose the system to known exploits |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section D (zero vuln scanning) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No vulnerability scanning exists for dependencies. No govulncheck, no Snyk, no GitHub Dependabot alerts, no Trivy for OS-level vulns. Both Go module and container image vulnerabilities go undetected.

**WHY_THIS_SCORE**: Zero vulnerability scanning (0). Score 4 requires automated scanning for both Go modules and container images.

**MISSING_CAPABILITIES**: govulncheck integration; container image scanning; vulnerability alerting; fix policy.

**RECOMMENDED_DIRECTION**: Add govulncheck to CI; integrate container scanning (Trivy); set up vulnerability alert notifications.

**DEPENDENCIES**: HARD: PARAM-093 (pinned versions) + CAT-26 CI/CD.

## PARAM-095: Go Module Hygiene

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-095 |
| **CATEGORY_ID** | CAT-30 |
| **CATEGORY_NAME** | Dependency Management |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Stale or unused dependencies accumulate and increase attack surface |
| **EVIDENCE** | evidence/00-evidence-manifest.md; evidence/09-supporting-verifications.md Section D |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: 5 Go modules with clean go.mod and go.sum files. No unused dependencies (go mod tidy has been run). Module naming follows Go convention with repository path. Direct dependencies only go to needed packages.

**WHY_THIS_SCORE**: Clean module structure (3). Score 4 requires module hygiene automation in CI (go mod tidy check, unused dep detection).

**MISSING_CAPABILITIES**: CI check for go mod tidy; unused dependency detection; module graph visualization.

**RECOMMENDED_DIRECTION**: Add go mod tidy check to CI pipeline; run go mod verify; automate module health report.

**DEPENDENCIES**: CAT-26 CI/CD.

## PARAM-096: Static Analysis Tooling

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-096 |
| **CATEGORY_ID** | CAT-31 |
| **CATEGORY_NAME** | Code Quality |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without static analysis, bugs, security issues, and style violations pass into production unnoticed |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md (static verification: all CONFIRMED_ABSENCE) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: evidence/06 confirms complete absence of linters: no golangci-lint, no staticcheck, no go vet integration. No CI linting step. No code quality enforcement at any stage of development.

**WHY_THIS_SCORE**: Confirmed zero static analysis tooling (0). Score 4 requires golangci-lint with comprehensive ruleset enforced in CI.

**MISSING_CAPABILITIES**: golangci-lint configuration; go vet in CI; staticcheck integration; lint error gating in CI.

**RECOMMENDED_DIRECTION**: Configure golangci-lint with recommended ruleset; add lint step to CI; resolve all existing lint issues before enforcement.

**DEPENDENCIES**: HARD: CAT-26 CI/CD for enforcement.

## PARAM-097: Coding Standards Enforcement

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-097 |
| **CATEGORY_ID** | CAT-31 |
| **CATEGORY_NAME** | Code Quality |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Inconsistent coding style reduces readability and increases maintenance overhead |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No coding standards document exists. No gofmt/gofumpt enforcement in CI. No code review checklist. Convention adherence relies entirely on developer discipline. Inconsistencies in error handling, naming, and file organization are evident across services.

**WHY_THIS_SCORE**: No enforced standards (1). Score 4 requires documented coding standards with automated enforcement (gofumpt, linters, review checklist).

**MISSING_CAPABILITIES**: Coding standards document; gofumpt in CI; code review checklist; automated formatting enforcement.

**RECOMMENDED_DIRECTION**: Create Go coding standards document; enforce gofumpt in CI; create PR review checklist template.

**DEPENDENCIES**: PARAM-096 (static analysis).

## PARAM-098: Code Review Practices

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-098 |
| **CATEGORY_ID** | CAT-31 |
| **CATEGORY_NAME** | Code Quality |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | LOW |
| **RISK_IF_IGNORED** | Direct pushes to main bypass peer review and increase defect injection risk |
| **EVIDENCE** | evidence/00-evidence-manifest.md; evidence/06-testing-code-quality-evidence.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No evidence of code review practices can be verified from repository contents. No pull request templates, no review guidelines, no required reviewers. Git history shows direct pushes to main branches.

**WHY_THIS_SCORE**: No verifiable evidence of code review process (1). Score 3 requires branch protection rules and PR template.

**MISSING_CAPABILITIES**: Branch protection rules; PR template; required reviews for main branch; review checklist.

**RECOMMENDED_DIRECTION**: Implement branch protection; create PR template; require at least one review for merges to main.

**DEPENDENCIES**: PARAM-097 (coding standards).

## PARAM-099: PII Field Inventory

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-099 |
| **CATEGORY_ID** | CAT-32 |
| **CATEGORY_NAME** | Data Privacy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without a maintained PII register, compliance gaps go undetected and breach notification cannot be timely |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (PII-001 through PII-032) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: evidence/08 catalogs 32 sensitive data fields across 12 project-scoped data classes. Fields include farmer name, phone, address, bank details, claim descriptions, policy details, OTP values, JWT tokens, and passwords. The inventory was created during the audit, not pre-existing.

**WHY_THIS_SCORE**: Audit-created PII inventory but no pre-existing data privacy program (2). Score 4 requires maintained PII inventory as living document with ownership and review cadence.

**MISSING_CAPABILITIES**: Maintained PII register; field-level ownership; classification review process; privacy impact assessment.

**RECOMMENDED_DIRECTION**: Formalize PII register as living document; assign data stewards per data class; establish quarterly review.

**DEPENDENCIES**: None.

## PARAM-100: PII Storage Protection

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-100 |
| **CATEGORY_ID** | CAT-32 |
| **CATEGORY_NAME** | Data Privacy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Plaintext PII in SQLite exposes sensitive data in any database breach or backup compromise |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (plaintext OTP, hashed passwords, JWT storage) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: PII storage protection is inconsistent. Passwords are bcrypt-hashed (good). OTPs are plaintext (critical gap, confirmed via FINDING-SEC-001). JWT tokens are stored in database for session tracking. PII fields (name, phone, address, bank details) are stored in plaintext in SQLite.

**WHY_THIS_SCORE**: Partial protection (passwords hashed) but significant gaps (OTP plaintext, PII plaintext) (2). Score 4 requires encryption-at-rest for sensitive PII fields.

**MISSING_CAPABILITIES**: OTP hashing; sensitive field encryption-at-rest; encryption key management; PII field-level access logging.

**RECOMMENDED_DIRECTION**: Implement column-level encryption for sensitive fields; hash OTPs before storage; add PII access audit logging.

**DEPENDENCIES**: HARD: PARAM-024 (OTP storage).

## PARAM-101: PII in API Responses

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-101 |
| **CATEGORY_ID** | CAT-32 |
| **CATEGORY_NAME** | Data Privacy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Unrestricted PII exposure in responses violates data minimization and increases breach impact |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (API_EXPOSURE column); ANALYSIS-09 Section 7 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: API responses expose PII fields (farmer name, phone, address, bank account numbers) in response bodies. evidence/08 API_EXPOSURE column documents which fields are returned. No PII masking for non-privileged roles. No role-based response filtering.

**WHY_THIS_SCORE**: PII exposed in API responses without role-based filtering (2). Score 4 requires role-based PII masking in responses.

**MISSING_CAPABILITIES**: PII masking for non-privileged roles; role-based response field filtering; response minimization audit.

**RECOMMENDED_DIRECTION**: Implement response interceptor that masks PII fields based on requesting user role; audit all API responses for over-exposure.

**DEPENDENCIES**: CAT-08 Authorization for role-based filtering.

## PARAM-102: PII in Log Output

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-102 |
| **CATEGORY_ID** | CAT-32 |
| **CATEGORY_NAME** | Data Privacy |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 5 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | PII in logs persists in log storage, backup, and SIEM, creating secondary exposure points outside database controls |
| **EVIDENCE** | evidence/08-data-privacy-evidence.md (3 critical log exposures in auth-service) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: evidence/08 identifies 3 critical log exposures in auth-service where PII (OTP values, personal data) is logged in plaintext. No PII redaction in logging. No log access controls. No log retention policy.

**WHY_THIS_SCORE**: Confirmed PII exposure in logs (1). Score 5 requires automatic PII redaction, strict log access controls, retention policy, and regular log audit.

**MISSING_CAPABILITIES**: PII redaction in log output; log access control; log retention policy; automated log audit for PII leaks.

**RECOMMENDED_DIRECTION**: Implement log redaction for known PII patterns; restrict log access; set retention policy; add periodic log audit.

**DEPENDENCIES**: HARD: PARAM-060 (sensitive data in logs) + PARAM-099 (PII inventory).

## PARAM-103: Feature Flag Infrastructure

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-103 |
| **CATEGORY_ID** | CAT-33 |
| **CATEGORY_NAME** | Feature Flags |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | N/A |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-33: NOT_CURRENTLY_JUSTIFIED_CATEGORY) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No feature flag infrastructure exists. The application does not use feature toggles, A/B testing, or gradual rollout patterns. All feature code is deployed at once. Given the current deployment manual process and small team size, feature flags have not been a requirement.

**WHY_THIS_SCORE**: Category not justified for current system scale. Marked N/A.

**MISSING_CAPABILITIES**: N/A.

**RECOMMENDED_DIRECTION**: Introduce feature flags only when multiple simultaneous feature development requires safe rollout or A/B testing.

**DEPENDENCIES**: None.

## PARAM-104: Multi-Tenancy Model

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-104 |
| **CATEGORY_ID** | CAT-34 |
| **CATEGORY_NAME** | Multi-Tenancy |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | N/A |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-34: NOT_CURRENTLY_JUSTIFIED_CATEGORY) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No multi-tenancy implementation. The database schema uses farmer_id for data isolation between farmers but is not a multi-tenant architecture. No tenant isolation, no tenant-specific configuration, no tenant routing. The current single-organization deployment model does not require multi-tenancy.

**WHY_THIS_SCORE**: Category not justified for current deployment model. Marked N/A.

**MISSING_CAPABILITIES**: N/A.

**RECOMMENDED_DIRECTION**: If the platform is offered as SaaS to multiple organizations, implement row-level tenant isolation first, then database-per-tenant if regulatory requirements demand.

**DEPENDENCIES**: None.

## PARAM-105: Event-Driven Patterns

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-105 |
| **CATEGORY_ID** | CAT-35 |
| **CATEGORY_NAME** | Event-Driven Architecture |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | N/A |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-35: NOT_CURRENTLY_JUSTIFIED_CATEGORY) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No event-driven architecture elements. No message broker, no event bus, no pub/sub, no event sourcing, no CQRS. The architecture is synchronous request-response with shared database for service communication. Given low throughput and single-node deployment, event-driven patterns are not justified.

**WHY_THIS_SCORE**: Category not justified for current architecture scale. Marked N/A.

**MISSING_CAPABILITIES**: N/A.

**RECOMMENDED_DIRECTION**: If cross-service coupling becomes untenable, consider event-driven integration for specific workflows (claim status changes, policy lifecycle events).

**DEPENDENCIES**: None.

## PARAM-106: API Documentation (OpenAPI)

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-106 |
| **CATEGORY_ID** | CAT-36 |
| **CATEGORY_NAME** | Documentation |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 4 |
| **GAP** | 4 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Without API documentation, frontend integration and third-party use require reading handler source code directly |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section F (9 docs found, missing OpenAPI) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No OpenAPI/Swagger specification exists for any service. evidence/09 Section F confirms OpenAPI as missing. Frontend developers must read Go handler code to understand API contracts. No API documentation tooling (swaggo, go-swagger).

**WHY_THIS_SCORE**: Zero API documentation (0). Score 4 requires auto-generated OpenAPI spec with interactive documentation (Swagger UI).

**MISSING_CAPABILITIES**: OpenAPI specification; Swagger UI endpoint; API documentation in CI; documentation review for API changes.

**RECOMMENDED_DIRECTION**: Integrate swaggo for auto-generated OpenAPI from Go annotations; serve Swagger UI; enforce documentation in CI.

**DEPENDENCIES**: HARD: CAT-03 API Design for consistent contracts.

## PARAM-107: Architecture Decision Records

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-107 |
| **CATEGORY_ID** | CAT-36 |
| **CATEGORY_NAME** | Documentation |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Undocumented architectural decisions are lost when team members leave, leading to repeated mistakes |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section F |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No ADRs exist. Key architectural decisions (service decomposition, SQLite choice, shared database, OTP approach) are undocumented. evidence/09 Section F confirms ADRs as missing from the 9 docs found.

**WHY_THIS_SCORE**: Zero ADRs (0). Score 3 requires ADRs for all significant architectural decisions with date, context, decision, and consequences.

**MISSING_CAPABILITIES**: ADR creation process; ADR template; historical ADRs for past decisions.

**RECOMMENDED_DIRECTION**: Create ADR template; document past key decisions as ADRs; establish ADR process for future decisions.

**DEPENDENCIES**: PARAM-106 (documentation foundation).

## PARAM-108: Operational Runbooks

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-108 |
| **CATEGORY_ID** | CAT-36 |
| **CATEGORY_NAME** | Documentation |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Without runbooks, incident response relies on individual knowledge and is not repeatable |
| **EVIDENCE** | evidence/09-supporting-verifications.md Section F |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No operational runbooks exist. evidence/09 Section F confirms runbooks as absent from found documentation. Deployment, incident response, backup/restore, and monitoring procedures are undocumented.

**WHY_THIS_SCORE**: Zero operational runbooks (0). Score 3 requires basic runbooks for deployment, backup/restore, and common incidents.

**MISSING_CAPABILITIES**: Deployment runbook; backup/restore procedure; incident response runbook; monitoring handbook.

**RECOMMENDED_DIRECTION**: Create deployment runbook (manual steps or automated); create backup/restore procedure; document common incident response steps.

**DEPENDENCIES**: CAT-38 Incident Readiness.

## PARAM-109: Graceful Shutdown Implementation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-109 |
| **CATEGORY_ID** | CAT-37 |
| **CATEGORY_NAME** | Production Readiness |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Missing graceful shutdown causes in-flight request loss and potential data corruption on restart or deploy |
| **EVIDENCE** | ANALYSIS-08 Section 13 (per-service table) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: ANALYSIS-08 Section 13 reveals no service implements proper graceful shutdown. SIGTERM causes immediate process termination without draining connections. In-flight requests are lost. Database connections are not cleanly closed.

**WHY_THIS_SCORE**: No graceful shutdown across all services (1). Score 4 requires signal handling, connection draining, and configurable shutdown timeout per service.

**MISSING_CAPABILITIES**: os.Signal handler; http.Server Shutdown() call; database connection drain; in-flight request completion; shutdown timeout.

**RECOMMENDED_DIRECTION**: Implement signal handler catching SIGTERM/SIGINT; call http.Server.Shutdown() with context; drain DB pool; set 30s timeout.

**DEPENDENCIES**: HARD: PARAM-092 (shutdown lifecycle).

## PARAM-110: Resource Limit Configuration

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-110 |
| **CATEGORY_ID** | CAT-37 |
| **CATEGORY_NAME** | Production Readiness |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Unlimited resource consumption can cause noisy-neighbor effects and host-level OOM kills |
| **EVIDENCE** | evidence/07-container-quality-evidence.md (no resource limits in compose) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No resource limits configured anywhere. Docker compose has no mem_limit or cpus. No Go runtime configuration (GOMAXPROCS, GOMEMLIMIT). No ulimit configuration. Services can consume unlimited host resources.

**WHY_THIS_SCORE**: No resource limits at any layer (1). Score 4 requires memory/CPU limits in compose, Go runtime configuration, and resource monitoring.

**MISSING_CAPABILITIES**: Docker compose memory/CPU limits; GOMAXPROCS setting; GOMEMLIMIT configuration; resource usage monitoring.

**RECOMMENDED_DIRECTION**: Set memory and CPU limits per service in docker-compose; configure GOMAXPROCS to match CPU limit; add resource monitoring.

**DEPENDENCIES**: CAT-27 Containerization for compose limits.

## PARAM-111: File Descriptor and Connection Management

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-111 |
| **CATEGORY_ID** | CAT-37 |
| **CATEGORY_NAME** | Production Readiness |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Resource leaks (file handles, DB connections) degrade performance and eventually cause service failure |
| **EVIDENCE** | ANALYSIS-08 Section 11 (RSRC-001 through RSRC-010) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: ANALYSIS-08 identifies 10 resource lifecycle issues (RSRC-001 through RSRC-010). Database connections use sql.Open with default pool settings (no max open, max idle, or lifetime configuration). File handles for report generation and uploads lack guaranteed cleanup.

**WHY_THIS_SCORE**: Default resource management with identified gaps (2). Score 4 requires explicit connection pool limits, file handle lifecycle management, and resource leak detection.

**MISSING_CAPABILITIES**: MaxOpenConns/MaxIdleConns/ConnMaxLifetime configuration; ensured file handle closure in all paths; resource leak detection.

**RECOMMENDED_DIRECTION**: Configure SQL connection pool limits; audit file handle lifecycle; add deferred close patterns; test for resource leaks.

**DEPENDENCIES**: PARAM-109 (graceful shutdown) for connection drain.

## PARAM-112: Incident Response Plan

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-112 |
| **CATEGORY_ID** | CAT-38 |
| **CATEGORY_NAME** | Incident Readiness |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 0 |
| **TARGET_SCORE** | 3 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Without an incident response plan, response is ad-hoc, slow, and inconsistent |
| **EVIDENCE** | evidence/09-supporting-verifications.md (GAP-P5A-011: CONFIRMED_ABSENCE) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: No incident response plan exists. evidence/09 confirms complete absence of incident readiness. No on-call rotation, no escalation matrix, no incident classification, no postmortem process, no communication templates. The system runs without any structured incident response capability.

**WHY_THIS_SCORE**: Confirmed zero incident response planning (0). Score 3 requires basic incident response plan with classification, escalation, and communication templates.

**MISSING_CAPABILITIES**: Incident response document; severity classification; escalation matrix; on-call rotation; postmortem process.

**RECOMMENDED_DIRECTION**: Create incident response plan document; define severity levels; document escalation paths; establish postmortem process.

**DEPENDENCIES**: CAT-17 Observability for detection capability.

## PARAM-113: Cost Monitoring and Optimization

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-113 |
| **CATEGORY_ID** | CAT-39 |
| **CATEGORY_NAME** | Cost and Resource Efficiency |
| **SUITABILITY** | na |
| **CURRENT_SCORE** | N/A |
| **TARGET_SCORE** | N/A |
| **GAP** | N/A |
| **STATUS** | na |
| **CONFIDENCE** | LOW |
| **RISK_IF_IGNORED** | N/A |
| **EVIDENCE** | 10-pass-5a-evidence-coverage-reconciliation.md (CAT-39: INSUFFICIENT_FOR_SCORING) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Insufficient evidence exists to score cost and resource efficiency. No cloud infrastructure cost data, no resource utilization metrics, no cost allocation tagging. The system runs on unknown infrastructure. GIS report image at ~1GB+ suggests potential optimization.

**WHY_THIS_SCORE**: Category has INSUFFICIENT_FOR_SCORING evidence. Marked N/A for this pass. Score evaluation requires infrastructure cost data and resource utilization metrics not available from repository evidence.

**MISSING_CAPABILITIES**: Infrastructure cost data; resource utilization metrics; cost allocation; optimization opportunities assessment.

**RECOMMENDED_DIRECTION**: Conduct infrastructure cost analysis; implement resource utilization monitoring; identify cost optimization opportunities (GIS image size, shared SQLite consolidation).

**DEPENDENCIES**: CAT-17 Observability for utilization metrics.

## PARAM-114: DRY (Don't Repeat Yourself) Adherence

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-114 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Code duplication increases maintenance burden and bug propagation across services |
| **EVIDENCE** | ANALYSIS-08 Section 3; ANALYSIS-09 Sections 6, 8 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Code duplication exists across services. Shared types in shared/go.mod help but each service duplicates similar repository and handler patterns. Error handling logic is duplicated (no shared error utility). Validation bindings are defined independently per route without reuse.

**WHY_THIS_SCORE**: Some sharing via shared module but significant duplication remains (2). Score 4 requires systematic code reuse with shared utilities for common patterns.

**MISSING_CAPABILITIES**: Shared error handling utility; reusable validation patterns; common middleware library; handler/repository code generation.

**RECOMMENDED_DIRECTION**: Extract common patterns into shared module; create middleware factory; consider code generation for repetitive CRUD handlers.

**DEPENDENCIES**: CAT-02 Project Structure.

## PARAM-115: Separation of Concerns

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-115 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Layer boundary violations erode maintainability and make testing more difficult |
| **EVIDENCE** | ANALYSIS-08 Section 3 (layering) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Services follow a layered architecture: handlers ? services ? repositories. This provides clear separation between HTTP handling, business logic, and data access. Some violations exist (handlers importing repositories directly). Dependency injection is ad-hoc (manual wiring in main.go).

**WHY_THIS_SCORE**: Established layered pattern with minor violations (3). Score 4 requires strict layer boundary enforcement with interface-based dependency injection.

**MISSING_CAPABILITIES**: Interface-based repository definitions; constructor injection; layer violation linter; dependency graph validation.

**RECOMMENDED_DIRECTION**: Define repository interfaces in handler packages; wire via constructors in main.go; add layer boundary lint rule.

**DEPENDENCIES**: PARAM-002 (layer separation).

## PARAM-116: Error Handling Philosophy

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-116 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Inconsistent error handling makes debugging harder and increases risk of information leakage through error messages |
| **EVIDENCE** | ANALYSIS-08 Section 10 (ERR-001 through ERR-003) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Error handling is inconsistent across services. Some errors are wrapped with context (Pattern A), most are returned as bare errors (Pattern B), some are logged and returned (Pattern C). No shared error philosophy documentation. No error type hierarchy.

**WHY_THIS_SCORE**: Inconsistent error philosophy across services (2). Score 4 requires documented error handling strategy with consistent implementation.

**MISSING_CAPABILITIES**: Documented error handling philosophy; error type hierarchy; error wrapping rules; error classification at boundaries.

**RECOMMENDED_DIRECTION**: Document error handling strategy; implement error types; enforce consistent wrapping rules in linting.

**DEPENDENCIES**: PARAM-013 (error classification).

## PARAM-117: Testability

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-117 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 4 |
| **GAP** | 3 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Low testability discourages testing and makes automated test coverage difficult to achieve |
| **EVIDENCE** | evidence/06-testing-code-quality-evidence.md; ANALYSIS-08 Section 3 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Code is not designed for testability. Direct repository imports make mocking difficult. No interfaces in handler packages. Database-dependent code cannot be tested without a live SQLite. Dependency injection is manual. No test helpers, no test doubles, no factory functions.

**WHY_THIS_SCORE**: Code structure hinders testing (1). Score 4 requires testable design with interfaces, dependency injection, and test helpers.

**MISSING_CAPABILITIES**: Interface-based dependencies; mock generation; test helpers/factories; test-specific build tags.

**RECOMMENDED_DIRECTION**: Introduce interfaces for all external dependencies; use constructor injection; generate mocks with mockgen; write test helpers.

**DEPENDENCIES**: HARD: PARAM-079 (unit tests) + PARAM-115 (separation of concerns).

## PARAM-118: Consistency of Conventions

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-118 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Inconsistent conventions across services increase cognitive load and slow developer onboarding |
| **EVIDENCE** | evidence/00-evidence-manifest.md (50 Go files) |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Conventions vary across services. Naming patterns differ: some use snake_case JSON tags, others camelCase. Error handling patterns differ. File organization varies. Import ordering is inconsistent. No convention documentation exists.

**WHY_THIS_SCORE**: Partial convention consistency with service-level variation (2). Score 4 requires documented conventions with automated enforcement across all services.

**MISSING_CAPABILITIES**: Convention documentation; cross-service convention audit; automated convention enforcement; convention review process.

**RECOMMENDED_DIRECTION**: Document conventions per Go best practices; run cross-service convention audit; enforce via CI linting.

**DEPENDENCIES**: PARAM-097 (coding standards).

## PARAM-119: Single Responsibility

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-119 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 3 |
| **TARGET_SCORE** | 4 |
| **GAP** | 1 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Files exceeding responsibility boundaries become hard to test and maintain |
| **EVIDENCE** | ANALYSIS-08 Section 3; evidence/00-evidence-manifest.md |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Service boundaries generally follow single responsibility: auth handles auth, customer handles domain entities, analytics handles reports, gis handles maps. Within services, files have focused responsibilities (handlers/, models/, repository/). Some exceptions exist where files exceed 500 lines.

**WHY_THIS_SCORE**: Good service-level separation with minor file-level violations (3). Score 4 requires strict file size limits and focused package responsibility.

**MISSING_CAPABILITIES**: File size limits; package responsibility documentation; cyclomatic complexity limits.

**RECOMMENDED_DIRECTION**: Set max file length (500 lines); split oversized files; add cyclomatic complexity linting.

**DEPENDENCIES**: PARAM-096 (static analysis).

## PARAM-120: Dependency Injection

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-120 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 2 |
| **TARGET_SCORE** | 4 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | HIGH |
| **RISK_IF_IGNORED** | Global state and manual wiring make testing harder and reduce code flexibility |
| **EVIDENCE** | ANALYSIS-08 Section 3 |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Dependencies are wired manually in main.go constructor-style. No DI framework (wire, dig, fx) is used. Some packages access global variables (DB handles) instead of receiving dependencies through constructors. Testing requires manual mock wiring without DI container.

**WHY_THIS_SCORE**: Manual constructor wiring with some global state (2). Score 4 requires clean constructor injection for all dependencies with no global state.

**MISSING_CAPABILITIES**: Interface-based dependencies throughout; elimination of global state; DI container for complex wiring; mock-friendly design.

**RECOMMENDED_DIRECTION**: Replace global DB handles with constructor injection; introduce Google Wire for DI code generation; eliminate remaining global state.

**DEPENDENCIES**: HARD: PARAM-115 (separation of concerns) + PARAM-117 (testability).

## PARAM-121: Consistent Code Documentation

| Field | Value |
|-------|-------|
| **PARAMETER_ID** | PARAM-121 |
| **CATEGORY_ID** | CAT-40 |
| **CATEGORY_NAME** | Backend Engineering Principles |
| **SUITABILITY** | score |
| **CURRENT_SCORE** | 1 |
| **TARGET_SCORE** | 3 |
| **GAP** | 2 |
| **STATUS** | open |
| **CONFIDENCE** | MEDIUM |
| **RISK_IF_IGNORED** | Poor documentation of exported symbols makes the codebase harder to navigate and use |
| **EVIDENCE** | evidence/00-evidence-manifest.md; evidence/09-supporting-verifications.md Section F |
| **RELATED_ROUTES** | -- |
| **RELATED_MUTATIONS** | -- |
| **RELATED_FINDINGS** | -- |

**CURRENT_IMPLEMENTATION**: Go documentation comments (// Package xxx, // FunctionXxx) are sparse. Many exported functions lack doc comments. Some packages have package-level doc comments, others don't. No documentation generation (godoc) is used. No documentation quality check exists.

**WHY_THIS_SCORE**: Sparse Go doc comments (1). Score 3 requires documented exported symbols with package-level docs and godoc CI check.

**MISSING_CAPABILITIES**: Exported symbol doc comments; package-level documentation; godoc lint check in CI; documentation quality metric.

**RECOMMENDED_DIRECTION**: Add doc comments to all exported symbols; add package-level documentation; enforce via golangci-lint comment check.

**DEPENDENCIES**: PARAM-096 (static analysis) for lint enforcement.
