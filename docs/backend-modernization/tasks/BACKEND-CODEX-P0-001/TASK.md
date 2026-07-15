# BACKEND-CODEX-P0-001 — Enforce JWT authentication middleware on all protected services

## TASK_ID

BACKEND-CODEX-P0-001

## TASK_TITLE

Enforce JWT authentication middleware on all protected services

## PRIORITY_CLASS

P0

## CANONICAL_IMPLEMENTATION_POSITION

1

## CANONICAL_PRIORITY_VALUE

74.3

## HARD_PREREQUISITES

NONE

## SOFT_DEPENDENCIES

NOT SPECIFIED IN CANONICAL AUDIT

## SEQUENCING_PREFERENCES

NOT SPECIFIED IN CANONICAL AUDIT

## LINKED_FINDINGS

FINDING-SEC-001, FINDING-SEC-008

## LINKED_PARAMETERS

PARAM-022

## CURRENT_STATE_PROBLEM

JWT middleware is attached only to ROUTE-011 (POST /api/auth/logout) in auth-service. The customer-service, analytics-service, and gis-report-service have no authentication middleware on any route. All 40 business-logic routes are unauthenticated.

## TARGET_STATE_CAPABILITY

Every route that accesses protected resources has JWTMiddleware (or equivalent) attached at the router-group level. Auth middleware is extracted to shared/ for reuse across all services.

## RATIONALE

All four services share a go.mod and the JWT validation logic already exists in auth-service/internal/middleware/jwt_middleware.go. The middleware is structurally reusable but is not imported or applied in customer-service, analytics-service, or gis-report-service cmd/main.go. This is a CONFIRMED VULNERABILITY (FINDING-SEC-001): unauthenticated access to all PII, claims, policies, and insurance operations.

## COMPLETION_CRITERIA

- All 40 routes return 401 without valid token; middleware code lives in shared/ module.
- Integration tests for each route group confirming 401 on missing/invalid token; unit tests for middleware.

---

## TASK_DEFINITION_SOURCE

docs/backend-audit-codex/final/15-master-improvement-backlog.md

## DEPENDENCY_SOURCE

docs/backend-audit-codex/final/16-task-dependency-analysis.md

## PRIORITIZATION_SOURCE

docs/backend-audit-codex/final/17-prioritization-analysis.md

## TASK_DEFINITION_STATUS

FROZEN_REFERENCE
