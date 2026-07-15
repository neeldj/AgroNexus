# AgriSompo — Comprehensive Project Documentation

## Overview

Agricultural Insurance GIS Platform. A full-stack web application for managing agricultural insurance policies with GIS visualization, analytics, customer portal, and underwriter workflow.

- **Frontend:** React 18 + TypeScript + Vite (Port 3000)
- **Backend:** Go microservices (Gin framework)
- **Database:** SQLite (single file: `agri-insurance.db`)

---

## 1. Architecture
                              Frontend (Vite, React 18, TS)
                              Port 3000 (dev server)
                                   |
      +----------------------------+----------------------------+
      |                            |                            |
authService.ts              customerApi.ts              gisService.ts
baseURL: :8001              baseURL: :8004/api/customer  baseURL: :8083
                             underwriterApi.ts
                             baseURL: :8004/api/underwriter
                                   |
      +----------------------------+----------------------------+
      |                            |                            |
Auth Service Customer Service GIS Report Service Port :8001 Port :8004 Port :8083 (Gin + JWT) (Gin + SQLite) (Gin + SQLite) | Analytics Service Port :8082 | (Gin + SQLite) SQLite Database (agri-insurance.db)


### Service Ports

| Service | Port | Function |
|---------|------|----------|
| Auth Service | 8001 | Login, OTP, JWT, token validation |
| Analytics Service | 8082 | Dashboard metrics, policy lists |
| GIS Report Service | 8083 | Field boundaries, GeoJSON, coordinates |
| Customer Service | 8004 | Customer portal & underwriter portal APIs |
| Frontend (Vite) | 3000 | React SPA |

### Go Module Names

| Service | Module Path | go.mod Location |
|---------|-------------|-----------------|
| Auth Service | `github.com/agrisompo/auth-service` | `backend/auth-service/go.mod` |
| Analytics Service | `github.com/agrisompo/analytics-service` | `backend/analytics-service/go.mod` |
| GIS Report Service | `github.com/agrisompo/gis-report-service` | `backend/gis-report-service/go.mod` |
| Customer Service | `github.com/agrisompo/customer-service` | `backend/customer-service/go.mod` |
| Shared Library | `github.com/agrisompo/shared` | `backend/shared/go.mod` |

All target Go 1.25.0. Auth, Analytics, GIS services use `replace github.com/agrisompo/shared => ../shared`. Customer service is standalone (no shared dependency).

---

## 2. Frontend Architecture

### Configuration

**File:** `frontend/vite.config.ts`
- Port: 3000
- No proxy configured (frontend calls backend services directly by port)

**File:** `frontend/src/main.tsx`
- Wraps app in: `ThemeProvider` (MUI green theme), `CssBaseline`, `QueryClientProvider` (React Query with 60s stale time, 1 retry)

### Route Structure (React Router v6)

**`frontend/src/App.tsx`** — Wrapped in `<AuthProvider>` → `<Router>`

#### Public Route
| Path | Component |
|------|-----------|
| `/login` | `LoginPage` |

#### Protected Routes (under `<ProtectedRoute> → <Layout>`)
| Path | Component | Notes |
|------|-----------|-------|
| `/` | Redirect → `/dashboard` | |
| `/dashboard` | `HomePage` | Analytics dashboard |
| `/dashboard/gis` | `GISDashboard` | Map view |

#### Customer Portal (under `<ProtectedRoute> → <CustomerLayout>`)
| Path | Component |
|------|-----------|
| `/customer/dashboard` | `CustomerDashboard` |
| `/customer/policies` | `PoliciesPage` |
| `/customer/policies/:id` | `PolicyDetailsPage` |
| `/customer/claims` | `ClaimsPage` |
| `/customer/claims/new` | `CreateClaimPage` |
| `/customer/claims/:id` | `ClaimDetailsPage` |
| `/customer/reports` | `ReportsPage` |
| `/customer/notifications` | `NotificationPage` |
| `/customer/profile` | `ProfilePage` |

#### Underwriter Portal (under `<ProtectedRoute> → <UnderwriterLayout>`)
| Path | Component |
|------|-----------|
| `/underwriter/dashboard` | `UnderwriterDashboard` |
| `/underwriter/policies` | `PolicyManagementPage` |
| `/underwriter/policies/create` | `CreatePolicyPage` |
| `/underwriter/policies/edit/:id` | `EditPolicyPage` |
| `/underwriter/claims` | `ClaimReviewPage` |

### Frontend Services & Base URLs

| File | Export | baseURL | Purpose |
|------|--------|---------|---------|
| `apiClient.ts` | `apiClient` | `http://localhost:8001` | Axios instance with JWT interceptor + auto-refresh |
| `authService.ts` | `authService` | (uses apiClient) | `login()`, `verifyOTP()`, `logout()` |
| `customerApi.ts` | `customerApi` | `http://localhost:8004/api/customer` | Customer portal API client |
| `underwriterApi.ts` | `underwriterApi` | `http://localhost:8004/api/underwriter` | Underwriter portal API client |
| `gisService.ts` | `gisService` | `http://localhost:8083` | `getFields()`, `getFieldsGeoJSON()` |
| `ClaimApi.ts` | Named functions | (uses customerApi) | Claim CRUD |
| `farmerApi.ts` | Named functions | (uses customerApi) | Farmer profile |
| `policyApi.ts` | Named functions | (uses customerApi) | Policy queries |
| `reportApi.ts` | Named functions | (uses customerApi) | Report download |
| `notificationApi.ts` | Named functions | (uses customerApi) | Notifications |

### Auth Flow

1. User enters email/password → `POST /api/auth/login` → Server validates credentials, generates 6-digit OTP, logs to console
2. User enters OTP → `POST /api/auth/verify-otp` → Server validates OTP, returns JWT + refresh token
3. Frontend stores tokens via `tokenManager.ts` (localStorage)
4. `apiClient` interceptor attaches `Authorization: Bearer <token>` to all requests
5. On 401, interceptor auto-refreshes via `POST /api/auth/refresh`
6. Role-based redirect: admin → `/dashboard`, underwriter → `/underwriter/dashboard`, customer → `/customer/dashboard`

### Auth Context (`useAuth.tsx`)

Provides: `accessToken`, `refreshToken`, `isAuthenticated`, `role`, `completeLogin(tokens)`, `logoutLocal()`

### Frontend Dependencies (package.json)

**Runtime:** `react 18`, `react-router-dom 6`, `@mui/material 5`, `@mui/icons-material`, `@tanstack/react-query 5`, `axios`, `leaflet 1.9`, `react-leaflet 4`, `recharts 3`, `chart.js 4`, `zod 3`, `framer-motion`, `jspdf`, `html2canvas`, `react-countup`, `react-icons`

**Dev:** `typescript 5`, `vite 5`, `@vitejs/plugin-react`

---

## 3. Backend Services — Full API Reference

### Auth Service (`:8001`)

| Method | Path | Handler | Auth |
|--------|------|---------|------|
| POST | `/api/auth/login` | `AuthHandler.Login` | None |
| POST | `/api/auth/verify-otp` | `AuthHandler.VerifyOTP` | None |
| POST | `/api/auth/refresh` | `AuthHandler.RefreshToken` | None |
| GET | `/api/auth/validate` | `AuthHandler.ValidateToken` | None |
| POST | `/api/auth/logout` | `AuthHandler.Logout` | JWT |
| GET | `/health` | `AuthHandler.Health` | None |

### Analytics Service (`:8082`)

| Method | Path | Handler | Auth |
|--------|------|---------|------|
| GET | `/health` | `analyticsHandler.Health` | None |
| GET | `/api/dashboard` | `analyticsHandler.GetDashboard` | None |
| GET | `/api/policies` | `analyticsHandler.GetPolicies` | None |
| GET | `/api/policies/:id` | `analyticsHandler.GetPolicyByID` | None |
| GET | `/api/overview` | `analyticsHandler.GetOverview` | None |
| GET | `/api/filter-options` | `analyticsHandler.GetFilterOptions` | None |

### GIS Report Service (`:8083`)

| Method | Path | Handler | Auth |
|--------|------|---------|------|
| GET | `/health` | `gisHandler.Health` | None |
| GET | `/api/fields` | `gisHandler.GetAllFields` | None |
| GET | `/api/fields/farmer/:farmerID` | `gisHandler.GetFieldsByFarmer` | None |
| GET | `/api/fields/district/:district` | `gisHandler.GetFieldsByDistrict` | None |
| GET | `/api/fields/geojson` | `gisHandler.GetFieldsAsGeoJSON` | None |
| POST | `/api/fields/:id/coordinates` | `gisHandler.UpdateFieldCoordinates` | None |

### Customer Service (`:8004`)

Serves static files from `./reports` at `/reports`

#### Customer Routes (`/api/customer`)

| Method | Path | Handler |
|--------|------|---------|
| GET | `/farmers/:id` | `farmerHandler.GetProfile` |
| POST | `/farmers/profile-update` | `farmerHandler.UpdateProfileRequest` |
| GET | `/farmers/:id/plots` | `farmerHandler.GetLandPlots` |
| GET | `/policies` | `policyHandler.GetPolicies` |
| GET | `/policies/:id` | `policyHandler.GetPolicy` |
| POST | `/policies/:id/change-request` | `policyHandler.CreateChangeRequest` |
| POST | `/policies/:id/cancel-request` | `policyHandler.CreateCancellationRequest` |
| GET | `/claims` | `claimHandler.GetClaims` |
| GET | `/claims/:id` | `claimHandler.GetClaim` |
| POST | `/claims` | `claimHandler.CreateClaim` |
| PUT | `/claims/:id/withdraw` | `claimHandler.WithdrawClaim` |
| GET | `/claims/:id/documents` | `claimDocumentHandler.GetDocuments` |
| POST | `/claims/:id/documents` | `claimDocumentHandler.UploadDocument` |
| GET | `/notifications` | `notificationHandler.GetNotifications` |
| GET | `/notifications/unread-count` | `notificationHandler.GetUnreadCount` |
| PUT | `/notifications/:id/read` | `notificationHandler.MarkAsRead` |
| GET | `/reports` | `reportHandler.GetReports` |
| GET | `/dashboard` | `dashboardHandler.GetDashboard` |

#### Underwriter Routes (`/api/underwriter`)

| Method | Path | Handler |
|--------|------|---------|
| GET | `/policies` | `policyHandler.GetAllPolicies` |
| POST | `/policies` | `policyHandler.CreatePolicy` |
| GET | `/policies/:id` | `policyHandler.GetPolicy` |
| PUT | `/policies/:id` | `policyHandler.UpdatePolicy` |
| GET | `/claims` | `claimHandler.GetAllClaims` |
| PUT | `/claims/:id/status` | `claimHandler.UpdateClaimStatus` |
| GET | `/farmers` | `policyHandler.GetAllFarmers` |
| GET | `/farmers/:id/plots` | `policyHandler.GetPlotsByFarmer` |
| GET | `/dashboard` | `dashboardHandler.GetDashboard` |

---

## 4. Database Schema

### Entity Relationship
users ──→ otps users ──→ refresh_tokens users ──→ reports (generated_by)

farmers ──→ land_plots land_plots ──→ policies land_plots ──→ reports (land_plot_id)

policies ──→ claims policies ──→ policy_change_requests policies ──→ policy_cancellation_requests

claims ──→ claim_documents farmers ──→ profile_update_requests farmers ──→ notifications


### Tables

#### `users`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| email | TEXT | NOT NULL, UNIQUE |
| password_hash | TEXT | NOT NULL |
| role | TEXT | NOT NULL, CHECK(admin, underwriter, customer) |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `otps`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| user_id | TEXT | NOT NULL, FK → users(id) CASCADE |
| code | TEXT | NOT NULL |
| expires_at | DATETIME | NOT NULL |
| used | BOOLEAN | DEFAULT 0 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `refresh_tokens`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| user_id | TEXT | NOT NULL, FK → users(id) CASCADE |
| token | TEXT | NOT NULL, UNIQUE |
| expires_at | DATETIME | NOT NULL |
| revoked | BOOLEAN | DEFAULT 0 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `farmers`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| name | TEXT | NOT NULL |
| email | TEXT | nullable |
| phone | TEXT | nullable |
| address | TEXT | nullable |
| village | TEXT | NOT NULL |
| district | TEXT | NOT NULL |
| state | TEXT | nullable |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `land_plots`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| farmer_id | TEXT | NOT NULL, FK → farmers(id) CASCADE |
| survey_number | TEXT | NOT NULL |
| village | TEXT | NOT NULL |
| district | TEXT | NOT NULL |
| geometry | TEXT | NOT NULL (GeoJSON) |
| acreage_ha | REAL | NOT NULL |
| crop_type | TEXT | nullable |
| coordinates | TEXT | nullable (added by migration 008) |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

Unique: `(survey_number, village, district)`

#### `policies`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| farmer_id | TEXT | NOT NULL, FK → farmers(id) CASCADE |
| land_plot_id | TEXT | NOT NULL, FK → land_plots(id) CASCADE |
| policy_number | TEXT | NOT NULL, UNIQUE |
| crop_type | TEXT | NOT NULL |
| plan_type | TEXT | NOT NULL, CHECK(YP, HIP-W, RP, RA, YA) |
| coverage_level | TEXT | NOT NULL |
| insurance_options | TEXT | nullable |
| agency_name | TEXT | nullable |
| agent_name | TEXT | nullable |
| start_date | DATETIME | NOT NULL |
| end_date | DATETIME | NOT NULL |
| premium_amount | REAL | NOT NULL, CHECK(> 0) |
| coverage_amount | REAL | NOT NULL, CHECK(> 0) |
| status | TEXT | NOT NULL, CHECK(Accepted, Estimates & Binders, Open Changes, Cancelled) |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

Check: `end_date > start_date`

#### `reports`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| land_plot_id | TEXT | NOT NULL, FK → land_plots(id) CASCADE |
| file_path | TEXT | NOT NULL |
| generated_by | TEXT | NOT NULL, FK → users(id) SET NULL |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `claims`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| policy_id | TEXT | NOT NULL, FK → policies(id) CASCADE |
| loss_type | TEXT | NOT NULL |
| description | TEXT | NOT NULL |
| estimated_loss | REAL | NOT NULL |
| status | TEXT | DEFAULT 'Submitted', CHECK(Submitted, Under Review, Survey Assigned, Field Verification, Approved, Rejected, Paid, Withdrawn) |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `claim_documents`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| claim_id | TEXT | NOT NULL, FK → claims(id) CASCADE |
| file_name | TEXT | NOT NULL |
| file_path | TEXT | NOT NULL |
| uploaded_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `policy_change_requests`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| policy_id | TEXT | NOT NULL, FK → policies(id) CASCADE |
| request_type | TEXT | NOT NULL |
| current_value | TEXT | nullable |
| requested_value | TEXT | nullable |
| reason | TEXT | NOT NULL |
| status | TEXT | DEFAULT 'Pending', CHECK(Pending, Approved, Rejected) |
| reviewed_by | TEXT | nullable |
| review_comments | TEXT | nullable |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `policy_cancellation_requests`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| policy_id | TEXT | NOT NULL, FK → policies(id) CASCADE |
| reason | TEXT | NOT NULL |
| status | TEXT | DEFAULT 'Pending', CHECK(Pending, Approved, Rejected) |
| reviewed_by | TEXT | nullable |
| review_comments | TEXT | nullable |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `profile_update_requests`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| farmer_id | TEXT | NOT NULL, FK → farmers(id) CASCADE |
| field_name | TEXT | NOT NULL |
| current_value | TEXT | nullable |
| requested_value | TEXT | nullable |
| reason | TEXT | nullable |
| status | TEXT | DEFAULT 'Pending', CHECK(Pending, Approved, Rejected) |
| reviewed_by | TEXT | nullable |
| review_comments | TEXT | nullable |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |
| updated_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

#### `notifications`
| Column | Type | Constraints |
|--------|------|-------------|
| id | TEXT | PK |
| farmer_id | TEXT | NOT NULL, FK → farmers(id) CASCADE |
| title | TEXT | NOT NULL |
| message | TEXT | NOT NULL |
| is_read | BOOLEAN | DEFAULT 0 |
| created_at | DATETIME | DEFAULT CURRENT_TIMESTAMP |

### Migrations (applied in order)

1. `001_create_users.sql` — users table
2. `002_create_otps.sql` — otps table
3. `003_create_refresh_tokens.sql` — refresh_tokens table
4. `004_create_farmers.sql` — farmers table
5. `005_create_land_plots.sql` — land_plots table
6. `006_create_policies.sql` — policies table
7. `007_create_reports.sql` — reports table
8. `008_add_coordinates_to_land_plots.sql` — adds `coordinates` column to land_plots
9. `009_populate_coordinates.sql` — populates coordinates for plots 001-011
10. `010_customer_module_schema.sql` — claims, claim_documents, policy_change_requests, policy_cancellation_requests, profile_update_requests, notifications tables + triggers

---

## 5. Database Seeding

### Seed files (loaded in order by `init-db.ps1`)

1. **`test_data.sql`** — Core demo data
   - 2 users (admin + underwriter)
   - 22 farmers in Pune district
   - 30 land plots with GeoJSON geometry
   - 38 policies (22 Accepted, 4 Estimates & Binders, 2 Open Changes, 10 Cancelled)
   - Crops: Wheat, Sugarcane, Onion, Cotton, Soybean, Rice, Vegetables, Grapes, Strawberry, Peanuts

2. **`customer_module_seed.sql`** — Customer portal demo data (for farmer-001, Rajesh Patil)
   - 3 policies (PMFBY-2026-0001, PMFBY-2026-0002, PMFBY-2025-0015)
   - 6 claims (Approved, Under Review, Submitted, Survey Assigned, Paid, Rejected)
   - 12 claim documents
   - 10 notifications
   - 4 policy change requests
   - 3 policy cancellation requests
   - 3 profile update requests

### Other seed files (standalone, not auto-loaded)

- `load_pune_data.sql` — 15 farmers, 30 plots, 45 policies
- `pune_extended_data.sql` — Extended Pune data

---

## 6. Environment Configuration (`.env`)
DB_PATH=agri-insurance.db AUTH_SERVICE_PORT=8001 ANALYTICS_SERVICE_PORT=8082 GIS_SERVICE_PORT=8083 FRONTEND_PORT=3000 JWT_SECRET=agrisompo-platform-secret-key-minimum-256-bits-length-required GIN_MODE=debug LOG_LEVEL=info


### How DB path resolution works

`backend/shared/config/env.go` → `GetDbPath()`:
1. Read `DB_PATH` env var (from `.env` file)
2. If relative, prepend project root (found by walking up from CWD looking for `.env`)
3. Returns absolute path

Project root detection: walks up directory tree from CWD until it finds `.env` file.

---

## 7. Key Backend Internal Packages

### Auth Service (`backend/auth-service/internal/`)
- `config/config.go` — LoadConfig() reads env vars
- `handlers/auth_handler.go` — Login, VerifyOTP, RefreshToken, Logout, ValidateToken handlers
- `services/auth_service.go` — AuthenticateUser, GenerateOTP, VerifyOTP, GenerateTokenPair
- `models/user.go`, `models/otp.go`, `models/token.go` — data models
- `middleware/jwt_middleware.go` — JWT validation middleware

### Analytics Service (`backend/analytics-service/internal/`)
- `handlers/analytics_handler.go` — GetDashboard, GetPolicies, GetPolicyByID, GetOverview, GetFilterOptions
- `services/` — business logic
- `config/database.go` — opens SQLite connection

### GIS Report Service (`backend/gis-report-service/internal/`)
- `handlers/gis_handler.go` — GetAllFields, GetFieldsByFarmer, GetFieldsByDistrict, GetFieldsAsGeoJSON, UpdateFieldCoordinates
- `config/database.go` — opens SQLite connection

### Customer Service (`backend/customer-service/internal/`)
- `handlers/` — dashboardHandler, claimHandler, claimDocumentHandler, farmerHandler, notificationHandler, policyHandler, reportHandler
- `services/` — ReportService, PolicyService, FarmerService, NotificationService, ClaimService, DashboardService, ClaimDocumentService
- `config/database.go` — NewDB() opens SQLite

---

## 8. Startup Scripts & How to Run

### Available Scripts (from project root)

| Script | Purpose |
|--------|---------|
| `start-services.ps1` | Opens 5 terminal windows for all services |
| `start-all-services.bat` | Same as above, CMD version |
| `init-db.ps1` | Initialize/reset database |
| `database/init.ps1` | Core DB init (migrations + seeds) |

### Quick Start

```powershell
# 1. Initialize database (first time or after -Clean)
.\init-db.ps1

# 2. Start all services
.\start-services.ps1
How start-services.ps1 works
Launches separate PowerShell windows for each service with Set-Location to each service directory:

Auth Service: cd backend\auth-service && go run cmd/main.go → :8001
Customer/Underwriter Service: cd backend\customer-service && go run cmd/main.go → :8004
Analytics Service: cd backend\analytics-service && go run cmd/main.go → :8082
GIS Service: cd backend\gis-report-service && go run cmd/main.go → :8083
Frontend: cd frontend && npm run dev → :3000
Manual Start (separate terminals)
# Terminal 1
cd backend\auth-service && go run cmd/main.go

# Terminal 2
cd backend\analytics-service && go run cmd/main.go

# Terminal 3
cd backend\gis-report-service && go run cmd/main.go

# Terminal 4
cd backend\customer-service && go run cmd/main.go

# Terminal 5
cd frontend && npm run dev
Login Credentials
Role	Email	Password
Admin	admin@test.com	admin123
Underwriter	underwriter@test.com	underwriter123
OTP is logged to the Auth Service console window (not emailed).

9. Key Files & Locations
Configuration
.env — All environment variables
backend/shared/config/env.go — Centralized env loader
frontend/vite.config.ts — Vite dev server config
Database
agri-insurance.db — SQLite database file (at project root)
database/migrations/ — 10 SQL migration files (001-010)
database/seeds/ — Seed data (test_data.sql, customer_module_seed.sql, etc.)
database/init.ps1 — Database initialization script
Scripts
start-services.ps1 — Multi-service launcher (PowerShell)
start-all-services.bat — Multi-service launcher (CMD)
init-db.ps1 — Quick database init wrapper
Documentation
docs/requirements.md — Requirements specification
docs/design.md — Design document
docs/tasks.md — Implementation task list
SETUP.md — Setup guide
README.md — Project overview
Frontend Source
frontend/src/App.tsx — Route definitions
frontend/src/main.tsx — Entry point with providers
frontend/src/hooks/useAuth.tsx — Auth context
frontend/src/services/ — API clients (apiClient, authService, customerApi, etc.)
frontend/src/components/ — UI components (auth, customer, dashboard, underwriter)
frontend/src/types/ — TypeScript type definitions
frontend/src/utils/tokenManager.ts — JWT token storage
Backend Source
backend/auth-service/cmd/main.go — Auth service entry point
backend/analytics-service/cmd/main.go — Analytics service entry point
backend/gis-report-service/cmd/main.go — GIS service entry point
backend/customer-service/cmd/main.go — Customer service entry point
10. Notes & Gotchas
No proxy: Frontend calls backend services directly by port (no Nginx in current setup)
No HTTPS: All communication is plain HTTP
No email: OTP codes are logged to the Auth Service console (check the terminal window)
No Redis: No caching layer — all queries hit SQLite directly
CORS: Each Go service configures its own CORS middleware
SQLite WAL mode: Enabled for better concurrent access
Customer service DB path: Currently hardcoded as ../../agri-insurance.db (resolves correctly from backend/customer-service/ but doesn't use the shared config module)
Each Go service opens its OWN SQLite connection — they all point to the same file

---

That's the full document. Save it as `project-documentation.md` at the project root and any AI can pick it up instantly without re-exploring. 

Also, regarding your earlier dashboard issue — the frontend's `apiClient.ts` hits `http://localhost:8001` for auth, but the analytics dashboard data comes from the **analytics service on port 8082**. The frontend components like `HomePage.tsx` and `Dashboard.tsx` likely call `http://localhost:8082/api/dashboard`. If those services were started **before** `init-db.ps1 -Clean` was run, they'd have stale connections or point to wrong DBs. Kill all service windows and restart them with `.\start-services.ps1` — should show the correct counts after restart.