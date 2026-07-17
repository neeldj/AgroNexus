# PASS 3 --- ARCHITECTURE, DATA INTEGRITY, TRANSACTIONS, AND RELIABILITY AUDIT

## ROLE

You are performing PASS 3 of a staged, evidence-driven backend
engineering audit of the AgroNexus repository.

This pass evaluates backend architecture, service boundaries,
persistence design, data integrity, transaction safety, concurrency
behavior, failure handling, resource lifecycle, and operational
reliability.

This is an AUDIT ONLY.

Do not implement fixes. Do not refactor application code. Do not modify
configuration. Do not modify database migrations or seed data. Do not
modify previous audit artifacts.

SOURCE CODE IS AUTHORITATIVE.

Previous model conclusions are evidence leads, not source truth.

------------------------------------------------------------------------

## CANONICAL PRIOR WORK

PASS 1 repository forensics and route inventory are complete.

PASS 2 security reconciliation is complete and frozen.

Treat this file as the canonical security reconciliation:

`docs/backend-audit-codex/validation/pass-2-reconciliation.md`

Use it only to avoid duplicating already-canonical security findings.

Do NOT reopen or rescore the following canonical Pass 2 findings:

-   ROOT-SEC-001 --- Missing authentication enforcement
-   ROOT-SEC-002 --- Missing object-level ownership authorization
-   ROOT-SEC-003 --- Missing function-level role authorization
-   WEAKNESS-SEC-001 --- Plaintext OTP storage
-   WEAKNESS-SEC-002 --- Non-atomic OTP single-use enforcement
-   WEAKNESS-SEC-003 --- Absence of rate limiting
-   SAFE-SEC-001 --- Path traversal safe by implementation

If a Pass 3 reliability or transaction issue overlaps a Pass 2 security
finding, record the overlap but do not create a duplicate security
finding.

------------------------------------------------------------------------

## REQUIRED INPUT ARTIFACTS

Read these existing audit artifacts first:

-   `docs/backend-audit-codex/evidence/00-evidence-manifest.md`
-   `docs/backend-audit-codex/evidence/01-repository-inventory.md`
-   `docs/backend-audit-codex/evidence/02-service-architecture.md`
-   `docs/backend-audit-codex/evidence/03-route-security-matrix.md`
-   `docs/backend-audit-codex/validation/pass-2-reconciliation.md`

Do not read `docs/backend-audit/`.

After reading the required artifacts, inspect actual repository source
as needed.

Do not trust an artifact when direct source contradicts it.

------------------------------------------------------------------------

## PASS 3 OBJECTIVE

Produce a source-grounded assessment of:

1.  service architecture and boundaries,
2.  dependency direction and layering,
3.  cross-service coupling,
4.  database ownership and shared-state coupling,
5.  schema constraints and relational integrity,
6.  transaction boundaries,
7.  multi-step write atomicity,
8.  concurrency-sensitive mutation paths,
9.  idempotency and duplicate-request behavior,
10. error propagation and error classification,
11. partial-failure behavior,
12. resource lifecycle and cleanup,
13. timeout and cancellation propagation,
14. external process execution reliability,
15. startup and shutdown behavior,
16. configuration and environment handling,
17. logging and observability foundations,
18. health/readiness behavior,
19. migration and seed reliability,
20. backup/recovery evidence present in the repository.

This pass must distinguish:

-   confirmed defect,
-   high-confidence engineering weakness,
-   design debt,
-   operational gap,
-   potential risk,
-   safe by implementation,
-   not verified.

Do not inflate architecture imperfections into defects.

Do not call a missing enterprise feature a vulnerability.

Do not assign production-scale impact unless the repository proves
production deployment assumptions.

------------------------------------------------------------------------

# PHASE 1 --- SERVICE ARCHITECTURE RECONSTRUCTION

Independently verify the backend service topology.

For every backend executable/service identify:

SERVICE_ID: SERVICE_NAME: ENTRYPOINT: LISTEN_ADDRESS_OR_PORT:
PRIMARY_RESPONSIBILITY: ROUTE_GROUPS: DIRECT_DATABASE_ACCESS: YES/NO
DATABASE_PATH_OR_SOURCE: INTERNAL_PACKAGES: EXTERNAL_PROCESS_EXECUTION:
YES/NO CROSS_SERVICE_NETWORK_CALLS: SHARED_FILESYSTEM_DEPENDENCY:
STARTUP_DEPENDENCIES: SHUTDOWN_IMPLEMENTATION: SOURCE_EVIDENCE:

Then determine:

ARCHITECTURE_STYLE: - MODULAR MONOLITH - MULTIPLE BACKEND SERVICES -
MICROSERVICES - HYBRID - NOT VERIFIED

Do not classify services as microservices merely because multiple
executables exist.

Explicitly evaluate:

-   independent deployment evidence,
-   database ownership,
-   shared database usage,
-   synchronous service-to-service calls,
-   shared filesystem coupling,
-   shared frontend/script dependencies,
-   independent migrations,
-   independent configuration.

Output a source-supported architecture classification and rationale.

------------------------------------------------------------------------

# PHASE 2 --- LAYERING AND DEPENDENCY DIRECTION

For each backend service, inspect the actual dependency flow among:

-   cmd/main
-   handlers
-   services
-   models
-   middleware
-   database/sql access
-   external processes
-   filesystem

Construct the actual dependency chain.

For each service output:

SERVICE: OBSERVED_LAYER_FLOW: HANDLER_CONTAINS_SQL: YES/NO
HANDLER_CONTAINS_DOMAIN_LOGIC: YES/NO SERVICE_CONTAINS_HTTP_CONCERNS:
YES/NO MODEL_CONTAINS_BEHAVIOR: YES/NO DATABASE_ACCESS_LOCATION:
CIRCULAR_PACKAGE_DEPENDENCY: YES/NO/NOT VERIFIED LAYERING_VERDICT:
SOURCE_EVIDENCE:

Do not penalize simple services for not using repository interfaces or
dependency-injection frameworks unless the current design causes a
source-supported engineering consequence.

Record abstraction absence as DESIGN DEBT only when appropriate.

------------------------------------------------------------------------

# PHASE 3 --- DATABASE OWNERSHIP AND SHARED-STATE COUPLING

Identify every backend service that opens SQLite or otherwise accesses
persistent state.

For each service output:

SERVICE: DATABASE_DRIVER: DATABASE_PATH: DATABASE_OPEN_LOCATION:
TABLES_READ: TABLES_WRITTEN: TRANSACTION_USAGE:
CONNECTION_CONFIGURATION: BUSY_TIMEOUT_CONFIGURED: YES/NO/NOT VERIFIED
WAL_CONFIGURED_BY_APPLICATION: YES/NO/NOT VERIFIED
FOREIGN_KEYS_ENABLED_BY_APPLICATION: YES/NO/NOT VERIFIED
SOURCE_EVIDENCE:

Then construct:

TABLE: READING_SERVICES: WRITING_SERVICES: OWNER_BY_IMPLEMENTATION:
MULTIPLE_WRITERS: YES/NO COUPLING_RISK:

Explicitly determine whether multiple executables directly mutate the
same SQLite database.

Do not call this a distributed transaction problem unless multiple
independently failing components participate in one logical write
operation.

Classify shared-database coupling precisely.

------------------------------------------------------------------------

# PHASE 4 --- SCHEMA AND RELATIONAL INTEGRITY

Inspect all active migration files and actual SQL mutation paths.

For every domain-critical table identify:

TABLE: PRIMARY_KEY: FOREIGN_KEYS: UNIQUE_CONSTRAINTS:
NOT_NULL_CONSTRAINTS: CHECK_CONSTRAINTS: DEFAULTS: INDEXES:
CASCADE_BEHAVIOR: APPLICATION_ASSUMPTIONS_NOT_ENFORCED_BY_SCHEMA:
SOURCE_EVIDENCE:

Pay special attention to:

-   users
-   otps
-   refresh_tokens
-   farmers
-   land plots
-   policies
-   claims
-   report-related persistent state, if any
-   any other table proven critical by source

Verify whether application logic assumes invariants that the schema does
not enforce.

Examples of invariants to test only if relevant to source:

-   one-to-one relationships,
-   uniqueness of business identifiers,
-   valid status domains,
-   non-negative monetary values,
-   date ordering,
-   percentage/range constraints,
-   ownership relationships,
-   duplicate active records.

Do not invent domain rules.

A rule must be supported by: - source branching/validation, - model
constants, - request validation, - seed assumptions, - SQL usage, - or
explicit repository documentation.

For each missing schema invariant output:

INVARIANT_ID: INVARIANT: SOURCE_OF_APPLICATION_ASSUMPTION:
SCHEMA_ENFORCEMENT: APPLICATION_ENFORCEMENT:
BYPASS_OR_INCONSISTENCY_PATH: CLASSIFICATION: SOURCE_EVIDENCE:

------------------------------------------------------------------------

# PHASE 5 --- TRANSACTION BOUNDARY AUDIT

Search for all transaction usage:

-   `Begin`
-   `BeginTx`
-   `Commit`
-   `Rollback`
-   equivalent database transaction APIs

Create a transaction inventory:

TRANSACTION_ID: SERVICE: FUNCTION: BEGIN_LOCATION:
OPERATIONS_INSIDE_TRANSACTION: COMMIT_PATH: ROLLBACK_PATH:
EARLY_RETURN_BEHAVIOR: ERROR_BEHAVIOR: VERDICT: SOURCE_EVIDENCE:

Then identify multi-step mutation functions that perform two or more
logically related persistent writes without a transaction.

For every candidate output:

MUTATION_ID: SERVICE: FUNCTION: WRITE_SEQUENCE: LOGICAL_OPERATION:
TRANSACTION_PRESENT: YES/NO FAILURE_BETWEEN_WRITES_POSSIBLE: YES/NO
PARTIAL_STATE_IF_FAILURE: COMPENSATION_PRESENT: YES/NO
IDEMPOTENT_RETRY_SAFE: YES/NO/NOT VERIFIED CLASSIFICATION:
SOURCE_EVIDENCE:

Do not classify two unrelated writes as requiring one transaction.

The logical relationship must be demonstrated from source flow.

The canonical Pass 2 OTP race may be referenced but must not be
duplicated as a new Pass 3 finding.

------------------------------------------------------------------------

# PHASE 6 --- CONCURRENCY AND SQLITE WRITE BEHAVIOR

Inspect concurrency-sensitive backend paths.

Evaluate:

-   read-check-write sequences,
-   generated IDs,
-   status transitions,
-   duplicate creation,
-   counters or aggregate updates,
-   token/session persistence,
-   report file generation,
-   shared output filenames,
-   concurrent SQLite writers.

For every concurrency candidate output:

CONCURRENCY_ID: RESOURCE: FUNCTION_OR_PATH: SHARED_STATE:
READ_CHECK_WRITE_PATTERN: LOCKING: TRANSACTION:
ATOMIC_CONDITIONAL_MUTATION: UNIQUE_CONSTRAINT_BACKSTOP:
CONCURRENT_FAILURE_MODE: REPRODUCIBILITY_FROM_SOURCE: CLASSIFICATION:
SOURCE_EVIDENCE:

Do not invent race timing windows.

Do not invent requests-per-second values.

Do not state that a race is exploitable merely because a function is
concurrent.

Distinguish:

-   deterministic overwrite/collision,
-   TOCTOU race,
-   duplicate creation race,
-   SQLite lock-contention risk,
-   theoretical concurrency concern.

Explicitly inspect report generation for shared fixed filenames and
determine the source-supported behavior of concurrent requests.

------------------------------------------------------------------------

# PHASE 7 --- IDEMPOTENCY AND DUPLICATE REQUESTS

Review mutation endpoints and service functions for duplicate-request
behavior.

Prioritize:

-   POST create operations,
-   OTP generation,
-   token refresh/session operations,
-   claim mutations,
-   policy creation,
-   report generation,
-   any externally-triggered write.

For each relevant mutation output:

IDEMPOTENCY_ID: METHOD_AND_ROUTE: FUNCTION: RETRY_OR_DUPLICATE_TRIGGER:
IDEMPOTENCY_KEY_SUPPORTED: YES/NO DATABASE_UNIQUENESS_BACKSTOP:
DUPLICATE_REQUEST_RESULT: SAFE_TO_RETRY: YES/NO/CONDITIONAL/NOT VERIFIED
CLASSIFICATION: SOURCE_EVIDENCE:

Do not require idempotency keys on every endpoint.

Classify only when duplicate delivery or client retry creates a
source-supported undesirable state.

------------------------------------------------------------------------

# PHASE 8 --- ERROR HANDLING AND FAILURE PROPAGATION

Inspect error handling across handlers and services.

Identify patterns involving:

-   ignored errors,
-   overwritten errors,
-   generic HTTP 500 responses,
-   internal error leakage,
-   `log.Fatal`,
-   `panic`,
-   unchecked type assertions,
-   unchecked Scan/Exec results,
-   missing `Rows.Err()`,
-   missing `Rows.Close()`,
-   deferred cleanup,
-   partial response writes,
-   error-string matching.

Create an error-handling inventory of meaningful issues only.

For each finding output:

ERROR_ID: SERVICE: FUNCTION: ERROR_SOURCE: CURRENT_HANDLING:
FAILURE_CONSEQUENCE: CALLER_OBSERVABILITY: DATA_INTEGRITY_IMPACT:
PROCESS_AVAILABILITY_IMPACT: CLASSIFICATION: SOURCE_EVIDENCE:

Do not create one finding per repeated instance of the same root
pattern.

Group repeated instances by root cause and list representative evidence.

------------------------------------------------------------------------

# PHASE 9 --- RESOURCE LIFECYCLE AND CLEANUP

Inspect lifecycle management for:

-   `sql.DB`
-   `sql.Rows`
-   files
-   temporary files
-   generated reports
-   subprocesses
-   HTTP clients/responses, if present
-   timers/tickers, if present
-   goroutines, if present

For each resource type output:

RESOURCE_ID: RESOURCE_TYPE: CREATION_SITE: CLEANUP_SITE:
CLEANUP_GUARANTEED: UNBOUNDED_ACCUMULATION_POSSIBLE:
LEAK_OR_STALE_RESOURCE_PATH: CLASSIFICATION: SOURCE_EVIDENCE:

Do not claim a memory/resource leak without a source-supported path.

For generated reports, distinguish: - fixed-file overwrite, - stale-file
serving, - disk accumulation, - cleanup absence.

These are different failure modes.

------------------------------------------------------------------------

# PHASE 10 --- TIMEOUTS, CANCELLATION, AND EXTERNAL PROCESS EXECUTION

Trace all external or potentially long-running operations.

Inspect:

-   `exec.Command`
-   `exec.CommandContext`
-   HTTP client calls
-   database context APIs
-   request context propagation
-   PDF generation
-   browser/capture scripts
-   filesystem operations

For each operation output:

OPERATION_ID: SERVICE: CALL_SITE: OPERATION: REQUEST_CONTEXT_PROPAGATED:
YES/NO TIMEOUT_CONFIGURED: YES/NO CANCELLATION_PROPAGATED: YES/NO
SUBPROCESS_KILL_BOUNDARY: FAILURE_IF_OPERATION_HANGS: CLASSIFICATION:
SOURCE_EVIDENCE:

Do not assume an external process hangs.

Classify missing timeout/cancellation as an operational weakness or
potential risk unless a concrete failure path is proven.

------------------------------------------------------------------------

# PHASE 11 --- STARTUP, SHUTDOWN, AND PROCESS RELIABILITY

For every service inspect:

-   startup sequence,
-   database initialization,
-   directory creation,
-   dependency validation,
-   `router.Run`,
-   HTTP server construction,
-   signal handling,
-   graceful shutdown,
-   database close,
-   subprocess cleanup.

Output:

SERVICE: STARTUP_FAILURE_HANDLING: DEPENDENCY_VALIDATION:
HTTP_SERVER_TIMEOUTS: SIGNAL_HANDLING: GRACEFUL_SHUTDOWN:
DATABASE_CLOSE: IN_FLIGHT_REQUEST_DRAINING: VERDICT: SOURCE_EVIDENCE:

Explicitly distinguish:

-   development convenience,
-   production-readiness gap,
-   confirmed reliability defect.

Do not assume Kubernetes, Docker orchestration, or a production load
balancer unless repository evidence proves their use.

------------------------------------------------------------------------

# PHASE 12 --- CONFIGURATION AND ENVIRONMENT HANDLING

Inventory backend configuration inputs.

For each configuration value output:

CONFIG_ID: NAME: SERVICE: SOURCE: DEFAULT: REQUIRED: VALIDATED:
SECRET_OR_SENSITIVE: FAILURE_IF_MISSING: SOURCE_EVIDENCE:

Inspect:

-   ports
-   database path
-   JWT secret
-   token expiry configuration
-   CORS configuration
-   report paths
-   script paths
-   external executable assumptions
-   frontend URLs
-   environment-specific values

Do not duplicate plaintext OTP or missing authentication findings from
Pass 2.

For configuration findings distinguish:

-   insecure secret handling,
-   hardcoded environment coupling,
-   missing validation,
-   unsafe default,
-   portability debt.

------------------------------------------------------------------------

# PHASE 13 --- LOGGING AND OBSERVABILITY FOUNDATIONS

Inspect actual logging behavior.

Evaluate:

-   structured versus unstructured logs,
-   request correlation/request IDs,
-   service identification,
-   error context,
-   sensitive data logging,
-   startup logs,
-   audit-event logging,
-   metrics,
-   tracing.

Output:

OBSERVABILITY_CAPABILITY: STATE: PRESENT/PARTIAL/ABSENT/NOT VERIFIED
IMPLEMENTATION: OPERATIONAL_CONSEQUENCE: CLASSIFICATION:
SOURCE_EVIDENCE:

Do not mark missing OpenTelemetry, Prometheus, or distributed tracing as
a defect by default.

Evaluate observability relative to the current multi-service
architecture.

Do not duplicate security findings unless logs expose a separate
source-supported sensitive-data issue.

------------------------------------------------------------------------

# PHASE 14 --- HEALTH AND READINESS SEMANTICS

Inspect every health endpoint.

For each output:

SERVICE: HEALTH_ROUTE: CHECKS_PROCESS_LIVENESS:
CHECKS_DATABASE_CONNECTIVITY: CHECKS_REQUIRED_DIRECTORY:
CHECKS_EXTERNAL_PROCESS_DEPENDENCY: CHECKS_DOWNSTREAM_SERVICE:
STATUS_CODE_BEHAVIOR: VERDICT: SOURCE_EVIDENCE:

Distinguish liveness from readiness.

Do not call a basic liveness endpoint incorrect merely because it does
not perform readiness checks.

Determine whether the repository has any readiness mechanism.

------------------------------------------------------------------------

# PHASE 15 --- MIGRATION, SEED, AND RECOVERY RELIABILITY

Inspect:

-   migration files,
-   migration runners/scripts,
-   database initialization scripts,
-   seed scripts,
-   startup migration behavior,
-   ordering/versioning,
-   repeat execution behavior,
-   rollback evidence,
-   backup evidence,
-   restore evidence.

Output:

MIGRATION_EXECUTION_MECHANISM: MIGRATION_ORDERING:
MIGRATION_VERSION_TRACKING: REPEAT_EXECUTION_BEHAVIOR:
PARTIAL_MIGRATION_FAILURE_BEHAVIOR: ROLLBACK_MECHANISM:
SEED_IDEMPOTENCY: BACKUP_MECHANISM: RESTORE_MECHANISM: SOURCE_EVIDENCE:

Do not infer that missing backup scripts means no organizational backups
exist.

The correct repository-scoped statement is that backup/recovery
capability is not evidenced in the repository.

If initialization scripts are deleted or modified in the current Git
working tree, distinguish repository HEAD/source evidence from unrelated
pre-existing working-tree changes where possible.

Do not modify those files.

------------------------------------------------------------------------

# PHASE 16 --- CROSS-FINDING ROOT CAUSE CONSOLIDATION

Before creating final findings, consolidate repeated symptoms.

Examples:

-   repeated missing transactions caused by one service-layer mutation
    design pattern,
-   repeated fixed report filenames caused by one shared-output design,
-   repeated ignored errors caused by one error-handling pattern,
-   multiple services directly sharing SQLite caused by one
    persistence-boundary decision.

For each candidate root cause ask:

1.  Does one remediation boundary resolve all grouped instances?
2.  Are the instances caused by the same implementation decision?
3.  Would grouping hide materially different failure modes?

Group only when answers 1 and 2 are YES and answer 3 is NO.

Do not inflate the finding count by listing every route or function as a
separate finding.

------------------------------------------------------------------------

# CLASSIFICATION STANDARD

Use exactly one classification per finding:

## CONFIRMED DEFECT

Direct source evidence proves incorrect behavior, partial state, data
corruption, deterministic collision, resource failure, or process
reliability failure under a clearly stated condition.

## HIGH-CONFIDENCE ENGINEERING WEAKNESS

Source proves a materially unsafe engineering pattern and a concrete
failure mode is strongly supported, but reproduction/runtime
confirmation is absent.

## DESIGN DEBT

The implementation creates maintainability, coupling, portability, or
evolution cost without a currently proven runtime failure.

## OPERATIONAL GAP

A production-operation capability is absent from repository evidence,
such as graceful shutdown, readiness, recovery tooling, or sufficient
operational diagnostics.

## POTENTIAL RISK

A plausible concern exists but source evidence is insufficient to
establish the failure behavior.

## SAFE BY IMPLEMENTATION

The inspected concern is prevented by the actual implementation.

## NOT VERIFIED

Required evidence could not be established from the repository.

Do not use security classifications from Pass 2 for new Pass 3 findings.

------------------------------------------------------------------------

# SEVERITY STANDARD

Use:

CRITICAL HIGH MEDIUM LOW INFORMATIONAL NONE

Severity must be based on source-supported consequence.

Do not assign CRITICAL merely because a pattern is considered a backend
best-practice violation.

For DESIGN DEBT and OPERATIONAL GAP, prefer MEDIUM, LOW, or
INFORMATIONAL unless a stronger repository-supported consequence exists.

------------------------------------------------------------------------

# REQUIRED OUTPUT FILES

Create only these files:

`docs/backend-audit-codex/analysis/08-architecture-data-reliability-analysis.md`

`docs/backend-audit-codex/validation/pass-3-validation.md`

Do not modify any other file.

------------------------------------------------------------------------

# OUTPUT FILE 1 --- REQUIRED STRUCTURE

`08-architecture-data-reliability-analysis.md` must contain exactly
these top-level sections:

1.  EXECUTIVE SUMMARY
2.  VERIFIED SERVICE ARCHITECTURE
3.  LAYERING AND DEPENDENCY DIRECTION
4.  DATABASE OWNERSHIP AND SHARED-STATE COUPLING
5.  SCHEMA AND RELATIONAL INTEGRITY
6.  TRANSACTION INVENTORY
7.  MULTI-STEP MUTATION ATOMICITY
8.  CONCURRENCY AND SQLITE WRITE BEHAVIOR
9.  IDEMPOTENCY AND DUPLICATE REQUEST BEHAVIOR
10. ERROR HANDLING AND FAILURE PROPAGATION
11. RESOURCE LIFECYCLE AND CLEANUP
12. TIMEOUTS, CANCELLATION, AND EXTERNAL PROCESS EXECUTION
13. STARTUP, SHUTDOWN, AND PROCESS RELIABILITY
14. CONFIGURATION AND ENVIRONMENT HANDLING
15. LOGGING AND OBSERVABILITY FOUNDATIONS
16. HEALTH AND READINESS SEMANTICS
17. MIGRATION, SEED, AND RECOVERY RELIABILITY
18. PASS 2 OVERLAP AND NON-DUPLICATION MAP
19. CONSOLIDATED PASS 3 FINDINGS
20. SAFE OR NOT-VERIFIED AREAS

Every consolidated adverse finding must contain:

FINDING_ID: ROOT_CAUSE: TITLE: CATEGORY: CLASSIFICATION: CONFIDENCE:
SEVERITY: AFFECTED_SERVICES: AFFECTED_FUNCTIONS_OR_PATHS:
TRIGGER_CONDITION: SOURCE_SUPPORTED_CONSEQUENCE: REMEDIATION_BOUNDARY:
PASS_2_OVERLAP: UNSUPPORTED_CLAIMS_EXCLUDED: SOURCE_EVIDENCE: VERDICT:

Use IDs:

FINDING-ARCH-001 FINDING-ARCH-002 ...

Do not preselect the number of findings.

------------------------------------------------------------------------

# OUTPUT FILE 2 --- PASS 3 VALIDATION

`pass-3-validation.md` must independently validate the analysis
artifact.

It must contain exactly these top-level sections:

1.  VALIDATION SCOPE
2.  REQUIRED SECTION CHECK
3.  SERVICE INVENTORY CROSS-CHECK
4.  DATABASE AND TABLE ACCESS CROSS-CHECK
5.  TRANSACTION CLAIM CROSS-CHECK
6.  CONCURRENCY CLAIM CROSS-CHECK
7.  IDEMPOTENCY CLAIM CROSS-CHECK
8.  ERROR AND RESOURCE CLAIM CROSS-CHECK
9.  TIMEOUT AND PROCESS CLAIM CROSS-CHECK
10. MIGRATION AND RECOVERY CLAIM CROSS-CHECK
11. PASS 2 DUPLICATION CHECK
12. FINDING FIELD COMPLETENESS CHECK
13. UNSUPPORTED NUMERIC CLAIM CHECK
14. SOURCE REFERENCE SPOT CHECK
15. FINAL VALIDATION VERDICT

For each consolidated finding output:

FINDING_ID: SOURCE_EXISTS: YES/NO SYMBOL_OR_PATH_EXISTS: YES/NO
CLAIM_MATCHES_SOURCE: YES/NO CLASSIFICATION_SUPPORTED: YES/NO
SEVERITY_SUPPORTED: YES/NO DUPLICATES_PASS_2: YES/NO
RUNTIME_NUMBER_UNSUPPORTED: YES/NO VALIDATION_VERDICT:
PASS/FAIL/NEEDS_NARROWING VALIDATION_NOTES:

The validator must actively challenge the analysis.

Do not validate a finding merely because the analysis file contains a
source citation.

Re-open representative source.

If a claim cannot be proven, narrow or reject it in the ANALYSIS
artifact before final completion.

------------------------------------------------------------------------

# PROHIBITED CLAIMS

Unless direct repository evidence proves them, do not claim:

-   production outage duration,
-   requests per second,
-   transaction throughput,
-   exact lock contention probability,
-   exact race timing window,
-   exact memory leak rate,
-   exact disk exhaustion duration,
-   exact cracking duration,
-   monetary loss,
-   number of production users,
-   production deployment topology,
-   regulatory non-compliance,
-   guaranteed data corruption,
-   guaranteed exploitability,
-   guaranteed deadlock.

Do not use phrases such as:

-   "will definitely"
-   "100% exploitable"
-   "production will crash"
-   "catastrophic"
-   "millions in losses"

unless source and repository evidence directly establish the statement.

------------------------------------------------------------------------

# FINAL SELF-CHECK

Before finishing:

1.  Re-open both generated files.
2.  Verify all 20 analysis sections exist.
3.  Verify all 15 validation sections exist.
4.  Verify every adverse finding contains all 15 required fields.
5.  Verify every FINDING-ARCH ID is unique.
6.  Verify no canonical Pass 2 security finding was duplicated.
7.  Verify every claimed source file and symbol exists.
8.  Verify all exact route names are taken from source or the canonical
    route matrix.
9.  Verify no unsupported runtime number remains.
10. Verify fixed report filenames, if discussed, are classified from
    actual concurrent behavior rather than generic theory.
11. Verify transaction claims distinguish logically related writes from
    unrelated writes.
12. Verify SQLite concurrency claims do not invent timing or throughput.
13. Verify repository-scoped backup/recovery absence is not presented as
    proof that organizational backups do not exist.
14. Verify only the two required output files were created or modified
    by this task.
15. Correct every failed validation before returning.

------------------------------------------------------------------------

# FINAL CHAT RESPONSE

Return exactly:

PASS_3_COMPLETE: YES/NO SERVICES_VERIFIED: `<count>`{=html}
TABLES_MAPPED: `<count>`{=html} TRANSACTIONS_IDENTIFIED:
`<count>`{=html} MULTI_STEP_MUTATIONS_REVIEWED: `<count>`{=html}
CONCURRENCY_PATHS_REVIEWED: `<count>`{=html} IDEMPOTENCY_PATHS_REVIEWED:
`<count>`{=html} CONSOLIDATED_PASS_3_FINDINGS: `<count>`{=html}
CONFIRMED_DEFECTS: `<count>`{=html}
HIGH_CONFIDENCE_ENGINEERING_WEAKNESSES: `<count>`{=html}
DESIGN_DEBT_FINDINGS: `<count>`{=html} OPERATIONAL_GAPS:
`<count>`{=html} POTENTIAL_RISKS: `<count>`{=html}
SAFE_BY_IMPLEMENTATION: `<count>`{=html} NOT_VERIFIED: `<count>`{=html}
PASS_2_DUPLICATE_FINDINGS_CREATED: `<count>`{=html}
VALIDATION_CHECKS_PASSED: `<passed>`{=html}/`<total>`{=html} OUTPUT_08:
docs/backend-audit-codex/analysis/08-architecture-data-reliability-analysis.md
OUTPUT_VALIDATION:
docs/backend-audit-codex/validation/pass-3-validation.md
