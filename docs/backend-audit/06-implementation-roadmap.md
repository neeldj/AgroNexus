# Implementation Roadmap

## STAGE 1 — SECURE THE EXISTING BACKEND

OBJECTIVE:
Close the catastrophic security loopholes that expose the system to immediate compromise. This includes protecting open endpoints, preventing horizontal privilege escalation (IDOR), and securing the 2FA mechanism.

TASK_SEQUENCE:

1. BACKEND-P1-001
2. BACKEND-P0-001
3. BACKEND-P0-002
4. BACKEND-P0-003

ENTRY_REQUIREMENTS:

* Access to all backend repositories.

EXIT_CRITERIA:

* [ ] No endpoints accessible without valid JWT.
* [ ] Attempting to access another farmer's policy returns 403.
* [ ] OTP codes are hashed in the database.

EXPECTED_MATURITY_AFTER_STAGE: 2.80/5

WHY_THIS_STAGE_COMES_NOW:
These vulnerabilities are actively exploitable. An attacker could trivially read or modify any insurance policy, or bypass 2FA for any user by reading the plaintext database or brute-forcing the active OTP. These must be resolved before any architectural improvements are made.

## STAGE 2 — ESTABLISH BACKEND FOUNDATIONS

OBJECTIVE:
Decouple the application's business logic from its persistence layer and establish sound session management.

TASK_SEQUENCE:

1. BACKEND-P1-003
2. BACKEND-P1-002

ENTRY_REQUIREMENTS:

* STAGE 1 complete.

EXIT_CRITERIA:

* [ ] Service files contain zero SQL statements.
* [ ] Refreshing a token generates a distinct new token string.

EXPECTED_MATURITY_AFTER_STAGE: 3.50/5

WHY_THIS_STAGE_COMES_NOW:
With security stabilized, the architecture must be refactored to support complex transactional logic and testability. The Repository pattern is a strict prerequisite for introducing application-level SQL transactions.

## STAGE 3 — HARDEN INSURANCE DOMAIN LOGIC

OBJECTIVE:
Ensure that the application enforces business rules and maintains consistency when executing complex mutations.

TASK_SEQUENCE:

1. BACKEND-P2-001
2. BACKEND-P3-001

ENTRY_REQUIREMENTS:

* STAGE 2 complete.

EXIT_CRITERIA:

* [ ] Repositories support `*sql.Tx` injection.
* [ ] Complex mutations are wrapped in transactions.
* [ ] Invalid dates and negative coverage amounts are rejected by API validation.

EXPECTED_MATURITY_AFTER_STAGE: 4.20/5

WHY_THIS_STAGE_COMES_NOW:
Now that the database logic is isolated, atomic transactions can be safely orchestrated from the service layer, guaranteeing that multi-step insurance operations (like claim creation with documents) succeed or fail as a single unit.

## STAGE 4 — ADD OBSERVABILITY

OBJECTIVE:
Implement systemic traceability and compliance tracking.

TASK_SEQUENCE:

1. BACKEND-P4-001
2. BACKEND-P4-002

ENTRY_REQUIREMENTS:

* STAGE 3 complete.

EXIT_CRITERIA:

* [ ] `audit_logs` table records all state mutations.
* [ ] Logs are emitted in JSON format containing a trace ID.

EXPECTED_MATURITY_AFTER_STAGE: 4.70/5

WHY_THIS_STAGE_COMES_NOW:
Observability is a Day 2 operational requirement. With the domain logic hardened and transactional consistency guaranteed, audit logs can be reliably generated and tied to the corresponding business transactions.
