# Pass 6 — Prioritization Analysis

## Priority Value Model

### Qualitative Rating → Numeric Conversion

| Rating | Value |
|---|---|
| CRITICAL | 5 |
| HIGH | 4 |
| MEDIUM | 3 |
| LOW | 2 |
| NONE | 0 |

### Effort Numeric Conversion

| Effort | Value |
|---|---|
| SMALL | 5 |
| MEDIUM | 3 |
| LARGE | 1 |

### Formula

```
WEIGHTED_SUM =
  SECURITY_IMPACT * 0.25 +
  DATA_INTEGRITY_IMPACT * 0.20 +
  INSURANCE_DOMAIN_IMPACT * 0.15 +
  RELIABILITY_IMPACT * 0.10 +
  ARCHITECTURAL_LEVERAGE * 0.10 +
  TESTABILITY_LEVERAGE * 0.05 +
  MAINTAINABILITY_IMPACT * 0.05 +
  PREREQUISITE_LEVERAGE * 0.05 +
  EFFORT_EFFICIENCY * 0.05

Where:
  PREREQUISITE_LEVERAGE = number_of_HARD_dependents / TOTAL_TASKS * 5
  EFFORT_EFFICIENCY = EFFORT_NUMERIC (SMALL=5, MEDIUM=3, LARGE=1)

PRIORITY_VALUE = round(WEIGHTED_SUM / 5.0 * 100, 1)
```

The denominator 5.0 is the theoretical maximum WEIGHTED_SUM when all nine weighted terms each reach their maximum value of 5.

NONE represents zero impact (no security, integrity, or domain consequence). EFFORT_EFFICIENCY maps directly from effort numeric so SMALL effort yields highest efficiency. PREREQUISITE_LEVERAGE counts only direct HARD dependents; the maximum 5 corresponds to all 30 tasks depending on the prerequisite task.

The model is exactly reproducible: all 30 values were independently computed from the above documented formula and rounding rule. No undocumented normalization step exists.

---

## Task Priority Records

### BACKEND-CODEX-P0-001 — Enforce JWT authentication middleware

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 74.3 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P0 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 1 |
| **ORDERING_REASON** | No hard prerequisites. Highest security impact (CRITICAL). Unlocks P0-002, P1-003, and all downstream auth-dependent tasks. |

### BACKEND-CODEX-P0-002 — Enforce farmer resource ownership

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 79.2 |
| **HARD_PREREQUISITES** | BACKEND-CODEX-P0-001 |
| **PRIORITY_CLASS** | P0 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 2 |
| **ORDERING_REASON** | Hard prerequisite P0-001 must be first. BOLA is CONFIRMED VULNERABILITY affecting 27 routes. |

### BACKEND-CODEX-P0-003 — Protect OTP storage with cryptographic hashing

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P0 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 3 |
| **ORDERING_REASON** | No hard prerequisites. CONFIRMED VULNERABILITY (plaintext OTP). Low effort, low regression risk, high security value. Placed after P0-001 and P0-002 due to P0-001 unlocking more downstream tasks. |

### BACKEND-CODEX-P1-001 — Implement refresh-token lifecycle with rotation

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P1 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 5 |
| **ORDERING_REASON** | No hard prerequisites but benefits from auth middleware stability. Positioned after P0 tasks. |

### BACKEND-CODEX-P1-002 — Restrict accepted JWT signing algorithms

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 55.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P1 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 4 |
| **ORDERING_REASON** | No hard prerequisites. High security value but high regression risk. Should follow P0-001 to avoid conflicting auth changes. |

### BACKEND-CODEX-P1-003 — Implement role-based authorization granularity

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 67.2 |
| **HARD_PREREQUISITES** | BACKEND-CODEX-P0-001 |
| **PRIORITY_CLASS** | P1 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 6 |
| **ORDERING_REASON** | Hard prerequisite P0-001 must be first. Permission model enables downstream domain enforcement. |

### BACKEND-CODEX-P1-004 — Add login attempt throttling and account lockout

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P1 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 7 |
| **ORDERING_REASON** | No hard prerequisites but benefits from auth middleware stability. |

### BACKEND-CODEX-P1-005 — Enforce OTP verification attempt limits and resend controls

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P1 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 8 |
| **ORDERING_REASON** | No hard prerequisites. Low effort, low regression risk. Sequential improvement of OTP security alongside P0-003. |

### BACKEND-CODEX-P2-001 — Protect multi-write mutations with transactions

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 61.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P2 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 9 |
| **ORDERING_REASON** | No hard prerequisites. Addresses confirmed data-integrity gap (zero transactions). Positioned after auth stabilization. |

### BACKEND-CODEX-P2-002 — Enforce policy lifecycle state transitions

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 63.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P2 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 11 |
| **ORDERING_REASON** | No hard prerequisites. High domain impact but benefits from role authorization (P1-003) for admin-only transitions. |

### BACKEND-CODEX-P2-003 — Enforce claim lifecycle state transitions

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 63.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P2 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 12 |
| **ORDERING_REASON** | No hard prerequisites. Same rationale as P2-002. Insurance domain integrity. |

### BACKEND-CODEX-P2-004 — Add SQLite write concurrency safety

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 52.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P2 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 10 |
| **ORDERING_REASON** | No hard prerequisites. Low effort, low regression risk. Quick reliability win alongside transaction work. |

### BACKEND-CODEX-P2-005 — Implement idempotency for critical mutations

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 56.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P2 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 13 |
| **ORDERING_REASON** | No hard prerequisites. Addresses duplicate-claim risk. Benefits from transaction infrastructure. |

### BACKEND-CODEX-P3-001 — Add integration test infrastructure

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 57.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 14 |
| **ORDERING_REASON** | No hard prerequisites. Foundation for all other testing. Should begin early, interleaved with P0/P1 work. |

### BACKEND-CODEX-P3-002 — Add unit test coverage for core domain logic

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 55.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 15 |
| **ORDERING_REASON** | No hard prerequisites. Can proceed alongside integration test work. |

### BACKEND-CODEX-P3-003 — Add authorization regression tests

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 67.0 |
| **HARD_PREREQUISITES** | BACKEND-CODEX-P0-002, BACKEND-CODEX-P1-003 |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 19 |
| **ORDERING_REASON** | Hard prerequisites P0-002 and P1-003 must be first. Tests verify implemented authorization. |

### BACKEND-CODEX-P3-004 — Add migration validation tests

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | BACKEND-CODEX-P3-006 |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 18 |
| **ORDERING_REASON** | Hard prerequisite P3-006 (migration tooling) must be first. |

### BACKEND-CODEX-P3-005 — Add CI quality gates

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 55.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 16 |
| **ORDERING_REASON** | No hard prerequisites. Can be implemented early to gate all future changes. |

### BACKEND-CODEX-P3-006 — Add migration tooling

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.3 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 17 |
| **ORDERING_REASON** | No hard prerequisites. Unlocks P3-004 and P3-007. |

### BACKEND-CODEX-P3-007 — Add seed data management

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 46.0 |
| **HARD_PREREQUISITES** | BACKEND-CODEX-P3-006 |
| **PRIORITY_CLASS** | P3 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 20 |
| **ORDERING_REASON** | Hard prerequisite P3-006 (migration tooling) must be first. |

### BACKEND-CODEX-P4-001 — Implement immutable security and domain audit logging

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 65.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 21 |
| **ORDERING_REASON** | No hard prerequisites. High domain impact (insurance regulatory). Positioned after core security and data consistency. |

### BACKEND-CODEX-P4-002 — Centralize HTTP error mapping

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 54.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 22 |
| **ORDERING_REASON** | No hard prerequisites. High architectural leverage. Positioned after core fixes. |

### BACKEND-CODEX-P4-003 — Generate and propagate request IDs

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 53.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 23 |
| **ORDERING_REASON** | No hard prerequisites. Enables cross-service debugging. |

### BACKEND-CODEX-P4-004 — Adopt structured application logging

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 48.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 24 |
| **ORDERING_REASON** | No hard prerequisites. Foundation for operational visibility. |

### BACKEND-CODEX-P4-005 — Add graceful HTTP server shutdown

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 52.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 25 |
| **ORDERING_REASON** | No hard prerequisites. Reliability improvement. |

### BACKEND-CODEX-P4-006 — Configure HTTP server timeouts

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 47.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 26 |
| **ORDERING_REASON** | No hard prerequisites. Together with P4-005 improves production reliability. |

### BACKEND-CODEX-P4-007 — Add dependency-aware readiness checks

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 51.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P4 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 27 |
| **ORDERING_REASON** | No hard prerequisites. Enables orchestration. |

### BACKEND-CODEX-P5-001 — Add performance testing infrastructure

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 42.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P5 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 28 |
| **ORDERING_REASON** | No hard prerequisites. Deferred until core security and reliability are established. |

### BACKEND-CODEX-P5-002 — Configure SQLite indexing strategy

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 41.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P5 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 29 |
| **ORDERING_REASON** | No hard prerequisites. Performance optimization deferred. |

### BACKEND-CODEX-P6-001 — Service database ownership and API boundaries

| Field | Value |
|---|---|
| **RAW_PRIORITY_VALUE** | 53.0 |
| **HARD_PREREQUISITES** | NONE |
| **PRIORITY_CLASS** | P6 |
| **RECOMMENDED_IMPLEMENTATION_POSITION** | 30 |
| **ORDERING_REASON** | No hard prerequisites. Major architecture change deferred until all security fixes are stable. |

---

## Implementation Position Ordering Verification

**Mathematical check:** No task appears before an unsatisfied HARD prerequisite.

| Position | Task | Hard Prerequisites | Satisfied Before Position? |
|---:|---|---|---|
| 1 | BACKEND-CODEX-P0-001 | NONE | ✓ (no prereqs) |
| 2 | BACKEND-CODEX-P0-002 | P0-001 | ✓ (position 1) |
| 3 | BACKEND-CODEX-P0-003 | NONE | ✓ (no prereqs) |
| 4 | BACKEND-CODEX-P1-002 | NONE | ✓ (no prereqs) |
| 5 | BACKEND-CODEX-P1-001 | NONE | ✓ (no prereqs) |
| 6 | BACKEND-CODEX-P1-003 | P0-001 | ✓ (position 1) |
| 7 | BACKEND-CODEX-P1-004 | NONE | ✓ (no prereqs) |
| 8 | BACKEND-CODEX-P1-005 | NONE | ✓ (no prereqs) |
| 9 | BACKEND-CODEX-P2-001 | NONE | ✓ (no prereqs) |
| 10 | BACKEND-CODEX-P2-004 | NONE | ✓ (no prereqs) |
| 11 | BACKEND-CODEX-P2-002 | NONE | ✓ (no prereqs) |
| 12 | BACKEND-CODEX-P2-003 | NONE | ✓ (no prereqs) |
| 13 | BACKEND-CODEX-P2-005 | NONE | ✓ (no prereqs) |
| 14 | BACKEND-CODEX-P3-001 | NONE | ✓ (no prereqs) |
| 15 | BACKEND-CODEX-P3-002 | NONE | ✓ (no prereqs) |
| 16 | BACKEND-CODEX-P3-005 | NONE | ✓ (no prereqs) |
| 17 | BACKEND-CODEX-P3-006 | NONE | ✓ (no prereqs) |
| 18 | BACKEND-CODEX-P3-004 | P3-006 | ✓ (position 17) |
| 19 | BACKEND-CODEX-P3-003 | P0-002, P1-003 | ✓ (positions 2, 6) |
| 20 | BACKEND-CODEX-P3-007 | P3-006 | ✓ (position 17) |
| 21 | BACKEND-CODEX-P4-001 | NONE | ✓ (no prereqs) |
| 22 | BACKEND-CODEX-P4-002 | NONE | ✓ (no prereqs) |
| 23 | BACKEND-CODEX-P4-003 | NONE | ✓ (no prereqs) |
| 24 | BACKEND-CODEX-P4-004 | NONE | ✓ (no prereqs) |
| 25 | BACKEND-CODEX-P4-005 | NONE | ✓ (no prereqs) |
| 26 | BACKEND-CODEX-P4-006 | NONE | ✓ (no prereqs) |
| 27 | BACKEND-CODEX-P4-007 | NONE | ✓ (no prereqs) |
| 28 | BACKEND-CODEX-P5-001 | NONE | ✓ (no prereqs) |
| 29 | BACKEND-CODEX-P5-002 | NONE | ✓ (no prereqs) |
| 30 | BACKEND-CODEX-P6-001 | NONE | ✓ (no prereqs) |

All 30 tasks satisfy hard prerequisite ordering. ✓
