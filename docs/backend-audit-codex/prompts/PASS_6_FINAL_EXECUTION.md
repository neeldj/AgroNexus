You are performing PASS 6, the FINAL pass of a six-pass forensic backend engineering audit.

This task is being executed in OpenCode.

Read and obey AGENTS.md.

IMPORTANT EXECUTION RULE:
Persist conclusions to the required Markdown files as work progresses.
Do not rely on chat memory for exact IDs, counts, task mappings, dependencies, or scores.
Before using an exact count or identifier in a final artifact, reconcile it against the canonical persisted audit artifacts.

==================================================
CANONICAL PASS 5 TRUTH — MANDATORY RECONCILIATION
==================================================

PASS 5 completed adversarial source-truth reconciliation and surgical scoring correction.

Before deriving ANY task, dependency, priority value, maturity result, Top 20 ranking, Top 5 candidate, Gemini comparison conclusion, or handoff total, establish the following as canonical CURRENT Pass 5 aggregate truth:

TOTAL_PARAMETERS: 121
UNIQUE_PARAMETER_IDS: 121
APPLICABLE_PARAMETERS: 115
NA_PARAMETERS: 6
SUM_CURRENT_SCORE: 166
SUM_TARGET_SCORE: 434
CURRENT_RAW_SCORE: 1.44/5
TARGET_RAW_SCORE: 3.77/5
TARGET_ATTAINMENT: 38.25%

CURRENT_SCORE_DISTRIBUTION:
SCORE_0: 22
SCORE_1: 38
SCORE_2: 37
SCORE_3: 18
SCORE_4: 0
SCORE_5: 0
NA: 6

The canonical current scoring artifacts are:

docs/backend-audit-codex/scoring/13-full-parameter-audit.md
docs/backend-audit-codex/scoring/14-category-scorecard.md

The canonical Pass 5 validation artifact is:

docs/backend-audit-codex/validation/pass-5-validation.md

PASS 5 validation state:

ORIGINAL_PASS_5_VALIDATION_CHECKS: 15/15
POST_RECONCILIATION_VALIDATION_CHECKS: 20/20

Historical pre-correction values may legitimately remain inside correction records, validator-defect narratives, chronology sections, or descriptions of superseded states.

Examples of HISTORICAL values include:

171
1.49
39.40%
1.43
score distribution 21/37/38/18/1/0/6

Do NOT interpret historical references as current scoring truth.

CURRENT truth is:

166
1.44
38.25%
22/38/37/18/0/0/6

If a current scoring table contradicts the canonical truth above, record the contradiction in:

docs/backend-audit-codex/validation/FINAL_VALIDATION_REPORT.md

Do NOT silently modify Pass 1 through Pass 5 artifacts.

==================================================
READ ORDER
==================================================

Read first:

1. AGENTS.md

2. docs/backend-audit-codex/evidence/00-evidence-manifest.md

3. docs/backend-audit-codex/scoring/13-full-parameter-audit.md

4. docs/backend-audit-codex/scoring/14-category-scorecard.md

5. ALL files under:
   docs/backend-audit-codex/analysis/

6. Summary, status, correction, reconciliation, and final-validation sections of files under:
   docs/backend-audit-codex/validation/

Open detailed validation evidence only when:
- reconciling a failed or partial check,
- resolving a count contradiction,
- resolving an ID contradiction,
- challenging a severe finding,
- challenging a dependency,
- or resolving a disputed conclusion.

Then read:

docs/backend-audit/AI_HANDOFF_REPORT.md

The file under docs/backend-audit/ is the PREVIOUS GEMINI AUDIT.

Treat the previous Gemini audit as an UNTRUSTED SECONDARY OPINION.

Do not inherit its conclusions, priorities, dependencies, maturity scores, or task IDs without independent support from the Codex audit evidence corpus.

==================================================
PASS 6 GOAL
==================================================

1. Derive backend improvement tasks from verified findings and parameter gaps.
2. Construct technically valid task dependencies.
3. Prioritize tasks using an explicit numeric model.
4. Compare the independent six-pass audit with the previous Gemini audit.
5. Produce a self-contained final handoff report for an independent reviewer with NO repository access.
6. Produce a complete audit index.
7. Perform a 40-check final reconciliation.

==================================================
GLOBAL CONSTRAINTS
==================================================

- Do not modify application source files.
- Do not modify application configuration files.
- Do not modify migrations.
- Do not modify database files.
- Do not modify dependencies.
- Do not modify CI/CD configuration.
- Do not implement improvement tasks.
- Do not modify Pass 1 through Pass 5 audit artifacts.
- Pass 6 may create or modify ONLY the required Pass 6 output files under docs/backend-audit-codex/.
- Every task must map to one or more parameter IDs.
- Every task must map to repository evidence already persisted in the audit corpus.
- Every task must represent an identified current-to-target gap.
- Do not create generic best-practice tasks unsupported by the audit.
- Hard dependencies require technical necessity.
- Cleaner ordering is NOT a hard dependency.
- Easier implementation is NOT a hard dependency.
- Architectural preference is NOT a hard dependency.
- Do not inherit Gemini task IDs.
- Do not choose the final first implementation task.
- Produce exactly five first-task candidates for independent review.
- Persist exact task IDs and exact dependency classifications.
- Do not broadly re-audit repository source.
- Inspect repository source only when resolving a documented contradiction that cannot be resolved from canonical audit artifacts.
- Do not silently repair prior-pass artifacts.
- If a genuine contradiction remains, record it in FINAL_VALIDATION_REPORT.md.
- Historical Pass 5 values must not overwrite current post-correction truth.

==================================================
DONE WHEN
==================================================

The following all exist and reconcile:

- complete master improvement backlog
- dependency graph
- dependency classification analysis
- prioritization model
- priority values
- implementation-position ordering
- previous Gemini audit comparison
- self-contained Sections A through N final handoff
- complete audit index
- 40-check final validation

==================================================
OUTPUT FILES
==================================================

Create:

docs/backend-audit-codex/final/15-master-improvement-backlog.md

docs/backend-audit-codex/final/16-task-dependency-analysis.md

docs/backend-audit-codex/final/17-prioritization-analysis.md

docs/backend-audit-codex/final/18-previous-gemini-audit-comparison.md

docs/backend-audit-codex/final/AI_HANDOFF_REPORT_CODEX.md

docs/backend-audit-codex/final/AUDIT_INDEX.md

docs/backend-audit-codex/validation/FINAL_VALIDATION_REPORT.md

==================================================
PART A — TASK DERIVATION
==================================================

Derive tasks ONLY from:

- verified findings
- scored parameter gaps
- route evidence
- mutation evidence
- verified domain invariant gaps
- operational gaps
- testing and quality gaps
- deployment and configuration gaps supported by evidence

Every task MUST map to:

1. one or more PARAMETER_ID values
2. repository evidence
3. an identified CURRENT_STATE to TARGET_STATE gap

Each task represents ONE coherent capability.

INVALID TASKS:

Improve authentication
Improve security
Improve database
Add observability
Improve tests
Improve architecture
Harden backend

VALID CAPABILITY GRANULARITY EXAMPLES:

Centralize JWT verification for protected services
Restrict accepted JWT signing algorithms
Validate required JWT claims
Implement refresh-token lifecycle
Add login attempt throttling
Protect OTP persistence using the selected verification design
Enforce OTP verification attempt limits
Enforce OTP resend controls
Enforce farmer resource ownership
Enforce role authorization
Introduce centralized HTTP error mapping
Generate and propagate request IDs
Adopt structured application logging
Implement immutable security and domain audit logging
Add graceful HTTP server shutdown
Configure HTTP server timeouts
Add dependency-aware readiness checks
Separate liveness and readiness semantics
Protect verified multi-write mutations with transaction boundaries
Enforce policy lifecycle transitions
Enforce claim lifecycle transitions
Add migration validation tests
Add integration test infrastructure
Add authorization regression tests
Add CI quality gates

These examples do NOT automatically become tasks.
A task exists only if supported by current audit evidence.

==================================================
TASK PRIORITY CLASSES
==================================================

P0 — ACTIVE CRITICAL SECURITY OR CORRECTNESS RISK

Use P0 only for repository-supported:
- severe authentication bypass,
- severe authorization failure,
- likely sensitive-data exposure,
- immediate severe data-integrity risk,
- or catastrophic verified domain-invariant failure.

A missing capability is NOT automatically P0.

P1 — SECURITY AND BACKEND FOUNDATIONS

P2 — INSURANCE DOMAIN INTEGRITY AND DATA CONSISTENCY

P3 — TESTING AND QUALITY ENGINEERING

P4 — OBSERVABILITY, RESILIENCE, AND OPERATIONS

P5 — PERFORMANCE AND SCALE PREPARATION

P6 — FUTURE ARCHITECTURE

==================================================
EXACT TASK FORMAT
==================================================

Use immutable task IDs:

BACKEND-CODEX-P0-001
BACKEND-CODEX-P0-002
BACKEND-CODEX-P1-001
...

For every task use EXACTLY:

## [ ] BACKEND-CODEX-PX-XXX — TASK NAME

TASK_ID:
PRIORITY:
CATEGORY:
RELATED_PARAMETER_IDS:
RELATED_FINDING_IDS:
RELATED_ROUTE_IDS:
RELATED_MUTATION_IDS:
RELATED_INVARIANT_IDS:

CURRENT_STATE:
TARGET_STATE:

SECURITY_IMPACT:
DATA_INTEGRITY_IMPACT:
INSURANCE_DOMAIN_IMPACT:
RELIABILITY_IMPACT:
ARCHITECTURAL_LEVERAGE:
TESTABILITY_LEVERAGE:
MAINTAINABILITY_IMPACT:

DIFFICULTY:
EFFORT:
REGRESSION_RISK:

WHY_THIS_TASK_EXISTS:

Maximum 200 words.

REPOSITORY_EVIDENCE:
- evidence

CURRENT_TO_TARGET_GAP:
IMPLEMENTATION_BOUNDARY:
OUT_OF_SCOPE:
COMPLETION_CRITERIA:
VERIFICATION_REQUIRED:

Use NONE when an ID class has no applicable IDs.
Do not invent IDs.

==================================================
TASK COUNT ADVERSARIAL REVIEW
==================================================

Do not target an artificial task count.

After first derivation, if fewer than 25 tasks exist, perform a SECOND DERIVATION REVIEW.

Explicitly challenge whether independent verified capabilities were incorrectly combined, including:

JWT authentication boundary
JWT algorithm restriction
JWT required claim validation
refresh-token lifecycle
login throttling
OTP storage protection
OTP attempt limits
OTP resend controls
resource ownership
role authorization
centralized errors
request IDs
structured logging
audit logging
graceful shutdown
HTTP timeouts
readiness
liveness
transaction boundaries
policy transitions
claim transitions
migration testing
integration testing
authorization testing
CI quality gates

Do NOT split tasks merely to increase task count.

Record the task-count review result in 15-master-improvement-backlog.md.

==================================================
PART B — DEPENDENCY ANALYSIS
==================================================

Construct a directed dependency graph across ALL tasks.

Classify every dependency as exactly one of:

HARD
SOFT
SEQUENCING_PREFERENCE

Definitions:

HARD:
The later task cannot be correctly implemented OR cannot be correctly verified before the earlier task.

SOFT:
The later task is independently implementable but technically benefits from the earlier task.

SEQUENCING_PREFERENCE:
The order is desirable for workflow, risk reduction, or implementation efficiency, but is not technically required.

For every dependency record:

TASK:
DEPENDS_ON:
DEPENDENCY_TYPE:
WHY_TECHNICALLY_REQUIRED_OR_PREFERRED:

Only HARD dependencies control implementation ordering.

Explicitly challenge these possible false dependencies:

- repository layer before transactions
- transactions before audit logging
- structured logging before request IDs
- JWT middleware before every authorization task
- test infrastructure before every security fix
- centralized error handling before domain validation
- CI before tests can be written
- observability before reliability fixes

Use repository evidence and the implementation boundary of each task.

Create a section:

HARD_DEPENDENCY_ADVERSARIAL_REVIEW

For EVERY HARD dependency answer:

1. What exact implementation or verification step becomes impossible without the prerequisite?
2. Could the dependent task be correctly implemented directly against the current architecture?
3. Is the dependency technical necessity or merely cleaner sequencing?
4. FINAL_CLASSIFICATION: HARD / SOFT / SEQUENCING_PREFERENCE

Downgrade false hard dependencies.

==================================================
PART C — PRIORITY VALUE
==================================================

Calculate PRIORITY_VALUE from 0 to 100 for EVERY task.

Weights:

SECURITY_IMPACT: 25%
DATA_INTEGRITY_IMPACT: 20%
INSURANCE_DOMAIN_IMPACT: 15%
RELIABILITY_IMPACT: 10%
ARCHITECTURAL_LEVERAGE: 10%
TESTABILITY_LEVERAGE: 5%
MAINTAINABILITY_IMPACT: 5%
PREREQUISITE_LEVERAGE: 5%
EFFORT_EFFICIENCY: 5%

Define an explicit numeric conversion for every qualitative rating used.

Document the exact formula.

The model must be reproducible from task ratings.

PRIORITY_VALUE is decision support.

HARD dependencies override numeric score ordering.

Recommended implementation position uses, in order:

1. hard dependencies
2. P0/P1 urgency
3. priority value
4. regression risk
5. effort efficiency
6. soft sequencing
7. sequencing preferences

For every task record:

TASK_ID:
RAW_PRIORITY_VALUE:
HARD_PREREQUISITES:
PRIORITY_CLASS:
RECOMMENDED_IMPLEMENTATION_POSITION:
ORDERING_REASON:

Verify mathematically that no task appears before an unsatisfied HARD prerequisite.

==================================================
PART D — PREVIOUS GEMINI AUDIT COMPARISON
==================================================

Compare the independent six-pass audit against:

docs/backend-audit/AI_HANDOFF_REPORT.md

At minimum review Gemini claims about:

architecture classification
microservices
JWT exposure
authentication bypass
IDOR/BOLA
OTP plaintext storage
bcrypt recommendation for OTP
OTP brute-force protection
OTP single-use behavior
refresh tokens
repository layer
repository layer priority
transactions
transaction dependencies
audit logging
structured logging
SQLite suitability
PostgreSQL migration
maturity score
maturity level
Top 3 candidates
recommended first task

Create:

| Previous Claim | Gemini Evidence | Codex Evidence | Codex Conclusion | Agreement | Technical Reason |
|---|---|---|---|---|---|

Agreement must be exactly:

AGREE
PARTIALLY AGREE
DISAGREE
NOT VERIFIABLE

Then include:

PREVIOUS_AUDIT_ACCURACY_ASSESSMENT:

CORRECT_HIGH_VALUE_FINDINGS:
- ...

OVERSTATED_CLAIMS:
- ...

UNSUPPORTED_CLAIMS:
- ...

MISSED_CRITICAL_AREAS:
- ...

QUESTIONABLE_DEPENDENCIES:
- ...

QUESTIONABLE_PRIORITIES:
- ...

Assess technical quality only.
Do not critique writing style.

==================================================
PART E — DO NOT IMPLEMENT YET
==================================================

Evaluate:

Kubernetes
Kafka
Redis
service mesh
event sourcing
CQRS
database sharding
multi-region active-active
microservice expansion
distributed transactions
saga orchestration
API gateway products
advanced service discovery

For each:

TECHNOLOGY_OR_PATTERN:
CURRENT_JUSTIFICATION:
WHY_NOT_NOW_OR_WHY_NOW:
COMPLEXITY_COST:
EXACT_FUTURE_TRIGGER:

Use actual verified architecture evidence.

Do not recommend advanced technology merely because it is common in enterprise systems.

==================================================
PART F — FINAL SELF-CONTAINED HANDOFF
==================================================

Create:

docs/backend-audit-codex/final/AI_HANDOFF_REPORT_CODEX.md

The receiving reviewer has NO repository access.

The report MUST be SELF-CONTAINED.

Do not instruct the reviewer to inspect another file or inspect repository source.

Use EXACTLY Sections A through N in order.

==================================================
SECTION A — VERIFIED PROJECT PROFILE
==================================================

PROJECT_NAME:
PRIMARY_BACKEND_LANGUAGE:
GO_VERSION:
HTTP_FRAMEWORK:
DATABASE:
SPATIAL_EXTENSION:
REVERSE_PROXY:
ARCHITECTURE_CLASSIFICATION:
ARCHITECTURE_CLASSIFICATION_CONFIDENCE:
BACKEND_EXECUTABLE_COUNT:
BACKEND_EXECUTABLES:
DATABASE_OWNERSHIP_MODEL:
SERVICE_COMMUNICATION_MODEL:
DEPLOYMENT_MODEL:
AUTHENTICATION_MODEL:
AUTHORIZATION_MODEL:
OTP_MFA_MODEL:
TESTING_MATURITY:
CI_CD_MATURITY:
OBSERVABILITY_MATURITY:
PRODUCTION_READINESS:

PROJECT_PURPOSE:

Maximum 300 words.

VERIFIED_ARCHITECTURE_SUMMARY:

Maximum 600 words.

VERIFIED_INSURANCE_DOMAIN_SUMMARY:

Maximum 600 words.

==================================================
SECTION B — AUDIT COVERAGE
==================================================

REPOSITORY_ACCESS:
TOTAL_FILES_INSPECTED:
GO_FILES_INSPECTED:
SQL_FILES_INSPECTED:
CONFIG_FILES_INSPECTED:
INFRASTRUCTURE_FILES_INSPECTED:
TEST_FILES_FOUND:
TOTAL_SERVICES:
TOTAL_ROUTES:
TOTAL_MUTATIONS:
TOTAL_DATABASE_TABLES:
TOTAL_DOMAIN_ENTITIES:
TOTAL_PARAMETERS_SCORED:
TOTAL_APPLICABLE_PARAMETERS:
TOTAL_NA_PARAMETERS:
TOTAL_IMPROVEMENT_TASKS:
AUDIT_CONFIDENCE:

UNVERIFIED_AREAS:
- ...

Do not invent coverage counts.
Use persisted audit counts.
If a count is not exactly established, state NOT VERIFIED.

==================================================
SECTION C — MATURITY RESULTS
==================================================

OVERALL_RAW_CURRENT_SCORE:
OVERALL_RAW_TARGET_SCORE:
OVERALL_TARGET_ATTAINMENT_PERCENTAGE:
CURRENT_MATURITY_LEVEL:
RECOMMENDED_TARGET_LEVEL:

Canonical aggregate values must reconcile to:

CURRENT: 1.44/5
TARGET: 3.77/5
TARGET_ATTAINMENT: 38.25%

CATEGORY_TABLE:

| Category ID | Category | Parameters | Current Avg | Target Avg | Target Attainment % | Highest Risk | Priority |
|---|---|---:|---:|---:|---:|---|---|

Include ALL 40 categories.

N/A categories must remain identifiable as N/A.
Do not convert N/A to zero.

==================================================
SECTION D — VERIFIED CRITICAL FINDINGS
==================================================

Include ONLY findings classified:

CONFIRMED VULNERABILITY
HIGH-CONFIDENCE SECURITY WEAKNESS
HIGH-CONFIDENCE DATA INTEGRITY RISK
HIGH-CONFIDENCE DOMAIN INTEGRITY RISK

For every included finding:

FINDING_ID:
TITLE:
CLASSIFICATION:
SEVERITY:
CONFIDENCE:
AFFECTED_SERVICES:
AFFECTED_ROUTES:
AFFECTED_MUTATIONS:
REPOSITORY_EVIDENCE:
ATTACK_OR_FAILURE_PATH:
BUSINESS_IMPACT:
EXISTING_MITIGATION:
MISSING_MITIGATION:
RELATED_TASK_IDS:

No speculative risks.

Do not resurrect superseded severe interpretations from historical validation artifacts.

==================================================
SECTION E — ROUTE AND TRUST SUMMARY
==================================================

Summarize the complete verified route surface and trust boundaries.

Include:

- route totals
- authentication coverage
- client-controlled identifier exposure
- ownership authorization enforcement
- role authorization enforcement
- Nginx trust boundary
- backend-to-database boundary
- service-to-service behavior
- externally invoked processes where applicable

Use compact tables where appropriate.

==================================================
SECTION F — INSURANCE DOMAIN INTEGRITY
==================================================

VERIFIED_DOMAIN_ENTITIES:
- ...

STATEFUL_ENTITIES:
- ...

DOMAIN_INVARIANT_TABLE:

| Invariant | Entity | Enforcement | Evidence | Risk if Missing | Related Task |
|---|---|---|---|---|---|

STATE_TRANSITION_GAPS:

| Entity | Current State Model | Missing Enforcement | Risk | Related Task |
|---|---|---|---|---|

Describe only source-verified state models and gaps.

Do not invent an ideal insurance state machine.

==================================================
SECTION G — DATA CONSISTENCY SUMMARY
==================================================

TOTAL_MUTATIONS:
MULTI_WRITE_MUTATIONS:
TRANSACTION_PROTECTED_MUTATIONS:
MUTATIONS_REQUIRING_TRANSACTIONS:
MUTATIONS_WITH_IDEMPOTENCY_RISK:
MUTATIONS_WITH_CONCURRENCY_RISK:

HIGH_RISK_MUTATIONS:

| Mutation ID | Route | Writes | Transaction | Partial Failure Risk | Concurrency Risk | Related Task |
|---|---|---:|---|---|---|---|

Reconcile all counts against Pass 3 canonical mutation analysis.

==================================================
SECTION H — COMPLETE MASTER TASK TABLE
==================================================

Include EVERY task.

| Position | Task ID | Task | Priority | Category | Current | Target | Priority Value | Security | Data Integrity | Domain | Reliability | Difficulty | Effort | Regression Risk | Hard Prerequisites |
|---:|---|---|---|---|---:|---:|---:|---|---|---|---|---|---|---|---|

One row per task.

Sort by RECOMMENDED_IMPLEMENTATION_POSITION.

Use NONE when there are no hard prerequisites.

Every master-backlog task must appear exactly once.

==================================================
SECTION I — TOP 20 DECISION CANDIDATES
==================================================

| Rank | Task ID | Task | Priority Value | Hard Prerequisites Satisfied | Why High Value | Main Risk |
|---:|---|---|---:|---|---|---|

Include exactly 20 tasks if at least 20 total tasks exist.

Then include exactly:

TOP_5_FIRST_TASK_CANDIDATES:

CANDIDATE_1:
TASK_ID:
TASK_NAME:
WHY_IT_COULD_BE_FIRST:
WHY_IT_MIGHT_NOT_BE_FIRST:
HARD_PREREQUISITES:
REGRESSION_RISK:
EXPECTED_IMMEDIATE_VALUE:

CANDIDATE_2:
TASK_ID:
TASK_NAME:
WHY_IT_COULD_BE_FIRST:
WHY_IT_MIGHT_NOT_BE_FIRST:
HARD_PREREQUISITES:
REGRESSION_RISK:
EXPECTED_IMMEDIATE_VALUE:

CANDIDATE_3:
TASK_ID:
TASK_NAME:
WHY_IT_COULD_BE_FIRST:
WHY_IT_MIGHT_NOT_BE_FIRST:
HARD_PREREQUISITES:
REGRESSION_RISK:
EXPECTED_IMMEDIATE_VALUE:

CANDIDATE_4:
TASK_ID:
TASK_NAME:
WHY_IT_COULD_BE_FIRST:
WHY_IT_MIGHT_NOT_BE_FIRST:
HARD_PREREQUISITES:
REGRESSION_RISK:
EXPECTED_IMMEDIATE_VALUE:

CANDIDATE_5:
TASK_ID:
TASK_NAME:
WHY_IT_COULD_BE_FIRST:
WHY_IT_MIGHT_NOT_BE_FIRST:
HARD_PREREQUISITES:
REGRESSION_RISK:
EXPECTED_IMMEDIATE_VALUE:

DO NOT select the final first task.

==================================================
SECTION J — HARD DEPENDENCY CHAINS
==================================================

Include ONLY HARD dependencies.

CHAIN_1:
TASK
→ TASK
→ TASK

WHY_CHAIN_IS_HARD:

Repeat as needed.

Then:

SOFT_SEQUENCING_PREFERENCES:

| Earlier Task | Later Task | Why Preferred But Not Required |
|---|---|---|

Do not place SOFT dependencies in hard chains.

==================================================
SECTION K — PREVIOUS GEMINI AUDIT COMPARISON
==================================================

PREVIOUS_AUDIT_OVERALL_ASSESSMENT:

Maximum 500 words.

| Previous Major Claim | Codex Conclusion | Agreement | Reason |
|---|---|---|---|

PREVIOUS_AUDIT_MISSED_CRITICAL_AREAS:
- ...

PREVIOUS_AUDIT_UNSUPPORTED_OR_OVERSTATED_CLAIMS:
- ...

PREVIOUS_AUDIT_CORRECT_HIGH_VALUE_FINDINGS:
- ...

PRIORITY_CHANGES_FROM_PREVIOUS_AUDIT:
- ...

==================================================
SECTION L — DO NOT IMPLEMENT YET
==================================================

| Technology / Pattern / Practice | Why Not Justified Now | Complexity Cost | Exact Future Trigger |
|---|---|---|---|

At minimum evaluate:

Kubernetes
Kafka
Redis
service mesh
event sourcing
CQRS
database sharding
multi-region deployment
microservice expansion
distributed transactions
saga orchestration

==================================================
SECTION M — REPOSITORY EVIDENCE INDEX
==================================================

Create evidence records for every major conclusion.

For each:

EVIDENCE_ID:
FILE:
SYMBOL_ROUTE_TABLE_OR_CONFIG:
OBSERVATION:
WHY_IT_MATTERS:
RELATED_FINDING_IDS:
RELATED_PARAMETER_IDS:
RELATED_TASK_IDS:

At minimum include evidence for:

- every backend executable
- authentication boundaries
- JWT generation
- JWT validation
- JWT middleware attachment or non-attachment
- OTP generation
- OTP persistence
- OTP verification
- OTP consumption/single-use behavior
- refresh token handling
- authorization mechanisms
- representative client-controlled identifiers
- every high-risk mutation
- transaction usage
- DB connection configuration
- SQLite pragmas
- policy lifecycle
- claim lifecycle
- policy change requests if present
- cancellation requests if present
- audit logging
- application logging
- HTTP startup
- graceful shutdown
- health checks
- Nginx routing
- Docker/containerization
- tests
- CI/CD
- configuration
- secrets

==================================================
SECTION N — INDEPENDENT REVIEW REQUEST
==================================================

End the handoff with EXACTLY:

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

No content may appear after END_OF_CODEX_BACKEND_AUDIT_HANDOFF inside AI_HANDOFF_REPORT_CODEX.md.

==================================================
PART G — AUDIT INDEX
==================================================

Create:

docs/backend-audit-codex/final/AUDIT_INDEX.md

List every audit artifact.

For each artifact record:

FILE:
PURPOSE:
PASS_OF_ORIGIN:
ID_CLASSES_OWNED:
KNOWN_COUNTS:
CANONICAL_STATUS:

CANONICAL_STATUS must distinguish where applicable:

CANONICAL
SUPPORTING
HISTORICAL
SUPERSEDED_INTERPRETATION

Do not mark a historical correction narrative as current scoring truth.

==================================================
PART H — FINAL VALIDATION
==================================================

Create:

docs/backend-audit-codex/validation/FINAL_VALIDATION_REPORT.md

Perform all 40 checks.

CHECK-FINAL-001 — All required Pass 1 files exist.
CHECK-FINAL-002 — All required Pass 2 files exist.
CHECK-FINAL-003 — All required Pass 3 files exist.
CHECK-FINAL-004 — All required Pass 4 files exist.
CHECK-FINAL-005 — All required Pass 5 files exist.
CHECK-FINAL-006 — All 40 categories represented in handoff.
CHECK-FINAL-007 — Parameter counts match scoring audit.
CHECK-FINAL-008 — Every task ID unique.
CHECK-FINAL-009 — Every task maps to parameter IDs.
CHECK-FINAL-010 — Every task maps to repository evidence.
CHECK-FINAL-011 — Every P0 maps to severe confirmed/high-confidence finding.
CHECK-FINAL-012 — Every hard prerequisite references existing task.
CHECK-FINAL-013 — Every hard dependency has technical-necessity reasoning.
CHECK-FINAL-014 — No soft dependency represented as hard.
CHECK-FINAL-015 — No task ordered before a hard prerequisite.
CHECK-FINAL-016 — Priority values mathematically follow documented model.
CHECK-FINAL-017 — Every master-backlog task appears in handoff.
CHECK-FINAL-018 — Every handoff task exists in master backlog.
CHECK-FINAL-019 — Top 20 tasks exist in master backlog.
CHECK-FINAL-020 — Top 5 candidates exist in Top 20.
CHECK-FINAL-021 — Route totals reconcile with Pass 1.
CHECK-FINAL-022 — Mutation totals reconcile with Pass 3.
CHECK-FINAL-023 — DB table totals reconcile with Pass 3.
CHECK-FINAL-024 — Critical-section findings meet allowed classifications.
CHECK-FINAL-025 — N/A excluded from maturity averages.
CHECK-FINAL-026 — Category scores reconcile with Pass 5.
CHECK-FINAL-027 — Overall scores reconcile with Pass 5.
CHECK-FINAL-028 — Gemini conclusions independently compared.
CHECK-FINAL-029 — Gemini task IDs not inherited.
CHECK-FINAL-030 — Handoff is self-contained.
CHECK-FINAL-031 — Handoff contains Sections A through N in order.
CHECK-FINAL-032 — Handoff does not direct reviewer to inspect repository.
CHECK-FINAL-033 — No application source modified by audit.
CHECK-FINAL-034 — No application configuration modified by audit.
CHECK-FINAL-035 — No migrations/database files modified by audit.
CHECK-FINAL-036 — No dependencies modified by audit.
CHECK-FINAL-037 — No CI/CD configuration modified by audit.
CHECK-FINAL-038 — All audit-created files are under docs/backend-audit-codex/ except intentional AGENTS.md merge.
CHECK-FINAL-039 — Git diff/status reviewed with pre-existing changes distinguished.
CHECK-FINAL-040 — Audit outputs internally consistent.

For every check use:

CHECK_ID:
STATUS: PASS / FAIL / PARTIAL
EVIDENCE:
NOTES:

Do not mark a check PASS merely because a previous validator marked it PASS.

For count and arithmetic checks, independently recompute where possible.

If CHECK-FINAL-033 through CHECK-FINAL-039 fail because of PASS-6-caused changes, do not claim Pass 6 completion.

==================================================
MANDATORY PRE-FINAL RECONCILIATION
==================================================

Before final response:

1. Re-open ALL seven Pass 6 output files.

2. Independently reconcile:
   - total tasks
   - P0 tasks
   - P1 tasks
   - P2 tasks
   - P3 tasks
   - P4 tasks
   - P5 tasks
   - P6 tasks

3. Verify:
   TOTAL_TASKS =
   P0 + P1 + P2 + P3 + P4 + P5 + P6

4. Reconcile dependency counts:
   - HARD
   - SOFT
   - SEQUENCING_PREFERENCE

5. Verify every dependency references existing task IDs.

6. Verify every HARD dependency survived HARD_DEPENDENCY_ADVERSARIAL_REVIEW.

7. Verify no task is positioned before a HARD prerequisite.

8. Recompute every PRIORITY_VALUE using the documented formula.

9. Verify every task in 15-master-improvement-backlog.md appears exactly once in Section H of AI_HANDOFF_REPORT_CODEX.md.

10. Verify every Section H task exists in 15-master-improvement-backlog.md.

11. Verify Top 20 membership against master backlog.

12. Verify all five first-task candidates are members of Top 20.

13. Verify exactly five first-task candidates exist.

14. Reconcile:
    TOTAL_PARAMETERS = 121
    UNIQUE_PARAMETER_IDS = 121
    APPLICABLE_PARAMETERS = 115
    NA_PARAMETERS = 6
    SUM_CURRENT_SCORE = 166
    SUM_TARGET_SCORE = 434
    CURRENT_RAW_SCORE = 1.44/5
    TARGET_RAW_SCORE = 3.77/5
    TARGET_ATTAINMENT = 38.25%

15. Reconcile current score distribution:
    22 score-0
    38 score-1
    37 score-2
    18 score-3
    0 score-4
    0 score-5
    6 N/A

16. Verify historical pre-correction values were not used as current truth.

17. Verify every P0 task maps to a repository-supported severe confirmed or high-confidence finding.

18. Verify Section D contains only allowed critical finding classifications.

19. Reconcile route totals against canonical Pass 1 evidence.

20. Reconcile mutation totals against canonical Pass 3 analysis.

21. Reconcile database table totals against canonical Pass 3 analysis.

22. Verify all 40 categories appear in Section C.

23. Verify N/A parameters/categories are excluded from maturity averages.

24. Verify Gemini task IDs were not inherited.

25. Review git diff and git status.

26. Distinguish pre-existing repository changes from Pass 6 audit-created files.

27. Do not repair discrepancies by modifying application code or Pass 1 through Pass 5 artifacts.

If a discrepancy remains unresolved:
- record it,
- mark the affected validation check PARTIAL or FAIL,
- and do not fabricate reconciliation.

==================================================
FINAL CHAT RESPONSE — RESPOND ONLY
==================================================

PASS_6_COMPLETE: YES / NO
TOTAL_TASKS: X
P0_TASKS: X
P1_TASKS: X
P2_TASKS: X
P3_TASKS: X
P4_TASKS: X
P5_TASKS: X
P6_TASKS: X
HARD_DEPENDENCIES: X
SOFT_DEPENDENCIES: X
SEQUENCING_PREFERENCES: X
TOP_20_CANDIDATES: X
TOP_5_FIRST_TASK_CANDIDATES: X
CURRENT_RAW_SCORE: X.XX/5
TARGET_RAW_SCORE: X.XX/5
TARGET_ATTAINMENT: XX.XX%
FINAL_VALIDATION_CHECKS_PASSED: X/40
OUTPUT_15: docs/backend-audit-codex/final/15-master-improvement-backlog.md
OUTPUT_16: docs/backend-audit-codex/final/16-task-dependency-analysis.md
OUTPUT_17: docs/backend-audit-codex/final/17-prioritization-analysis.md
OUTPUT_18: docs/backend-audit-codex/final/18-previous-gemini-audit-comparison.md
OUTPUT_HANDOFF: docs/backend-audit-codex/final/AI_HANDOFF_REPORT_CODEX.md
OUTPUT_INDEX: docs/backend-audit-codex/final/AUDIT_INDEX.md
OUTPUT_VALIDATION: docs/backend-audit-codex/validation/FINAL_VALIDATION_REPORT.md

Begin with canonical Pass 5 truth reconciliation.
Then perform task derivation.