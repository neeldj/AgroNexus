# BACKEND-CODEX-P0-001 — Implementation Plan

## Task identity

**TASK_ID:** BACKEND-CODEX-P0-001
**TASK_TITLE:** Enforce JWT authentication middleware on all protected services
**PRIORITY_CLASS:** P0
**CANONICAL_IMPLEMENTATION_POSITION:** 1
**CURRENT_PHASE:** CHANGE_DESIGN
**IMPLEMENTATION_AUTHORIZATION:** NOT_GRANTED

---

## Canonical task summary

**Frozen definition:** JWT middleware is attached only to ROUTE-011 (POST /api/auth/logout) in auth-service. The customer-service, analytics-service, and gis-report-service have no authentication middleware on any route. All 40 business-logic routes are unauthenticated.

**Target state:** Every route that accesses protected resources has JWTMiddleware (or equivalent) attached at the router-group level. Auth middleware is extracted to shared/ for reuse across all services.

**Completion criteria:**
1. All 40 routes return 401 without valid token; middleware code lives in shared/ module.
2. Integration tests for each route group confirming 401 on missing/invalid token; unit tests for middleware.

### Frozen wording reconciliation

The frozen current-state wording says "All 40 business-logic routes are unauthenticated."
Source truth shows 40 protected-target routes total, of which 1 (POST /api/auth/logout) is already JWT-protected and 39 lack JWT enforcement.

The frozen current-to-target gap and completion criterion are operationally reconciled as:

FROM: 1/40 protected target routes JWT-protected
TO: 40/40 protected target routes JWT-protected

This is a modernization implementation discovery only. The frozen task definition is unchanged.

---

## OBJECTIVE A — VERIFY REPOSITORY STRUCTURE

### Service inventory

| SERVICE_NAME | SERVICE_ROOT | GO_MODULE | MAIN_ENTRYPOINT | ROUTER_LIBRARY | ROUTER_CREATION | HTTP_START | IMPORTS_SHARED |
|---|---|---|---|---|---|---|---|
| auth-service | backend/auth-service/ | github.com/agrisompo/auth-service | cmd/main.go | Gin | gin.Default() | http.Server + ListenAndServe (goroutine with signal) | YES (config, database) |
| analytics-service | backend/analytics-service/ | github.com/agrisompo/analytics-service | cmd/main.go | Gin | gin.Default() | router.Run | YES (config only) |
| customer-service | backend/customer-service/ | github.com/agrisompo/customer-service | cmd/main.go | Gin | gin.Default() | router.Run | NO (standalone) |
| gis-report-service | backend/gis-report-service/ | github.com/agrisompo/gis-report-service | cmd/main.go | Gin | gin.Default() | router.Run | YES (config only) |

### Module topology

- **go.work**: NOT PRESENT (no workspace file found at any level)
- **5 separate Go modules**:
  - `github.com/agrisompo/shared` — config/env + database (no JWT dependencies)
  - `github.com/agrisompo/auth-service` — depends on shared via `replace github.com/agrisompo/shared => ../shared`
  - `github.com/agrisompo/analytics-service` — depends on shared via `replace`
  - `github.com/agrisompo/gis-report-service` — depends on shared via `replace`
  - `github.com/agrisompo/customer-service` — NO dependency on shared (standalone)
- **Local package imports**: All services use `replace` directives for shared
- **Internal package boundary**: Each service has `internal/` packages that cannot be imported cross-module by Go toolchain rules

### Critical finding: customer-service isolation

`backend/customer-service/go.mod` does not require `github.com/agrisompo/shared`. The service opens its own database with a hardcoded relative path `../../agri-insurance.db`. It has no dependency on shared packages. This means:
- A middleware package placed in `backend/shared/middleware/` is NOT automatically importable by customer-service
- Customer-service must either: (a) add the shared dependency, or (b) duplicate middleware locally
- Option (a) is viable: shared currently depends only on sqlite3 + testify; adding JWT dependency makes it importable by customer-service with a `replace` directive

---

## OBJECTIVE B — RECONSTRUCT CURRENT JWT FLOW

### JWT creation path

| Step | FILE | SYMBOL | SOURCE_BEHAVIOR | P0_001_RELEVANCE |
|---|---|---|---|---|
| 1. Login handler | `backend/auth-service/internal/handlers/auth_handler.go:28` | `AuthHandler.Login` | Validates credentials, generates OTP | Login is PUBLIC — no middleware needed |
| 2. Auth service auth | `backend/auth-service/internal/services/auth_service.go:32` | `AuthService.AuthenticateUser` | Bcrypt password check | Service layer only |
| 3. OTP verify | `auth_handler.go:72` | `AuthHandler.VerifyOTP` | Validates OTP, calls GenerateTokenPair | PUBLIC route — issues tokens |
| 4. Token generation | `auth_service.go:143` | `AuthService.GenerateTokenPair` | Creates refresh + access JWT | Token creation |
| 5. Access token func | `auth_service.go:178` | `createAccessToken` | Builds jwt.MapClaims, HS256 signs | Core JWT creation |

### JWT token details

| Property | VALUE | FILE:LINE |
|---|---|---|
| Library | `github.com/golang-jwt/jwt/v5` | `auth-service/go.mod:8` |
| Signing method | HS256 (`jwt.SigningMethodHS256`) | `auth_service.go:187` |
| Signing secret source | `JWT_SECRET` environment variable | `config/config.go:25` |
| Fallback secret | `"agrisompo-platform-secret-key-minimum-256-bits-length-required"` | `config/config.go:25` |
| Claims type | `jwt.MapClaims` (untyped) | `auth_service.go:179` |
| Claims written | `user_id`, `email`, `role`, `exp`, `iat` | `auth_service.go:180-184` |
| Expiration | `time.Now().Add(15 * time.Minute).Unix()` | `auth_service.go:183` |
| No `sub`, `iss`, `aud`, `nbf` | NOT SET | `auth_service.go:179-185` |

### Current middleware implementation

| Aspect | FILE | SYMBOL | SOURCE_BEHAVIOR |
|---|---|---|---|
| Middleware func | `backend/auth-service/internal/middleware/jwt_middleware.go:14` | `JWTMiddleware(authService *AuthService)` | Factory returns gin.HandlerFunc |
| Token extraction | `jwt_middleware.go:17` | `c.GetHeader("Authorization")` | Reads Authorization header |
| Bearer parsing | `jwt_middleware.go:27-28` | `strings.SplitN(authHeader, " ", 2)` | Checks `parts[0] != "Bearer"` |
| Validation delegation | `jwt_middleware.go:39` | `authService.ValidateToken(token)` | Delegates to AuthService |
| Context keys set | `jwt_middleware.go:49-51` | `c.Set("user_id", ...)`, `c.Set("email", ...)`, `c.Set("role", ...)` | Populates Gin context |
| Error responses | `jwt_middleware.go:19-23,29-34,41-46` | 401 JSON with message | Consistent error shape |

### Validation function (used by middleware)

| Aspect | FILE:LINE | SOURCE_BEHAVIOR |
|---|---|---|
| Parse + validate | `auth_service.go:248` | `jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, keyFunc)` |
| Algorithm check | `auth_service.go:250` | `token.Method != jwt.SigningMethodHS256` — explicitly enforced |
| Claims checks | `auth_service.go:269-282` | Manual asserts `user_id`, `email`, `role` are non-empty strings |
| TokenClaims struct | `backend/auth-service/internal/models/token.go:20-24` | `UserID`, `Email`, `Role` fields |

### Logout flow (only currently protected path)

| Step | FILE:LINE | BEHAVIOR |
|---|---|---|
| Handler | `auth_handler.go:178` | `Logout` reads `user_id` from c.GetString |
| Service | `auth_service.go:312` | `InvalidateSession` sets `revoked=true` for all user refresh tokens |

### DEFERRED_ISSUES (P1-002 scope)

- No `sub`, `iss`, `aud`, `nbf` claims enforced
- `jwt.MapClaims` used instead of typed claims struct
- Fallback hardcoded JWT secret in source
- No refresh token rotation on use

---

## OBJECTIVE C — EXACT ROUTE RECONCILIATION

### SERVICE-001: analytics-service (6 routes)

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 1 | GET | /health | `analytics-service/cmd/main.go:43` | CORS | NONE | PUBLIC (health) |
| 2 | GET | /api/dashboard | `analytics-service/cmd/main.go:44` | CORS | NONE | PROTECTED |
| 3 | GET | /api/policies | `analytics-service/cmd/main.go:45` | CORS | NONE | PROTECTED |
| 4 | GET | /api/policies/:id | `analytics-service/cmd/main.go:46` | CORS | NONE | PROTECTED |
| 5 | GET | /api/overview | `analytics-service/cmd/main.go:47` | CORS | NONE | PROTECTED |
| 6 | GET | /api/filter-options | `analytics-service/cmd/main.go:48` | CORS | NONE | PROTECTED |

### SERVICE-002: auth-service (6 routes)

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 7 | POST | /api/auth/login | `auth-service/cmd/main.go:54` | CORS | NONE | PUBLIC (login) |
| 8 | POST | /api/auth/verify-otp | `auth-service/cmd/main.go:55` | CORS | NONE | PUBLIC (OTP verify) |
| 9 | POST | /api/auth/refresh | `auth-service/cmd/main.go:56` | CORS | NONE | PUBLIC (token refresh) |
| 10 | GET | /api/auth/validate | `auth-service/cmd/main.go:57` | CORS | NONE | PUBLIC (token validate) |
| 11 | POST | /api/auth/logout | `auth-service/cmd/main.go:64` | CORS, JWTMiddleware | YES — only currently protected route | PROTECTED |
| 12 | GET | /health | `auth-service/cmd/main.go:68` | NONE | NONE | PUBLIC (health) |

### SERVICE-003: customer-service (27 routes)

**Customer group — 18 routes:**

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 13 | GET | /api/customer/farmers/:id | `customer-service/cmd/main.go:77-79` | CORS (group-level) | NONE | PROTECTED |
| 14 | GET | /api/customer/reports | `customer-service/cmd/main.go:81-84` | CORS | NONE | PROTECTED |
| 15 | POST | /api/customer/claims/:id/documents | `customer-service/cmd/main.go:85-88` | CORS | NONE | PROTECTED |
| 16 | GET | /api/customer/notifications/unread-count | `customer-service/cmd/main.go:89-92` | CORS | NONE | PROTECTED |
| 17 | GET | /api/customer/claims/:id/documents | `customer-service/cmd/main.go:93-96` | CORS | NONE | PROTECTED |
| 18 | GET | /api/customer/dashboard | `customer-service/cmd/main.go:97-100` | CORS | NONE | PROTECTED |
| 19 | GET | /api/customer/notifications | `customer-service/cmd/main.go:101-104` | CORS | NONE | PROTECTED |
| 20 | GET | /api/customer/claims | `customer-service/cmd/main.go:105-108` | CORS | NONE | PROTECTED |
| 21 | GET | /api/customer/claims/:id | `customer-service/cmd/main.go:110-113` | CORS | NONE | PROTECTED |
| 22 | POST | /api/customer/claims | `customer-service/cmd/main.go:115-118` | CORS | NONE | PROTECTED |
| 23 | GET | /api/customer/farmers/:id/plots | `customer-service/cmd/main.go:119-122` | CORS | NONE | PROTECTED |
| 24 | POST | /api/customer/farmers/profile-update | `customer-service/cmd/main.go:124-127` | CORS | NONE | PROTECTED |
| 25 | GET | /api/customer/policies | `customer-service/cmd/main.go:129-132` | CORS | NONE | PROTECTED |
| 26 | GET | /api/customer/policies/:id | `customer-service/cmd/main.go:134-137` | CORS | NONE | PROTECTED |
| 27 | POST | /api/customer/policies/:id/change-request | `customer-service/cmd/main.go:139-142` | CORS | NONE | PROTECTED |
| 28 | POST | /api/customer/policies/:id/cancel-request | `customer-service/cmd/main.go:144-147` | CORS | NONE | PROTECTED |
| 29 | PUT | /api/customer/claims/:id/withdraw | `customer-service/cmd/main.go:148-151` | CORS | NONE | PROTECTED |
| 30 | PUT | /api/customer/notifications/:id/read | `customer-service/cmd/main.go:152-155` | CORS | NONE | PROTECTED |

**Underwriter group — 9 routes:**

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 31 | GET | /api/underwriter/policies | `customer-service/cmd/main.go:161` | CORS | NONE | PROTECTED |
| 32 | POST | /api/underwriter/policies | `customer-service/cmd/main.go:162` | CORS | NONE | PROTECTED |
| 33 | PUT | /api/underwriter/policies/:id | `customer-service/cmd/main.go:163` | CORS | NONE | PROTECTED |
| 34 | GET | /api/underwriter/policies/:id | `customer-service/cmd/main.go:164` | CORS | NONE | PROTECTED |
| 35 | GET | /api/underwriter/claims | `customer-service/cmd/main.go:165` | CORS | NONE | PROTECTED |
| 36 | PUT | /api/underwriter/claims/:id/status | `customer-service/cmd/main.go:166` | CORS | NONE | PROTECTED |
| 37 | GET | /api/underwriter/farmers | `customer-service/cmd/main.go:167` | CORS | NONE | PROTECTED |
| 38 | GET | /api/underwriter/farmers/:id/plots | `customer-service/cmd/main.go:168` | CORS | NONE | PROTECTED |
| 39 | GET | /api/underwriter/dashboard | `customer-service/cmd/main.go:169` | CORS | NONE | PROTECTED |

**Static routes — 2 routes:**

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 40 | GET | /reports/*filepath | `customer-service/cmd/main.go:22` | NONE (registered before CORS) | NONE | PUBLIC (static file serving) |
| 41 | HEAD | /reports/*filepath | `customer-service/cmd/main.go:22` | NONE (before CORS) | NONE | PUBLIC (static file serving) |

### SERVICE-004: gis-report-service (8 routes)

| # | METHOD | PATH | REGISTRATION_FILE | CURRENT_MIDDLEWARE | CURRENT_AUTH | PROPOSED_CLASSIFICATION |
|---|---|---|---|---|---|---|
| 42 | GET | /health | `gis-report-service/cmd/main.go:50` | NONE | NONE | PUBLIC (health) |
| 43 | GET | /api/fields | `gis-report-service/cmd/main.go:53` | CORS | NONE | PROTECTED |
| 44 | GET | /api/fields/farmer/:farmerID | `gis-report-service/cmd/main.go:54` | CORS | NONE | PROTECTED |
| 45 | GET | /api/fields/district/:district | `gis-report-service/cmd/main.go:55` | CORS | NONE | PROTECTED |
| 46 | GET | /api/fields/geojson | `gis-report-service/cmd/main.go:56` | CORS | NONE | PROTECTED |
| 47 | POST | /api/fields/:id/coordinates | `gis-report-service/cmd/main.go:57` | CORS | NONE | PROTECTED |
| 48 | POST | /api/reports/dashboard | `gis-report-service/cmd/main.go:60-63` | CORS | NONE | PROTECTED |
| 49 | POST | /api/reports/filter | `gis-report-service/cmd/main.go:65-68` | CORS | NONE | PROTECTED |

### Count reconciliation

| METRIC | VALUE | VERIFICATION |
|---|---|---|
| TOTAL_ROUTES | 49 | Source enumeration of all 4 services |
| PUBLIC_ROUTES | 9 | 3 health + 4 public auth + 2 static report routes |
| PROTECTED_TARGET_ROUTES | 40 | 49 total − 9 public routes |

Within the 40 protected target routes:

| METRIC | VALUE | VERIFICATION |
|---|---|---|
| CURRENTLY_PROTECTED_WITH_JWT | 1 | POST /api/auth/logout |
| CURRENTLY_MISSING_JWT_ENFORCEMENT | 39 | All other protected target routes |

**P0-001_TARGET:** 40/40 protected target routes reject requests without a valid JWT.

### IMPLEMENTATION_DISCOVERIES

| ID | DISCOVERY | SOURCE_EVIDENCE | IMPACT |
|---|---|---|---|
| DISCOVERY-P0-001-01 | customer-service does NOT import shared module | `customer-service/go.mod` has no `require github.com/agrisompo/shared` | Shared middleware in `github.com/agrisompo/shared/middleware` requires either: (a) adding shared dependency to customer-service, or (b) duplicating middleware |
| DISCOVERY-P0-001-02 | customer-service static routes (/reports/*filepath) are registered BEFORE CORS middleware | `customer-service/cmd/main.go:22` `router.Static` before `router.Use(cors.New(...))` on line 23 | Static routes do not pass through CORS middleware — they are effectively PUBLIC and cannot easily be grouped for middleware attachment |
| DISCOVERY-P0-001-03 | auth-service uses gin.Recovery() and gin.Logger() explicitly AFTER CORS | `auth-service/cmd/main.go:46-49` | Middleware order is: CORS → Logger → Recovery → (group: JWTMiddleware). Custom middleware applied per-group |
| DISCOVERY-P0-001-04 | analytics-service and gis-report-service have NO route groups — all routes at root level | Both cmd/main.go files register routes via `router.GET(...)` | Group-level middleware attachment is not possible without restructuring routes into groups |
| DISCOVERY-P0-001-05 | auth-service currently has its own local JWTMiddleware in `internal/middleware/` | Go `internal/` package rule blocks cross-module import | Must extract to shared or use wrapper |
| DISCOVERY-P0-001-06 | gis-report-service ReportHandler reads Authorization header but does NOT validate JWT | `gis-report-service/internal/handlers/report_handler.go:32,79` | Forwarding unvalidated auth header to Node process — DEFERRED to P0-001 (not in scope, but observed) |

---

## OBJECTIVE D — ROUTER AND MIDDLEWARE ATTACHMENT DESIGN

### Per-service analysis

**SERVICE: auth-service**
- `CURRENT_ROUTER_TOPOLOGY`: Groups exist. Public `/api/auth` group (4 routes), Protected `/api/auth` group (1 route), root-level `/health`.
- `PUBLIC_ROUTE_GROUP`: `/api/auth` (login, verify-otp, refresh, validate)
- `PROTECTED_ROUTE_GROUP`: `/api/auth` (logout — already has JWTMiddleware)
- `CURRENT_GLOBAL_MIDDLEWARE`: CORS, gin.Logger(), gin.Recovery()
- `PROPOSED_ATTACHMENT_POINT`: Group-level on existing protected group (already done)
- `EXPECTED_MIDDLEWARE_ORDER`: CORS → Recovery → Logger → JWTMiddleware (on protected group)
- `ROUTER_RESTRUCTURE_REQUIRED`: NO — structure already supports group-level middleware

**SERVICE: analytics-service**
- `CURRENT_ROUTER_TOPOLOGY`: All routes at root level (no groups). `/health` at root, 5 `/api/*` routes at root.
- `PUBLIC_ROUTE_GROUP`: NONE (all at root)
- `PROTECTED_ROUTE_GROUP`: NONE
- `CURRENT_GLOBAL_MIDDLEWARE`: CORS (custom function)
- `PROPOSED_ATTACHMENT_POINT`: Create `/api` route group, apply JWTMiddleware to group; keep `/health` outside group
- `EXPECTED_MIDDLEWARE_ORDER`: Global CORS → [Group: JWTMiddleware]
- `ROUTER_RESTRUCTURE_REQUIRED`: YES — need to group /api/* routes under gin.Group("/api")

**SERVICE: customer-service**
- `CURRENT_ROUTER_TOPOLOGY`: Two groups `/api/customer` (18 routes) and `/api/underwriter` (9 routes); static `/reports/*filepath` at root; CORS globally after static
- `PUBLIC_ROUTE_GROUP`: Static `/reports/*filepath` (registered before CORS)
- `PROTECTED_ROUTE_GROUP`: `/api/customer` and `/api/underwriter` (no middleware currently)
- `CURRENT_GLOBAL_MIDDLEWARE`: CORS (gin-contrib/cors)
- `PROPOSED_ATTACHMENT_POINT`: Group-level on `/api/customer` and `/api/underwriter` groups
- `EXPECTED_MIDDLEWARE_ORDER`: Static → CORS → [Customer Group: JWTMiddleware] → [Underwriter Group: JWTMiddleware]
- `ROUTER_RESTRUCTURE_REQUIRED`: NO — existing groups can accept middleware
- `NOTE`: Static `/reports/*filepath` remains public. CORS order is fine since static does not need CORS.

**SERVICE: gis-report-service**
- `CURRENT_ROUTER_TOPOLOGY`: All routes at root level. `/health` at root, 7 API routes at root (no groups).
- `PUBLIC_ROUTE_GROUP`: NONE
- `PROTECTED_ROUTE_GROUP`: NONE
- `CURRENT_GLOBAL_MIDDLEWARE`: CORS (custom function)
- `PROPOSED_ATTACHMENT_POINT`: Create `/api` route group, apply JWTMiddleware; keep `/health` outside
- `EXPECTED_MIDDLEWARE_ORDER`: Global CORS → [Group: JWTMiddleware]
- `ROUTER_RESTRUCTURE_REQUIRED`: YES — need to group /api/* routes under gin.Group("/api")

---

## OBJECTIVE E — SHARED MIDDLEWARE LOCATION FEASIBILITY

### Option evaluation

| OPTION | IMPORT_PATH | GO_MODULE | COMPATIBILITY | INTERNAL_RULE | CYCLE_RISK | CANONICAL_CRITERION |
|---|---|---|---|---|---|---|
| A: shared/middleware | github.com/agrisompo/shared/middleware | existing shared | 3/4 services (not customer) | No issues (shared has no internal packages) | NONE | SATISFIES "shared/ module" |
| B: New shared-middleware module | github.com/agrisompo/shared-middleware | new module | 4/4 | No issues | NONE | Meets "shared" but adds module complexity |
| C: Keep in auth-service/internal/middleware | github.com/agrisompo/auth-service/internal/middleware | auth-service | 1/4 (auth only) | BLOCKED by Go internal rule | NONE | FAILS — not shared |
| D: Duplicate per service | local per service | each service | 4/4 | No issues | NONE | FAILS — not shared |

### Critical constraint: JWTMiddleware dependency on AuthService

Current middleware signature: `JWTMiddleware(authService *services.AuthService)`  
AuthService is in `backend/auth-service/internal/services/` — NOT importable cross-module.

Two viable approaches for shared middleware:

**APPROACH 1: TokenSecret-based middleware (recommended)**
- Create `backend/shared/middleware/jwt_middleware.go`
- Function: `JWTMiddleware(jwtSecret string) gin.HandlerFunc`
- Owns full JWT parsing, validation, context setting internally
- Requires adding `github.com/golang-jwt/jwt/v5` to shared go.mod
- Each service passes `cfg.JWTSecret` on creation
- auth-service can keep its `AuthService.ValidateToken` as a service-layer convenience

**APPROACH 2: Callback-based middleware**
- Create `backend/shared/middleware/jwt_middleware.go`
- Function: `JWTMiddleware(validateFn func(string) (string, string, string, error)) gin.HandlerFunc`
- No JWT dependency needed in shared
- Each service passes its validation function
- More flexible but obscures the validation contract

### RECOMMENDATION

**RECOMMENDED_SHARED_MIDDLEWARE_LOCATION:** `backend/shared/middleware/jwt_middleware.go` under package `github.com/agrisompo/shared/middleware` (APPROACH 1)

**RECOMMENDATION_REASON:** Satisfies canonical "shared/ module" criterion; minimal architectural footprint; every service passes the same JWT secret; token validation is self-contained.

**EXPECTED_PACKAGE_NAME:** `middleware`

**EXPECTED_IMPORT_PATH:** `github.com/agrisompo/shared/middleware`

**FILES_EXPECTED_TO_IMPORT_PACKAGE:**
- `backend/auth-service/cmd/main.go`
- `backend/analytics-service/cmd/main.go`
- `backend/customer-service/cmd/main.go` (after adding shared dependency)
- `backend/gis-report-service/cmd/main.go`

### Mandatory semantic parity constraint

The shared `JWTMiddleware(jwtSecret string) gin.HandlerFunc` implementation must preserve the
current validation behavior of `auth-service/internal/services/auth_service.go:248` (`AuthService.ValidateToken`).

**PRESERVED BEHAVIORS:**
- HS256 signing-method acceptance (`jwt.SigningMethodHS256`, enforced at `auth_service.go:250`)
- Signature verification via secret-based key function
- Expiration validation (library behavior for `exp` claim)
- Non-empty `user_id` claim requirement
- Non-empty `email` claim requirement
- Non-empty `role` claim requirement
- `user_id` context population (`c.Set("user_id", ...)`)
- `email` context population (`c.Set("email", ...)`)
- `role` context population (`c.Set("role", ...)`)

P0-001 must **not** weaken any current validation behavior.

P0-001 must **not** intentionally add P1-002 hardening such as:
- `sub` enforcement
- `iss` enforcement
- `aud` enforcement
- `nbf` enforcement beyond existing library behavior
- Typed claims redesign
- Expanded algorithm policy redesign

**SEMANTIC PARITY UNIT TEST REQUIREMENTS** (minimum):
- Valid token with user_id/email/role
- Token missing `user_id` claim
- Token missing `email` claim
- Token missing `role` claim
- Empty `user_id` string value
- Empty `email` string value
- Empty `role` string value
- Expired token (past `exp`)
- Invalid signature (wrong signing key)
- Malformed token string

### Customer-service dependency addition

To use the shared middleware, customer-service needs:
- `go.mod` addition: `require github.com/agrisompo/shared v0.0.0` + `replace github.com/agrisompo/shared => ../shared`
- This is a one-line addition; no other source changes needed in customer-service beyond the import

---

## OBJECTIVE F — FRONTEND AND PROXY CONTRACT CHECK

### Frontend API client token behavior

| CLIENT | FILE | BASE_URL | SENDS BEARER | 401 HANDLER | REGRESSION RISK |
|---|---|---|---|---|---|
| `apiClient` | `frontend/src/services/apiClient.ts` | `/api/auth` | YES | YES — auto-refresh via `/refresh` | LOW — already sends tokens, auth service already protected |
| `customerApi` | `frontend/src/services/customerApi.ts:4` | `/api/customer` | YES | NO | LOW — sends token; customer routes becoming protected will work |
| `gisClient` | `frontend/src/services/gisService.ts:5` | `/api/gis` | YES | NO | LOW — sends token; GIS routes becoming protected will work |
| `underwriterApi` | `frontend/src/services/underwriterApi.ts:3` | `http://localhost:8004/api/underwriter` | **NO** | NO | **HIGH** — after P0-001, all underwriter routes will reject requests without Bearer token |
| Direct fetch (Dashboard) | `Dashboard.tsx:78,83` | `http://localhost:8082/api/dashboard`, `http://localhost:8083/api/fields` | **UNKNOWN** | N/A | MEDIUM — hardcoded direct service URLs bypass Nginx proxy |

### Token storage
- Location: `localStorage` keys `agrisompo.access_token`, `agrisompo.refresh_token`
- Access: `getAccessToken()` and `getRefreshToken()` in `tokenManager.ts`

### REGRESSION RISKS

| RISK_ID | COMPONENT | EVIDENCE | FAILURE_MODE | SEVERITY | P0_001_ACTION |
|---|---|---|---|---|---|
| RISK-FRONT-001 | underwriterApi | `baseURL: "http://localhost:8004/api/underwriter"` with NO auth interceptor | All underwriter requests (FC-020 to FC-028) will fail with 401 after P0-001 | HIGH | VALIDATE_ONLY — underwriterApi must be fixed to send Bearer token; DEFERRED to separate task or handled as breaking change communication |
| RISK-FRONT-002 | Direct dashboard calls | `Dashboard.tsx` calling `localhost:8082` and `localhost:8083` directly | These calls bypass Nginx and reach unprotected service ports | MEDIUM | VALIDATE_ONLY — services must reject unauthenticated requests even on direct ports; the 401 response is correct behavior |
| RISK-FRONT-003 | Direct report download | `ReportDownload.tsx` calling `/api/reports/filter` | Works if proxy routes correctly | LOW | VALIDATE_ONLY |
| RISK-FRONT-004 | customerApi no 401 refresh | `customerApi` has no 401 interceptor | After token expiry, customer API calls will fail with 401 without automatic retry | LOW | DEFER — frontend should handle 401 globally, but not blocking P0-001 |

### Nginx analysis

- **proxy_pass** mappings forward ALL standard headers (Host, X-Real-IP, X-Forwarded-For, X-Forwarded-Proto)
- **Authorization header** is NOT explicitly stripped — Nginx forwards it by default
- **Direct service ports** 8001, 8004, 8082, 8083 are exposed in docker-compose
- Nginx does not add authentication; it's purely a routing proxy
- No special auth-related proxy directives (no `proxy_set_header Authorization` manipulation)

---

## OBJECTIVE G — CURRENT TEST INFRASTRUCTURE

### Existing test files

| FILE | PACKAGE | TYPE | WHAT IT TESTS |
|---|---|---|---|
| `backend/shared/database/connection_test.go` | database | Unit/integration | SQLite connection, WAL mode, queries, transactions, pool config |
| `test-proxy.js` | N/A | Manual proxy test | Not a Go test; pre-existing untracked file |
| `test-proxy-manual.js` | N/A | Manual proxy test | Not a Go test; pre-existing untracked file |

### Test infrastructure assessment

| METRIC | ASSESSMENT | EVIDENCE |
|---|---|---|
| EXISTING_GO_TEST_FILES | 1 | `backend/shared/database/connection_test.go` only |
| EXISTING_HTTP_TEST_INFRASTRUCTURE | NONE | No httptest usage found |
| ROUTER_TESTABILITY | PARTIAL | Services construct routers in `main()` — not exported. Would need `gin.New()` in tests |
| MIDDLEWARE_UNIT_TESTABILITY | YES | Middleware is a `gin.HandlerFunc` — testable with `httptest.NewRecorder()` + `gin.CreateTestContext()` |
| DATABASE_REQUIRED_FOR_401_TESTS | NO | JWT validation is stateless (only requires secret) |
| EXTERNAL_SERVICE_REQUIRED_FOR_401_TESTS | NO | All validation is local |
| TEST_ENV_REQUIREMENTS | None | Shared middleware tests need only `go test`; integration tests need test secret |

### Router testability design

Each affected service must expose a callable router-construction function used by both:
- Production `main()` entry point
- Service-local integration tests

**Design rule:** Each `cmd/main.go` must extract a `func SetupRouter(cfg <ConfigType>) *gin.Engine` that registers all routes and returns the Gin engine. The `main()` function calls `SetupRouter(cfg)` and starts the server. Tests call `SetupRouter(testCfg)` and exercise the actual production route topology.

This ensures integration tests validate the exact same route registrations that run in production.

### Minimal test architecture for P0-001

1. **Middleware unit tests** (`backend/shared/middleware/jwt_middleware_test.go`):
   - All BYPASS failure mode tests
   - Semantic parity tests (valid token, missing claims, empty claims, expired, invalid signature, malformed)
   - Uses `httptest.NewRecorder()` + `gin.CreateTestContext()`
   - No service dependency required

2. **Per-service production-router integration tests** (one `*_test.go` per service `cmd/` package):
   - Import the service's `main` package (or a test-support package that exposes `SetupRouter`)
   - Call `SetupRouter(testCfg)` to build the actual production router
   - For each of the service's protected target routes:
     - Request with no `Authorization` header → assert 401 before handler
     - Request with `Authorization: Bearer <invalid-jwt>` → assert 401 before handler
   - Where a route requires path parameters, use syntactically valid placeholder IDs (e.g., `:id` → `"999"`)
   - Where a route is POST/PUT and middleware rejects before handler execution, a minimal or empty request body may be used
   - Tests must NOT require a real database: setup middleware at the router-level aborts before handlers execute
   - Tests must NOT recreate representative routes that could diverge from production registration

3. **Protected route coverage per service:**

   | SERVICE | PROTECTED_TARGET_ROUTES | TEST_FILE | TEST_LOCATION |
   |---|---|---|---|
   | analytics-service | 5 | `cmd/main_test.go` | `backend/analytics-service/cmd/` |
   | auth-service | 1 | `cmd/main_test.go` | `backend/auth-service/cmd/` |
   | customer-service | 27 | `cmd/main_test.go` | `backend/customer-service/cmd/` |
   | gis-report-service | 7 | `cmd/main_test.go` | `backend/gis-report-service/cmd/` |
   | **Total** | **40** | **4 test files** | |

---

## OBJECTIVE H — FAILURE-MODE AND BYPASS MODEL

| BYPASS_CASE_ID | INPUT_OR_REQUEST | EXPECTED_RESULT | WHY | TEST_LEVEL |
|---|---|---|---|---|
| BYPASS-001 | No Authorization header | 401 "missing authorization header" | Middleware rejects absent header | ROUTE_GROUP_INTEGRATION |
| BYPASS-002 | `Authorization: ` (empty) | 401 or 400 | Header present but empty; depends on header parsing | UNIT |
| BYPASS-003 | `Authorization: Bearer` (no token) | 401 "invalid authorization header format" | Split produces ["Bearer"] → len!=2 | UNIT |
| BYPASS-004 | `Authorization: Basic dXNlcjpwYXNz` | 401 "invalid authorization header format" | Scheme is "Basic", not "Bearer" | UNIT |
| BYPASS-005 | `Authorization: Token eyJ...` | 401 "invalid authorization header format" | Scheme is "Token", not "Bearer" | UNIT |
| BYPASS-006 | `Authorization: Bearer invalid-jwt` | 401 "invalid or expired token" | Malformed JWT fails parse | ROUTE_GROUP_INTEGRATION |
| BYPASS-007 | JWT signed with different secret | 401 "invalid or expired token" | Signature validation fails | ROUTE_GROUP_INTEGRATION |
| BYPASS-008 | Expired JWT (past exp) | 401 "invalid or expired token" | jwt library validates exp automatically | ROUTE_GROUP_INTEGRATION |
| BYPASS-009 | Valid JWT (correctly signed, not expired) | 200 | Happy path | ROUTE_GROUP_INTEGRATION |
| BYPASS-010 | Direct service port access (no proxy) | 401 | Middleware applies regardless of Nginx | MANUAL_OR_STRUCTURAL_VALIDATION |
| BYPASS-011 | OPTIONS preflight request | 204 (CORS should allow) | CORS middleware handles OPTIONS before JWTMiddleware | ROUTE_GROUP_INTEGRATION |
| BYPASS-012 | Trailing slash variation | 404 or 301 (Gin default behavior) | Gin does not normalize trailing slashes by default | MANUAL_OR_STRUCTURAL_VALIDATION |
| BYPASS-013 | JWT with algorithm "none" | 401 (rejected) | jwt library rejects unsigned tokens when key function returns key | UNIT |

### Deferred security concerns (not P0-001 acceptance criteria)

- Algorithm confusion beyond "none" → P1-002
- Required claim validation (sub, iss, aud) → P1-002
- Token type checking in header → P1-002
- Refresh token rotation → P1-001

---

## OBJECTIVE I — FILE-LEVEL CHANGE PLAN

### APPLICATION SOURCE OPERATIONS

| FILE | OPERATION | PURPOSE | EXACT_SYMBOLS_OR_SECTIONS | WHY_REQUIRED | ACCEPTANCE_CRITERION |
|---|---|---|---|---|---|
| `backend/shared/middleware/jwt_middleware.go` | CREATE | Shared JWT middleware in shared/ module | Package `middleware`, func `JWTMiddleware(jwtSecret string) gin.HandlerFunc` | Criterion 2 — middleware in shared/ | CRITERION_2 |
| `backend/shared/go.mod` | MODIFY | Add JWT library dependency | Add `require github.com/golang-jwt/jwt/v5 v5.3.1` | Shared middleware needs JWT parsing | CRITERION_2 |
| `backend/auth-service/cmd/main.go` | MODIFY | Extract SetupRouter, adopt shared middleware | Add `func SetupRouter(cfg *config.Config) *gin.Engine`; main() calls SetupRouter then starts server; replace `middleware.JWTMiddleware(authService)` with `middleware.JWTMiddleware(cfg.JWTSecret)`; remove internal middleware package import | Shared middleware reuse; router testability for integration tests | CRITERION_1, CRITERION_2 |
| `backend/analytics-service/cmd/main.go` | MODIFY | Extract SetupRouter, restructure routes, add JWT auth | Add `func SetupRouter(jwtSecret string) *gin.Engine`; main() calls SetupRouter; create `/api` route group with JWTMiddleware; move 5 API routes under group; keep /health at root; add JWT_SECRET env config | Route group auth; router testability | CRITERION_1, CRITERION_2 |
| `backend/customer-service/cmd/main.go` | MODIFY | Extract SetupRouter, attach JWTMiddleware to groups | Add `func SetupRouter(jwtSecret string) *gin.Engine`; main() calls SetupRouter; add `customer.Use(middleware.JWTMiddleware(jwtSecret))` and `underwriter.Use(...)`; add JWT_SECRET env config | Protect all customer/underwriter routes; router testability | CRITERION_1, CRITERION_2 |
| `backend/customer-service/go.mod` | MODIFY | Add shared module dependency | Add `require github.com/agrisompo/shared v0.0.0` + `replace github.com/agrisompo/shared => ../shared` | customer-service must import shared middleware | CRITERION_2 |
| `backend/gis-report-service/cmd/main.go` | MODIFY | Extract SetupRouter, restructure routes, add JWT auth | Add `func SetupRouter(jwtSecret string) *gin.Engine`; main() calls SetupRouter; create `/api` route group with JWTMiddleware; move 7 API routes under group; keep /health at root; add JWT_SECRET env config | Route group auth; router testability | CRITERION_1, CRITERION_2 |

### TEST OPERATIONS

| FILE | OPERATION | PURPOSE | EXACT_SYMBOLS_OR_SECTIONS | ACCEPTANCE_CRITERION |
|---|---|---|---|---|
| `backend/shared/middleware/jwt_middleware_test.go` | CREATE | Unit tests for middleware | Test functions covering BYPASS failure modes and semantic parity (valid token, missing claims, empty claims, expired, invalid signature, malformed) | CRITERION_4 |
| `backend/analytics-service/cmd/main_test.go` | CREATE | Production-router integration tests for analytics-service | Call SetupRouter; test all 5 protected routes for missing + invalid token 401 | CRITERION_3 |
| `backend/auth-service/cmd/main_test.go` | CREATE | Production-router integration tests for auth-service | Call SetupRouter; test logout route for missing + invalid token 401 | CRITERION_3 |
| `backend/customer-service/cmd/main_test.go` | CREATE | Production-router integration tests for customer-service | Call SetupRouter; test all 27 protected routes for missing + invalid token 401 | CRITERION_3 |
| `backend/gis-report-service/cmd/main_test.go` | CREATE | Production-router integration tests for gis-report-service | Call SetupRouter; test all 7 protected routes for missing + invalid token 401 | CRITERION_3 |

### MODERNIZATION DOCUMENTATION OPERATIONS

| FILE | OPERATION | PURPOSE |
|---|---|---|
| `docs/backend-modernization/plans/BACKEND-CODEX-P0-001-plan.md` | MODIFY | This file — record reconnaissance and implementation plan |
| `docs/backend-modernization/tasks/BACKEND-CODEX-P0-001/IMPLEMENTATION_RECORD.md` | MODIFY | Record discoveries and deferred issues |

### Summary counts

| CATEGORY | COUNT |
|---|---|---|
| APPLICATION_SOURCE_FILES_PROPOSED_FOR_MODIFICATION | 6 (`backend/shared/go.mod`, `backend/auth-service/cmd/main.go`, `backend/analytics-service/cmd/main.go`, `backend/customer-service/cmd/main.go`, `backend/customer-service/go.mod`, `backend/gis-report-service/cmd/main.go`) |
| APPLICATION_SOURCE_FILES_PROPOSED_FOR_CREATION | 1 (`backend/shared/middleware/jwt_middleware.go`) |
| APPLICATION_SOURCE_FILES_PROPOSED_FOR_DELETION | 0 |
| TEST_FILES_PROPOSED_FOR_CREATION | 5 (`backend/shared/middleware/jwt_middleware_test.go`, `backend/analytics-service/cmd/main_test.go`, `backend/auth-service/cmd/main_test.go`, `backend/customer-service/cmd/main_test.go`, `backend/gis-report-service/cmd/main_test.go`) |
| MODERNIZATION_DOCUMENTATION_FILES_PROPOSED_FOR_MODIFICATION | 2 (`plans/BACKEND-CODEX-P0-001-plan.md`, `tasks/BACKEND-CODEX-P0-001/IMPLEMENTATION_RECORD.md`) |
| FILES_READ_DURING_RECONNAISSANCE | 37+ (see below) |

### Files read during reconnaissance

```
docs/backend-modernization/MODERNIZATION_PROCESS_PLAYBOOK.md
docs/backend-modernization/IMPLEMENTATION_RULES.md
docs/backend-modernization/IMPLEMENTATION_STATE.md
docs/backend-modernization/IMPLEMENTATION_ROADMAP.md
docs/backend-modernization/tasks/BACKEND-CODEX-P0-001/TASK.md
docs/backend-modernization/tasks/BACKEND-CODEX-P0-001/IMPLEMENTATION_RECORD.md
docs/backend-modernization/plans/BACKEND-CODEX-P0-001-plan.md
docs/backend-modernization/validation/BACKEND-CODEX-P0-001-validation.md
docs/backend-audit-codex/evidence/01-repository-inventory.md
docs/backend-audit-codex/evidence/02-service-architecture.md
docs/backend-audit-codex/evidence/03-route-security-matrix.md
docs/backend-audit-codex/evidence/04-input-validation-matrix.md
docs/backend-audit-codex/analysis/04-authentication-analysis.md
docs/backend-audit-codex/analysis/06-authorization-analysis.md
docs/backend-audit-codex/analysis/07-security-threat-analysis.md
docs/backend-audit-codex/analysis/09-api-contract-integration-analysis.md
backend/shared/go.mod
backend/shared/config/env.go
backend/shared/database/connection.go
backend/shared/database/connection_test.go
backend/auth-service/go.mod
backend/auth-service/cmd/main.go
backend/auth-service/internal/config/config.go
backend/auth-service/internal/middleware/jwt_middleware.go
backend/auth-service/internal/handlers/auth_handler.go
backend/auth-service/internal/services/auth_service.go
backend/auth-service/internal/models/token.go
backend/auth-service/internal/models/user.go
backend/analytics-service/go.mod
backend/analytics-service/cmd/main.go
backend/customer-service/go.mod
backend/customer-service/cmd/main.go
backend/gis-report-service/go.mod
backend/gis-report-service/cmd/main.go
backend/gis-report-service/internal/handlers/report_handler.go
frontend/src/services/apiClient.ts
frontend/src/services/customerApi.ts
frontend/src/services/underwriterApi.ts
frontend/src/services/gisService.ts
frontend/src/utils/tokenManager.ts
nginx/conf.d/agrisompo.conf
docker-compose.yml
```

---

## OBJECTIVE J — ACCEPTANCE CRITERIA MAPPING

### CRITERION_1: All 40 routes return 401 without valid token

| ASPECT | DETAIL |
|---|---|
| CURRENT_SOURCE_RECONCILIATION | 49 total routes: 9 public (3 health + 4 public auth + 2 static report) + 40 protected target routes. Within the 40 protected target routes: 1 (POST /api/auth/logout) is currently JWT-protected; 39 lack JWT enforcement. |
| PLANNED_IMPLEMENTATION | Attach shared JWTMiddleware via production router to: analytics-service `/api` group (5 routes), auth-service protected `/api/auth` group (1 route — switch to shared), customer-service `/api/customer` group (18 routes) and `/api/underwriter` group (9 routes), gis-report-service `/api` group (7 routes). Total protected: 5+1+18+9+7 = 40. Public routes remain: 3 health + 4 auth public + 2 static = 9. |
| PLANNED_TEST_EVIDENCE | Per-service production-router integration tests: for each of the 40 protected target routes, confirm 401 on missing Authorization header and 401 on invalid JWT. |
| PLANNED_STRUCTURAL_EVIDENCE | Source inspection of all 4 cmd/main.go files showing middleware attached to all protected route groups. Each service exposes `SetupRouter` used by both `main()` and tests. |
| OPEN_QUESTION | The `/api/auth/validate` route is public (validates tokens for client-side use). It remains public — no middleware attached. |

### CRITERION_2: Middleware code lives in shared/ module

| ASPECT | DETAIL |
|---|---|
| CURRENT_SOURCE_RECONCILIATION | Current middleware is in `backend/auth-service/internal/middleware/` — blocked by Go internal rule from cross-module import. No shared middleware exists. |
| PLANNED_IMPLEMENTATION | Create `backend/shared/middleware/jwt_middleware.go` with `JWTMiddleware(jwtSecret string) gin.HandlerFunc`. Package `github.com/agrisompo/shared/middleware`. Add golang-jwt dependency to shared go.mod. |
| PLANNED_TEST_EVIDENCE | Unit tests for shared middleware. |
| PLANNED_STRUCTURAL_EVIDENCE | File exists at `backend/shared/middleware/jwt_middleware.go`. All 4 services import from `github.com/agrisompo/shared/middleware`. |
| OPEN_QUESTION | Customer-service must add shared dependency. Need `go mod tidy` after changes. |

### CRITERION_3: Integration tests for each route group confirming 401 on missing/invalid token

| ASPECT | DETAIL |
|---|---|
| CURRENT_SOURCE_RECONCILIATION | Zero integration tests exist. No httptest infrastructure. |
| PLANNED_IMPLEMENTATION | Per-service `cmd/main_test.go` files that call each service's exported `SetupRouter` (extracted from `main()`) with test config. For each of the service's protected target routes, assert 401 on missing Authorization header and 401 on invalid JWT. Tests exercise the actual production router topology, not representative routes. Path parameters use placeholder IDs; POST/PUT routes use minimal body. No real database required. |
| PLANNED_TEST_EVIDENCE | Test output showing 401 responses from each of the 40 protected target routes under both missing-token and invalid-token conditions. |
| PLANNED_STRUCTURAL_EVIDENCE | 4 per-service test files exist and pass. Each service `cmd/main.go` exposes `SetupRouter` used by both `main()` and tests. |
| OPEN_QUESTION | NONE — per-service production-router tests are the minimum viable design for P0-001. |

### CRITERION_4: Unit tests for middleware

| ASPECT | DETAIL |
|---|---|
| CURRENT_SOURCE_RECONCILIATION | Zero middleware unit tests exist. |
| PLANNED_IMPLEMENTATION | Create `backend/shared/middleware/jwt_middleware_test.go` covering all BYPASS failure modes and semantic parity tests. Use `httptest.NewRecorder()` and `gin.CreateTestContext()`. Semantic parity tests: valid token with all claims; token missing user_id; token missing email; token missing role; empty user_id; empty email; empty role; expired token; invalid signature; malformed token. |
| PLANNED_TEST_EVIDENCE | Test output showing all failure modes and semantic parity conditions pass. |
| PLANNED_STRUCTURAL_EVIDENCE | Test file exists and passes. |
| OPEN_QUESTION | NONE |

---

## OBJECTIVE K — DIVERGENCE CHECK

| CHECK | EXPECTED | ACTUAL | RESULT |
|---|---|---|---|
| FROZEN_AUDIT_UNMODIFIED | YES | YES — no audit files modified during reconnaissance | PASS |
| ONE_ACTIVE_TASK_ONLY | YES | YES — only P0-001 is IN_PROGRESS | PASS |
| ACTIVE_TASK_IS_P0_001 | YES | YES | PASS |
| HARD_PREREQUISITES_SATISFIED | YES | YES — P0-001 has NONE HARD prerequisites | PASS |
| RECONNAISSANCE_COMPLETED_BEFORE_SOURCE_EDITS | YES | YES — all evidence collected, no source edits made | PASS |
| APPLICATION_SOURCE_MODIFIED | NO | NO | PASS |
| APPLICATION_CONFIG_MODIFIED | NO | NO | PASS |
| JWT_BEHAVIOR_CHANGED | NO | NO | PASS |
| ROUTE_BEHAVIOR_CHANGED | NO | NO | PASS |
| TESTS_ADDED | NO | NO | PASS |
| ADJACENT_TASK_IMPLEMENTED | NO | NO | PASS |
| IMPLEMENTATION_AUTHORIZATION_GRANTED | NO | NO | PASS |

All divergence checks match expected safe reconnaissance state.

---

## OBJECTIVE L — POST-IMPLEMENTATION PLAN RECONCILIATION

This section records divergence between the approved pre-implementation plan and actual source changes discovered during BUILD_STATIC_VALIDATION.

### L.1 Unplanned go.mod modifications

The approved plan (OBJECTIVE I) proposed 6 application source files for modification:

| # | FILE | APPROVED | STATUS |
|---|---|---|---|
| 1 | `backend/shared/go.mod` | MODIFY | MODIFIED |
| 2 | `backend/auth-service/cmd/main.go` | MODIFY | MODIFIED |
| 3 | `backend/analytics-service/cmd/main.go` | MODIFY | MODIFIED |
| 4 | `backend/customer-service/cmd/main.go` | MODIFY | MODIFIED |
| 5 | `backend/customer-service/go.mod` | MODIFY | MODIFIED |
| 6 | `backend/gis-report-service/cmd/main.go` | MODIFY | MODIFIED |

Two additional module files were modified during implementation:

1. **`backend/analytics-service/go.mod`** — Added `github.com/golang-jwt/jwt/v5 v5.3.1` as a direct dependency.
2. **`backend/gis-report-service/go.mod`** — Added `github.com/golang-jwt/jwt/v5 v5.3.1` as a direct dependency.

### L.2 Root cause analysis

The approved plan (OBJECTIVE G) requires per-service production-router integration tests (`cmd/main_test.go`) that exercise the actual production router topology and confirm 401 responses for missing/invalid tokens (BYPASS-006, BYPASS-007, BYPASS-008, BYPASS-009). To construct valid signed test tokens, these test files import `github.com/golang-jwt/jwt/v5` directly.

**Source evidence:**

| FILE | LINE | IMPORT | USAGE |
|---|---|---|---|
| `backend/analytics-service/cmd/main_test.go` | 9 | `"github.com/golang-jwt/jwt/v5"` | `generateValidToken()` — creates HS256-signed `jwt.MapClaims` for BYPASS-009 happy-path testing |
| `backend/gis-report-service/cmd/main_test.go` | 9 | `"github.com/golang-jwt/jwt/v5"` | `generateValidToken()` — creates HS256-signed `jwt.MapClaims` for BYPASS-009 happy-path testing |

The test files reside in each service's `cmd/` package (package `main`). Each service is a separate Go module. When `go mod tidy` detects a direct import of `github.com/golang-jwt/jwt/v5` in a package belonging to that module, it promotes the dependency from transitive to direct and records it in the module's `go.mod`.

The same pattern applies to `backend/auth-service/cmd/main_test.go` and `backend/customer-service/cmd/main_test.go`, but:
- `backend/auth-service/go.mod` already included `github.com/golang-jwt/jwt/v5` as a direct dependency at HEAD (pre-existing, required by production code).
- `backend/customer-service` test imports JWT through the shared module dependency (no direct JWT entry needed in customer-service/go.mod).

### L.3 Classification

**Both modifications are classified as: REQUIRED_SUB_CHANGE_WITHIN_P0_001**

Justification:
1. The test files that require the JWT dependency are part of the approved plan (OBJECTIVE G, 4 per-service `cmd/main_test.go` files).
2. The dependency addition is an automatic consequence of `go mod tidy` when a package in the module directly imports the library.
3. No unrelated dependency churn is present — only `github.com/golang-jwt/jwt/v5 v5.3.1` (the same version used by production code in auth-service) was added.
4. These modifications do not implement an adjacent canonical task: P0-001 explicitly requires integration tests with valid and invalid tokens; constructing valid JWTs is a test-mechanics necessity, not scope expansion.
5. The corresponding `go.sum` lockfile changes (observed in `backend/analytics-service/go.sum` and `backend/gis-report-service/go.sum`) are automatic dependency-lock consequences of the go.mod addition and `go mod tidy` execution.

### L.4 Updated count reconciliation

| METRIC | PRE-IMPLEMENTATION PLAN | POST-IMPLEMENTATION ACTUAL |
|---|---|---|
| APPROVED_PLAN_COUNT | 6 | 6 |
| ACTUAL_MODIFIED_APPLICATION_OR_MODULE_FILES | 6 | 8 |
| POST_IMPLEMENTATION_REQUIRED_SUB_CHANGES | 0 | 2 |
| PLAN_TO_SOURCE_DIVERGENCES_RECORDED | 0 | 2 |

The approved plan count remains 6 — the two additional go.mod files are classified as post-plan required sub-changes, not plan errors.

### L.5 Adjacent task protection

These modifications do not implement adjacent canonical tasks:
- P1-002 (JWT algorithm restriction) — not implemented; only the same HS256 test-token construction as production code.
- P1-001 (refresh token rotation) — not implemented.
- No P2/P3/P4 scope inadvertently added.

---

## Implementation authorization

**IMPLEMENTATION_AUTHORIZATION:** GRANTED_FOR_P0_001_SURGICAL_IMPLEMENTATION
**NEXT_PHASE:** SURGICAL_IMPLEMENTATION (after authorization)
**PHASE_STATUS:** CHANGE_DESIGN IN PROGRESS
