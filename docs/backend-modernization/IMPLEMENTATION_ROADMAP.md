# AgriSompu Backend Modernization — Implementation Roadmap

**Program:** AgriSompu Backend Modernization
**Canonical backlog:** 30 tasks (frozen from docs/backend-audit-codex/final/15-master-improvement-backlog.md)
**Current execution pointer:** BACKEND-CODEX-P0-001

---

## Canonical task map

| Position | Task ID | Title | Priority | HARD Prerequisites | Execution Status |
|----------|---------|-------|----------|--------------------|------------------|
| 1 | BACKEND-CODEX-P0-001 | Enforce JWT authentication middleware on all protected services | P0 | NONE | **COMPLETE** |
| 2 | BACKEND-CODEX-P0-002 | Enforce farmer resource ownership on all client-controlled ID routes | P0 | P0-001 | NOT_STARTED |
| 3 | BACKEND-CODEX-P0-003 | Protect OTP storage with cryptographic hashing | P0 | NONE | NOT_STARTED |
| 4 | BACKEND-CODEX-P1-002 | Restrict accepted JWT signing algorithms and validate required claims | P1 | NONE | NOT_STARTED |
| 5 | BACKEND-CODEX-P1-001 | Implement refresh-token lifecycle with rotation | P1 | NONE | NOT_STARTED |
| 6 | BACKEND-CODEX-P1-003 | Implement role-based authorization granularity | P1 | P0-001 | NOT_STARTED |
| 7 | BACKEND-CODEX-P1-004 | Add login attempt throttling and account lockout | P1 | NONE | NOT_STARTED |
| 8 | BACKEND-CODEX-P1-005 | Enforce OTP verification attempt limits and resend controls | P1 | NONE | NOT_STARTED |
| 9 | BACKEND-CODEX-P2-001 | Protect verified multi-write mutations with transaction boundaries | P2 | NONE | NOT_STARTED |
| 10 | BACKEND-CODEX-P2-004 | Add SQLite write concurrency safety (WAL mode, busy timeout, retry) | P2 | NONE | NOT_STARTED |
| 11 | BACKEND-CODEX-P2-002 | Enforce policy lifecycle state transitions | P2 | NONE | NOT_STARTED |
| 12 | BACKEND-CODEX-P2-003 | Enforce claim lifecycle state transitions | P2 | NONE | NOT_STARTED |
| 13 | BACKEND-CODEX-P2-005 | Implement idempotency for critical mutation endpoints | P2 | NONE | NOT_STARTED |
| 14 | BACKEND-CODEX-P3-001 | Add integration test infrastructure | P3 | NONE | NOT_STARTED |
| 15 | BACKEND-CODEX-P3-002 | Add unit test coverage for core domain logic | P3 | NONE | NOT_STARTED |
| 16 | BACKEND-CODEX-P3-005 | Add CI quality gates | P3 | NONE | NOT_STARTED |
| 17 | BACKEND-CODEX-P3-006 | Add migration tooling (golang-migrate or goose) | P3 | NONE | NOT_STARTED |
| 18 | BACKEND-CODEX-P3-004 | Add migration validation tests | P3 | P3-006 | NOT_STARTED |
| 19 | BACKEND-CODEX-P3-003 | Add authorization regression tests | P3 | P0-002, P1-003 | NOT_STARTED |
| 20 | BACKEND-CODEX-P3-007 | Add seed data management | P3 | P3-006 | NOT_STARTED |
| 21 | BACKEND-CODEX-P4-001 | Implement immutable security and domain audit logging | P4 | NONE | NOT_STARTED |
| 22 | BACKEND-CODEX-P4-002 | Centralize HTTP error mapping | P4 | NONE | NOT_STARTED |
| 23 | BACKEND-CODEX-P4-003 | Generate and propagate request IDs | P4 | NONE | NOT_STARTED |
| 24 | BACKEND-CODEX-P4-004 | Adopt structured application logging | P4 | NONE | NOT_STARTED |
| 25 | BACKEND-CODEX-P4-005 | Add graceful HTTP server shutdown | P4 | NONE | NOT_STARTED |
| 26 | BACKEND-CODEX-P4-006 | Configure HTTP server timeouts | P4 | NONE | NOT_STARTED |
| 27 | BACKEND-CODEX-P4-007 | Add dependency-aware readiness checks | P4 | NONE | NOT_STARTED |
| 28 | BACKEND-CODEX-P5-001 | Add performance testing infrastructure | P5 | NONE | NOT_STARTED |
| 29 | BACKEND-CODEX-P5-002 | Configure SQLite indexing strategy | P5 | NONE | NOT_STARTED |
| 30 | BACKEND-CODEX-P6-001 | Service database ownership and API boundaries | P6 | NONE | NOT_STARTED |

---

## Task-selection policy

1. COMPLETE all HARD prerequisites for candidate tasks.
2. Determine the set of incomplete tasks whose HARD prerequisites are all COMPLETE.
3. Among eligible tasks, select the task with the highest canonical implementation position (lowest position number).
4. Activate exactly one task at a time.
5. Complete full validation and closure (Phases 4-8 of the execution lifecycle) before activating the next task.

Priority value alone does not override HARD dependency ordering.
Canonical implementation position (1-30) is the primary ordering mechanism among eligible tasks.

---

## Current execution pointer

**CURRENT_EXECUTION_POINTER:** BACKEND-CODEX-P0-001 — COMPLETE
**IMMEDIATE_NEXT_ACTION:** POST_P0_001_FRONTEND_ALIGNMENT — COMPLETE (afff7cf)
**NEXT_CANONICAL_TASK:** NOT_ACTIVATED — Human/ChatGPT must select and authorize the next eligible canonical backlog task according to existing roadmap and dependency rules
