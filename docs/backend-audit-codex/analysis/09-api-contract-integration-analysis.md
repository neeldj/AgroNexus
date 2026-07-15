# PASS 4 — API Contract, Routing, and Cross-Layer Integration Analysis

**Date:** 2026-07-12
**Method:** Direct repository source code inspection
**Scope:** All backend HTTP routes, frontend API calls, request/response models, TypeScript types, Nginx/Vite proxy routing

---

## 1. PASS 4 SCOPE AND METHODOLOGY

This pass audits the contract consistency across the full HTTP request/response lifecycle:

FRONTEND → HTTP ROUTES / REVERSE PROXY → GIN HANDLERS → REQUEST DTOs / JSON BINDING → SERVICE METHODS → DATABASE MODELS / QUERY RESULTS → RESPONSE DTOs / JSON SERIALIZATION → FRONTEND CONSUMERS

**Methodology:**
- Read all backend `cmd/main.go` files (4 files) for route registration
- Read all backend handler files for request binding and response construction
- Read all backend model/DTO files for JSON tags, binding tags
- Read all frontend API service files and React Query mutation definitions
- Read all frontend TypeScript type/interface files
- Read Vite proxy configuration (`vite.config.ts`)
- Read Nginx configuration (`nginx/conf.d/agrisompo.conf`)
- Cross-verified every frontend API call against backend route registration

---

## 2. PRIOR PASS EXCLUSION MAP

### Pass 2 Canonical Findings (Excluded from Pass 4)

| Finding ID | Title | Exclusion Rationale |
|---|---|---|
| FINDING-SEC-001 | Missing Authentication and Authorization Enables System-Wide BOLA/IDOR | Entirely about missing auth middleware - not a contract mismatch |
| WEAKNESS-SEC-001 | Plaintext OTP Storage | Storage design, not API contract |
| WEAKNESS-SEC-002 | OTP Race Condition | Concurrency, not contract |
| SAFE-SEC-001 | Path Traversal (report files) | Confirmed safe, not a contract issue |
| WEAKNESS-SEC-004 | JWT Weakness (refresh token not rotated) | Token design, not contract |

### Pass 3 Canonical Findings (Excluded from Pass 4)

| Finding ID | Title | Exclusion Rationale |
|---|---|---|
| FINDING-ARCH-001 | Shared SQLite Database Without Writer Isolation | Architecture, not contract |
| FINDING-ARCH-002 | Shared-Path Concurrency Race | Already covers report output path issue |
| FINDING-ARCH-003 | Missing Graceful Shutdown | Operations, not contract |
| FINDING-ARCH-004 | Silent Data Truncation (rows.Err) | Error handling, not contract |
| FINDING-ARCH-005 | Missing Timeout for Node Subprocesses | Process reliability, not contract |
| FINDING-ARCH-006 | Missing HTTP Server Timeouts | Operations, not contract |
| FINDING-ARCH-007 | Missing Health Endpoint on Customer Service | Operations, not contract |
| FINDING-ARCH-008 | Internal Error Exposure in HTTP 500s | Error handling - ERROR EXPOSURE is already canonical |
| FINDING-ARCH-009 | Missing Migration Version Tracking | Operations, not contract |
| FINDING-ARCH-010 | Missing Idempotency Controls | Data integrity, not contract |
| FINDING-ARCH-011 | Unstructured Logging | Observability, not contract |
| FINDING-ARCH-012 | No Request Context Propagation | Resource management, not contract |

### Pass 4 Contract Exclusions (Not Duplicated)

The following authentication/token contract aspects are REFERENCED but not re-enumerated as Pass 4 findings because they are canonically classified as Pass 2 authentication enforcement findings:
- Missing JWT middleware on business APIs (SERVICE-001, SERVICE-003, SERVICE-004)
- Underwriter API not attaching auth token - this is PART of the broader missing auth enforcement finding

---

## 3. BACKEND ROUTE INVENTORY

### 3.1 SERVICE-001: analytics-service (6 routes)

| Route ID | Method | Path | Handler | Handler File | Global Middleware | Auth |
|---|---|---|---|---|---|---|
| R-001 | GET | /health | AnalyticsHandler.Health | `backend/analytics-service/internal/handlers/analytics_handler.go:113` | CORS | NONE |
| R-002 | GET | /api/dashboard | AnalyticsHandler.GetDashboard | `analytics_handler.go:22` | CORS | NONE |
| R-003 | GET | /api/policies | AnalyticsHandler.GetPolicies | `analytics_handler.go:54` | CORS | NONE |
| R-004 | GET | /api/policies/:id | AnalyticsHandler.GetPolicyByID | `analytics_handler.go:74` | CORS | NONE |
| R-005 | GET | /api/overview | AnalyticsHandler.GetOverview | `analytics_handler.go:91` | CORS | NONE |
| R-006 | GET | /api/filter-options | AnalyticsHandler.GetFilterOptions | `analytics_handler.go:102` | CORS | NONE |

### 3.2 SERVICE-002: auth-service (6 routes)

| Route ID | Method | Path | Handler | Handler File | Middleware | Auth |
|---|---|---|---|---|---|---|
| R-007 | POST | /api/auth/login | AuthHandler.Login | `auth_handler.go:28` | CORS + Logger + Recovery | NONE |
| R-008 | POST | /api/auth/verify-otp | AuthHandler.VerifyOTP | `auth_handler.go:72` | CORS + Logger + Recovery | NONE |
| R-009 | POST | /api/auth/refresh | AuthHandler.RefreshToken | `auth_handler.go:115` | CORS + Logger + Recovery | NONE |
| R-010 | GET | /api/auth/validate | AuthHandler.ValidateToken | `auth_handler.go:141` | CORS + Logger + Recovery | NONE |
| R-011 | POST | /api/auth/logout | AuthHandler.Logout | `auth_handler.go:178` | CORS + Logger + Recovery + JWTMiddleware | YES |
| R-012 | GET | /health | AuthHandler.Health | `auth_handler.go:196` | CORS + Logger + Recovery | NONE |

### 3.3 SERVICE-003: customer-service (27 routes)

**Customer group** (`/api/customer`, 18 routes)

| Route ID | Method | Path | Handler | Handler File | Auth |
|---|---|---|---|---|---|
| R-013 | GET | /api/customer/farmers/:id | FarmerHandler.GetProfile | `farmer_handler.go:36` | NONE |
| R-014 | GET | /api/customer/reports | ReportHandler.GetReports | `report_handler.go` (customer-service) | NONE |
| R-015 | POST | /api/customer/claims/:id/documents | ClaimDocumentHandler.UploadDocument | `claim_document_handler.go` | NONE |
| R-016 | GET | /api/customer/notifications/unread-count | NotificationHandler.GetUnreadCount | `notification_handler.go` | NONE |
| R-017 | GET | /api/customer/claims/:id/documents | ClaimDocumentHandler.GetDocuments | `claim_document_handler.go` | NONE |
| R-018 | GET | /api/customer/dashboard | DashboardHandler.GetDashboard | `dashboard_handler.go` | NONE |
| R-019 | GET | /api/customer/notifications | NotificationHandler.GetNotifications | `notification_handler.go` | NONE |
| R-020 | GET | /api/customer/claims | ClaimHandler.GetClaims | `claim_handler.go:48` | NONE |
| R-021 | GET | /api/customer/claims/:id | ClaimHandler.GetClaim | `claim_handler.go:73` | NONE |
| R-022 | POST | /api/customer/claims | ClaimHandler.CreateClaim | `claim_handler.go:94` | NONE |
| R-023 | GET | /api/customer/farmers/:id/plots | FarmerHandler.GetLandPlots | `farmer_handler.go:57` | NONE |
| R-024 | POST | /api/customer/farmers/profile-update | FarmerHandler.UpdateProfileRequest | `farmer_handler.go:82` | NONE |
| R-025 | GET | /api/customer/policies | PolicyHandler.GetPolicies | `policy_handler.go:47` | NONE |
| R-026 | GET | /api/customer/policies/:id | PolicyHandler.GetPolicy | `policy_handler.go:71` | NONE |
| R-027 | POST | /api/customer/policies/:id/change-request | PolicyHandler.CreateChangeRequest | `policy_handler.go:89` | NONE |
| R-028 | POST | /api/customer/policies/:id/cancel-request | PolicyHandler.CreateCancellationRequest | `policy_handler.go:123` | NONE |
| R-029 | PUT | /api/customer/claims/:id/withdraw | ClaimHandler.WithdrawClaim | `claim_handler.go:150` | NONE |
| R-030 | PUT | /api/customer/notifications/:id/read | NotificationHandler.MarkAsRead | `notification_handler.go` | NONE |

**Underwriter group** (`/api/underwriter`, 9 routes)

| Route ID | Method | Path | Handler | Handler File | Auth |
|---|---|---|---|---|---|
| R-031 | GET | /api/underwriter/policies | PolicyHandler.GetAllPolicies | `policy_handler.go:160` | NONE |
| R-032 | POST | /api/underwriter/policies | PolicyHandler.CreatePolicy | `policy_handler.go:172` | NONE |
| R-033 | PUT | /api/underwriter/policies/:id | PolicyHandler.UpdatePolicy | `policy_handler.go:197` | NONE |
| R-034 | GET | /api/underwriter/policies/:id | PolicyHandler.GetPolicy | `policy_handler.go:71` | NONE |
| R-035 | GET | /api/underwriter/claims | ClaimHandler.GetAllClaims | `claim_handler.go:213` | NONE |
| R-036 | PUT | /api/underwriter/claims/:id/status | ClaimHandler.UpdateClaimStatus | `claim_handler.go:228` | NONE |
| R-037 | GET | /api/underwriter/farmers | PolicyHandler.GetAllFarmers | `policy_handler.go:223` | NONE |
| R-038 | GET | /api/underwriter/farmers/:id/plots | PolicyHandler.GetPlotsByFarmer | `policy_handler.go:235` | NONE |
| R-039 | GET | /api/underwriter/dashboard | DashboardHandler.GetDashboard | `dashboard_handler.go` | NONE |

**Static routes** (2 routes)

| Route ID | Method | Path | Handler | Auth |
|---|---|---|---|---|
| R-040 | GET | /reports/*filepath | Gin `router.Static` | NONE |
| R-041 | HEAD | /reports/*filepath | Gin `router.Static` | NONE |

### 3.4 SERVICE-004: gis-report-service (8 routes)

| Route ID | Method | Path | Handler | Handler File | Auth |
|---|---|---|---|---|---|
| R-042 | GET | /health | GISHandler.Health | `gis_handler.go:115` | NONE |
| R-043 | GET | /api/fields | GISHandler.GetAllFields | `gis_handler.go:23` | NONE |
| R-044 | GET | /api/fields/farmer/:farmerID | GISHandler.GetFieldsByFarmer | `gis_handler.go:40` | NONE |
| R-045 | GET | /api/fields/district/:district | GISHandler.GetFieldsByDistrict | `gis_handler.go:59` | NONE |
| R-046 | GET | /api/fields/geojson | GISHandler.GetFieldsAsGeoJSON | `gis_handler.go:78` | NONE |
| R-047 | POST | /api/fields/:id/coordinates | GISHandler.UpdateFieldCoordinates | `gis_handler.go:90` | NONE |
| R-048 | POST | /api/reports/dashboard | ReportHandler.GenerateDashboardReport | `report_handler.go:77` (gis-report-service) | NONE |
| R-049 | POST | /api/reports/filter | ReportHandler.GenerateFilteredReport | `report_handler.go:21` (gis-report-service) | NONE |

**Total backend routes: 49** (47 explicit + 2 from Gin static handler)

---

## 4. FRONTEND API CALL INVENTORY

### 4.1 API Client Instances

| Client | File | baseURL | Auth Interceptor | Token Refresh |
|---|---|---|---|---|
| `apiClient` | `frontend/src/services/apiClient.ts:4` | `/api/auth` | YES - Bearer token from localStorage | YES - 401 interceptor calls `/refresh` |
| `customerApi` | `frontend/src/services/customerApi.ts:4` | `/api/customer` | YES - Bearer token from localStorage | NO |
| `gisClient` | `frontend/src/services/gisService.ts:5` | `/api/gis` | YES - Bearer token from localStorage | NO |
| `underwriterApi` | `frontend/src/services/underwriterApi.ts:3` | `http://localhost:8004/api/underwriter` | **NO** - no auth header | NO |

### 4.2 Auth Service Calls (`frontend/src/services/authService.ts`)

| FCall ID | Function | Method | Path | Body | Response | Backend Route |
|---|---|---|---|---|---|---|
| FC-001 | `login()` | POST | `/login` | `{ email, password }` | `LoginResponse` (message, otp_sent) | R-007 (EXACT MATCH) |
| FC-002 | `verifyOTP()` | POST | `/verify-otp` | `{ email, otp }` | `TokenPair` | R-008 (EXACT MATCH) |
| FC-003 | `logout()` | POST | `/logout` | none | void | R-011 (EXACT MATCH) |

### 4.3 Customer API Calls (`frontend/src/services/ClaimApi.ts`, `policyApi.ts`, etc.)

| FCall ID | Function | Method | Path | Query/Params | Backend Route |
|---|---|---|---|---|---|
| FC-004 | `getClaims()` | GET | `/claims` | `farmerId={user.id}` | R-020 (EXACT MATCH) |
| FC-005 | `withdrawClaim(id)` | PUT | `/claims/{id}/withdraw` | - | R-029 (EXACT MATCH) |
| FC-006 | `getClaim(id)` | GET | `/claims/{id}` | - | R-021 (EXACT MATCH) |
| FC-007 | `createClaim(claim)` | POST | `/claims` | body | R-022 (EXACT MATCH) |
| FC-008 | `getClaimDocuments(id)` | GET | `/claims/{id}/documents` | - | R-017 (EXACT MATCH) |
| FC-009 | `uploadClaimDocument(id, file)` | POST | `/claims/{id}/documents` | FormData `file` | R-015 (EXACT MATCH) |
| FC-010 | `getFarmer()` | GET | `/farmers/{user.id}` | - | R-013 (EXACT MATCH) |
| FC-011 | `requestProfileUpdate(farmer)` | POST | `/farmers/profile-update` | body | R-024 (EXACT MATCH) |
| FC-012 | `getPolicies()` | GET | `/policies` | `farmerId={user.id}` | R-025 (EXACT MATCH) |
| FC-013 | `getPolicy(policyId)` | GET | `/policies/{policyId}` | - | R-026 (EXACT MATCH) |
| FC-014 | `createPolicyChangeRequest(id, data)` | POST | `/policies/{id}/change-request` | body | R-027 (EXACT MATCH) |
| FC-015 | `createPolicyCancellationRequest(id, data)` | POST | `/policies/{id}/cancel-request` | body | R-028 (EXACT MATCH) |
| FC-016 | `getReports()` | GET | `/reports` | `farmerId={user.id}` | R-014 (EXACT MATCH) |
| FC-017 | `getNotifications()` | GET | `/notifications` | `farmerId={user?.id}` | R-019 (EXACT MATCH) |
| FC-018 | `markNotificationRead(id)` | PUT | `/notifications/{id}/read` | - | R-030 (EXACT MATCH) |
| FC-019 | `getUnreadCount()` | GET | `/notifications/unread-count` | `farmerId={user?.id}` | R-016 (EXACT MATCH) |

### 4.4 Underwriter API Calls (`frontend/src/services/underwriterApi.ts`)

| FCall ID | Function | Method | Path | Backend Route |
|---|---|---|---|---|
| FC-020 | `getAllPolicies()` | GET | `/policies` | R-031 (EXACT MATCH via proxy) |
| FC-021 | `getPolicy(id)` | GET | `/policies/{id}` | R-034 (EXACT MATCH via proxy) |
| FC-022 | `createPolicy(data)` | POST | `/policies` | R-032 (EXACT MATCH via proxy) |
| FC-023 | `updatePolicy(id, data)` | PUT | `/policies/{id}` | R-033 (EXACT MATCH via proxy) |
| FC-024 | `getAllClaims()` | GET | `/claims` | R-035 (EXACT MATCH via proxy) |
| FC-025 | `updateClaimStatus(id, status, comments)` | PUT | `/claims/{id}/status` | R-036 (EXACT MATCH via proxy) |
| FC-026 | `getAllFarmers()` | GET | `/farmers` | R-037 (EXACT MATCH via proxy) |
| FC-027 | `getFarmerPlots(farmerId)` | GET | `/farmers/{farmerId}/plots` | R-038 (EXACT MATCH via proxy) |
| FC-028 | `getDashboard()` | GET | `/dashboard?farmerId=all` | R-039 (EXACT MATCH via proxy) |

### 4.5 GIS Service Calls (`frontend/src/services/gisService.ts`)

| FCall ID | Function | Method | Path | Backend Route |
|---|---|---|---|---|
| FC-029 | `getFields()` | GET | `/fields` | R-043 (EXACT MATCH via proxy rewrite) |
| FC-030 | `getFieldsGeoJSON()` | GET | `/fields/geojson` | R-046 (EXACT MATCH via proxy rewrite) |
| FC-031 | `generateReport(plotId)` | POST | `/reports/generate` | **NO BACKEND ROUTE FOUND** |

### 4.6 Direct HTTP Calls (No Service Wrapper)

| FCall ID | Source | Method | URL | Backend Route |
|---|---|---|---|---|
| FC-032 | `Dashboard.tsx:78` | GET | `http://localhost:8082/api/dashboard` | R-002 (EXACT MATCH - direct) |
| FC-033 | `Dashboard.tsx:83` | GET | `http://localhost:8083/api/fields` | R-043 (EXACT MATCH - direct) |
| FC-034 | `ReportDownload.tsx:102` | POST | `/api/reports/filter` | R-049 (EXACT MATCH via proxy) |

---

## 5. FRONTEND-TO-BACKEND ROUTE MATCH MATRIX

| FCall ID | Frontend Path | Backend Route | Method Match | Path Match | Match Type |
|---|---|---|---|---|---|
| FC-001 | `/login` (via `/api/auth` baseURL) | POST `/api/auth/login` | YES | YES | EXACT MATCH |
| FC-002 | `/verify-otp` (via `/api/auth` baseURL) | POST `/api/auth/verify-otp` | YES | YES | EXACT MATCH |
| FC-003 | `/logout` (via `/api/auth` baseURL) | POST `/api/auth/logout` | YES | YES | EXACT MATCH |
| FC-004 | `/claims?farmerId={id}` (via `/api/customer`) | GET `/api/customer/claims` | YES | YES | EXACT MATCH |
| FC-005 | `/claims/{id}/withdraw` | PUT `/api/customer/claims/:id/withdraw` | YES | YES | EXACT MATCH |
| FC-006 | `/claims/{id}` | GET `/api/customer/claims/:id` | YES | YES | EXACT MATCH |
| FC-007 | `/claims` (POST) | POST `/api/customer/claims` | YES | YES | EXACT MATCH |
| FC-008 | `/claims/{id}/documents` | GET `/api/customer/claims/:id/documents` | YES | YES | EXACT MATCH |
| FC-009 | `/claims/{id}/documents` (POST) | POST `/api/customer/claims/:id/documents` | YES | YES | EXACT MATCH |
| FC-010 | `/farmers/{id}` | GET `/api/customer/farmers/:id` | YES | YES | EXACT MATCH |
| FC-011 | `/farmers/profile-update` | POST `/api/customer/farmers/profile-update` | YES | YES | EXACT MATCH |
| FC-012 | `/policies?farmerId={id}` | GET `/api/customer/policies` | YES | YES | EXACT MATCH |
| FC-013 | `/policies/{id}` | GET `/api/customer/policies/:id` | YES | YES | EXACT MATCH |
| FC-014 | `/policies/{id}/change-request` | POST `/api/customer/policies/:id/change-request` | YES | YES | EXACT MATCH |
| FC-015 | `/policies/{id}/cancel-request` | POST `/api/customer/policies/:id/cancel-request` | YES | YES | EXACT MATCH |
| FC-016 | `/reports?farmerId={id}` | GET `/api/customer/reports` | YES | YES | EXACT MATCH |
| FC-017 | `/notifications?farmerId={id}` | GET `/api/customer/notifications` | YES | YES | EXACT MATCH |
| FC-018 | `/notifications/{id}/read` | PUT `/api/customer/notifications/:id/read` | YES | YES | EXACT MATCH |
| FC-019 | `/notifications/unread-count?farmerId={id}` | GET `/api/customer/notifications/unread-count` | YES | YES | EXACT MATCH |
| FC-020 | `/policies` (GET) via `localhost:8004` | GET `/api/underwriter/policies` | YES | YES | EXACT MATCH |
| FC-021 | `/policies/{id}` via `localhost:8004` | GET `/api/underwriter/policies/:id` | YES | YES | EXACT MATCH |
| FC-022 | `/policies` (POST) via `localhost:8004` | POST `/api/underwriter/policies` | YES | YES | EXACT MATCH |
| FC-023 | `/policies/{id}` (PUT) via `localhost:8004` | PUT `/api/underwriter/policies/:id` | YES | YES | EXACT MATCH |
| FC-024 | `/claims` via `localhost:8004` | GET `/api/underwriter/claims` | YES | YES | EXACT MATCH |
| FC-025 | `/claims/{id}/status` via `localhost:8004` | PUT `/api/underwriter/claims/:id/status` | YES | YES | EXACT MATCH |
| FC-026 | `/farmers` via `localhost:8004` | GET `/api/underwriter/farmers` | YES | YES | EXACT MATCH |
| FC-027 | `/farmers/{id}/plots` via `localhost:8004` | GET `/api/underwriter/farmers/:id/plots` | YES | YES | EXACT MATCH |
| FC-028 | `/dashboard?farmerId=all` via `localhost:8004` | GET `/api/underwriter/dashboard` | YES | YES | EXACT MATCH |
| FC-029 | `/fields` (via `/api/gis` proxy rewrite) | GET `/api/fields` | YES | YES | EXACT MATCH |
| FC-030 | `/fields/geojson` (via `/api/gis` proxy rewrite) | GET `/api/fields/geojson` | YES | YES | EXACT MATCH |
| FC-031 | `/reports/generate` (via `/api/gis` proxy rewrite) | **NO BACKEND ROUTE** | N/A | N/A | NO BACKEND ROUTE FOUND |
| FC-032 | `http://localhost:8082/api/dashboard` | GET `/api/dashboard` | YES | YES | EXACT MATCH (direct) |
| FC-033 | `http://localhost:8083/api/fields` | GET `/api/fields` | YES | YES | EXACT MATCH (direct) |
| FC-034 | `/api/reports/filter` (POST) | POST `/api/reports/filter` | YES | YES | EXACT MATCH |

### Match Summary

| Category | Count |
|---|:---:|
| EXACT MATCH | 33 |
| NO BACKEND ROUTE FOUND | 1 (FC-031: generateReport) |
| MATCH WITH CONTRACT DIFFERENCE | 0 |
| **Total** | **34** |

---

## 6. REQUEST BODY CONTRACT ANALYSIS

### 6.1 Auth Requests

| Route | Backend Struct | JSON Tags | Binding Tags | Frontend Body | Match |
|---|---|---|---|---|---|
| POST /api/auth/login | `LoginRequest` | `email`, `password` | `required,email` / `required` | `{ email, password }` | CONSISTENT |
| POST /api/auth/verify-otp | `OTPVerifyRequest` | `email`, `otp` | `required,email` / `required,len=6` | `{ email, otp }` | CONSISTENT |
| POST /api/auth/refresh | `RefreshTokenRequest` | `refresh_token` | `required` | `{ refresh_token: refreshToken }` | CONSISTENT |

### 6.2 Customer Requests

| Route | Backend Struct | JSON Tags | Binding Tags | Frontend Body | Match |
|---|---|---|---|---|---|
| POST /api/customer/claims | `CreateClaimRequest` | `policy_id`, `loss_type`, `description`, `estimated_loss` | all `required` | `{ policy_id, loss_type, description, estimated_loss }` | CONSISTENT |
| PUT /api/customer/claims/:id/withdraw | none (no body read) | N/A | N/A | none | CONSISTENT |
| POST /api/customer/claims/:id/documents | FormFile `file` | N/A (multipart) | N/A | FormData `file` | CONSISTENT |
| POST /api/customer/farmers/profile-update | `ProfileUpdateRequest` | `farmer_id`, `field_name`, `current_value`, `requested_value`, `reason` | none | `{ farmer_id, field_name, current_value, requested_value, reason }` | CONSISTENT |

### 6.3 Underwriter Requests

| Route | Backend Struct | JSON Tags | Binding Tags | Frontend Body | Match |
|---|---|---|---|---|---|
| POST /api/underwriter/policies | `CreatePolicyRequest` | 12 fields, all snake_case | 7 `required` | `{ farmer_id, land_plot_id, crop_type, plan_type, coverage_level, ... }` | CONSISTENT |
| PUT /api/underwriter/policies/:id | `UpdatePolicyRequest` | 10 fields, all snake_case | none (all optional) | `{ crop_type, plan_type, coverage_level, ... }` | CONSISTENT |
| PUT /api/underwriter/claims/:id/status | `UpdateClaimStatusRequest` | `status` (required), `review_comments` | `required` / none | `{ status: string, review_comments: string }` | PARTIALLY CONSISTENT — review_comments accepted at HTTP binding but discarded downstream (FINDING-CONTRACT-007) |
| POST /api/customer/policies/:id/change-request | `PolicyChangeRequest` | `policy_id`, `request_type`, `current_value`, `requested_value`, `reason` | none (bind checks only) | `{ field_name, current_value, requested_value, reason }` | **INCONSISTENT** - see below |
| POST /api/customer/policies/:id/cancel-request | `CancellationRequest` | `id`, `policy_id`, `reason` | none (bind checks only) | `{ reason: string }` | CONSISTENT |

**Finding: `review_comments` accepted at HTTP binding but discarded downstream**

`PUT /api/underwriter/claims/:id/status` (R-036) receives `review_comments` from the frontend, binds it into `UpdateClaimStatusRequest.ReviewComments`, but the handler does not propagate it to the service layer and the database schema lacks a `review_comments` column on the `claims` table. Full trace:

| Layer | Source | Detail |
|---|---|---|
| Frontend | `underwriterApi.ts:37-43` | `updateClaimStatus(id, status, reviewComments?)` sends `{ status, review_comments: reviewComments \|\| "" }` |
| DTO binding | `claim.go:32-35` | `UpdateClaimStatusRequest` JSON tags: `status` (required), `review_comments` |
| Handler | `claim_handler.go:233-242` | `c.ShouldBindJSON(&req)` populates both fields; call: `h.service.UpdateClaimStatus(claimID, req.Status)` — only `status` passed |
| Service | `claim_service.go:319-341` | `UpdateClaimStatus(id string, status string)` — no `reviewComments` parameter |
| SQL | `claim_service.go:321-325` | `UPDATE claims SET status = ? WHERE id = ?` — no `review_comments` column referenced |
| Schema | `010_customer_module_schema.sql:1-30` | `claims` table has columns: id, policy_id, loss_type, description, estimated_loss, status, created_at, updated_at — **no `review_comments` column** |

**Consequence:** The `review_comments` value submitted by the frontend is accepted at the HTTP binding boundary but is not propagated to the service/persistence path. The submitted comment is silently discarded from the backend state transition path.

**Finding: PolicyChangeRequest field name mismatch**

Backend `PolicyChangeRequest` struct (`backend/customer-service/internal/models/policy_change_request.go`) has JSON fields:
- `request_type`
- `current_value`
- `requested_value`
- `reason`

Frontend sends: `{ field_name, current_value, requested_value, reason }` (from `policyApi.ts:createPolicyChangeRequest`).

The backend field `request_type` doesn't match frontend `field_name`. However, `CreateChangeRequest` handler (`policy_handler.go:89`) binds JSON into `PolicyChangeRequest` struct. Gin's `ShouldBindJSON` only populates matching JSON tag fields. The frontend's `field_name` value would be silently dropped. Conversely, `request_type` would default to zero value (empty string). This means the `request_type` metadata is lost in the API contract.

### 6.4 GIS/Report Requests

| Route | Backend Struct | JSON Tags | Frontend Body | Match |
|---|---|---|---|---|
| POST /api/fields/:id/coordinates | anonymous struct | `coordinates` (required) | `{ coordinates: [[number, number][]] }` | CONSISTENT |
| POST /api/reports/filter | `FilterReportRequest` | `district`, `crop`, `farmer` | `{ district, crop, farmer }` (ReportDownload.tsx:108-112) | CONSISTENT |
| POST /api/reports/generate | **NO BACKEND ROUTE** | N/A | `{ plot_id: string }` (gisService.ts:25-26) | NO BACKEND ROUTE |

### 6.5 Multipart Form (Document Upload)

| Field | Frontend (`ClaimApi.ts:136`) | Backend (`claim_document_handler.go`) | Match |
|---|---|---|---|
| Form field name | `"file"` | `file` from `c.FormFile("file")` | CONSISTENT |
| Content-Type | `multipart/form-data` | Gin parses multipart form | CONSISTENT |

---

## 7. RESPONSE CONTRACT ANALYSIS

### 7.1 Auth Responses

| Backend Response Type | JSON Fields | Frontend TypeScript Type | Frontend Consumer | Match |
|---|---|---|---|---|
| `LoginResponse` | `message`, `otp_sent` | `LoginResponse` (auth.types.ts: `message: string, otp_sent: boolean`) | LoginPage | CONSISTENT |
| `TokenPair` / `OTPVerifyResponse` | `access_token`, `refresh_token`, `token_type`, `expires_in` | `TokenPair` (auth.types.ts: `access_token, refresh_token, token_type: 'Bearer', expires_in: number`) | LoginPage | CONSISTENT |
| ValidateToken inline | `user_id`, `email`, `role`, `valid` | accessed via `getCurrentUser()` / JWT decode | auth flow | CONSISTENT |

### 7.2 Customer Service Responses

#### Claims

| Handler | Response | Frontend Type | Fields Used | Match |
|---|---|---|---|---|
| GET /claims | `[]models.Claim` | `Claim` (claim.ts) | `id, policy_id, loss_type, description, estimated_loss, status, created_at` | CONSISTENT |
| GET /claims/:id | `*models.Claim` | `Claim` (claim.ts) | `id, policy_id, loss_type, description, estimated_loss, status, created_at` | CONSISTENT |
| POST /claims | `{ message: "claim created successfully" }` | any (message) | message | CONSISTENT |
| PUT /claims/:id/withdraw | `{ message: "claim withdrawn successfully" }` | any (message) | message | CONSISTENT |
| PUT /underwriter/claims/:id/status | `{ message: "claim status updated successfully" }` | any (message) | message | CONSISTENT |
| GET /underwriter/claims | `[]models.FullClaim` | `any` | none typed | CONSISTENT (no type enforcement) |

**Go `Claim` model fields** (`backend/customer-service/internal/models/claim.go:5-14`):
`id`, `policy_id`, `loss_type`, `description`, `estimated_loss`, `status`, `created_at`, `updated_at`

**TypeScript `Claim`** (`frontend/src/types/claim.ts:1-9`):
`id`, `policy_id`, `loss_type`, `description`, `estimated_loss`, `status`, `created_at`

**Difference:** TypeScript `Claim` is missing `updated_at`. The backend `Claim` struct includes `UpdatedAt time.Time` with `json:"updated_at"`. The TypeScript interface does not declare `updated_at`. This is a partial match - the frontend does not consume `updated_at`, but the backend always returns it. This is NOT a contract failure because the frontend simply ignores the extra field. Classified as PARTIALLY CONSISTENT.

#### Policies

| Handler | Response | Frontend Type | Match |
|---|---|---|---|
| GET /customer/policies | `[]models.Policy` | `Policy` (policy.ts) | CONSISTENT |
| GET /customer/policies/:id | `*models.Policy` | `Policy` (policy.ts) | CONSISTENT |
| GET /underwriter/policies | `[]models.FullPolicy` | `any` | CONSISTENT (untyped) |

**Go `Policy` model** fields:
`id`, `policy_number`, `crop_type`, `plan_type`, `coverage_level`, `premium_amount`, `coverage_amount`, `status`, `start_date`, `end_date`, `land_plot_id`

**TypeScript `Policy`** fields:
`id`, `policy_number`, `crop_type`, `plan_type`, `coverage_level`, `premium_amount`, `coverage_amount`, `status`, `start_date`, `end_date`, `land_plot_id`

CONSISTENT.

#### Farmer Profile

**Go `FarmerProfile`** (`backend/customer-service/internal/models/farmer_profile.go`):
`id`, `name`, `email`, `phone`, `address`, `village`, `district`, `state`, `created_at`, `updated_at`

**TypeScript:** No interface defined (`frontend/src/types/farmer.ts` is empty). Consumer (`ProfilePage`) accesses `data` as `any`. NOT VERIFIED - no TS type to compare.

#### Notifications

**Go `Notification`** (`backend/customer-service/internal/models/notification.go`):
`id`, `farmer_id`, `title`, `message`, `is_read`, `created_at`

**TypeScript `Notification`** (`frontend/src/types/notification.ts`):
`id`, `farmer_id`, `title`, `message`, `is_read`, `created_at`

CONSISTENT.

#### Reports

**Go `Report`** (`backend/customer-service/internal/models/report.go`):
`id`, `land_plot_id`, `file_path`, `generated_by`, `created_at`

**TypeScript `Report`** (`frontend/src/types/report.ts`):
`id`, `land_plot_id`, `file_path`, `generated_by`, `created_at`

CONSISTENT.

### 7.3 Analytics Service Responses

| Handler | Response | Frontend Consumer | Match |
|---|---|---|---|
| GET /api/dashboard | `DashboardResponse` | Dashboard.tsx | CONSISTENT (see trace below) |
| GET /api/policies | `PolicyListResponse` | not directly consumed | CONSISTENT |
| GET /api/overview | `PolicyOverview` | not directly consumed | CONSISTENT |

**Dashboard.tsx response trace:**

Backend returns `DashboardResponse` with:
- `overview` (object with `total_policies`, `accepted_count`, `estimates_count`, `open_changes_count`, `cancelled_count`, `total_premium`)
- `recent_policies` (array of `PolicyResponse`)
- `filter_options` (object)

Frontend reads:
- `analyticsData.overview` → accesses `total_policies`, `accepted_count`, `total_premium`, etc.
- `analyticsData.recent_policies` → iterates as policies

**Go JSON tags** (`backend/analytics-service/internal/models/policy.go:67-70`):
```go
Overview       PolicyOverview        `json:"overview"`
RecentPolicies []PolicyResponse      `json:"recent_policies"`
FilterOptions  FilterOptionsResponse `json:"filter_options"`
```

Frontend reads `analyticsData.overview` and `analyticsData.recent_policies` - these match the JSON tags exactly. CONSISTENT.

**PolicyOverview field mapping:**

| Go Field | JSON Tag | Frontend Access | Match |
|---|---|---|---|
| TotalPolicies | `total_policies` | `overview.total_policies` | CONSISTENT |
| AcceptedCount | `accepted_count` | `overview.accepted_count` | CONSISTENT |
| TotalPremium | `total_premium` | `overview.total_premium` | CONSISTENT |
| EstimatesCount | `estimates_count` | not read by Dashboard | NOT CONSUMED |
| OpenChangesCount | `open_changes_count` | not read by Dashboard | NOT CONSUMED |
| CancelledCount | `cancelled_count` | not read by Dashboard | NOT CONSUMED |

### 7.4 GIS Service Responses

| Handler | Response | Frontend Type | Match |
|---|---|---|---|
| GET /api/fields | `FieldListResponse` | `FieldsResponse` (field.ts) | CONSISTENT |
| GET /api/fields/geojson | `FieldGeoJSON` | not typed/not called | NOT VERIFIED |

**Field response mismatch - `survey_number`:**

| Go `FieldResponse` | TypeScript `FieldData` | Match |
|---|---|---|
| `id` | `id` | CONSISTENT |
| `farmer_id` | `farmer_id` | CONSISTENT |
| `farmer_name` | `farmer_name` | CONSISTENT |
| `crop_type` | `crop_type` | CONSISTENT |
| `area_acres` | `area_acres` | CONSISTENT |
| `coordinates [][]float64` | `coordinates [number, number][]` | CONSISTENT |
| `village` | `village` | CONSISTENT |
| `district` | `district` | CONSISTENT |
| `state` | `state` | CONSISTENT |
| **NOT PRESENT** | **`survey_number: string`** | **INCONSISTENT - TS expects field backend never returns** |

The TypeScript `FieldData` interface declares `survey_number: string` at `frontend/src/types/field.ts:7`. The backend Go `FieldResponse` struct does NOT have a `survey_number` field. The database `land_plots` table HAS a `survey_number` column, but the GIS service query (`gis_service.go:GetAllFields`) does not SELECT it, and the Go model `FieldResponse` has no `survey_number` field.

**Consequence:** The `survey_number` property on `FieldData` will always be `undefined` at runtime. Any frontend code that reads `field.survey_number` will receive `undefined`. The `FieldsResponse` and `FieldData` types include this field, creating a misleading type contract.

---

## 8. BACKEND MODEL AND DTO INVENTORY

### 8.1 Auth Service Models

| Struct | File | Role | JSON Tags | Notes |
|---|---|---|---|---|
| `CreateUserRequest` | `backend/auth-service/internal/models/user.go` | REQUEST | `email`, `password`, `role` | NEVER CALLED by any handler (dead code) |
| `LoginRequest` | `user.go` | REQUEST | `email`, `password` | Live |
| `LoginResponse` | `user.go` | RESPONSE | `message`, `otp_sent` | Live |
| `OTPVerifyRequest` | `otp.go` | REQUEST | `email`, `otp` | Live |
| `OTPVerifyResponse` | `otp.go` | RESPONSE | `access_token`, `refresh_token`, `token_type`, `expires_in` | Live |
| `RefreshTokenRequest` | `token.go` | REQUEST | `refresh_token` | Live |
| `TokenPair` | `token.go` | RESPONSE | `access_token`, `refresh_token`, `token_type`, `expires_in` | Live |
| `User` | `user.go` | DATABASE MODEL | `id`, `email`, `role`, `created_at`, `updated_at` | `password_hash` has `json:"-"` |

### 8.2 Analytics Service Models

| Struct | File | Role | Notes |
|---|---|---|---|
| `PolicyFilter` | `policy.go` | REQUEST | Used for query binding |
| `PolicyResponse` | `policy.go` | RESPONSE | 15 fields, all snake_case |
| `PolicyOverview` | `policy.go` | RESPONSE | 6 fields |
| `PolicyListResponse` | `policy.go` | RESPONSE | Pagination wrapper |
| `DashboardResponse` | `policy.go` | RESPONSE | Wraps overview + policies + filters |
| `FilterOptionsResponse` | `policy.go` | RESPONSE | Enumerated filter values |

### 8.3 Customer Service Models

| Struct | File | Role | Notes |
|---|---|---|---|
| `Claim` | `claim.go` | DATABASE MODEL / RESPONSE | Full claim with timestamps - used as API response |
| `ClaimResponse` | `claim.go` | RESPONSE | Subset without timestamps - DEFINED BUT NEVER USED by any handler |
| `CreateClaimRequest` | `claim.go` | REQUEST | Binding tags on all fields |
| `UpdateClaimStatusRequest` | `claim.go` | REQUEST | |
| `FullClaim` | `claim.go` | RESPONSE | Underwriter claim listing |
| `Policy` | `policy.go` | DATABASE MODEL / RESPONSE | Used as API response |
| `FullPolicy` | `policy.go` | RESPONSE | Underwriter policy listing |
| `CreatePolicyRequest` | `policy.go` | REQUEST | |
| `UpdatePolicyRequest` | `policy.go` | REQUEST | |
| `FarmerProfile` | `farmer_profile.go` | RESPONSE | |
| `LandPlot` | `farmer_profile.go` | RESPONSE | |
| `ProfileUpdateRequest` | `farmer_profile.go` | REQUEST | |
| `DashboardResponse` | `dashboard.go` | RESPONSE | |
| `Notification` | `notification.go` | RESPONSE | |
| `PolicyChangeRequest` | `policy_change_request.go` | REQUEST / MODEL | Used both as request binding and persistence |
| `CancellationRequest` | `cancellation_request.go` | REQUEST / MODEL | |
| `ClaimDocument` | `claim_document.go` | RESPONSE | |
| `Report` | `report.go` | RESPONSE | |

**Finding: `ClaimResponse` is dead code.** The struct is defined at `claim.go:23-30` but never used by any handler. Handlers return `models.Claim` or `models.FullClaim` directly. This DTO is orphaned.

**Finding: Database models used as API responses.** `Claim`, `Policy`, and `LandPlot` structs are used as both database scan targets and HTTP JSON responses. This means database-layer fields (like `CreatedAt`, `UpdatedAt`) are always serialized to API consumers. While this is not necessarily a defect for the current API surface, it couples API shape to database schema.

### 8.4 GIS/Report Service Models

| Struct | File | Role | Notes |
|---|---|---|---|
| `Field` | `field.go` | DATABASE MODEL / RESPONSE | Same fields as FieldResponse |
| `FieldResponse` | `field.go` | RESPONSE | Identical to Field - DTO duplication |
| `FieldListResponse` | `field.go` | RESPONSE | |
| `FieldGeoJSON` | `field.go` | RESPONSE | GeoJSON format |
| `FieldGeoJSONFeature` | `field.go` | RESPONSE | |
| `FieldGeometry` | `field.go` | RESPONSE | |
| `FieldGeoJSONProperties` | `field.go` | RESPONSE | |
| `Report` (GIS) | `field.go` | RESPONSE | Has embed/download URLs |
| `PowerBIReportResponse` | `field.go` | RESPONSE | Not wired to any route |
| `FilterReportRequest` | `report_handler.go` | REQUEST | Defined in handler file, not models package |

---

## 9. AUTH TOKEN AND OTP CONTRACT TRACE

### 9.1 Token Flow

| Step | Frontend | Backend Mechanism | Contract |
|---|---|---|---|
| Login success | receives `LoginResponse` (message, otp_sent) | POST /api/auth/login returns `LoginResponse` | CONSISTENT |
| OTP verify | receives `TokenPair` (access_token, refresh_token, token_type, expires_in) | POST /api/auth/verify-otp returns `OTPVerifyResponse`/`TokenPair` | CONSISTENT |
| Save tokens | `saveTokens()` stores in localStorage (`agrisompo.access_token`, `agrisompo.refresh_token`) | N/A (client-side) | CONSISTENT |
| API call auth | `getAccessToken()` → `Authorization: Bearer <token>` header | JWT middleware extracts `Bearer ` prefix, validates token | CONSISTENT |
| Token refresh | `apiClient.ts` interceptor: 401 → POST `/refresh` with `{refresh_token}` | POST /api/auth/refresh returns new `TokenPair` | CONSISTENT |
| Logout | `apiClient.post('/logout')` with Bearer token | POST /api/auth/logout (JWT protected) invalidates session | CONSISTENT |

### 9.2 Auth Header Usage by API Client

| Client | Sends Auth? | Token Refresh? | Contract |
|---|---|---|---|
| `apiClient` | YES | YES (401 interceptor) | CONSISTENT |
| `customerApi` | YES | NO | CONSISTENT (sends token but no auto-refresh) |
| `gisClient` | YES | NO | CONSISTENT |
| `underwriterApi` | **NO** | NO | PASS 2 OVERLAP - missing auth enforcement |

### 9.3 Token Response Fields

Backend `TokenPair` / `OTPVerifyResponse` JSON:
```json
{
  "access_token": "eyJ...",
  "refresh_token": "eyJ...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

Frontend `TokenPair` TypeScript:
```typescript
interface TokenPair {
  access_token: string;
  refresh_token: string;
  token_type: 'Bearer';
  expires_in: number;
}
```

CONSISTENT.

### 9.4 ValidateToken Response

Backend response (`auth_handler.go:168-173`):
```json
{
  "user_id": "...",
  "email": "...",
  "role": "...",
  "valid": true
}
```

Frontend `AuthUser` TypeScript:
```typescript
interface AuthUser {
  id: string;
  email: string;
  role: string;
}
```

Note: Frontend `AuthUser.id` expects the field `id`, but backend returns `user_id`. The `getCurrentUser()` function (`frontend/src/utils/currentUser.ts`) decodes the JWT payload directly rather than using the ValidateToken endpoint. The JWT payload contains `user_id` claim. The `decodeTokenClaims` function in `tokenManager.ts` reads `decoded.user_id`. So the frontend reads from JWT decode, not from ValidateToken response. The ValidateToken endpoint returns `user_id` which is consistent with JWT claims.

---

## 10. ERROR RESPONSE CONTRACT MATRIX

### 10.1 Backend Error Shapes

All backend services use a consistent error response pattern:

```go
c.JSON(http.StatusXXX, gin.H{"error": err.Error()})
```

Exception pattern:
```go
c.JSON(http.StatusXXX, gin.H{"error": "hardcoded error message"})
```

| Route | Error Example | Shape |
|---|---|---|
| POST /api/auth/login 400 | `{"error":"invalid request format"}` | `{"error": string}` |
| POST /api/auth/login 401 | `{"error":"invalid email or password"}` | `{"error": string}` |
| GET /api/customer/claims 404 | `{"error":"farmer not found"}` | `{"error": string}` |
| GET /api/policies/:id 404 | `{"error":"Policy not found"}` | `{"error": string}` |
| POST /api/customer/claims 400 | `{"error": "Key: 'CreateClaimRequest.PolicyID' Error:...}"}` | `{"error": string}` (validation error exposed) |
| POST /api/reports/filter 500 | `{"error": err.Error()}` | `{"error": string}` (internal error) |
| Generic 500 | `{"error": err.Error()}` | `{"error": string}` |

Error response shape is CONSISTENT across all services: `{"error": <string>}`.

### 10.2 Frontend Error Handling

| Frontend | Error Access Pattern | Backend Produces | Match |
|---|---|---|---|
| LoginPage | React Query error handling | `{"error": string}` | CONSISTENT |
| Dashboard.tsx | `err.message` from catch | Axios error wrapping backend | CONSISTENT |
| ReportDownload.tsx | `throw new Error("Failed to generate report")` on !response.ok | `{"error": string}` | CONSISTENT (checks only status) |
| General | Axios `error.response.data` | `{"error": string}` | CONSISTENT |

### 10.3 Error Contract Summary

| Dimension | Status |
|---|---|
| Error response shape | CONSISTENT - all services return `{"error": "message"}` |
| HTTP status codes | CONSISTENT - 400/401/404/500 as appropriate |
| Validation errors exposed | CONSISTENT - Gin binding errors returned in `error` field |
| Internal error leakage | Already canonical Pass 3 finding (FINDING-ARCH-008) - not duplicated |
| Error format in frontend handling | CONSISTENT - Axios interceptor and catch blocks handle standard errors |

---

## 11. STATUS CODE CONTRACT MATRIX

### 11.1 Backend Status Codes by Route

| Route | Success Code | Error Codes |
|---|---|---|
| GET /health (all) | 200 | N/A (always succeeds) |
| POST /api/auth/login | 200 | 400, 401, 500 |
| POST /api/auth/verify-otp | 200 | 400, 401, 500 |
| POST /api/auth/refresh | 200 | 400, 401 |
| GET /api/auth/validate | 200 | 401 |
| POST /api/auth/logout | 200 | 500 |
| GET /api/dashboard (analytics) | 200 | 500 |
| GET /api/policies | 200 | 400, 500 |
| GET /api/policies/:id | 200 | 404, 500 |
| GET /api/overview | 200 | 500 |
| GET /api/filter-options | 200 | 500 |
| GET /api/customer/farmers/:id | 200 | 404 |
| GET /api/customer/reports | 200 | 404, 500 |
| POST /api/customer/claims/:id/documents | 200 | 500 |
| GET /api/customer/notifications/unread-count | 200 | 404, 500 |
| GET /api/customer/claims/:id/documents | 200 | 500 |
| GET /api/customer/dashboard | 200 | 500 |
| GET /api/customer/notifications | 200 | 404, 500 |
| GET /api/customer/claims | 200 | 404, 500 |
| GET /api/customer/claims/:id | 200 | 404 |
| **POST /api/customer/claims** | **201** | 400, 500 |
| GET /api/customer/farmers/:id/plots | 200 | 404, 500 |
| POST /api/customer/farmers/profile-update | 200 | 400, 500 |
| GET /api/customer/policies | 200 | 404, 500 |
| GET /api/customer/policies/:id | 200 | 404 |
| **POST /api/customer/policies/:id/change-request** | **201** | 400, 500 |
| **POST /api/customer/policies/:id/cancel-request** | **201** | 400, 500 |
| PUT /api/customer/claims/:id/withdraw | 200 | 404, 500 |
| PUT /api/customer/notifications/:id/read | 200 | 500 |
| GET /api/underwriter/policies | 200 | 500 |
| **POST /api/underwriter/policies** | **201** | 400, 500 |
| PUT /api/underwriter/policies/:id | 200 | 400, 500 |
| GET /api/underwriter/policies/:id | 200 | 404 |
| GET /api/underwriter/claims | 200 | 500 |
| PUT /api/underwriter/claims/:id/status | 200 | 400, 404, 500 |
| GET /api/underwriter/farmers | 200 | 500 |
| GET /api/underwriter/farmers/:id/plots | 200 | 500 |
| GET /api/underwriter/dashboard | 200 | 500 |
| GET /api/fields | 200 | 500 |
| GET /api/fields/farmer/:farmerID | 200 | 500 |
| GET /api/fields/district/:district | 200 | 500 |
| GET /api/fields/geojson | 200 | 500 |
| POST /api/fields/:id/coordinates | 200 | 400, 404, 500 |
| POST /api/reports/dashboard | 200 | 500 |
| POST /api/reports/filter | 200 | 400, 500 |

### 11.2 Frontend Status Code Branching

| Frontend Component | Status Code Check | Backend Produces | Match |
|---|---|---|---|
| `apiClient.ts` 401 interceptor | `error.response?.status === 401` | 401 on auth failures | CONSISTENT |
| `ReportDownload.tsx` | `response.ok` check (200-299) | 200 on success | CONSISTENT |
| General Axios | `.catch` on non-2xx | 400/401/404/500 as appropriate | CONSISTENT |

### 11.3 Status Code Observations

- Three routes return 201 (Created): CreateClaim (R-022), CreateChangeRequest (R-027), CreateCancellationRequest (R-028), CreatePolicy (R-032). The frontend does not branch on 201 vs 200 - both are treated as success via Axios. This is CONSISTENT.
- No frontend code explicitly checks for specific error codes other than 401 (for token refresh).

---

## 12. QUERY PARAMETER AND FILTER CONTRACT ANALYSIS

### 12.1 Dashboard and Filter Parameters

| Endpoint | Backend Query Param | Frontend Query Param | Match |
|---|---|---|---|
| GET /api/customer/claims | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/customer/policies | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/customer/reports | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/customer/notifications | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/customer/notifications/unread-count | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/customer/dashboard | `farmerId` | `farmerId` (from `getCurrentUser().id`) | CONSISTENT |
| GET /api/underwriter/dashboard | `farmerId` | `farmerId=all` (hardcoded) | CONSISTENT |
| GET /api/analytics/policies | `status`, `crop_type`, `plan_type`, `state`, `district`, `coverage_level`, `insurance_options`, `page`, `page_size` | not directly called by frontend (no observable caller) | NOT VERIFIED |

### 12.2 Report Filter Parameters

| Backend Field (`FilterReportRequest`) | Frontend Field | Match |
|---|---|---|
| `district` | `district` (from `filters.district`) | CONSISTENT |
| `crop` | `crop` (from `filters.cropType` → sent as `crop`) | CONSISTENT |
| `farmer` | `farmer` (from `filters.farmerName` → sent as `farmer`) | CONSISTENT |

**Note:** The frontend `ReportDownload.tsx` sends `filters.cropType` as JSON `"crop"` and `filters.farmerName` as `"farmer"`. The backend `FilterReportRequest` expects `crop` and `farmer`. This is CONSISTENT.

### 12.3 GIS Filter Parameters

| Backend Route | Frontend Path | Query Parameters | Match |
|---|---|---|---|
| GET /api/fields/farmer/:farmerID | not called directly | path param `farmerID` | NOT CALLED |
| GET /api/fields/district/:district | not called directly | path param `district` | NOT CALLED |
| GET /api/fields | no params | none | CONSISTENT (no params needed) |

---

## 13. FILE UPLOAD AND DOWNLOAD CONTRACT ANALYSIS

### 13.1 Document Upload

| Contract Element | Frontend (`ClaimApi.ts:131-148`) | Backend (`claim_document_handler.go`) | Match |
|---|---|---|---|
| HTTP Method | POST | POST | CONSISTENT |
| URL | `/claims/{claimId}/documents` | `/api/customer/claims/:id/documents` | CONSISTENT |
| Form field name | `"file"` | `c.FormFile("file")` | CONSISTENT |
| Content-Type header | `multipart/form-data` | Gin automatic parsing | CONSISTENT |
| Auth header | YES (via `customerApi` interceptor) | NOT CHECKED (no middleware) | CONSISTENT (auth not enforced) |
| Upload directory | N/A | `uploads/claims/` | NOT VERIFIED at runtime |

### 13.2 PDF Report Generation and Download

| Contract Element | Frontend (`ReportDownload.tsx:96-137`) | Backend (`report_handler.go:21-66`) | Match |
|---|---|---|---|
| HTTP Method | POST | POST | CONSISTENT |
| URL | `/api/reports/filter` | `/api/reports/filter` | CONSISTENT |
| Request body | `{ district, crop, farmer }` | `{ district, crop, farmer }` | CONSISTENT |
| Auth header | `Authorization: Bearer <token>` from localStorage | Reads but does not validate | CONSISTENT (auth not enforced) |
| Response type | `blob` | `c.FileAttachment` (PDF) | CONSISTENT |
| Download filename | `"filtered_report.pdf"` (hardcoded) | `"filtered_report.pdf"` (hardcoded) | CONSISTENT |
| Content-Disposition | N/A (browser handles) | Set by Gin's `c.FileAttachment` | CONSISTENT |

### 13.3 Static Report File Serving

| Contract Element | Frontend (`reportApi.ts:downloadReport`) | Backend | Match |
|---|---|---|---|
| URL construction | `window.open(filePath)` (opens in new tab) | `router.Static("/reports", "./reports")` | CONSISTENT |
| File resolution | N/A - browser navigates to `/reports/{filePath}` | Gin serves from `./reports/` directory | CONSISTENT |

### 13.4 Report Download from GIS Service

**Pass 3 overlap note:** The shared-path concurrency race (FINDING-ARCH-002, CONC-002, CONC-003) documents the fixed filename `reports/filtered_report.pdf` and `reports/dashboard_report.pdf`. This is a verified concurrency issue but PASS 4 does not re-find it. It is REFERENCED here only for completeness.

---

## 14. TYPESCRIPT TYPE VS BACKEND JSON MATRIX

### 14.1 Auth Types

| TS Interface | TS Field | Backend JSON Field | Backend Source | Match |
|---|---|---|---|---|
| `LoginResponse` | `message: string` | `message` | `LoginResponse.Message json:"message"` | CONSISTENT |
| | `otp_sent: boolean` | `otp_sent` | `LoginResponse.OTPSent json:"otp_sent"` | CONSISTENT |
| `TokenPair` | `access_token: string` | `access_token` | `TokenPair.AccessToken json:"access_token"` | CONSISTENT |
| | `refresh_token: string` | `refresh_token` | `TokenPair.RefreshToken json:"refresh_token"` | CONSISTENT |
| | `token_type: 'Bearer'` | `token_type` | `TokenPair.TokenType json:"token_type"` | CONSISTENT |
| | `expires_in: number` | `expires_in` | `TokenPair.ExpiresIn json:"expires_in"` | CONSISTENT |

### 14.2 Claim Types

| TS Interface | TS Field | Backend JSON Field | Backend Source | Match |
|---|---|---|---|---|
| `Claim` | `id: string` | `id` | `Claim.ID json:"id"` | CONSISTENT |
| | `policy_id: string` | `policy_id` | `Claim.PolicyID json:"policy_id"` | CONSISTENT |
| | `loss_type: string` | `loss_type` | `Claim.LossType json:"loss_type"` | CONSISTENT |
| | `description: string` | `description` | `Claim.Description json:"description"` | CONSISTENT |
| | `estimated_loss: number` | `estimated_loss` | `Claim.EstimatedLoss json:"estimated_loss"` | CONSISTENT |
| | `status: string` | `status` | `Claim.Status json:"status"` | CONSISTENT |
| | `created_at: string` | `created_at` | `Claim.CreatedAt json:"created_at"` | CONSISTENT |
| | **MISSING** | `updated_at` | `Claim.UpdatedAt json:"updated_at"` | PARTIAL - backend returns field TS doesn't declare |

### 14.3 Policy Types

| TS Interface | TS Field | Backend JSON Field | Backend Source | Match |
|---|---|---|---|---|
| `Policy` | `id: string` | `id` | `Policy.ID json:"id"` | CONSISTENT |
| | `policy_number: string` | `policy_number` | `Policy.PolicyNumber json:"policy_number"` | CONSISTENT |
| | `crop_type: string` | `crop_type` | `Policy.CropType json:"crop_type"` | CONSISTENT |
| | `plan_type: string` | `plan_type` | `Policy.PlanType json:"plan_type"` | CONSISTENT |
| | `coverage_level: string` | `coverage_level` | `Policy.CoverageLevel json:"coverage_level"` | CONSISTENT |
| | `premium_amount: number` | `premium_amount` | `Policy.PremiumAmount json:"premium_amount"` | CONSISTENT |
| | `coverage_amount: number` | `coverage_amount` | `Policy.CoverageAmount json:"coverage_amount"` | CONSISTENT |
| | `status: string` | `status` | `Policy.Status json:"status"` | CONSISTENT |
| | `start_date: string` | `start_date` | `Policy.StartDate json:"start_date"` | CONSISTENT |
| | `end_date: string` | `end_date` | `Policy.EndDate json:"end_date"` | CONSISTENT |
| | `land_plot_id: string` | `land_plot_id` | `Policy.LandPlotID json:"land_plot_id"` | CONSISTENT |

### 14.4 Notification Types

| TS Field | Backend JSON Field | Match |
|---|---|---|
| `id: string` | `id` | CONSISTENT |
| `farmer_id: string` | `farmer_id` | CONSISTENT |
| `title: string` | `title` | CONSISTENT |
| `message: string` | `message` | CONSISTENT |
| `is_read: boolean` | `is_read` (Go `bool`) | CONSISTENT |
| `created_at: string` | `created_at` (Go `time.Time`) | CONSISTENT |

### 14.5 Report Types

| TS Field | Backend JSON Field | Match |
|---|---|---|
| `id: string` | `id` | CONSISTENT |
| `land_plot_id: string` | `land_plot_id` | CONSISTENT |
| `file_path: string` | `file_path` | CONSISTENT |
| `generated_by: string` | `generated_by` | CONSISTENT |
| `created_at: string` | `created_at` (Go `time.Time`) | CONSISTENT |

### 14.6 Field Types

| TS `FieldData` | Backend `FieldResponse` | Match |
|---|---|---|
| `id: string` | `id` | CONSISTENT |
| `farmer_id: string` | `farmer_id` | CONSISTENT |
| `farmer_name: string` | `farmer_name` | CONSISTENT |
| `crop_type: string` | `crop_type` | CONSISTENT |
| `area_acres: number` | `area_acres` | CONSISTENT |
| **`survey_number: string`** | **NOT PRESENT** | **INCONSISTENT** |
| `coordinates: [number, number][]` | `coordinates [][]float64` | CONSISTENT |
| `village: string` | `village` | CONSISTENT |
| `district: string` | `district` | CONSISTENT |
| `state: string` | `state` | CONSISTENT |

### 14.7 Type Contract Summary

| Domain | TypeScript Backend | Status |
|---|---|---|
| Auth LoginResponse | CONSISTENT | ✅ |
| Auth TokenPair | CONSISTENT | ✅ |
| Claim | PARTIALLY CONSISTENT | ⚠️ Missing `updated_at` in TS |
| Policy | CONSISTENT | ✅ |
| Notification | CONSISTENT | ✅ |
| Report | CONSISTENT | ✅ |
| FieldData / FieldResponse | **INCONSISTENT** | ❌ `survey_number` in TS but not in backend JSON |
| Farmer | NOT VERIFIED | ⏭️ No TS interface defined |

---

## 15. NGINX AND PROXY ROUTING CONTRACT ANALYSIS

### 15.1 Vite Dev Proxy (`frontend/vite.config.ts`)

| Proxy Rule | Target | Rewrite | Backend Route Matched |
|---|---|---|---|
| `/api/auth` → `http://127.0.0.1:8001` | auth-service:8001 | none | YES (R-007 through R-011) |
| `/api/customer` → `http://127.0.0.1:8004` | customer-service:8004 | none | YES (R-013 through R-030) |
| `/api/analytics` → `http://127.0.0.1:8082` | analytics-service:8082 | `/api/analytics` → `/api` | YES (strips `/api/analytics` prefix) |
| `/api/gis` → `http://127.0.0.1:8083` | gis-report-service:8083 | `/api/gis` → `/api` | YES (strips `/api/gis` prefix) |
| `/api/reports` → `http://127.0.0.1:8083` | gis-report-service:8083 | no-op rewrite | YES (R-048, R-049) |
| `/reports` → `http://127.0.0.1:8004` | customer-service:8004 | none | YES (R-040, R-041) |

### 15.2 Nginx Production Proxy (`nginx/conf.d/agrisompo.conf`)

| Location Block | Proxy Pass | Backend Service | Path Rewrite | Route Match |
|---|---|---|---|---|
| `/api/auth/` | `http://auth_service` | auth-service:8001 | none | YES |
| `/api/customer/` | `http://customer_service` | customer-service:8004 | none | YES |
| `/api/analytics/` | `http://analytics_service` | analytics-service:8082 | rewrite `/api/analytics/(.*)` → `/api/$1` | YES |
| `/api/gis/` | `http://gis_service` | gis-report-service:8083 | rewrite `/api/gis/(.*)` → `/api/$1` | YES |
| `/api/reports/` | `http://gis_service` | gis-report-service:8083 | none (passthrough) | YES |
| `/reports/` | `http://customer_service` | customer-service:8004 | none | YES |
| `/` | `http://frontend_app` | frontend:3000 | none (SPA) | YES |

### 15.3 Proxy Inconsistencies

**Finding: Underwriter API bypasses proxy entirely.**

`frontend/src/services/underwriterApi.ts:3`:
```typescript
baseURL: "http://localhost:8004/api/underwriter"
```

This hardcoded URL connects directly to port 8004, bypassing both Vite dev proxy AND Nginx production proxy. The browser addresses requests directly to `localhost:8004` rather than using a relative proxy-managed API path. These requests do not traverse the configured Vite API proxy and do not target the configured Nginx ingress URL/path. The frontend is coupled to a browser-visible localhost service endpoint, and the request path depends on direct accessibility of localhost:8004 from the browser environment.

**Note:** The docker-compose file exposes port 8004 and maps it to the customer-service container, so the direct connection works in a Docker setup where ports are exposed. But it creates a hardcoded dependency on the service port and bypasses the single-ingress architecture intended by the Nginx proxy configuration.

**Finding: Dashboard.tsx uses hardcoded service URLs.**

`frontend/src/components/dashboard/Dashboard.tsx:78,83`:
```typescript
const analyticsResponse = await axios.get('http://localhost:8082/api/dashboard');
const gisResponse = await axios.get('http://localhost:8083/api/fields');
```

These bypass the Vite proxy and Nginx entirely. In development, CORS works because services 001 and 004 use permissive CORS (`*`). In production behind Nginx, this would still work if the ports are exposed, but it defeats the purpose of having Nginx as a single ingress point.

---

## 16. DEAD OR ORPHANED CONTRACT SURFACE INVENTORY

### 16.1 Backend Routes With No Observed Frontend Caller

| Route ID | Path | Handler | Notes |
|---|---|---|---|
| R-001 | GET /health (analytics) | AnalyticsHandler.Health | Liveness endpoint, not expected to be called by frontend |
| R-004 | GET /api/policies/:id | AnalyticsHandler.GetPolicyByID | Not called by frontend - analytics route independent from customer |
| R-005 | GET /api/overview | AnalyticsHandler.GetOverview | Not directly called by frontend |
| R-006 | GET /api/filter-options | AnalyticsHandler.GetFilterOptions | Not directly called by frontend |
| R-012 | GET /health (auth) | AuthHandler.Health | Liveness endpoint |
| R-042 | GET /health (GIS) | GISHandler.Health | Liveness endpoint |
| R-044 | GET /api/fields/farmer/:farmerID | GISHandler.GetFieldsByFarmer | Not called by frontend |
| R-045 | GET /api/fields/district/:district | GISHandler.GetFieldsByDistrict | Not called by frontend |
| R-048 | POST /api/reports/dashboard | ReportHandler.GenerateDashboardReport | Not directly called by frontend (no observed caller) |

Note: These are inventory observations, not automatically defects. Health endpoints are infrastructure-level.

### 16.2 Frontend API Calls With No Backend Route

| FCall ID | Frontend Function | Path | Backend Route |
|---|---|---|---|
| FC-031 | `gisService.generateReport(plotId)` | POST `/reports/generate` | **NO BACKEND ROUTE FOUND** |

This is a CONFIRMED orphan. The function at `frontend/src/services/gisService.ts:25-26` calls:
```typescript
generateReport: (plotId: string) =>
    gisClient.post('/reports/generate', { plot_id: plotId }),
```

This would result in a request to `/api/gis/reports/generate` which Vite rewrites to `/api/reports/generate` → `http://127.0.0.1:8083/api/reports/generate`. But the GIS service only has routes at `/api/reports/dashboard` (POST) and `/api/reports/filter` (POST). The backend will return 404.

### 16.3 DTO Fields Never Consumed

| DTO | Field | Backend Source | Frontend Consumer | Status |
|---|---|---|---|---|
| `PolicyOverview` | `estimates_count` | `analytics_service/policy.go` | Dashboard.tsx | NOT CONSUMED (int field not read) |
| `PolicyOverview` | `open_changes_count` | `analytics_service/policy.go` | Dashboard.tsx | NOT CONSUMED |
| `PolicyOverview` | `cancelled_count` | `analytics_service/policy.go` | Dashboard.tsx | NOT CONSUMED |
| `Claim` | `updated_at` | `customer-service/claim.go` | No TS type declares it | NOT CONSUMED by type system |
| `UpdateClaimStatusRequest` | `review_comments` | `customer-service/claim.go:34` | Sent by frontend, bound by DTO, not passed to service | NOT USED — see FINDING-CONTRACT-007 |

### 16.4 Backend DTO Never Used

| DTO | File | Evidence |
|---|---|---|
| `ClaimResponse` | `backend/customer-service/internal/models/claim.go:23-30` | Defined but never referenced by any handler. All claim response paths use `models.Claim` or `models.FullClaim`. |

### 16.5 Frontend Functions Defined But Not Called

| Function | File | Status |
|---|---|---|
| `logout()` | `frontend/src/services/authService.ts:21` | NOT CALLED by any component |
| `getFieldsGeoJSON()` | `frontend/src/services/gisService.ts:24` | NOT CALLED by any component |
| `getDashboard()` | `frontend/src/services/underwriterApi.ts:57` | NOT CALLED by any component |
| `getUnreadNotificationCount()` | `frontend/src/services/notificationApi.ts` | NOT CALLED by any component (duplicate of `getUnreadCount`) |

---

## 17. END-TO-END CROSS-LAYER FLOW TRACES

### 17.1 Login Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `LoginPage.tsx` | Email/password form submission |
| Frontend API function | `authService.login(email, password)` | POST `/api/auth/login` |
| Vite proxy | `vite.config.ts` | `/api/auth` → `http://127.0.0.1:8001` (no rewrite) |
| Nginx (production) | `agrisompo.conf` | `/api/auth/` → `http://auth_service` |
| Gin route | `auth-service/cmd/main.go:54` | POST `/api/auth/login` → `AuthHandler.Login` |
| Middleware | CORS + Logger + Recovery | No JWT middleware |
| Handler binding | `auth_handler.go:32` | `c.ShouldBindJSON(&req)` → `LoginRequest` |
| Service | `auth_service.go:AuthenticateUser` | Email/password check |
| Database | `SELECT * FROM users WHERE email = ?` | Bcrypt password check |
| OTP generation | `auth_service.go:GenerateOTP` | INSERT INTO otps |
| Handler response | `auth_handler.go:63-66` | `LoginResponse` with `message` and `otp_sent` |
| Frontend consumption | `LoginPage.tsx` | Shows OTP input on success |

Flow: **CONTRACT CONSISTENT**

### 17.2 OTP Verification and Token Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `LoginPage.tsx` | OTP form submission |
| Frontend API function | `authService.verifyOTP(email, otp)` | POST `/api/auth/verify-otp` |
| Gin route | `auth-service/cmd/main.go:55` | POST `/api/auth/verify-otp` → `AuthHandler.VerifyOTP` |
| Handler binding | `auth_handler.go:76` | `c.ShouldBindJSON(&req)` → `OTPVerifyRequest` |
| Service | `auth_service.go:VerifyOTP` | OTP check (SELECT + UPDATE) |
| Token generation | `auth_service.go:GenerateTokenPair` | Access JWT + refresh token |
| Handler response | `auth_handler.go:110` | `TokenPair` (access_token, refresh_token, token_type, expires_in) |
| Frontend storage | `tokenManager.ts:saveTokens()` | localStorage `agrisompo.access_token` + `agrisompo.refresh_token` |

Flow: **CONTRACT CONSISTENT**

### 17.3 Dashboard Loading (Admin Dashboard.tsx)

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `Dashboard.tsx:72` | Component mount → `useEffect` |
| Frontend direct GET | `Dashboard.tsx:78` | `axios.get('http://localhost:8082/api/dashboard')` - bypasses proxy |
| Backend route | `analytics-service/cmd/main.go:44` | GET `/api/dashboard` → `AnalyticsHandler.GetDashboard` |
| Handler response | `analytics_handler.go:44-50` | `DashboardResponse` (overview + recent_policies + filter_options) |
| Frontend direct GET | `Dashboard.tsx:83` | `axios.get('http://localhost:8083/api/fields')` - bypasses proxy |
| Backend route | `gis-report-service/cmd/main.go:53` | GET `/api/fields` → `GISHandler.GetAllFields` |
| Handler response | `gis_handler.go:23-36` | `FieldListResponse` (fields array + total) |
| Frontend transformation | `Dashboard.tsx:87-116` | Transforms `overview` field names (camelCase map), calculates stats |
| Render | `Dashboard.tsx:280-623` | Cards, charts, table |

Flow: **CONTRACT WEAKNESS FOUND** - Hardcoded URLs bypass proxy layer.

### 17.4 Claim Creation Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `CreateClaimPage.tsx` | Form submit |
| Frontend API function | `createClaim(claim)` | POST `/claims` via `customerApi` |
| Vite proxy | `vite.config.ts` | `/api/customer` → `http://127.0.0.1:8004` |
| Gin route | `customer-service/cmd/main.go:115` | POST `/api/customer/claims` → `ClaimHandler.CreateClaim` |
| Handler binding | `claim_handler.go:100` | `c.ShouldBindJSON(&req)` → `CreateClaimRequest` |
| Service | `claim_service.go:CreateClaim` | INSERT INTO claims |
| Handler response | `claim_handler.go:118-123` | 201 + `{"message":"claim created successfully"}` |
| Frontend consumption | Claim created, navigation to claims list | Message not used by component |

Flow: **CONTRACT CONSISTENT**

### 17.5 PDF Report Generation Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `ReportDownload.tsx` | Dialog filter form submit |
| Frontend fetch | `ReportDownload.tsx:102` | `fetch('/api/reports/filter', POST)` with JSON body |
| Vite proxy | `vite.config.ts` | `/api/reports` → `http://127.0.0.1:8083` (no-op rewrite) |
| Gin route | `gis-report-service/cmd/main.go:65-68` | POST `/api/reports/filter` → `ReportHandler.GenerateFilteredReport` |
| Handler binding | `report_handler.go:25` | `c.ShouldBindJSON(&req)` → `FilterReportRequest` (district, crop, farmer) |
| GIS service | `gis_service.go:GetFilteredFields` | SELECT from land_plots + farmers |
| Report service | `report_service.go:GenerateFilteredPDF` | Node capture + gofpdf PDF generation |
| Handler response | `report_handler.go:62-65` | `c.FileAttachment("reports/filtered_report.pdf", "filtered_report.pdf")` |
| Frontend consumption | `ReportDownload.tsx:119-128` | Receives blob → creates object URL → triggers download as `filtered_report.pdf` |

Flow: **CONTRACT CONSISTENT** (excluding the already-documented shared-path concurrency race)

### 17.6 Policy Change Request Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | `PolicyDetailsPage.tsx` | Change request form submit |
| Frontend API function | `createPolicyChangeRequest(id, data)` | POST `/policies/{id}/change-request` |
| Vite proxy | `vite.config.ts` | `/api/customer` → `http://127.0.0.1:8004` |
| Gin route | `customer-service/cmd/main.go:139-142` | POST `/api/customer/policies/:id/change-request` → `PolicyHandler.CreateChangeRequest` |
| Handler binding | `policy_handler.go:93-95` | `c.ShouldBindJSON(&req)` → `PolicyChangeRequest` |
| **Contract issue** | `policy_handler.go:93` | Binds to `PolicyChangeRequest` which expects `request_type` field. Frontend sends `field_name`. These field names do not match. |

Flow: **CONTRACT WEAKNESS FOUND** - Field name mismatch between frontend `field_name` and backend `request_type`.

### 17.7 Claim Status Update Flow

| Step | Source | Detail |
|---|---|---|
| Frontend trigger | Underwriter UI (claim status update action) | User updates claim status with optional review comments |
| Frontend API function | `underwriterApi.ts:37-43` | `updateClaimStatus(id, status, reviewComments?)` → PUT `/claims/{id}/status` with body `{ status, review_comments }` |
| Direct HTTP call | `underwriterApi.ts:3-8` | `baseURL: "http://localhost:8004/api/underwriter"` — bypasses Vite proxy and Nginx |
| Gin route | `customer-service/cmd/main.go:159-163` | PUT `/api/underwriter/claims/:id/status` → `ClaimHandler.UpdateClaimStatus` |
| Handler binding | `claim_handler.go:233-240` | `c.ShouldBindJSON(&req)` → `UpdateClaimStatusRequest` (both `status` and `review_comments` bound) |
| **Contract issue** | `claim_handler.go:242` | Calls `h.service.UpdateClaimStatus(claimID, req.Status)` — `req.ReviewComments` is NOT passed |
| Service method | `claim_service.go:319` | `UpdateClaimStatus(id string, status string)` — no `reviewComments` parameter |
| SQL executed | `claim_service.go:321-325` | `UPDATE claims SET status = ? WHERE id = ?` — no `review_comments` column updated |
| Database schema | `010_customer_module_schema.sql:1-30` | `claims` table has no `review_comments` column |
| Handler response | `claim_handler.go:258-260` | 200 + `{"message":"claim status updated successfully"}` |

Flow: **CONTRACT WEAKNESS FOUND** — The `review_comments` field is accepted at the HTTP binding boundary but silently discarded. It is not passed to the service, not referenced in the SQL, and the database schema has no column to store it. See FINDING-CONTRACT-007.

---

## 18. PRIOR PASS OVERLAP REVIEW

### 18.1 Pass 2 Overlap Check

| Pass 4 Observation | Pass 2 Finding | Overlap Decision |
|---|---|---|
| Underwriter API lacks auth token header | FINDING-SEC-001 (missing auth enforcement) | OVERLAP - not duplicated. Pass 4 references this as context only. |
| GIS service report handlers read but don't validate Authorization header | FINDING-SEC-001 | OVERLAP - not duplicated. |
| Customer service handlers use `farmerId` query param as identity | FINDING-SEC-001 (IDOR via query parameter) | OVERLAP - not duplicated. This is the attack vector for BOLA/IDOR already documented. |

### 18.2 Pass 3 Overlap Check

| Pass 4 Observation | Pass 3 Finding | Overlap Decision |
|---|---|---|
| Fixed report filenames (contract/URL level) | FINDING-ARCH-002 (shared-path concurrency) | OVERLAP on filename issue but DISTINCT perspective. Pass 3 covers concurrency. Pass 4 would only cover if there were a contract-level URL/filename mismatch. The contract is consistent between frontend and backend on filename usage. |
| Error response shape `{"error": string}` | FINDING-ARCH-008 (error exposure) | ADJACENT but DISTINCT. Pass 3 covers that internal errors are exposed. Pass 4 covers that the error response shape is consistent across services. Pass 4 does NOT create a duplicate finding. |
| `review_comments` sent but not used (FINDING-CONTRACT-007) | Not covered by Pass 3 | DISTINCT - new Pass 4 finding. No Pass 2 or Pass 3 overlap. |

### 18.3 No Duplicate Findings Created

All Pass 4 findings below are verified as not overlapping with existing Pass 2 or Pass 3 canonical findings.

---

## 19. CONSOLIDATED PASS 4 FINDINGS

### FINDING-CONTRACT-001: Frontend GIS Service Generates Request to Non-Existent Route

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-001 |
| ROOT_CAUSE | `gisService.ts` defines `generateReport(plotId)` calling `POST /reports/generate` but no backend route exists for this path |
| TITLE | Frontend GIS Service Maps to Nonexistent Backend Route `/reports/generate` |
| CATEGORY | API Contract / Dead Code |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-004 (gis-report-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/services/gisService.ts:25-26` (generateReport), `backend/gis-report-service/cmd/main.go:60-68` (routes: only `/api/reports/dashboard` and `/api/reports/filter` exist) |
| TRIGGER_CONDITION | Any code path that calls `gisService.generateReport(plotId)` |
| SOURCE_SUPPORTED_CONSEQUENCE | The frontend function `/api/gis/reports/generate` (rewritten by Vite proxy to `/api/reports/generate`) hits the GIS service which has no matching route. The backend returns HTTP 404. No component in the current codebase calls this function, so no runtime failure is observed. |
| REMEDIATION_BOUNDARY | Either implement the `POST /api/reports/generate` route in gis-report-service, or remove the dead function from `gisService.ts` |
| PASS_2_OR_PASS_3_OVERLAP | NO - No existing finding covers a nonexistent backend route from a frontend API function definition |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim that this function is ever called at runtime. Grep of frontend source shows no caller. |
| SOURCE_EVIDENCE | `frontend/src/services/gisService.ts:25-26`: `generateReport: (plotId: string) => gisClient.post('/reports/generate', { plot_id: plotId })`; `backend/gis-report-service/cmd/main.go:60-68`: only `/api/reports/dashboard` and `/api/reports/filter` routes registered |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS - Orphaned API call with no backend route. Currently not causing runtime failure because the function is uncalled, but it is dead code that misrepresents the API surface. |

### FINDING-CONTRACT-002: TypeScript Field Type Declares `survey_number` Not Returned by Backend

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-002 |
| ROOT_CAUSE | TypeScript `FieldData` interface declares `survey_number: string` field but backend `FieldResponse` Go struct has no `survey_number` JSON field |
| TITLE | TypeScript FieldData Interface Declares `survey_number` Absent from Backend FieldResponse |
| CATEGORY | API Contract / Type Mismatch |
| CLASSIFICATION | CONFIRMED DEFECT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-004 (gis-report-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/types/field.ts:7` (FieldData.survey_number), `backend/gis-report-service/internal/models/field.go:19-29` (FieldResponse struct - no survey_number field), `backend/gis-report-service/internal/services/gis_service.go` (GetAllFields, GetFieldsByFarmer, GetFieldsByDistrict - none SELECT survey_number) |
| TRIGGER_CONDITION | Any frontend code reading `field.survey_number` from GIS API response will receive `undefined` |
| SOURCE_SUPPORTED_CONSEQUENCE | TypeScript declares `survey_number: string` - the type system treats it as always-present string. At runtime, the backend `FieldResponse` JSON never includes `survey_number`. The `FieldData.survey_number` will be `undefined`. The `GISDashboard` component reads `field.farmer_name`, `field.crop_type`, `field.area_acres` but does NOT read `survey_number`. No runtime failure is currently triggered. |
| REMEDIATION_BOUNDARY | Either (a) add `survey_number` to the backend `FieldResponse` struct and SELECT it in the GIS queries, or (b) remove `survey_number` from the TypeScript `FieldData` type |
| PASS_2_OR_PASS_3_OVERLAP | NO - Distinct contract mismatch between TypeScript type declaration and backend JSON serialization |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of runtime field access failure - current consumers do not read this field |
| SOURCE_EVIDENCE | `frontend/src/types/field.ts:1-12`: `interface FieldData { ... survey_number: string; ... }`; `backend/gis-report-service/internal/models/field.go:19-29`: `type FieldResponse struct { ID, FarmerID, FarmerName, CropType, AreaAcres, Coordinates, Village, District, State }` - no SurveyNumber field |
| VERDICT | CONFIRMED DEFECT - TypeScript type contract declares a field the backend never returns. The `survey_number` column exists in the `land_plots` database table but is never queried by the GIS service. |

### FINDING-CONTRACT-003: Policy Change Request Field Name Mismatch Between Frontend and Backend

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-003 |
| ROOT_CAUSE | Frontend sends `field_name` in change request body but backend `PolicyChangeRequest` struct expects `request_type` |
| TITLE | Policy Change Request Uses `field_name` (Frontend) vs `request_type` (Backend) |
| CATEGORY | API Contract / Request Body |
| CLASSIFICATION | CONFIRMED DEFECT |
| CONFIDENCE | HIGH |
| SEVERITY | MEDIUM |
| AFFECTED_SERVICES | SERVICE-003 (customer-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/services/policyApi.ts:14`: calls `createPolicyChangeRequest(policyId, data)` sending `{ field_name, current_value, requested_value, reason }`; `backend/customer-service/internal/handlers/policy_handler.go:93`: binds `PolicyChangeRequest` struct expecting `request_type` JSON field; `backend/customer-service/internal/models/policy_change_request.go` defines `RequestType json:"request_type"` |
| TRIGGER_CONDITION | User submits a policy change request from `PolicyDetailsPage` |
| SOURCE_SUPPORTED_CONSEQUENCE | Gin's `ShouldBindJSON` populates matching JSON tag fields only. The frontend sends `field_name` which has no matching field in `PolicyChangeRequest`. Conversely, `request_type` is never populated because the frontend doesn't send it. The resulting `PolicyChangeRequest.RequestType` is an empty string. The `request_type` metadata is lost. The service stores the struct including `request_type` as empty string into the `policy_change_requests` table. The `current_value`, `requested_value`, and `reason` fields ARE correctly mapped. |
| REMEDIATION_BOUNDARY | Either change the backend struct field to `FieldName json:"field_name"` or change the frontend to send `request_type` instead of `field_name` |
| PASS_2_OR_PASS_3_OVERLAP | NO - Distinct contract field name mismatch not covered by any prior finding |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim that the change request creation fails - it succeeds with a `request_type` of empty string |
| SOURCE_EVIDENCE | `policy_handler.go:89-121`: binds `var req models.PolicyChangeRequest` with `c.ShouldBindJSON(&req)`. `policy_change_request.go`: `RequestType string json:"request_type"`. Frontend `policyApi.ts`: `createPolicyChangeRequest(policyId, data)` where `data` includes `{ field_name, current_value, requested_value, reason }` |
| VERDICT | CONFIRMED DEFECT - `request_type` (backend) / `field_name` (frontend) are semantically similar but JSON field names differ, causing `request_type` to always be stored as empty string |

### FINDING-CONTRACT-004: Underwriter API Client Bypasses Proxy with Hardcoded Port

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-004 |
| ROOT_CAUSE | `underwriterApi.ts` uses `baseURL: "http://localhost:8004/api/underwriter"` hardcoding the service port directly instead of using the configured proxy path |
| TITLE | Underwriter API Client Connects Directly to Service Port, Bypassing Proxy Layer |
| CATEGORY | API Contract / Deployment Configuration |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 (customer-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/services/underwriterApi.ts:3-4`: `axios.create({ baseURL: "http://localhost:8004/api/underwriter" })` |
| TRIGGER_CONDITION | Any underwriter API call from the frontend (getAllPolicies, createPolicy, getAllClaims, etc.) |
| SOURCE_SUPPORTED_CONSEQUENCE | All underwriter API calls address requests directly to `localhost:8004` rather than using a relative proxy-managed API path. These requests do not traverse the configured Vite API proxy and do not target the configured Nginx ingress URL/path. The frontend is coupled to a browser-visible localhost service endpoint. The request path depends on direct accessibility of localhost:8004 from the browser environment. The Nginx proxy headers (`X-Real-IP`, `X-Forwarded-For`, `X-Forwarded-Proto`) set by `proxy_set_header` directives in the Nginx configuration are not applied to these requests. The auth-token absence (no request interceptor) is adjacent to the canonical Pass 2 authentication enforcement finding and is not asserted here as a distinct Pass 4 proxy-bypass consequence. |
| REMEDIATION_BOUNDARY | Change baseURL to a proxy-managed path (e.g., `/api/underwriter` or `/api/customer/underwriter`) and configure Vite/Nginx to route it to customer-service |
| PASS_2_OR_PASS_3_OVERLAP | ADJACENT to FINDING-SEC-001 (missing auth enforcement). The auth-token aspect is fully within Pass 2 scope. Pass 4 covers only the distinct proxy-bypass architectural issue, which is NOT covered by Pass 2. |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of Nginx security headers, rate limiting, TLS termination, access logging controls, or production ingress topology. The Nginx configuration does not configure security headers or rate limiting. |
| SOURCE_EVIDENCE | `frontend/src/services/underwriterApi.ts:3`: `baseURL: "http://localhost:8004/api/underwriter"` - direct port, no proxy. Compare with `customerApi.ts:4` which uses `baseURL: '/api/customer'` (proxy-managed). `underwriterApi` has no request interceptor (no auth token attachment). |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS - Underwriter API client uses a hardcoded direct port connection bypassing both Vite dev proxy and Nginx production proxy architecture. The frontend is coupled to a browser-visible localhost endpoint. Auth-token absence is a Pass 2 finding. |

### FINDING-CONTRACT-005: Admin Dashboard Uses Hardcoded Service URLs Bypassing Proxy

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-005 |
| ROOT_CAUSE | `Dashboard.tsx` uses `http://localhost:8082` and `http://localhost:8083` hardcoded URLs directly instead of using proxy-managed paths |
| TITLE | Admin Dashboard Component Accesses Services via Hardcoded Direct URLs |
| CATEGORY | API Contract / Deployment Configuration |
| CLASSIFICATION | HIGH-CONFIDENCE ENGINEERING WEAKNESS |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-001 (analytics-service), SERVICE-004 (gis-report-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/components/dashboard/Dashboard.tsx:78`: `axios.get('http://localhost:8082/api/dashboard')`; `Dashboard.tsx:83`: `axios.get('http://localhost:8083/api/fields')` |
| TRIGGER_CONDITION | Admin user navigates to Dashboard component |
| SOURCE_SUPPORTED_CONSEQUENCE | The dashboard bypasses Vite proxy and Nginx routing. In development, CORS works because analytics-service and gis-report-service use permissive `*` CORS. In production behind Nginx, this would require ports 8082 and 8083 to be exposed and accessible from the browser, which may not align with the intended single-ingress (Nginx port 80) deployment model. No auth token is attached to these requests. |
| REMEDIATION_BOUNDARY | Use proxy-managed paths (e.g., `/api/analytics/dashboard` and `/api/gis/fields`) through the configured proxy, with appropriate Vite/Nginx rewrite rules |
| PASS_2_OR_PASS_3_OVERLAP | NO - Distinct frontend architectural issue not covered by prior passes |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of production deployment topology. CORS works in dev because of `*` CORS headers. |
| SOURCE_EVIDENCE | `frontend/src/components/dashboard/Dashboard.tsx:78`: `axios.get('http://localhost:8082/api/dashboard')`; `Dashboard.tsx:83`: `axios.get('http://localhost:8083/api/fields')`; Compare with `vite.config.ts` proxy configuration which provides `/api/analytics` and `/api/gis` proxy rules that these calls bypass |
| VERDICT | HIGH-CONFIDENCE ENGINEERING WEAKNESS - Hardcoded direct service URLs bypassing the proxy layer. Works in development due to permissive CORS but inconsistent with the proxy architecture. |

### FINDING-CONTRACT-006: `ClaimResponse` DTO Defined but Never Used

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-006 |
| ROOT_CAUSE | `ClaimResponse` struct is defined in `claim.go` but no handler or service references it |
| TITLE | Dead Request/Response DTO: ClaimResponse Struct Is Orphaned |
| CATEGORY | Code Organization / Dead Code |
| CLASSIFICATION | DESIGN DEBT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 (customer-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `backend/customer-service/internal/models/claim.go:23-30`: `ClaimResponse` struct definition |
| TRIGGER_CONDITION | N/A - no runtime trigger (dead code) |
| SOURCE_SUPPORTED_CONSEQUENCE | `ClaimResponse` struct is defined alongside `Claim` and `FullClaim` but is never instantiated or returned by any handler. All claim responses use `Claim` or `FullClaim`. This is dead code that adds maintenance surface area. |
| REMEDIATION_BOUNDARY | Remove the unused `ClaimResponse` struct or add a handler that uses it |
| PASS_2_OR_PASS_3_OVERLAP | NO |
| UNSUPPORTED_CLAIMS_EXCLUDED | No runtime impact - purely a code maintenance concern |
| SOURCE_EVIDENCE | `backend/customer-service/internal/models/claim.go:23-30`: `type ClaimResponse struct { ... }`; Grep for `ClaimResponse` usage across all Go files under `backend/customer-service/internal/` - only the definition and no references found in handlers or services |
| VERDICT | DESIGN DEBT - Orphaned DTO with no consumer |

### FINDING-CONTRACT-007: `review_comments` Accepted at HTTP Binding but Discarded Downstream

| Field | Value |
|---|---|
| FINDING_ID | FINDING-CONTRACT-007 |
| ROOT_CAUSE | `UpdateClaimStatus` handler binds `review_comments` via `ShouldBindJSON` but does not pass it to the service layer; the service method has no `reviewComments` parameter; the `claims` database table has no `review_comments` column |
| TITLE | Claim Status Update Request Field `review_comments` Is Accepted at the HTTP Binding Boundary but Silently Discarded |
| CATEGORY | API Contract / Request Body |
| CLASSIFICATION | CONFIRMED DEFECT |
| CONFIDENCE | HIGH |
| SEVERITY | LOW |
| AFFECTED_SERVICES | SERVICE-003 (customer-service) |
| AFFECTED_FUNCTIONS_OR_PATHS | `frontend/src/services/underwriterApi.ts:37-43` (sends review_comments), `backend/customer-service/internal/models/claim.go:32-35` (UpdateClaimStatusRequest binds review_comments), `backend/customer-service/internal/handlers/claim_handler.go:242` (handler drops req.ReviewComments), `backend/customer-service/internal/services/claim_service.go:319-341` (UpdateClaimStatus has no reviewComments parameter), `backend/customer-service/internal/services/claim_service.go:321-325` (SQL does not update review_comments), `database/migrations/010_customer_module_schema.sql:1-30` (claims table has no review_comments column) |
| TRIGGER_CONDITION | Any underwriter claim status update (PUT `/api/underwriter/claims/:id/status`) that supplies a non-empty `review_comments` value |
| SOURCE_SUPPORTED_CONSEQUENCE | The frontend always submits `review_comments` (defaulting to `""` when not provided). The `UpdateClaimStatusRequest` DTO binds the field via `json:"review_comments"`. The handler calls `h.service.UpdateClaimStatus(claimID, req.Status)` — `req.ReviewComments` is not passed. The service `UpdateClaimStatus(id, status)` has no review-comments parameter. The SQL `UPDATE claims SET status = ? WHERE id = ?` does not reference any review-comments column. The `claims` database table has no `review_comments` column. The submitted `review_comments` value is discarded from the backend state transition path. No database corruption, claim approval failure, audit compliance violation, or production incident is directly proven from source. |
| REMEDIATION_BOUNDARY | Either (a) add `review_comments` as a column to the `claims` table, propagate it through the service method and SQL, and pass `req.ReviewComments` from the handler; or (b) remove `review_comments` from the frontend payload and backend DTO if the feature is not intended |
| PASS_2_OR_PASS_3_OVERLAP | NO — Not covered by Pass 2 or Pass 3. Pass 2 covers auth enforcement; Pass 3 covers architecture/operations. This is a distinct request-to-persistence contract defect. |
| UNSUPPORTED_CLAIMS_EXCLUDED | No claim of database corruption, claim approval failure, audit compliance violation, legal violation, regulatory violation, production incident, or financial loss. The only source-supported consequence is that the submitted comment value is discarded. |
| SOURCE_EVIDENCE | `frontend/src/services/underwriterApi.ts:37-43`: `updateClaimStatus(id, status, reviewComments?)` sends `{ status, review_comments: reviewComments \|\| "" }`; `backend/customer-service/internal/models/claim.go:32-35`: `UpdateClaimStatusRequest{ Status, ReviewComments }`; `backend/customer-service/internal/handlers/claim_handler.go:242`: `h.service.UpdateClaimStatus(claimID, req.Status)` — ReviewComments omitted; `backend/customer-service/internal/services/claim_service.go:319`: `UpdateClaimStatus(id string, status string)` — no reviewComments; `claim_service.go:321-325`: `UPDATE claims SET status = ? WHERE id = ?`; `database/migrations/010_customer_module_schema.sql:1-30`: claims table columns — no review_comments. |
| VERDICT | CONFIRMED DEFECT — The `review_comments` field is accepted at the HTTP binding boundary but not propagated to service or persistence. The submitted value is discarded from the backend state transition path. |

---

## 20. PASS 4 SOURCE-TRUTH LIMITATIONS

1. **Runtime behavior not verified.** This analysis traces source code paths but does not run the application. Gin binding behavior, SQLite query results, and JSON serialization are analyzed from source but not executed.

2. **TypeScript type safety is not runtime enforcement.** The TypeScript types listed may not match the actual shape of data consumed by frontend components. Only source-verifiable type declarations are compared.

3. **No production deployment verification.** Proxy contract analysis is based on Vite dev server and Nginx configuration in the repository. Actual production topology may differ.

4. **Frontend dependencies not inspected.** Frontend package.json and lock files are excluded from audit scope per project rules.

5. **Dynamic path parameters not exhaustively tested.** Path parameters like `:id`, `:farmerID`, `:policyId` are verified by name but not exhaustively tested against all valid/invalid inputs.

6. **No API documentation exists.** This analysis reverse-engineers contracts from source code. No OpenAPI/Swagger specification exists to compare against.

7. **`NOT VERIFIED` fields are explicitly marked.** Where evidence is insufficient to make a determination, the field is marked NOT VERIFIED rather than speculated.
