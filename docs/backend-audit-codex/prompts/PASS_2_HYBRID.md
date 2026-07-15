You are performing PASS 2 of a six-pass forensic backend engineering audit of the current repository.

IMPORTANT CROSS-AGENT HANDOFF:

PASS 1 was completed by OpenAI Codex GPT-5.6 Terra.

You did NOT perform Pass 1.

The Pass 1 artifacts are persisted in the repository and are the only prior-pass evidence you should consume.

Do not assume Codex's conclusions are correct merely because they are persisted.

Treat Pass 1 as an evidence index and route inventory.

For every security-critical conclusion in this pass, independently verify the relevant claim against actual repository source code.

Do NOT rerun broad repository inventory.

Do NOT recursively rediscover the entire repository.

Do NOT perform another complete route-enumeration pass unless a concrete contradiction is discovered.

The purpose of the persisted Pass 1 evidence is to direct source verification and avoid paying the cost of broad repository exploration again.

Read and obey the repository-root AGENTS.md.

Read first:

docs/backend-audit-codex/evidence/00-evidence-manifest.md
docs/backend-audit-codex/evidence/03-route-security-matrix.md
docs/backend-audit-codex/validation/pass-1-validation.md

Read:

docs/backend-audit-codex/evidence/01-repository-inventory.md

or:

docs/backend-audit-codex/evidence/02-service-architecture.md

ONLY when a specific service, file, architecture, middleware, or trust-boundary fact is required for this security pass.

PASS 1 REPORTED:

FILES_INSPECTED: 213
BACKEND_EXECUTABLES: 4
SERVICES_IDENTIFIED: 4
ROUTES_IDENTIFIED: 49
CLIENT_CONTROLLED_ID_ROUTES: 27
ARCHITECTURE_CLASSIFICATION: MULTIPLE BACKEND SERVICES
PASS_1_VALIDATION: 11/11

These counts are navigation anchors, not unquestionable facts.

If actual source code contradicts a Pass 1 artifact:

1. verify the contradiction directly against source,
2. document the exact contradiction,
3. use source code as authoritative,
4. do not silently rewrite Pass 1 evidence,
5. record the contradiction in the relevant Pass 2 output and pass-2-validation.md.

GOAL:

Perform source-supported forensics of authentication, password handling, JWT, OTP/MFA, authorization, BOLA/IDOR, trust boundaries, and applicable API security risks.

PASS 2 IS SECURITY ANALYSIS.

It is NOT:
- a broad repository inventory,
- a maturity scoring pass,
- a backlog creation pass,
- an implementation pass.

Continue with all remaining GOAL, CONSTRAINTS, DONE WHEN, OUTPUT FILES, and PART A through PART I instructions from the Pass 2 specification below.
CONSTRAINTS:
- Do not read docs/backend-audit/ in this pass.
- Do not perform full maturity scoring.
- Do not create the master backlog.
- Do not assign final implementation priorities.
- Do not modify application/configuration files.
- Do not call a vulnerability confirmed without a complete code-supported attack path.
- Use NOT VERIFIED where evidence is insufficient.
- Persist exact finding IDs to output files.
- Do not force OWASP categories to produce findings.
- Do not delegate final vulnerability classification to subagents. If subagents are used for narrow searches, independently verify their evidence in the main task.

DONE WHEN:
Authentication and OTP state paths are reconstructed, every resource-identifier route is reviewed for authorization, findings are classified by evidence strength, all validation checks are recorded, and Git review shows no non-audit modification caused by the pass.

==================================================
OUTPUT FILES
==================================================

Create only:
docs/backend-audit-codex/analysis/04-authentication-analysis.md
docs/backend-audit-codex/analysis/05-otp-mfa-analysis.md
docs/backend-audit-codex/analysis/06-authorization-analysis.md
docs/backend-audit-codex/analysis/07-security-threat-analysis.md
docs/backend-audit-codex/validation/pass-2-validation.md

==================================================
PART A — AUTHENTICATION FLOW RECONSTRUCTION
==================================================

Trace actual source paths for:
registration
password validation
password persistence
login request
user lookup
password verification
OTP requirement
OTP generation
OTP persistence
OTP delivery/simulated delivery
OTP verification
token generation
token response
client storage assumptions only where verifiable
token presentation
token validation
identity extraction
request context
protected handler

Do not assume every step exists.

Use AUTH-STEP-001, AUTH-STEP-002, ...

For each:
STEP:
SOURCE_SYMBOL:
INPUT:
SECURITY_DECISION:
OUTPUT:
NEXT_STEP:
EVIDENCE:

==================================================
PART B — PASSWORD SECURITY
==================================================

Inspect:
- hashing algorithm
- parameters/cost
- salt behavior
- plaintext exposure
- validation
- minimum/maximum length
- complexity if present
- normalization
- password reset
- password change
- account enumeration
- brute-force protection
- login rate limiting
- authentication event logging

Cite exact repository-relative evidence.
Do not automatically classify missing complexity rules as critical.

==================================================
PART C — JWT FORENSICS
==================================================

Trace token creation and validation separately.

Inspect:
SIGNING_ALGORITHM
SIGNING_KEY_SOURCE
DEFAULT_KEY_BEHAVIOR
KEY_STRENGTH_ASSUMPTIONS
CLAIMS_TYPE
SUBJECT
USER_ID_CLAIM
ROLE_CLAIM
ISSUER
AUDIENCE
ISSUED_AT
NOT_BEFORE
EXPIRATION
ACCESS_TOKEN_LIFETIME
REFRESH_TOKEN_EXISTENCE
REFRESH_TOKEN_PERSISTENCE
REFRESH_TOKEN_ROTATION
REFRESH_TOKEN_REUSE_DETECTION
REVOCATION
LOGOUT
SESSION_INVALIDATION

For validation inspect:
- signature verification
- allowed algorithm restriction
- algorithm-confusion resistance
- expiration
- issuer
- audience
- required claims
- malformed token handling
- missing token handling
- Bearer parsing
- identity extraction
- context propagation

Create:

| Validation Property | Token Generation | Token Validation | Enforced | Evidence | Risk |
|---|---|---|---|---|---|

Map JWT middleware to Pass 1 ROUTE IDs.
Do not say APIs are publicly exposed until route registration and middleware application are verified.

==================================================
PART D — OTP/MFA FORENSIC STATE MACHINE
==================================================

Determine:
GENERATION_FUNCTION:
RANDOMNESS_SOURCE:
OTP_LENGTH:
OTP_CHARACTER_SPACE:
APPROXIMATE_ENTROPY:
STORAGE_TABLE:
STORAGE_COLUMN:
STORAGE_FORMAT:
EXPIRATION_FIELD:
EXPIRATION_DURATION:
EXPIRATION_ENFORCEMENT:
USER_BINDING:
PURPOSE_BINDING:
SESSION_OR_CHALLENGE_BINDING:
ATTEMPT_COUNTER:
ATTEMPT_LIMIT:
RESEND_LIMIT:
RESEND_COOLDOWN:
OLD_OTP_INVALIDATION:
SUCCESS_INVALIDATION:
SINGLE_USE_ENFORCEMENT:
CONCURRENT_VALID_OTPS:
CONCURRENT_VERIFICATION_RISK:
LOGGING_EXPOSURE:
API_RESPONSE_EXPOSURE:

Create actual OTP transitions:

STATE:
EVENT:
GUARD:
DATABASE_OPERATION:
NEXT_STATE:
ATOMIC:
EVIDENCE:

Identify races only when source supports them.

==================================================
PART E — OTP STORAGE DESIGN ANALYSIS
==================================================

Do not automatically recommend bcrypt.

Compare:
PLAINTEXT
BCRYPT
ARGON2ID
SHA-256
HMAC-SHA-256 WITH SERVER-SIDE PEPPER/SECRET
OTHER KEYED HASH DESIGN IF APPROPRIATE

Evaluate:
- low OTP entropy
- offline DB compromise
- application-secret compromise
- brute-force economics
- verification latency
- rate limiting
- operational complexity
- Go implementation suitability
- current architecture

Create:

| Design | Offline DB Compromise | Low-Entropy Resistance | Verification Cost | Operational Complexity | Suitability |
|---|---|---|---|---|---|

Then:
RECOMMENDED_OTP_VERIFICATION_DESIGN:
WHY:
THREAT_MODEL_ASSUMPTIONS:

No implementation code.

==================================================
PART F — AUTHORIZATION RECONSTRUCTION
==================================================

Identify every role from schema, constants, models, JWT claims, middleware, handlers, and services.

For every Pass 1 route reconstruct:
AUTHENTICATED_PRINCIPAL:
ROLE_SOURCE:
RESOURCE:
RESOURCE_IDENTIFIER_SOURCE:
OWNERSHIP_RELATIONSHIP:
ROLE_CHECK:
OWNERSHIP_CHECK:
AUTHORIZATION_DECISION_POINT:

Create:

| Route ID | Principal Available | Resource | Client-Controlled ID | Role Check | Ownership Check | Effective Authorization |
|---|---|---|---|---|---|---|

Effective Authorization:
DENY BY DEFAULT
ROLE AUTHORIZED
RESOURCE AUTHORIZED
ROLE + RESOURCE AUTHORIZED
AUTHENTICATED ONLY
CLIENT ID TRUSTED
NO AUTHORIZATION
NOT VERIFIED

Create role capability matrix:

| Role | Resource | Create | Read | Update | Delete | Approve | Cancel | Special Operations | Enforcement Evidence |
|---|---|---|---|---|---|---|---|---|---|

Do not infer intended permissions solely from frontend UI.

==================================================
PART G — BOLA/IDOR ANALYSIS
==================================================

For every route containing a resource identifier:
1. Identify attacker-controlled input.
2. Identify whether authenticated identity exists.
3. Identify resource ownership relation.
4. Identify role requirements.
5. Trace database lookup.
6. Trace authorization decision.
7. Determine whether changing the identifier could access another principal's resource.

Classify:
CONFIRMED VULNERABILITY
HIGH-CONFIDENCE SECURITY WEAKNESS
DEFENSE-IN-DEPTH GAP
POTENTIAL RISK
SAFE BY IMPLEMENTATION
NOT VERIFIED

CONFIRMED VULNERABILITY requires a complete code-supported attack path.

For every confirmed or high-confidence issue:

FINDING_ID:
TITLE:
CLASSIFICATION:
CONFIDENCE:
SEVERITY:
ATTACK_PREREQUISITE:
ATTACKER_CONTROLLED_INPUT:
AFFECTED_ROUTE_IDS:
AUTHENTICATION_STATE:
AUTHORIZATION_FAILURE:
DATABASE_PATH:
ATTACK_PATH:
DATA_AT_RISK:
BUSINESS_IMPACT:
EXISTING_MITIGATION:
MISSING_MITIGATION:
REPOSITORY_EVIDENCE:

Use FINDING-SEC-001, FINDING-SEC-002, ...

==================================================
PART H — TRUST BOUNDARY AND API SECURITY ANALYSIS
==================================================

Construct only verified trust boundaries, including where present:
Browser → Nginx
Nginx → backend
Backend → SQLite
Backend → filesystem
Service → service
Backend → external integration

Review applicable risks:
broken object-level authorization
broken authentication
broken function-level authorization
unrestricted resource consumption
mass assignment
SSRF
injection
path traversal
unsafe file handling
sensitive data exposure
CORS
CSRF applicability
JWT weaknesses
brute force
rate limiting
debug exposure
report/PDF generation
geospatial input handling
denial-of-service opportunities

Do not force a finding.
Use the same FINDING format for real findings.

==================================================
PART I — PASS 2 VALIDATION
==================================================

Create pass-2-validation.md.

CHECK-P2-001 — Login flow traced end-to-end.
CHECK-P2-002 — JWT generation traced.
CHECK-P2-003 — JWT validation traced.
CHECK-P2-004 — JWT middleware mapped to Pass 1 routes.
CHECK-P2-005 — OTP generation traced.
CHECK-P2-006 — OTP persistence traced.
CHECK-P2-007 — OTP verification traced to terminal state.
CHECK-P2-008 — OTP storage alternatives technically compared.
CHECK-P2-009 — Every resource-identifier route reviewed for BOLA/IDOR.
CHECK-P2-010 — Every confirmed vulnerability has a complete code-supported path.
CHECK-P2-011 — Role capability matrix is evidence-based.
CHECK-P2-012 — Trust boundaries are source/configuration supported.
CHECK-P2-013 — No maturity scoring performed.
CHECK-P2-014 — No final implementation priorities assigned.
CHECK-P2-015 — Git diff/status reviewed and no non-audit modification was caused by this pass.

For each:
CHECK_ID:
STATUS: PASS / FAIL / PARTIAL
EVIDENCE:
NOTES:

Before final response, re-open all outputs and reconcile finding IDs, route IDs, and counts.

FINAL CHAT RESPONSE — RESPOND ONLY:

PASS_2_COMPLETE: YES / NO
AUTH_FLOW_STEPS: X
JWT_VALIDATION_PROPERTIES_REVIEWED: X
OTP_STATE_TRANSITIONS: X
ROUTES_REVIEWED_FOR_AUTHORIZATION: X
CONFIRMED_VULNERABILITIES: X
HIGH_CONFIDENCE_SECURITY_WEAKNESSES: X
NOT_VERIFIED_SECURITY_AREAS: X
VALIDATION_CHECKS_PASSED: X/15
OUTPUT_04: docs/backend-audit-codex/analysis/04-authentication-analysis.md
OUTPUT_05: docs/backend-audit-codex/analysis/05-otp-mfa-analysis.md
OUTPUT_06: docs/backend-audit-codex/analysis/06-authorization-analysis.md
OUTPUT_07: docs/backend-audit-codex/analysis/07-security-threat-analysis.md
