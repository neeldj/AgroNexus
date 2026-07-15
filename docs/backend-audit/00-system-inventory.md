# System Inventory

## 1. auth-service
* **Purpose**: Manages user authentication, token generation, refresh tokens, and OTP (2FA) validation.
* **Entry Point**: `cmd/main.go`
* **Port**: 8001 (proxied via Nginx at `/api/auth/`)
* **Routes**: Login, OTP Generation, OTP Verification, Token Refresh.
* **Dependencies**: `gin-gonic/gin`, `golang-jwt/jwt/v5`, `google/uuid`, `golang.org/x/crypto/bcrypt`.
* **Database Usage**: Accesses `users`, `otps`, `refresh_tokens` tables via SQLite.
* **Internal Service Dependencies**: Shared module (`github.com/agrisompo/shared`).
* **External Dependencies**: None.
* **Authentication Requirements**: Unprotected endpoints (Login, OTP generation/verification).
* **Authorization Requirements**: None.
* **Configuration Mechanism**: `.env` file and `config.go`.
* **Logging Mechanism**: Standard Go `log` package (unstructured).
* **Failure Handling**: Basic error returns and standard HTTP status codes. No central error handling.
* **Testing Status**: Basic unit testing present for database connection in shared package.

## 2. customer-service
* **Purpose**: Core domain logic for farmers, policies, claims, dashboards, and profile updates.
* **Entry Point**: `cmd/main.go`
* **Port**: 8004 (proxied via Nginx at `/api/customer/` and `/reports/`)
* **Routes**: `/farmers/*`, `/policies/*`, `/claims/*`, `/reports`, `/dashboard`, `/notifications`, underwriter routes `/api/underwriter/*`.
* **Dependencies**: `gin-gonic/gin`, `gin-contrib/cors`, `google/uuid`.
* **Database Usage**: Direct SQL access to `farmers`, `policies`, `claims`, `claim_documents`, `policy_change_requests`, `policy_cancellation_requests`, `profile_update_requests`, `notifications`.
* **Internal Service Dependencies**: Shared module.
* **External Dependencies**: None.
* **Authentication Requirements**: **CRITICAL FLAW** - Missing JWT middleware entirely on both customer and underwriter routes.
* **Authorization Requirements**: **CRITICAL FLAW** - No RBAC or BOLA/IDOR protection. Directly uses `farmerId` from query params.
* **Configuration Mechanism**: `.env` and `config.go`.
* **Logging Mechanism**: Standard Go `log` package.
* **Failure Handling**: Basic error returns.
* **Testing Status**: Missing service/handler layer tests.

## 3. analytics-service
* **Purpose**: Provides data aggregation and analytics for dashboards.
* **Entry Point**: `cmd/main.go`
* **Port**: 8082 (proxied via Nginx at `/api/analytics/`)
* **Routes**: `/api/analytics/*`
* **Dependencies**: `gin-gonic/gin`.
* **Database Usage**: Read-only SQLite queries for analytics.
* **Internal Service Dependencies**: Shared module.
* **External Dependencies**: None.
* **Authentication Requirements**: **CRITICAL FLAW** - Missing JWT middleware.
* **Authorization Requirements**: Missing.
* **Configuration Mechanism**: `.env` and `config.go`.
* **Logging Mechanism**: Standard Go `log`.
* **Failure Handling**: Basic.
* **Testing Status**: Missing.

## 4. gis-report-service
* **Purpose**: Handles geospatial land plot queries, SpatiaLite functions, and PDF report generation.
* **Entry Point**: `cmd/main.go`
* **Port**: 8083 (proxied via Nginx at `/api/gis/` and `/api/reports/`)
* **Routes**: GIS queries, PDF report endpoints.
* **Dependencies**: `gin-gonic/gin`, `jung-kurt/gofpdf`.
* **Database Usage**: Heavy `land_plots` and `reports` queries. Relies on SQLite SpatiaLite extension.
* **Internal Service Dependencies**: Shared module.
* **External Dependencies**: None.
* **Authentication Requirements**: **CRITICAL FLAW** - Missing JWT middleware.
* **Authorization Requirements**: Missing.
* **Configuration Mechanism**: `.env` and `config.go`.
* **Logging Mechanism**: Standard Go `log`.
* **Failure Handling**: Basic.
* **Testing Status**: Missing.

## 5. shared (Library)
* **Purpose**: Centralized database connection, SpatiaLite loading, and configuration models.
* **Database Usage**: Initiates `*sql.DB` with pragmas for WAL mode, foreign keys, and max open connections.
* **Testing Status**: Includes `connection_test.go` with transaction and concurrent access testing.
