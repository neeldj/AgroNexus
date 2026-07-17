# AgroNexus Backend Modernization — Changelog

## Policy

- This file records ACCEPTED implementation changes only.
- Reconnaissance does not create a changelog entry.
- Planning does not create a changelog entry.
- Failed implementation attempts do not create accepted-change entries.
- A task is added only after all canonical completion criteria PASS.
- Each accepted task entry includes: task ID, completion status, concise behavior change, files changed, tests added/updated, validation status, and commit identifier when available.

---

## Entries

## BACKEND-CODEX-P0-001 — Enforce JWT authentication middleware on all protected services

**STATUS:** COMPLETE
**DATE:** 2026-07-13
**VALIDATION:** PASS_ACCEPTANCE_CLOSURE_ELIGIBLE (post-Human-acceptance); historical: PASS_WITH_BLOCKING_REGRESSION (pre-acceptance)
**COMMIT:** feat(auth): enforce JWT on protected backend routes

### Behavior change
- Created shared JWT middleware at `backend/shared/middleware/jwt_middleware.go` in new `github.com/agronexus/shared/middleware` package
- Extracted `SetupRouter()` production router construction in all 4 services, used by both `main()` and integration tests
- Attached shared `JWTMiddleware` to all 40 protected target routes
- 9 public routes remain outside JWT middleware (3 health, 4 public auth, 2 static reports)
- Auth-service switched from local internal middleware to shared middleware (semantic parity preserved, 9/9 checks verified)
- P1-002 scope (algorithm restriction, claim hardening) explicitly deferred — NOT implemented

### Files changed
- **Application/module files modified (8):** `backend/shared/go.mod`, `backend/auth-service/cmd/main.go`, `backend/analytics-service/cmd/main.go`, `backend/analytics-service/go.mod`, `backend/customer-service/cmd/main.go`, `backend/customer-service/go.mod`, `backend/gis-report-service/cmd/main.go`, `backend/gis-report-service/go.mod`
- **Source files created (1):** `backend/shared/middleware/jwt_middleware.go`
- **Test files created (5):** `backend/shared/middleware/jwt_middleware_test.go` (15 unit tests), `backend/auth-service/cmd/main_test.go`, `backend/analytics-service/cmd/main_test.go`, `backend/customer-service/cmd/main_test.go`, `backend/gis-report-service/cmd/main_test.go`
- **No files deleted**

### Validation summary
- 5/5 affected Go modules: shared, auth-service, analytics-service, customer-service, gis-report-service — all pass `go test`, `go vet`, `go build`
- 40/40 protected routes reject missing JWT (401)
- 40/40 protected routes reject invalid JWT (401)
- 15/15 middleware unit test cases pass
- 4/4 acceptance criteria PASS
- Zero protected-handler bypass registrations found
- Zero implementation defects found
- Valid-JWT per-service execution limitation: 0/5 directly executed, 5/5 source-topology inferred — TASK.md does not require DIRECTLY_EXECUTED valid-JWT tests
- 2 validation artifact defects corrected (stale test count, valid-JWT evidence overclaim)

### Frontend regressions
- **FRONT-001** (underwriterApi missing Bearer token): ACCEPTED_TEMPORARILY_UNRESOLVED — all 9 `/api/underwriter/*` routes now return 401 without valid JWT
- **FRONT-002** (Dashboard.tsx direct service port calls): ACCEPTED_TEMPORARILY_UNRESOLVED — direct calls to analytics-service and gis-report-service ports now return 401
- Both regressions accepted by Human/User (Choice C) as temporary consequences of correct backend JWT enforcement
- Immediate frontend alignment repair required next (POST_P0_001_FRONTEND_ALIGNMENT)

### Documentation updates
- IMPLEMENTATION_STATE.md, IMPLEMENTATION_RECORD.md, IMPLEMENTATION_ROADMAP.md, CHANGELOG.md updated for P0-001 closure
- Validation artifact updated with Human acceptance record and final closure-eligible result

---

## POST_P0_001_FRONTEND_ALIGNMENT — Frontend compatibility alignment for P0-001 JWT enforcement

**STATUS:** COMPLETE
**DATE:** 2026-07-13
**TYPE:** Direct frontend compatibility repair (not a canonical modernization backlog task)
**COMMIT:** afff7cf fix(frontend): align protected API calls with JWT routing

### Behavior change
- **FRONT-001 RESOLVED:** Underwriter frontend requests now use proxy-managed `/api/underwriter` path with Bearer JWT from canonical `getAccessToken()` via Axios request interceptor; 9/9 protected underwriter operations authenticated
- **FRONT-002 RESOLVED:** Dashboard analytics request uses `/api/analytics/dashboard`; Dashboard GIS request uses `/api/gis/fields`; both attach Bearer JWT from canonical `getAccessToken()`

### Proxy alignment
- **Vite:** Added `/api/underwriter` proxy entry (no rewrite) to customer-service port 8004
- **Nginx:** Added `location /api/underwriter/` proxying to `customer_service` upstream (no path rewrite)
- Both development and production proxy contracts verified for all three request families (UNDERWRITER, ANALYTICS_DASHBOARD, GIS_FIELDS)

### Files changed (intentional repair scope)
- `frontend/src/services/underwriterApi.ts` — proxy-managed baseURL + auth interceptor
- `frontend/src/components/dashboard/Dashboard.tsx` — proxy-managed paths + Bearer JWT
- `frontend/vite.config.ts` — underwriter proxy mapping
- `nginx/conf.d/agrisompo.conf` — underwriter Nginx location

### Validation summary
- `npm run build`: PASS
- `npm run test`: PASS
- Nginx config syntax (`nginx -t`): PASS
- All three development and production contracts: VERIFIED
- Backend application source, JWT middleware, and route registration unchanged
- No protected route made public
- No hardcoded JWT or secret added

### Known limitations
- vite.config.js (tracked generated artifact) requires synchronization with vite.config.ts — diff contains both FRONT-001-attributable change and pre-existing historical sync debt; Human/ChatGPT to decide commit scope
- No runtime end-to-end authenticated browser execution performed
