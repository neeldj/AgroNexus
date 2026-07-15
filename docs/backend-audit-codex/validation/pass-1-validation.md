# Pass 1 Validation

CHECK-P1-001
STATUS: PASS
EVIDENCE: Four HTTP executable entrypoints were found in `backend/*/cmd/main.go`; `docker-compose.yml` defines matching backend containers. `backend/auth-service/generate_hash.go` was separately classified as a non-service utility.
NOTES: SERVICE-001 through SERVICE-004 are documented in `02-service-architecture.md`.

CHECK-P1-002
STATUS: PASS
EVIDENCE: Inspected `backend/analytics-service/cmd/main.go`, `backend/auth-service/cmd/main.go`, `backend/customer-service/cmd/main.go`, and `backend/gis-report-service/cmd/main.go`.
NOTES: No generated backend registration source was found.

CHECK-P1-003
STATUS: PASS
EVIDENCE: First count: 47 explicit `GET`/`POST`/`PUT` registration calls. Independent recount: 47 explicit registrations plus `router.Static("/reports", "./reports")`; Gin `RouterGroup.Static` generates GET and HEAD wildcard routes, yielding 49 total.
NOTES: Per service: SERVICE-001 6, SERVICE-002 6, SERVICE-003 29, SERVICE-004 8.

CHECK-P1-004
STATUS: PASS
EVIDENCE: `03-route-security-matrix.md` contains ROUTE-001 through ROUTE-049 once each.
NOTES: Static routes are ROUTE-048 and ROUTE-049.

CHECK-P1-005
STATUS: PASS
EVIDENCE: Every matrix row has an `Auth Required By Code` value. Only ROUTE-011 is JWT middleware protected; ROUTE-010 requires handler-level Bearer token validation; all remaining routes are recorded from code.
NOTES: PARTIAL is used only where a handler reads unvalidated Authorization data.

CHECK-P1-006
STATUS: PASS
EVIDENCE: Matrix identifies 27 routes with client-controlled domain resource IDs (user/farmer/policy/claim/notification/field IDs).
NOTES: Credentials, generic filters, district, and static wildcard paths are recorded but excluded from that count.

CHECK-P1-007
STATUS: PASS
EVIDENCE: REQUEST_FLOW-001 through REQUEST_FLOW-006 cover auth login/logout, customer claim creation, analytics policy read, GIS coordinate update, and GIS report generation.
NOTES: Each SERVICE-001–004 has at least one representative flow.

CHECK-P1-008
STATUS: PASS
EVIDENCE: `02-service-architecture.md` cites Go modules/entrypoints, Dockerfiles/Compose services, shared `agri-insurance.db` mount, overlapping table access, and absence of observed backend HTTP clients.
NOTES: Classification is MULTIPLE BACKEND SERVICES.

CHECK-P1-009
STATUS: PASS
EVIDENCE: The Pass 1 files contain source evidence, route facts, architecture reconstruction, flows, and validation only.
NOTES: No maturity score, improvement task, recommendation, or priority was added.

CHECK-P1-010
STATUS: PASS
EVIDENCE: Manifest is refreshed after detailed evidence reconciliation and indexes services, routes, flows, assets, and counts.
NOTES: See `00-evidence-manifest.md`.

CHECK-P1-011
STATUS: PASS
EVIDENCE: `git status --short` and `git diff --stat` were reviewed before the audit and again after audit document creation.
NOTES: Pre-existing non-audit changes included modified/deleted source, database seed, frontend, Nginx, scripts, and untracked files. This pass added only the five allowed files under `docs/backend-audit-codex/`.
