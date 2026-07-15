# PASS 5B — Domain Lifecycle Evidence

## WORK PACKAGE

WP-P5A-002 — Claim and Policy State Machine Audit

## RESOLVED GAP

GAP-P5A-002

## CATEGORY

CAT-14 — Insurance Domain Integrity

## SCOPE

Analyze claim status transition enforcement and policy lifecycle from source code. Do not invent an insurance-industry ideal state machine. Describe only what the repository source actually enforces.

## FILES INSPECTED

- `backend/customer-service/internal/services/claim_service.go`
- `backend/customer-service/internal/services/policy_service.go`
- `backend/customer-service/internal/models/claim.go`
- `backend/customer-service/internal/models/policy.go`
- `backend/customer-service/internal/handlers/claim_handler.go`
- `backend/customer-service/internal/handlers/policy_handler.go`
- `backend/customer-service/cmd/main.go`
- `database/migrations/006_create_policies.sql`
- `database/migrations/010_customer_module_schema.sql`

## SEARCH METHOD

Line-by-line reading of all mutation functions, model definitions, schema files, and handler registrations. Verification of every status write path.

## SECTION A: CLAIMS — ACTUAL SOURCE-ENFORCED STATE MACHINE

### A1. ALL_STATUS_VALUES_OBSERVED

Eight status values from schema CHECK constraint (`010_customer_module_schema.sql` lines 10-22):

`Submitted`, `Under Review`, `Survey Assigned`, `Field Verification`, `Approved`, `Rejected`, `Paid`, `Withdrawn`

### A2. STATUS_INITIALIZATION

Claim is created with status `Submitted`. Two enforcement points:
- Schema DEFAULT: `status TEXT NOT NULL DEFAULT 'Submitted'`
- Go hardcode: `claim_service.go:43` explicitly inserts `"Submitted"`

The `CreateClaimRequest` model does not have a Status field — caller cannot override.

### A3. STATUS_UPDATE_ENTRYPOINTS

| Entrypoint | File:Line | Route | Intended Actor |
|---|---|---|---|
| `ClaimService.CreateClaim` | `claim_service.go:19-47` | POST /api/customer/claims | Customer/farmer (no auth) |
| `ClaimService.WithdrawClaim` | `claim_service.go:135-160` | PUT /api/customer/claims/:id/withdraw | Customer/farmer (no auth) |
| `ClaimService.UpdateClaimStatus` | `claim_service.go:319-341` | PUT /api/underwriter/claims/:id/status | Underwriter (no auth) |

### A4. ALLOWED TRANSITIONS ENFORCED

NONE. Go code enforces zero transition rules.

- `WithdrawClaim` (`claim_service.go:139`): `UPDATE claims SET status = 'Withdrawn' WHERE id = ?` — no WHERE clause on current status. A claim in any state can be withdrawn.
- `UpdateClaimStatus` (`claim_service.go:321`): `UPDATE claims SET status = ? WHERE id = ?` — caller-supplied status with no transition whitelist. Any of the 8 values is accepted regardless of current state.

The database CHECK constraint rejects non-enumerated values but does NOT enforce transition ordering.

### A5. DISALLOWED TRANSITIONS REJECTED

NONE. No Go code path explicitly rejects any transition.

### A6. TERMINAL STATES

NONE. No terminal-state logic exists. `"Paid"`, `"Rejected"`, and `"Withdrawn"` can all be transitioned from.

### A7. REOPENING BEHAVIOR

NOT IMPLEMENTED. Since no terminal state exists, any claim can be moved to any status including back to `"Submitted"`.

### A8. ROLE_DEPENDENT_TRANSITIONS

NOT ENFORCED. Route-group naming (`/api/customer/` vs `/api/underwriter/`) suggests role separation but no JWT middleware, role-check middleware, or Gin middleware group is wired. Any HTTP client can call either endpoint.

### A9. OWNERSHIP_DEPENDENT_TRANSITIONS

NOT ENFORCED FOR STATUS MUTATIONS.
- `WithdrawClaim` accepts only `id` param — no ownership check via `GetFarmerIDByUserID`.
- `UpdateClaimStatus` similarly has no ownership check.
- Ownership filtering exists only for read queries.

### A10. SIDE EFFECTS PER TRANSITION

NONE. No notifications, token invalidations, document updates, or audit log entries are created on status changes. The only automatic effect is the SQLite trigger `update_claims_timestamp` updating `updated_at`.

### A11. ATOMICITY BOUNDARY

STATEMENT-LEVEL ONLY. Each mutation uses `s.db.Exec()` with no explicit transaction. SQLite auto-commits single statements, so each UPDATE is atomic in isolation, but no multi-step atomicity exists.

### A12. INVALID STATUS BEHAVIOR

Rejected by database CHECK constraint. Invalid non-enumerated values cause `s.db.Exec()` error -> handler returns HTTP 500.

## SECTION B: CLAIMS TRANSITION MATRIX

Since no Go-level transition enforcement exists, the effective matrix is 8×8 = 64 possible transitions (including self-transitions), all accepted by the code.

| FROM_STATE | TO_STATE | SOURCE_ACCEPTS_TRANSITION | SOURCE_EXPLICITLY_REJECTS | ENFORCEMENT_LOCATION | ROLE_CHECK | OWNERSHIP_CHECK | SIDE_EFFECTS | SOURCE_PROOF | EVIDENCE_STATUS |
|---|---|---|---|---|---|---|---|---|---|
| Any of 8 | Any of 8 (via UpdateClaimStatus) | YES | NO | `claim_service.go:321` bare UPDATE | NO | NO | updated_at | L321-325 | VERIFIED |
| Any of 8 | Withdrawn (via WithdrawClaim) | YES | NO | `claim_service.go:139` bare UPDATE | NO | NO | updated_at | L139-143 | VERIFIED |
| Any of 8 | InvalidValue | NO | YES (DB CHECK only) | SQLite CHECK constraint | N/A | N/A | constraint violation error | migration:010:10-22 | VERIFIED |

## SECTION C: POLICIES — ACTUAL SOURCE-ENFORCED LIFECYCLE

### C1. POLICY_STATUS_VALUES

Four status values from schema CHECK constraint (`006_create_policies.sql` line 19):

`Accepted`, `Estimates & Binders`, `Open Changes`, `Cancelled`

Additional constrained fields:
- `plan_type`: CHECK('YP', 'HIP-W', 'RP', 'RA', 'YA')
- `premium_amount`: CHECK(premium_amount > 0)
- `coverage_amount`: CHECK(coverage_amount > 0)
- Date invariant: CHECK(end_date > start_date)

### C2. INITIALIZATION

Caller-provided, not hardcoded. `CreatePolicyRequest.Status` has `binding:"required"` but no default.

### C3. UPDATE_ENTRYPOINTS

| Entrypoint | File:Line | Route | What it modifies |
|---|---|---|---|
| `PolicyService.CreatePolicy` | `policy_service.go:252-280` | POST /api/underwriter/policies | Insert row with caller-provided status |
| `PolicyService.UpdatePolicy` | `policy_service.go:283-323` | PUT /api/underwriter/policies/:id | Updates ALL fields including status |
| `PolicyService.CreateChangeRequest` | `policy_service.go:127-155` | POST /api/customer/policies/:id/change-request | Inserts into policy_change_requests (does NOT modify policies.status) |
| `PolicyService.CreateCancellationRequest` | `policy_service.go:157-179` | POST /api/customer/policies/:id/cancel-request | Inserts into policy_cancellation_requests (does NOT modify policies.status) |

### C4. BUSINESS RULE CHECKS

NONE IN GO CODE. CreatePolicy and UpdatePolicy perform zero business rule checks before writing.

### C5. DATE INVARIANTS

- Database level: `CHECK(end_date > start_date)` — VERIFIED
- Go level: ABSENT. StartDate and EndDate are `string` types with no date parsing or comparison.

### C6. PREMIUM/COVERAGE INVARIANTS

- Database level: `CHECK(premium_amount > 0)` and `CHECK(coverage_amount > 0)` — VERIFIED
- Go level: ABSENT. Both `float64` with no positive-value validation.

### C7. RELATIONSHIP INVARIANTS

- Database level: `FOREIGN KEY (farmer_id) REFERENCES farmers(id) ON DELETE CASCADE`, `FOREIGN KEY (land_plot_id) REFERENCES land_plots(id) ON DELETE CASCADE` — VERIFIED
- Go level: ABSENT. CreatePolicy does not verify LandPlotID belongs to FarmerID.

### C8. STATE TRANSITION ENFORCEMENT

NONE. `UpdatePolicy` accepts any status from the 4-element set and writes it directly with no transition logic.

## SECTION D: KEY FINDINGS

| Finding | Classification | Evidence |
|---|---|---|
| Zero application-layer state machine enforcement (claims) | HIGH-CONFIDENCE SECURITY WEAKNESS | All 64 transitions accepted by `claim_service.go:139,321` |
| Zero role-based access control for status mutations | HIGH-CONFIDENCE SECURITY WEAKNESS | No middleware on any claim/policy route |
| No ownership check on claim mutations | HIGH-CONFIDENCE SECURITY WEAKNESS | `WithdrawClaim`, `UpdateClaimStatus` have no ownership check |
| No side effects on claim status changes | DEFENSE-IN-DEPTH GAP | No notifications, audit, or payment triggers |
| No transaction boundary for multi-step operations | DEFENSE-IN-DEPTH GAP | Single `s.db.Exec()` calls; no `tx.Begin`/`Commit` |
| No Go-level business rule validation for policies | HIGH-CONFIDENCE SECURITY WEAKNESS | All INV-SCH-001/002/003 invariants enforced only at DB level |
| No policy state transition enforcement | HIGH-CONFIDENCE SECURITY WEAKNESS | Status freely mutable via `UpdatePolicy` |

## SOURCE-PROOF REFERENCES

Full symbol-level references are included inline in each section above. Key lines:
- `claim_service.go:139-143` — WithdrawClaim bare UPDATE
- `claim_service.go:321-325` — UpdateClaimStatus bare UPDATE
- `policy_service.go:283-323` — UpdatePolicy bare UPDATE
- `database/migrations/010_customer_module_schema.sql:10-22` — claims CHECK constraint
- `database/migrations/006_create_policies.sql:19` — policies CHECK constraint

## ABSENCE CLAIM VERIFICATION METHOD

Every claim- and policy-mutation function body was read to confirm absence of: `if` guards on status, transition whitelists, role checks, ownership checks, `tx.Begin()`/`tx.Commit()`, and side-effect calls.

## CONTRADICTIONS WITH PRIOR CANONICAL ARTIFACTS

None. This analysis deepens the partial evidence in ANALYSIS-08 S5 (INV-SCH-001 through 004) by providing the complete unenforced transition matrix.

## REMAINING NOT VERIFIED ITEMS

None. All claim status mutation paths and policy lifecycle paths are accounted for.

## WORK PACKAGE STOP-CONDITION VERIFICATION

Every source-observed claim status mutation path and policy lifecycle mutation path is accounted for. Stop condition met.

## EVIDENCE COMPLETION VERDICT

COMPLETE. Gap GAP-P5A-002 is resolved. CAT-14 now has a complete state transition matrix for claims and policies.
