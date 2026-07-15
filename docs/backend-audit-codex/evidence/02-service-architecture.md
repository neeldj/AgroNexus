# Pass 1 Service Architecture

## Executable reconstruction

SERVICE_ID: SERVICE-001

SERVICE_NAME: analytics-service
ENTRYPOINT: `backend/analytics-service/cmd/main.go`
GO_MODULE: `github.com/agrisompo/analytics-service` (`backend/analytics-service/go.mod`)
LISTEN_ADDRESS: `:<ANALYTICS_SERVICE_PORT>`
PORT: `8082` default
ROUTER: Gin `gin.Default()`
DATABASE_ACCESS: `internal/config.GetDatabase` → `sql.Open("sqlite3", dbPath)` and `Ping`; direct SQL in `AnalyticsService`
DATABASE_FILE_OR_DSN: `DB_PATH`, default `agri-insurance.db`, resolved by `backend/shared/config/env.go:GetDbPath`
SHARED_PACKAGES: `github.com/agrisompo/shared/config`
INTERNAL_NETWORK_DEPENDENCIES: NOT VERIFIED (no HTTP client call found in service source)
EXTERNAL_DEPENDENCIES: SQLite driver; Gin
AUTHENTICATION_MIDDLEWARE: NONE
AUTHORIZATION_MECHANISM: NONE
LOGGING_MECHANISM: standard `log`; Gin default logger
CONFIGURATION_MECHANISM: `.env` search/load and environment variables via shared config
HEALTH_ENDPOINT: `GET /health`
GRACEFUL_SHUTDOWN: NOT VERIFIED (`router.Run`)
BACKGROUND_GOROUTINES: NONE FOUND
PURPOSE: policy dashboard, filtering, overview, and policy detail reads.

SERVICE_ID: SERVICE-002

SERVICE_NAME: auth-service
ENTRYPOINT: `backend/auth-service/cmd/main.go`
GO_MODULE: `github.com/agrisompo/auth-service` (`backend/auth-service/go.mod`)
LISTEN_ADDRESS: `:<AUTH_SERVICE_PORT>`
PORT: `8001` default
ROUTER: Gin `gin.Default()` hosted by `http.Server`
DATABASE_ACCESS: `shared/database.NewConnection(database.DefaultConfig(cfg.DBPath))`; `AuthService` direct SQL
DATABASE_FILE_OR_DSN: `DB_PATH`, default `agri-insurance.db`
SHARED_PACKAGES: `github.com/agrisompo/shared/config`, `github.com/agrisompo/shared/database`
INTERNAL_NETWORK_DEPENDENCIES: NOT VERIFIED
EXTERNAL_DEPENDENCIES: SQLite driver, Gin, JWT/bcrypt packages
AUTHENTICATION_MIDDLEWARE: `middleware.JWTMiddleware(authService)` on protected `/api/auth` group only
AUTHORIZATION_MECHANISM: validated JWT; no role check registered
LOGGING_MECHANISM: standard `log`; Gin default logger plus explicit `gin.Logger()`
CONFIGURATION_MECHANISM: `config.LoadConfig`, shared `.env`/environment lookup
HEALTH_ENDPOINT: `GET /health`
GRACEFUL_SHUTDOWN: signal wait then `server.Close()`
BACKGROUND_GOROUTINES: server `ListenAndServe` goroutine
PURPOSE: password/OTP authentication, JWT creation/validation, refresh-token session invalidation.

SERVICE_ID: SERVICE-003

SERVICE_NAME: customer-service
ENTRYPOINT: `backend/customer-service/cmd/main.go`
GO_MODULE: `github.com/agrisompo/customer-service` (`backend/customer-service/go.mod`)
LISTEN_ADDRESS: `:8004`
PORT: `8004`
ROUTER: Gin `gin.Default()`
DATABASE_ACCESS: `internal/config.NewDB("../../agri-insurance.db")` → SQLite; direct SQL in services
DATABASE_FILE_OR_DSN: literal relative path `../../agri-insurance.db` in entrypoint
SHARED_PACKAGES: NONE
INTERNAL_NETWORK_DEPENDENCIES: NOT VERIFIED
EXTERNAL_DEPENDENCIES: SQLite driver, Gin, gin-contrib/cors
AUTHENTICATION_MIDDLEWARE: NONE
AUTHORIZATION_MECHANISM: NONE
LOGGING_MECHANISM: Gin default logger
CONFIGURATION_MECHANISM: literal DB path and port in entrypoint
HEALTH_ENDPOINT: NOT VERIFIED (no registered `/health` route)
GRACEFUL_SHUTDOWN: NOT VERIFIED (`router.Run`)
BACKGROUND_GOROUTINES: NONE FOUND
PURPOSE: customer, underwriter, claims, policy, notification, report metadata, file-upload, and static-report APIs.

SERVICE_ID: SERVICE-004

SERVICE_NAME: gis-report-service
ENTRYPOINT: `backend/gis-report-service/cmd/main.go`
GO_MODULE: `github.com/agrisompo/gis-report-service` (`backend/gis-report-service/go.mod`)
LISTEN_ADDRESS: `:<GIS_SERVICE_PORT>`
PORT: `8083` default
ROUTER: Gin `gin.Default()`
DATABASE_ACCESS: `internal/config.GetDatabase` → SQLite; direct SQL in `GISService`
DATABASE_FILE_OR_DSN: `DB_PATH`, default `agri-insurance.db`, resolved by shared config
SHARED_PACKAGES: `github.com/agrisompo/shared/config`
INTERNAL_NETWORK_DEPENDENCIES: invokes local `node ../../frontend/scripts/capture-*.cjs` child processes for PDF generation; no HTTP service client found
EXTERNAL_DEPENDENCIES: SQLite driver, Gin, gofpdf, Node executable at runtime for report capture
AUTHENTICATION_MIDDLEWARE: NONE
AUTHORIZATION_MECHANISM: NONE; report handlers read but do not validate `Authorization`
LOGGING_MECHANISM: standard `log`; Gin default logger
CONFIGURATION_MECHANISM: shared `.env`/environment lookup
HEALTH_ENDPOINT: `GET /health`
GRACEFUL_SHUTDOWN: NOT VERIFIED (`router.Run`)
BACKGROUND_GOROUTINES: NONE FOUND
PURPOSE: field GIS reads/coordinate updates and PDF report generation.

## Architecture evidence and classification

1. Independently running processes: YES. Each service has a separate Go module, `cmd/main.go`, port, and Dockerfile. `docker-compose.yml` defines four separate backend containers.
2. Network communication between services: NOT VERIFIED. No backend HTTP/RPC client is present in inspected source. Nginx is an ingress proxy, not evidence of service-to-service calls.
3. Shared database: YES. `docker-compose.yml` bind-mounts `./agri-insurance.db` into every backend container; all source entrypoints open SQLite at that file/path.
4. Shared tables: YES. `policies`, `farmers`, and `land_plots` are read by multiple services; customer writes policies/claims and analytics/GIS read overlapping policy/farmer/plot data.
5. Separated data ownership: NO CODE-ENFORCED SEPARATION FOUND. Direct SQL against shared tables occurs in multiple service modules.
6. Coordinated deployment: YES in supplied Compose topology: one `docker-compose.yml` mounts one database and Nginx depends on all four services. Independently runnable source artifacts also exist.
7. Independent deployment artifacts: YES: four service Dockerfiles and four Compose service definitions.
8. Stateless: PARTIAL. Source keeps no in-process domain session store, but services depend on shared SQLite state; customer/GIS write local filesystem reports/uploads.
9. Service discovery: NOT VERIFIED. Compose names containers; no discovery client/registry is present.
10. Best architecture classification: MULTIPLE BACKEND SERVICES. Evidence supports separate runnable processes and artifacts, but a shared SQLite database/table access and absence of observed service-to-service networking do not support classifying them as microservices.

## Representative request flows

REQUEST_FLOW-001

ROUTE_ID: ROUTE-007
REQUEST_ENTRY: `POST /api/auth/login`
MIDDLEWARE_CHAIN: Gin default logger/recovery → CORS
HANDLER: `AuthHandler.Login`
SERVICE_OR_USE_CASE: `AuthService.AuthenticateUser` then `GenerateOTP`
DATA_ACCESS: direct `database/sql` calls in `auth_service.go`
DATABASE_OPERATION: read `users`; insert/update `otps`
IDENTITY_PROPAGATION: body email/password; authenticated `User` supplies ID/email to OTP creation
AUTHORIZATION_POINT: credential comparison in `AuthenticateUser`
ERROR_PROPAGATION: service errors become 401 or 500 JSON
RESPONSE_CONSTRUCTION: `models.LoginResponse` JSON.

REQUEST_FLOW-002

ROUTE_ID: ROUTE-011
REQUEST_ENTRY: `POST /api/auth/logout`
MIDDLEWARE_CHAIN: Gin default → CORS → `JWTMiddleware`
HANDLER: `AuthHandler.Logout`
SERVICE_OR_USE_CASE: `AuthService.InvalidateSession`
DATA_ACCESS: direct SQL
DATABASE_OPERATION: update `refresh_tokens` for context `user_id`
IDENTITY_PROPAGATION: JWT claims → Gin context keys `user_id`, `email`, `role`; handler uses `user_id`
AUTHORIZATION_POINT: JWT middleware validation
ERROR_PROPAGATION: service error → 500 JSON
RESPONSE_CONSTRUCTION: success message JSON.

REQUEST_FLOW-003

ROUTE_ID: ROUTE-022
REQUEST_ENTRY: `POST /api/customer/claims`
MIDDLEWARE_CHAIN: Gin default → CORS
HANDLER: `ClaimHandler.CreateClaim`
SERVICE_OR_USE_CASE: `ClaimService.CreateClaim`
DATA_ACCESS: direct SQL in `claim_service.go`
DATABASE_OPERATION: insert `claims`
IDENTITY_PROPAGATION: `CreateClaimRequest` body carries request fields; no authenticated identity
AUTHORIZATION_POINT: NONE
ERROR_PROPAGATION: bind error → 400; service error → 500
RESPONSE_CONSTRUCTION: 201 message JSON.

REQUEST_FLOW-004

ROUTE_ID: ROUTE-004
REQUEST_ENTRY: `GET /api/policies/:id`
MIDDLEWARE_CHAIN: Gin default → CORS
HANDLER: `AnalyticsHandler.GetPolicyByID`
SERVICE_OR_USE_CASE: `AnalyticsService.GetPolicyByID`
DATA_ACCESS: direct SQL in `analytics_service.go`
DATABASE_OPERATION: select policy joined with farmer
IDENTITY_PROPAGATION: policy ID path parameter
AUTHORIZATION_POINT: NONE
ERROR_PROPAGATION: not-found service error → 404; other error → 500
RESPONSE_CONSTRUCTION: policy JSON.

REQUEST_FLOW-005

ROUTE_ID: ROUTE-045
REQUEST_ENTRY: `POST /api/fields/:id/coordinates`
MIDDLEWARE_CHAIN: Gin default → CORS
HANDLER: `GISHandler.UpdateFieldCoordinates`
SERVICE_OR_USE_CASE: `GISService.UpdateFieldCoordinates`
DATA_ACCESS: direct SQL
DATABASE_OPERATION: update `land_plots.coordinates` using marshaled request coordinates and path ID
IDENTITY_PROPAGATION: path field ID and JSON coordinates; no authenticated identity
AUTHORIZATION_POINT: NONE
ERROR_PROPAGATION: bind error → 400; absent affected row → 404; other error → 500
RESPONSE_CONSTRUCTION: success message JSON.

REQUEST_FLOW-006

ROUTE_ID: ROUTE-047
REQUEST_ENTRY: `POST /api/reports/filter`
MIDDLEWARE_CHAIN: Gin default → CORS
HANDLER: `ReportHandler.GenerateFilteredReport`
SERVICE_OR_USE_CASE: `GISService.GetFilteredFields` then `ReportService.GenerateFilteredPDF`
DATA_ACCESS: SQL reads in `GISService`; `exec.Command` invokes `frontend/scripts/capture-map.cjs`; gofpdf writes a report file
DATABASE_OPERATION: select `land_plots` joined with `farmers`; write `reports/filtered_report.pdf` filesystem artifact
IDENTITY_PROPAGATION: request body filters and unvalidated Authorization header are forwarded to the Node command
AUTHORIZATION_POINT: NONE
ERROR_PROPAGATION: bind/service/PDF errors → 400/500 JSON
RESPONSE_CONSTRUCTION: `c.FileAttachment` streams generated PDF.
