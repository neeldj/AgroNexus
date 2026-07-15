# Pass 6 — Task Dependency Analysis

## Dependency Classification Rules

| Classification | Definition |
|---|---|
| **HARD** | The later task cannot be correctly implemented OR cannot be correctly verified before the earlier task. |
| **SOFT** | The later task is independently implementable but technically benefits from the earlier task. |
| **SEQUENCING_PREFERENCE** | The order is desirable for workflow, risk reduction, or implementation efficiency, but is not technically required. |

---

## Dependency Graph

| TASK | DEPENDS_ON | DEPENDENCY_TYPE | WHY_TECHNICALLY_REQUIRED_OR_PREFERRED |
|---|---|---|---|
| BACKEND-CODEX-P0-002 | BACKEND-CODEX-P0-001 | HARD | Ownership checks require authenticated identity (farmer_id from JWT). Without P0-001, there is no principal to check ownership against. |
| BACKEND-CODEX-P1-003 | BACKEND-CODEX-P0-001 | HARD | Role-based authorization requires JWT middleware to extract the role claim. Without authentication, authorization cannot function. |
| BACKEND-CODEX-P1-005 | BACKEND-CODEX-P0-003 | SOFT | OTP attempt limits and resend controls share the same code path as OTP hashing but are independently implementable. Attempt counting, max-attempt invalidation, resend cooldown, and constant-time comparison all work against the current plaintext schema. Technical benefit from coordination, not technical impossibility. |
| BACKEND-CODEX-P2-003 | BACKEND-CODEX-P1-003 | SOFT | Claim state enforcement can be implemented with hardcoded role checks, but benefits from the permission infrastructure for route-level authorization. |
| BACKEND-CODEX-P2-002 | BACKEND-CODEX-P1-003 | SOFT | Policy state enforcement can be implemented independently but benefits from role authorization for admin-only transitions. |
| BACKEND-CODEX-P2-001 | BACKEND-CODEX-P0-001 | SOFT | Transaction boundaries can be added independently of auth, but multi-write mutations (e.g., claim creation) should ideally be authenticated first to prevent unauthenticated partial writes. |
| BACKEND-CODEX-P2-004 | BACKEND-CODEX-P2-001 | SOFT | WAL mode and busy timeout improve reliability of transactions but can be configured independently. |
| BACKEND-CODEX-P2-005 | BACKEND-CODEX-P0-001 | SOFT | Idempotency can be added without auth, but mutation endpoints should be authenticated first. |
| BACKEND-CODEX-P1-001 | BACKEND-CODEX-P0-001 | SOFT | Refresh token rotation requires the JWT infrastructure from P0-001 to be in place for secure token handling. |
| BACKEND-CODEX-P1-002 | BACKEND-CODEX-P0-001 | SOFT | Algorithm restriction can be done independently but should be coordinated with auth middleware changes. |
| BACKEND-CODEX-P1-004 | BACKEND-CODEX-P0-001 | SOFT | Login throttling should ideally follow auth middleware to ensure consistent auth boundary. |
| BACKEND-CODEX-P4-001 | BACKEND-CODEX-P0-001 | SOFT | Audit logging benefits from authenticated user identity but can be implemented with user_id extracted from any context. |
| BACKEND-CODEX-P4-001 | BACKEND-CODEX-P2-001 | SOFT | Audit entries benefit from transaction atomicity but can be appended independently. |
| BACKEND-CODEX-P4-002 | BACKEND-CODEX-P0-001 | SOFT | Centralized error handling can be implemented independently but should be coordinated with auth. |
| BACKEND-CODEX-P4-003 | BACKEND-CODEX-P4-002 | SEQUENCING_PREFERENCE | Request IDs in error responses are cleaner when centralized error handling exists. |
| BACKEND-CODEX-P4-004 | BACKEND-CODEX-P4-003 | SEQUENCING_PREFERENCE | Structured logging benefits from having request IDs available, but can be implemented first. |
| BACKEND-CODEX-P4-005 | BACKEND-CODEX-P0-001 | SEQUENCING_PREFERENCE | Graceful shutdown is independent but practically should follow auth stabilization. |
| BACKEND-CODEX-P4-006 | BACKEND-CODEX-P4-005 | SEQUENCING_PREFERENCE | HTTP timeouts can be configured alongside or after graceful shutdown. |
| BACKEND-CODEX-P4-007 | BACKEND-CODEX-P0-001 | SEQUENCING_PREFERENCE | Readiness checks are independent but practically benefit from stable auth. |
| BACKEND-CODEX-P3-001 | BACKEND-CODEX-P0-001 | SEQUENCING_PREFERENCE | Integration tests for auth routes should be written alongside or after auth middleware. |
| BACKEND-CODEX-P3-002 | BACKEND-CODEX-P3-001 | SEQUENCING_PREFERENCE | Unit tests are easier to write and validate when integration test infrastructure exists. |
| BACKEND-CODEX-P3-003 | BACKEND-CODEX-P0-002 | HARD | Authorization regression tests verify ownership checks. Without P0-002 implemented, there is no authorization to test. |
| BACKEND-CODEX-P3-003 | BACKEND-CODEX-P1-003 | HARD | Role authorization tests require role-based permissions to be implemented first. |
| BACKEND-CODEX-P4-001 | BACKEND-CODEX-P3-001 | SEQUENCING_PREFERENCE | Audit logging changes should be validated with integration tests. |
| BACKEND-CODEX-P3-004 | BACKEND-CODEX-P3-006 | HARD | Migration validation tests require migration tooling to be implemented first. |
| BACKEND-CODEX-P3-007 | BACKEND-CODEX-P3-006 | HARD | Seed data management depends on migration tooling for execution integration. |
| BACKEND-CODEX-P3-005 | BACKEND-CODEX-P3-001 | SEQUENCING_PREFERENCE | CI quality gates are more valuable when tests exist to gate on. |
| BACKEND-CODEX-P3-005 | BACKEND-CODEX-P3-002 | SEQUENCING_PREFERENCE | CI quality gates benefit from unit tests. |
| BACKEND-CODEX-P3-005 | BACKEND-CODEX-P3-004 | SEQUENCING_PREFERENCE | CI quality gates benefit from migration tests. |
| BACKEND-CODEX-P5-001 | BACKEND-CODEX-P3-005 | SOFT | Performance testing in CI requires CI pipeline. |
| BACKEND-CODEX-P5-002 | BACKEND-CODEX-P3-006 | SOFT | Indexing strategy changes should be applied via migration tooling. |
| BACKEND-CODEX-P6-001 | BACKEND-CODEX-P0-001 | SEQUENCING_PREFERENCE | Architecture refactoring benefits from stable auth boundary. |
| BACKEND-CODEX-P6-001 | BACKEND-CODEX-P3-005 | SEQUENCING_PREFERENCE | Architecture changes should be validated by CI. |

---

## Dependency Count Summary

| Type | Count |
|---|---|
| **HARD** | 6 |
| **SOFT** | 14 |
| **SEQUENCING_PREFERENCE** | 13 |

---

## HARD_DEPENDENCY_ADVERSARIAL_REVIEW

### HARD: BACKEND-CODEX-P0-002 → BACKEND-CODEX-P0-001

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Ownership middleware compares JWT farmer_id against resource owner. Without P0-001, no JWT is validated and no principal exists in context.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   No. Ownership requires an authenticated identity to compare against. The current architecture has no identity on business routes.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity. The ownership check fundamentally requires an identity principal.

4. **FINAL_CLASSIFICATION: HARD**

### HARD: BACKEND-CODEX-P1-003 → BACKEND-CODEX-P0-001

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Role-based authorization extracts role from JWT claims. Without JWT middleware, role claims are never populated.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   No. Role authorization requires the role claim to be available in context.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity. Authorization is meaningless without authentication.

4. **FINAL_CLASSIFICATION: HARD**

### SOFT_ADVERSARIAL_REVIEW: BACKEND-CODEX-P1-005 → BACKEND-CODEX-P0-003

1. **Can attempt counters be persisted against the current OTP record/schema?**  
   YES — an `attempt_count` column can be added alongside the existing plaintext `code` column.

2. **Can max-attempt invalidation be implemented before OTP hashing?**  
   YES — the invalidation checks `attempt_count >= max_attempts` before allowing verification, regardless of OTP storage format.

3. **Can resend cooldown be implemented before OTP hashing?**  
   YES — a `last_sent_at` timestamp column and check is entirely independent of storage format.

4. **Can constant-time comparison be implemented independently?**  
   YES — `crypto/subtle.ConstantTimeCompare` can wrap either a plaintext or hashed comparison target.

5. **Can each P1-005 completion criterion be independently tested before P0-003?**  
   YES — attempt counting, invalidation, cooldown, and constant-time comparison all have independently verifiable test cases.

6. **What exact step is technically impossible without OTP hashing?**  
   NONE — every implementation and verification criterion is achievable against the current schema.

7. **FINAL_CLASSIFICATION: SOFT**

### HARD: BACKEND-CODEX-P3-003 → BACKEND-CODEX-P0-002

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Authorization regression tests verify that ownership checks work. Without P0-002, there is no authorization code to test.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   No. Tests must verify implemented behavior. There is no ownership enforcement to test.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity. Tests without implementation are vacuous.

4. **FINAL_CLASSIFICATION: HARD**

### HARD: BACKEND-CODEX-P3-003 → BACKEND-CODEX-P1-003

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Role authorization tests require role permissions to be implemented.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   No. Role-based authorization code must exist before tests can be written.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity. Tests verify existing code.

4. **FINAL_CLASSIFICATION: HARD**

### HARD: BACKEND-CODEX-P3-004 → BACKEND-CODEX-P3-006

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Migration validation tests need migration tooling (version tracking, up/down commands) to test against.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   Partially. Basic SQL execution tests could be written, but full up/down migration tests require tooling.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity for comprehensive migration testing. Without tooling, the test cannot verify version tracking or rollback.

4. **FINAL_CLASSIFICATION: HARD**

### HARD: BACKEND-CODEX-P3-007 → BACKEND-CODEX-P3-006

1. **What implementation/verification step becomes impossible without the prerequisite?**  
   Seed data management integrated with migration pipeline requires migration tooling.

2. **Could the dependent task be correctly implemented directly against the current architecture?**  
   Partially. Standalone seed scripts exist. But integration with migration execution requires tooling.

3. **Is the dependency technical necessity or merely cleaner sequencing?**  
   Technical necessity for integrated seed+migration workflow.

4. **FINAL_CLASSIFICATION: HARD**
