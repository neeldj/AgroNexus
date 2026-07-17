# Pass 1 Evidence Manifest

This is a compact index. Source remains authoritative for later security- or transaction-critical verification.

## Counts

- Files discovered for inventory (excluding `.git`, frontend dependency tree, and audit directories): 213
- Backend Go files inspected/classified: 50
- Go modules: 5
- Backend service executables: 4
- HTTP routes: 49 (47 explicit registrations plus 2 Gin static routes)
- Representative request flows: 6
- Client-controlled domain-ID routes: 27
- Architecture classification: MULTIPLE BACKEND SERVICES

## Services → entrypoints

- SERVICE-001 → `backend/analytics-service/cmd/main.go`
- SERVICE-002 → `backend/auth-service/cmd/main.go`
- SERVICE-003 → `backend/customer-service/cmd/main.go`
- SERVICE-004 → `backend/gis-report-service/cmd/main.go`

## Routes → service, method, path, handler, auth

- ROUTE-001–006 → SERVICE-001: GET `/health` Health NO; GET `/api/dashboard` GetDashboard NO; GET `/api/policies` GetPolicies NO; GET `/api/policies/:id` GetPolicyByID NO; GET `/api/overview` GetOverview NO; GET `/api/filter-options` GetFilterOptions NO.
- ROUTE-007–012 → SERVICE-002: POST `/api/auth/login` Login NO; POST `/api/auth/verify-otp` VerifyOTP NO; POST `/api/auth/refresh` RefreshToken NO; GET `/api/auth/validate` ValidateToken PARTIAL; POST `/api/auth/logout` Logout YES; GET `/health` Health NO.
- ROUTE-013–030 → SERVICE-003 customer: GET `/api/customer/farmers/:id` GetProfile NO; GET `/api/customer/reports` GetReports NO; POST `/api/customer/claims/:id/documents` UploadDocument NO; GET `/api/customer/notifications/unread-count` GetUnreadCount NO; GET `/api/customer/claims/:id/documents` GetDocuments NO; GET `/api/customer/dashboard` GetDashboard NO; GET `/api/customer/notifications` GetNotifications NO; GET `/api/customer/claims` GetClaims NO; GET `/api/customer/claims/:id` GetClaim NO; POST `/api/customer/claims` CreateClaim NO; GET `/api/customer/farmers/:id/plots` GetLandPlots NO; POST `/api/customer/farmers/profile-update` UpdateProfileRequest NO; GET `/api/customer/policies` GetPolicies NO; GET `/api/customer/policies/:id` GetPolicy NO; POST `/api/customer/policies/:id/change-request` CreateChangeRequest NO; POST `/api/customer/policies/:id/cancel-request` CreateCancellationRequest NO; PUT `/api/customer/claims/:id/withdraw` WithdrawClaim NO; PUT `/api/customer/notifications/:id/read` MarkAsRead NO.
- ROUTE-031–039 → SERVICE-003 underwriter: GET `/api/underwriter/policies` GetAllPolicies NO; POST `/api/underwriter/policies` CreatePolicy NO; PUT `/api/underwriter/policies/:id` UpdatePolicy NO; GET `/api/underwriter/policies/:id` GetPolicy NO; GET `/api/underwriter/claims` GetAllClaims NO; PUT `/api/underwriter/claims/:id/status` UpdateClaimStatus NO; GET `/api/underwriter/farmers` GetAllFarmers NO; GET `/api/underwriter/farmers/:id/plots` GetPlotsByFarmer NO; GET `/api/underwriter/dashboard` GetDashboard NO.
- ROUTE-040–047 → SERVICE-004: GET `/health` Health NO; GET `/api/fields` GetAllFields NO; GET `/api/fields/farmer/:farmerID` GetFieldsByFarmer NO; GET `/api/fields/district/:district` GetFieldsByDistrict NO; GET `/api/fields/geojson` GetFieldsAsGeoJSON NO; POST `/api/fields/:id/coordinates` UpdateFieldCoordinates NO; POST `/api/reports/dashboard` GenerateDashboardReport NO; POST `/api/reports/filter` GenerateFilteredReport NO.
- ROUTE-048–049 → SERVICE-003: GET and HEAD `/reports/*filepath`, Gin static-file handler, NO.

## Request flows → route IDs

- REQUEST_FLOW-001 → ROUTE-007
- REQUEST_FLOW-002 → ROUTE-011
- REQUEST_FLOW-003 → ROUTE-022
- REQUEST_FLOW-004 → ROUTE-004
- REQUEST_FLOW-005 → ROUTE-045
- REQUEST_FLOW-006 → ROUTE-047

## Important source files → responsibility

- `backend/*/cmd/main.go` → service construction, routing, middleware attachment
- `backend/auth-service/internal/middleware/jwt_middleware.go` → JWT validation/context claims
- `backend/*/internal/handlers/*.go` → HTTP handling
- `backend/*/internal/services/*.go` → use cases and direct SQL; GIS report service also filesystem/Node integration
- `backend/*/internal/models/*.go` → persisted/request/response types
- `backend/*/internal/config/*.go`, `backend/shared/config/env.go` → database/environment configuration
- `backend/shared/database/connection.go` → shared SQLite connection wrapper

## Database assets → paths

- Live/local SQLite assets → `agri-insurance.db`, `agri-insurance.db-wal`, `agri-insurance.db-shm`
- Schema/migrations → `database/migrations/001_create_users.sql` through `010_customer_module_schema.sql`
- Seeds → `database/seeds/customer_module_seed.sql`, `load_pune_data.sql`, `pune_extended_data.sql`, `test_data.sql`
- Root SQL/init assets → `database.sql`, `init.sql`, `init-database.ps1`

## Infrastructure/config/test assets → paths

- Compose/proxy → `docker-compose.yml`, `nginx/nginx.conf`, `nginx/conf.d/agrisompo.conf`
- Per-service build artifacts → `backend/analytics-service/Dockerfile`, `backend/auth-service/Dockerfile`, `backend/customer-service/Dockerfile`, `backend/gis-report-service/Dockerfile`
- Environment/operations → `.env`, `start-services.ps1`, `nginx/start-nginx.ps1`, `nginx/stop-nginx.ps1`
- Tests → `backend/shared/database/connection_test.go`, `test-proxy.js`, `test-proxy-manual.js`
- CI/CD → NOT VERIFIED; no CI configuration found.

## Phase 3B.3 — Database & GIS Production Hardening

- Evidence file → `evidence/10-phase-3B3-database-production-hardening.md`
- Config changes → `backend/*/internal/config/database.go` (3 files): all services now use shared `database.NewConnection()`
- PRAGMA coverage → All 4 services + launcher apply WAL, synchronous=NORMAL, busy_timeout=5000, foreign_keys=ON, cache_size=-64000, temp_store=MEMORY
- Pool limits → All 4 services: MaxOpenConns=10, MaxIdleConns=5, ConnMaxLifetime=1h, ConnMaxIdleTime=10m
- GIS concurrency → Per-request unique temp filenames with defer cleanup in `backend/gis-report-service/internal/handlers/report_handler.go` and `backend/gis-report-service/internal/services/report_service.go`
- Connection lifecycle → All main.go files have `defer config.CloseDB()` and signal-based graceful shutdown
- Backup strategy → Documented online backup via `.backup` command; restore procedure; consistency requirements
