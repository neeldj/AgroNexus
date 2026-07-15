# Pass 1 Repository Inventory

REPOSITORY_ROOT: `E:\Tech Mahindra\AgriSompu`

GO_MODULES: `backend/analytics-service/go.mod` (`github.com/agrisompo/analytics-service`); `backend/auth-service/go.mod` (`github.com/agrisompo/auth-service`); `backend/customer-service/go.mod` (`github.com/agrisompo/customer-service`); `backend/gis-report-service/go.mod` (`github.com/agrisompo/gis-report-service`); `backend/shared/go.mod` (`github.com/agrisompo/shared`).

BACKEND_EXECUTABLES: `backend/analytics-service/cmd/main.go`; `backend/auth-service/cmd/main.go`; `backend/customer-service/cmd/main.go`; `backend/gis-report-service/cmd/main.go`. `backend/auth-service/generate_hash.go` is also `package main` but is a password-hash printing utility, not referenced by a Dockerfile or Compose service. `backend/analytics-service/analytics-service.exe` is a built executable artifact.

SHARED_MODULES: `backend/shared/config/env.go`; `backend/shared/database/connection.go`.

DATABASE_ASSETS: SQLite database `agri-insurance.db` plus `agri-insurance.db-wal`/`agri-insurance.db-shm`; root `database.sql` and `init.sql`; migrations `database/migrations/001_create_users.sql` through `010_customer_module_schema.sql`; seeds `database/seeds/customer_module_seed.sql`, `load_pune_data.sql`, `pune_extended_data.sql`, `test_data.sql`; `init-database.ps1`.

INFRASTRUCTURE_ASSETS: `docker-compose.yml`; four backend Dockerfiles under `backend/*/Dockerfile`; `frontend/Dockerfile`; `nginx/nginx.conf`, `nginx/conf.d/agrisompo.conf`, `nginx/mime.types`, `nginx/start-nginx.ps1`, `nginx/stop-nginx.ps1`; `.env`; `start-services.ps1`.

TEST_ASSETS: `backend/shared/database/connection_test.go`; root `test-proxy.js`, `test-proxy-manual.js`. No service-specific Go test source was found.

CI_CD_ASSETS: NOT VERIFIED. No `.github/workflows`, GitLab CI file, Azure pipeline, Jenkinsfile, or equivalent was found in the inspected repository tree.

Frontend inspection was limited to API consumers: `frontend/src/services/apiClient.ts`, `authService.ts`, `customerApi.ts`, `ClaimApi.ts`, `farmerApi.ts`, `notificationApi.ts`, `policyApi.ts`, `reportApi.ts`, `underwriterApi.ts`, and `gisService.ts`; frontend styling/static assets and dependency trees were excluded.

| File | Classification | Actual Responsibility | Important Symbols | Backend Relevance |
|---|---|---|---|---|
| backend/analytics-service/cmd/main.go | ENTRYPOINT, ROUTING | opens SQLite, wires analytics service/handler, registers routes and CORS | `main`, `corsMiddleware` | SERVICE-001 |
| backend/analytics-service/internal/config/database.go | CONFIGURATION, DATA_ACCESS | SQLite open/ping | `GetDatabase` | SERVICE-001 persistence |
| backend/analytics-service/internal/handlers/analytics_handler.go | HANDLER | dashboard/policy HTTP responses | `AnalyticsHandler`, `GetDashboard`, `GetPolicies` | SERVICE-001 routes |
| backend/analytics-service/internal/services/analytics_service.go | SERVICE, DATA_ACCESS | direct policy/farmer query and aggregation | `AnalyticsService`, `GetFilteredPolicies` | reads shared tables |
| backend/analytics-service/internal/models/policy.go | MODEL, DTO | analytics response/filter types | `PolicyFilter`, `DashboardResponse` | request/response shapes |
| backend/analytics-service/Dockerfile; go.mod; go.sum; README.md | INFRASTRUCTURE, DOCUMENTATION | build/module/documentation assets | module declaration | deployment/dependencies |
| backend/auth-service/cmd/main.go | ENTRYPOINT, ROUTING | config/DB/auth wiring, JWT route group, signal shutdown | `main`, `corsMiddleware` | SERVICE-002 |
| backend/auth-service/generate_hash.go | OTHER | standalone bcrypt hash printer | `main` | not Compose-wired |
| backend/auth-service/internal/config/config.go | CONFIGURATION | derives DB/JWT/port config | `Config`, `LoadConfig` | SERVICE-002 config |
| backend/auth-service/internal/middleware/jwt_middleware.go | MIDDLEWARE, AUTHENTICATION | validates Bearer JWT and sets Gin context claims | `JWTMiddleware` | protected logout |
| backend/auth-service/internal/handlers/auth_handler.go | HANDLER, AUTHENTICATION | login/OTP/token/logout HTTP operations | `AuthHandler` methods | SERVICE-002 routes |
| backend/auth-service/internal/services/auth_service.go | SERVICE, DATA_ACCESS, AUTHENTICATION | credentials, OTP, tokens, sessions | `AuthService`, `ValidateToken` | users/otps/refresh_tokens |
| backend/auth-service/internal/models/otp.go; token.go; user.go | MODEL, DTO | OTP, token and user/request types | `OTP`, `TokenClaims`, `User`, `LoginRequest` | auth data shapes |
| backend/auth-service/Dockerfile; go.mod; go.sum | INFRASTRUCTURE | service build/module assets | module declaration | deployment/dependencies |
| backend/customer-service/cmd/main.go | ENTRYPOINT, ROUTING | opens DB, static reports, CORS, customer/underwriter routes | `main`, `router.Static` | SERVICE-003 |
| backend/customer-service/internal/config/database.go | CONFIGURATION, DATA_ACCESS | opens SQLite from supplied path | `NewDB` | SERVICE-003 persistence |
| backend/customer-service/internal/handlers/claim_document_handler.go | HANDLER | upload/list claim document endpoints | `UploadDocument`, `GetDocuments` | claims/files |
| backend/customer-service/internal/handlers/claim_handler.go | HANDLER | claim query/create/withdraw/status endpoints | `ClaimHandler` | claims |
| backend/customer-service/internal/handlers/dashboard_handler.go | HANDLER | dashboard endpoint | `GetDashboard` | customer/underwriter dashboard |
| backend/customer-service/internal/handlers/farmer_handler.go | HANDLER | profile, plots, profile update endpoint | `GetProfile`, `GetLandPlots` | farmers |
| backend/customer-service/internal/handlers/notification_handler.go | HANDLER | notification query/read endpoints | `GetNotifications`, `MarkAsRead` | notifications |
| backend/customer-service/internal/handlers/policy_handler.go | HANDLER | customer/underwriter policy endpoints | `CreatePolicy`, `UpdatePolicy` | policies |
| backend/customer-service/internal/handlers/report_handler.go | HANDLER | farmer report listing endpoint | `GetReports` | reports |
| backend/customer-service/internal/services/claim_document_service.go | SERVICE, DATA_ACCESS | document metadata persistence and upload directory | `SaveDocument`, `EnsureUploadDirectory` | claim_documents/filesystem |
| backend/customer-service/internal/services/claim_service.go | SERVICE, DATA_ACCESS | direct claim and claim-document SQL | `CreateClaim`, `WithdrawClaim` | claims |
| backend/customer-service/internal/services/dashboard_services.go | SERVICE, DATA_ACCESS | dashboard aggregates | `GetDashboard` | policies/claims/etc. |
| backend/customer-service/internal/services/farmer_service.go | SERVICE, DATA_ACCESS | farmer/profile/plot SQL | `GetFarmerProfile`, `CreateProfileUpdateRequest` | farmers/plots |
| backend/customer-service/internal/services/notification_service.go | SERVICE, DATA_ACCESS | notification SQL | `GetNotifications`, `MarkAsRead` | notifications |
| backend/customer-service/internal/services/policy_service.go | SERVICE, DATA_ACCESS | policy/farmer/plot/change/cancel SQL | `GetPolicyByID`, `CreatePolicy` | policies |
| backend/customer-service/internal/services/report_service.go | SERVICE, DATA_ACCESS | reports by farmer SQL | `GetReportsByFarmer` | reports |
| backend/customer-service/internal/services/user_lookup.go | SERVICE, DATA_ACCESS | user-to-farmer lookup | `GetFarmerIDByUserID` | farmers |
| backend/customer-service/internal/models/cancellation_request.go; claim.go; claim_document.go; dashboard.go; farmer_profile.go; notification.go; policy.go; policy_change_request.go; report.go | MODEL, DTO | customer request/response and persisted data types | `CreateClaimRequest`, `ProfileUpdateRequest`, `CreatePolicyRequest` | SERVICE-003 shapes |
| backend/customer-service/Dockerfile; go.mod; go.sum; readme.md | INFRASTRUCTURE, DOCUMENTATION | build/module/documentation assets | module declaration | deployment/dependencies |
| backend/gis-report-service/cmd/main.go | ENTRYPOINT, ROUTING | opens DB, wires GIS/report handlers, CORS/routes | `main`, `corsMiddleware` | SERVICE-004 |
| backend/gis-report-service/internal/config/database.go | CONFIGURATION, DATA_ACCESS | SQLite open/ping | `GetDatabase` | SERVICE-004 persistence |
| backend/gis-report-service/internal/handlers/gis_handler.go | HANDLER | field GIS endpoints | `GISHandler`, `UpdateFieldCoordinates` | fields |
| backend/gis-report-service/internal/handlers/report_handler.go | HANDLER | PDF generation endpoints | `GenerateFilteredReport`, `GenerateDashboardReport` | reports |
| backend/gis-report-service/internal/services/gis_service.go | SERVICE, DATA_ACCESS | field/coordinate direct SQL | `GISService`, `GetFilteredFields` | land_plots/farmers |
| backend/gis-report-service/internal/services/report_service.go | SERVICE, INTEGRATION | invokes Node capture scripts and renders PDFs | `GenerateDashboardPDF`, `GenerateFilteredPDF` | filesystem/process integration |
| backend/gis-report-service/internal/models/field.go | MODEL, DTO | field/GeoJSON/report data types | `FieldResponse`, `FieldGeoJSON` | API shapes |
| backend/gis-report-service/Dockerfile; go.mod; go.sum; README.md | INFRASTRUCTURE, DOCUMENTATION | build/module/documentation assets | module declaration | deployment/dependencies |
| backend/shared/config/env.go | CONFIGURATION | dotenv discovery/loading and DB path resolution | `LoadEnvFile`, `GetDbPath` | used by services 001/002/004 |
| backend/shared/database/connection.go | DATA_ACCESS | SQLite/optional SpatiaLite pooled connection wrapper and pragmas | `NewConnection`, `Connection` | used by SERVICE-002 |
| backend/shared/database/connection_test.go | TEST | tests shared connection behavior | `TestNewConnection_Success` | shared test |
| database/migrations/001_create_users.sql–009_populate_coordinates.sql | MIGRATION | users, OTPs, tokens, farmers, plots, policies, reports, coordinate changes | table DDL/DML | baseline database schema |
| database/migrations/010_customer_module_schema.sql | MIGRATION | customer-module schema | claims, documents, requests, notifications | SERVICE-003 tables |
| database/seeds/customer_module_seed.sql; load_pune_data.sql; pune_extended_data.sql; test_data.sql | SEED | seed/load database data | SQL inserts/updates | local data population |
| docker-compose.yml | INFRASTRUCTURE | builds/runs four backend containers, frontend, Nginx; shared DB mount | `auth-service`, `customer-service`, `analytics-service`, `gis-service` | deployment topology |
| nginx/nginx.conf; nginx/conf.d/agrisompo.conf | INFRASTRUCTURE | reverse proxy/upstream routing | upstream and `location` blocks | HTTP ingress |
| init-database.ps1; start-services.ps1; nginx/start-nginx.ps1; nginx/stop-nginx.ps1 | INFRASTRUCTURE | database/service/proxy operational scripts | PowerShell scripts | local operations |
| README.md; README-docker.md; SETUP.md; # AgriSompo.md; CLAUDE.md; nginx/README.md | DOCUMENTATION | project and deployment documentation | N/A | contextual only |
