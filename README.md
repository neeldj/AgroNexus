# 🌾 AgriSompo

### Agricultural Insurance GIS & Analytics Platform

AgriSompo is a full-stack web application for managing agricultural insurance policies, farmer data, land records, and geographic field visualization. It brings together secure authentication, role-based portals, dashboard analytics, charts, and an interactive map into a single interface that insurance teams can use to work with policy, farmer, and geographic information.

> **Demo-ready**: Run one command, open a browser, and explore the application with seeded development data.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go) ![React](https://img.shields.io/badge/React-18-61DAFB?logo=react) ![TypeScript](https://img.shields.io/badge/TypeScript-5.5-3178C6?logo=typescript) ![Vite](https://img.shields.io/badge/Vite-5-646CFF?logo=vite) ![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite) ![Leaflet](https://img.shields.io/badge/Leaflet-1.9-199900?logo=leaflet)

---

## 🚀 Quick Start

### Prerequisites

- **Go** 1.25 or later — [download](https://go.dev/dl/)
- **Node.js** 18 or later with npm — [download](https://nodejs.org/)

No SQLite CLI, database server, or manual configuration needed.

### One Command to Start

```powershell
git clone https://github.com/ArunCS1005/AgriSompu.git
cd AgriSompu
.\START_AGRISOMPO.bat
```

That is all. On a fresh clone the launcher will:

1. Detect that no database exists
2. Create `agri-insurance.db` with foreign keys enabled
3. Apply all 10 database migrations in order
4. Execute the 3 seed files with demo data
5. Check frontend dependencies and install if needed
6. Start all four backend Go services
7. Start the Vite frontend dev server
8. Wait for every service to report healthy
9. Let you know when the application is ready

Open **http://127.0.0.1:3000** in your browser.

### What Gets Started

| Component | Port | Purpose |
|---|---|---|
| Frontend | 3000 | React + TypeScript web application |
| Auth Service | 8001 | Login, OTP, JWT tokens |
| Customer Service | 8004 | Policy, claim, farmer, notification APIs |
| Analytics Service | 8082 | Dashboard data, policy analytics |
| GIS Report Service | 8083 | Field data, GeoJSON, PDF reports |

---

## 🔐 Login & OTP

Authentication uses a two-step flow:

1. **POST /api/auth/login** — send email and password, receive `otp_sent: true`
2. **POST /api/auth/verify-otp** — send the 6-digit code, receive JWT access and refresh tokens

### Where Does the OTP Appear?

In the current development setup, OTP codes are logged to the **auth-service output** rather than delivered by email or SMS. When using the launcher, auth-service output appears in the launcher terminal with an `[auth-service]` prefix:

```
[auth-service] 2026/07/15 12:34:56 🔐 OTP for farmer@test.com: 483921 (expires in 5 minutes)
```

### Development Accounts

Seeded demo accounts are created by the seed files in `database/seeds/test_data.sql` and `database/seeds/customer_module_seed.sql`. Key roles include:

| Role | Email | Notes |
|---|---|---|
| Admin | admin@test.com | Full system access, analytics dashboard |
| Farmer | farmer@test.com | Farmer profile and land data |
| Underwriter | underwriter@test.com | Policy creation and claim review |
| Customer | customer@test.com | Customer portal access |

An additional 19 customer accounts (customer1@test.com through customer21@test.com) are seeded for multi-user testing. Refer to the seed files for the full list.

---

## ✨ Features

### 🔐 Authentication & Security

- Email/password login with bcrypt password hashing
- Two-step authentication: login → OTP verification → JWT token issuance
- 6-digit OTP codes with 5-minute expiry and single-use enforcement
- Role-aware access control: admin, underwriter, customer, farmer
- Access and refresh token management

### 👨‍🌾 Farmer & Customer Management

- Farmer profiles with contact details, village, district, and land plot data
- Customer portal for policy lookup, claim submission and tracking
- Policy change and cancellation requests
- Notification system with unread counts and read/unread tracking
- Profile update requests
- Document uploads for claims

### 📊 Dashboard & Analytics

- Summary cards: total policies, active policies, premium totals, pending claims
- Pie chart distribution of policies by status
- Bar charts for policies by district and crop type by field count
- Field statistics: total acreage, average field size, farmer count
- Recent policies table with sortable data
- Analytics service exposes dashboard, policy, overview, and filter endpoints

### 🗺️ GIS & Map Reporting

- Interactive map powered by Leaflet with OpenStreetMap tiles
- Field boundary polygons overlaid on the map, color-coded by crop type
- Popup information for each field: farmer name, crop, area, district
- District, crop type, and farmer name filters for map data
- GeoJSON field data export
- Server-side PDF report generation via Playwright
- CSV report download

### 📋 Agricultural Insurance Data

- Full policy lifecycle: create, view, update, and status management
- Land plot records with geographic coordinates, area, and survey numbers
- Crop type classification across fields
- Farmer-to-plot relationships with ownership tracking
- Underwriter portal for policy creation and claim review
- Seeded sample data covering Pune and Nashik districts

---

## 🧭 How the Platform Works

```mermaid
flowchart LR
    A[Landing Page] --> B[Login]
    B --> C[OTP Verification]
    C --> D{Dashboard}
    D --> E[Policy / Farmer Data]
    D --> F[Analytics & Charts]
    D --> G[GIS Map & Reports]
```

A visitor lands on the portal selection screen, chooses their role (Customer, Underwriter, or Admin), enters email and password, then completes a second-factor OTP step. Inside the application, they navigate between dashboards, policy lists, claim management, analytics charts, and the interactive GIS map with field boundary visualization.

---

## 🏗️ Architecture

```mermaid
graph TB
    Browser["Browser<br/>http://127.0.0.1:3000"]

    subgraph Frontend["Frontend (React + TypeScript + Vite)"]
        F1["Port 3000"]
    end

    subgraph Backend["Backend Services (Go + Gin)"]
        A["auth-service<br/>Port 8001"]
        C["customer-service<br/>Port 8004"]
        AN["analytics-service<br/>Port 8082"]
        G["gis-report-service<br/>Port 8083"]
    end

    DB[("SQLite Database<br/>agri-insurance.db")]

    L["Bootstrap Launcher (Go)<br/>Orchestrates startup, readiness, shutdown"]

    L -- starts --> Frontend
    L -- starts --> Backend
    L -- monitors --> Frontend
    L -- monitors --> Backend

    Browser -- "API requests" --> Frontend
    Frontend -- "/api/auth/*" --> A
    Frontend -- "/api/customer/*, /api/underwriter/*" --> C
    Frontend -- "/api/analytics/*" --> AN
    Frontend -- "/api/gis/*, /api/reports/*" --> G

    A --> DB
    C --> DB
    AN --> DB
    G --> DB
```

The launcher orchestrates multi-service startup but does not proxy API traffic. Vite's dev server proxies frontend API requests to the appropriate backend service. Each backend service connects directly to the shared SQLite database.

---

## Technology Stack

| Layer | Technology | Purpose |
|---|---|---|
| Frontend | React 18, TypeScript | Component-based UI framework |
| Build | Vite 5 | Fast dev server and bundling |
| UI Library | Material UI 5 | Design system and components |
| Maps | Leaflet, react-leaflet | Interactive field boundary visualization |
| Charts | Chart.js, react-chartjs-2, Recharts | Dashboard graphs and analytics |
| State & Data | React Query, Axios, Zod | API calls, caching, validation |
| Backend | Go 1.25, Gin | REST API services |
| Auth | golang-jwt, bcrypt, UUID | Token management and password hashing |
| Database | SQLite (mattn/go-sqlite3) | Local embedded persistence |
| PDF Reports | Playwright (headless Chromium) | Server-side dashboard report generation |
| Runtime | Go standard library + golang.org/x/sys | Bootstrap launcher and process supervision |

---

## ⚡ One-Command Runtime

Before the bootstrap launcher existed, running AgriSompo meant opening multiple terminal windows to manually start each backend service, initialize the database, and launch the frontend separately. That workflow was replaced with a Go-based launcher that handles everything from database creation through coordinated shutdown.

**`START_AGRISOMPO.bat`** is a thin batch entrypoint. It verifies Go and npm are on PATH, builds the launcher binary from `backend/launcher/` if it does not already exist, then hands control to the compiled binary.

<details>
<summary><strong>What happens after you run the batch file</strong></summary>

The launcher binary executes a startup lifecycle in sequence:

1. **Repository root detection** — Walks up the working directory looking for `.git/` or `.env`.
2. **Prerequisite validation** — Confirms `go`, `node`, and `npm` are available.
3. **Readiness timeout** — Reads `AGRISOMPO_READINESS_TIMEOUT_SECONDS` from the environment (default 30s).
4. **Database classification** — Opens the SQLite file and classifies it into one of seven states.
5. **State action** — Fresh bootstrap, upgrade, integrity validation, legacy adoption, or refusal depending on the state.
6. **Dependency freshness** — Checks whether `npm install` is needed by comparing a SHA-256 hash of `package-lock.json` against a stored marker.
7. **Process startup** — Starts the four backend Go services with `go run ./cmd/` and the frontend with `npm run dev -- --host 127.0.0.1`.
8. **Process supervision** — A goroutine monitors all child process exit channels.
9. **Readiness polling** — Polls `GET /health` on each backend service (1s interval) and checks TCP connectivity on port 3000 for the frontend.
10. **Pre-readiness multiplexing** — Concurrently waits for signal, child failure, or readiness. A child exit before readiness triggers immediate fail-fast.
11. **Post-readiness supervision** — Once all services are ready, blocks on signal or child failure. Any unexpected child exit triggers coordinated shutdown.
12. **Coordinated shutdown** — Kills all child processes, closes the Windows Job Object (if applicable), waits up to 10 seconds, then force-kills any remaining processes.
13. **Port release** — Verifies all ports (3000, 8001, 8004, 8082, 8083) are released.

### Launcher Flags

| Flag | Purpose |
|---|---|
| `--reset` | Destroy the existing database and perform a fresh bootstrap |
| `--adopt-legacy` | Accept a database created before the launcher with UNKNOWN provenance |
| `--confirm-upgrade` | Confirm migration 009 coordinate data overwrite during upgrades |

</details>

---

## 🗄️ Database Bootstrap & Integrity

AgriSompo uses SQLite for local persistence. Instead of running SQL scripts on every launch, the launcher first determines the database state and verifies the history it is about to trust.

### Seven Database States

| State | What It Means | What the Launcher Does |
|---|---|---|
| `DATABASE_ABSENT` | No database file exists | Create file, run fresh bootstrap |
| `DATABASE_EMPTY` | File exists but no tables | Run fresh bootstrap |
| `DATABASE_LEGACY_UNTRACKED` | Tables exist but no launcher tracking | Refuse unless `--adopt-legacy` or `--reset` |
| `DATABASE_LEGACY_ADOPTED` | Adopted via `--adopt-legacy`, provenance UNKNOWN | Warn on every startup, start services |
| `DATABASE_CURRENT` | All 10 migrations applied, no dirty entries | Validate migration and seed integrity, start services |
| `DATABASE_SCHEMA_OUTDATED` | Migrations applied but below version 10 | Validate history, apply pending upgrades |
| `DATABASE_DIRTY_MIGRATION` | A migration is marked dirty | Exit with code 2, manual recovery needed |

### Migration Integrity

Every database connection opens with `_foreign_keys=on`, enforcing referential integrity at the SQLite level. The launcher also validates:

- **Sequence** — 10 migrations numbered 001–010 with no gaps or duplicates
- **Identity** — Every applied migration's recorded filename matches the current file
- **Checksum** — Normalized SHA-256 of each migration file compared against stored checksums
- **Dirty detection** — Any partially applied migration causes immediate refusal
- **Gap detection** — Every version from 1 through the maximum applied version is present in the history
- **Migration 009 gate** — Coordinate population requires explicit `--confirm-upgrade` to proceed

### Seed Integrity

Three seeds are enforced:

1. `database/seeds/test_data.sql` — users, farmers, land plots, policies, coordinates
2. `database/seeds/pune_extended_data.sql` — extended Pune region data
3. `database/seeds/customer_module_seed.sql` — claims, notifications, reports, profile requests

The launcher validates seed identity, checksum, and count on every startup. If `schema_seeds` is absent, incomplete, or checksum-mismatched, the launcher refuses to start and recommends `--reset`. It never silently re-executes or auto-repairs seed history.

### Frontend Dependency Freshness

The launcher stores a SHA-256 hash of `frontend/package-lock.json` in `frontend/node_modules/.dependency-freshness`. On each startup:

- Marker absent → run `npm install`
- Marker not a valid 64-character hex string → run `npm install`
- Hash mismatch → run `npm install`
- Marker matches → skip `npm install`

If `npm install` fails, the launcher exits without writing a marker.

---

## 🩺 Readiness & Process Supervision

The launcher does not assume a process is ready just because it started. Every backend service exposes a `GET /health` endpoint that must return HTTP 200:

| Service | Health Response | Probe |
|---|---|---|
| auth-service | `{"status":"healthy","service":"auth-service","version":"1.0.0"}` | GET /health |
| customer-service | `{"status":"healthy"}` | GET /health |
| analytics-service | `{"status":"healthy"}` | GET /health |
| gis-report-service | `{"status":"healthy"}` | GET /health |

The frontend is probed by checking TCP connectivity on port 3000. The frontend binds explicitly to `127.0.0.1` so the readiness probe and the application share the same network path.

### Fail-Fast Behavior

- **Supervision is active during readiness** — The monitor goroutine starts before readiness polling. If a child exits during startup, the launcher catches it immediately.
- **Early exit** → immediate termination of all remaining children + exit code 1 (no unnecessary timeout wait)
- **Post-readiness exit** → immediate coordinated shutdown of all children
- **No automatic restart** — Failed children are not restarted; manual intervention is required
- **Coordinated shutdown** — On Ctrl+C or child failure, all children are killed, the Windows Job Object is closed (if applicable), a 10-second bounded wait begins, any remaining processes are force-killed, and port release is verified

### Cross-Platform Process Handling

- **Windows**: A named Job Object (`AgriSompoLauncherJob`) with `KILL_ON_JOB_CLOSE` ensures the entire process tree terminates when the launcher exits. Children start with `CREATE_NEW_PROCESS_GROUP`.
- **Unix / Linux**: Children start with `Setpgid: true` for independent process group management. Shutdown sends `Process.Kill()` to each child.

---

## 🛠️ A Reliability Bug We Found and Fixed

During runtime failure testing, a service was intentionally terminated before the system finished starting up. The launcher originally waited for the full readiness timeout (up to 180 seconds) instead of failing immediately. The root cause was that process monitoring started after the readiness wait, so early exit events were never observed.

The fix moved the monitor goroutine before the readiness polling and introduced concurrent channel multiplexing for signal, child failure, and readiness events. The failed scenario (V029) was independently revalidated against the corrected launcher and passed. A targeted regression suite covering readiness timeout, post-readiness child exit, fail-fast coordination, bounded shutdown, and no-automatic-restart (V028, V030–V033) confirmed the fix preserved all existing behavior.

---

## 🧪 Validation

The launcher and runtime were validated against 33 scenarios through multiple execution passes.

| Area | What Was Tested |
|---|---|
| Database bootstrap | Fresh creation, empty file, legacy detection, full adopt/upgrade cycle |
| Migration integrity | Sequence, gaps, checksums, dirty state detection |
| Seed integrity | Canonical identity, checksum matching, count enforcement |
| Dependency freshness | Marker creation, npm install trigger/skip, failure handling |
| Readiness | Configurable timeout, health endpoint polling, clean timeout shutdown |
| Early process failure | Child exit before readiness (V029 defect, corrected, revalidated) |
| Post-readiness failure | Fail-fast, sibling coordination, bounded shutdown, no restart |
| Build | `go test ./...`, `go vet ./...`, Windows amd64 build, Linux amd64 cross-compile |

<details>
<summary><strong>Detailed validation references</strong></summary>

- **V001–V033**: 33 controlled runtime validation scenarios
- **I001–I010**: Migration and seed integrity scenarios
- **FRC001–FRC010**: Frontend readiness contract scenarios
- **D001–D003**: Dependency lifecycle scenarios
- **V029**: Original early-child-exit defect (FAIL), corrected and independently revalidated (PASS)
- **Post-correction regression**: V028, V030–V033 all PASS after V029 fix

</details>

### Measured Startup Intervals

These are environment-specific measurements from the development validation workstation, not performance guarantees:

| Scenario | Time | Notes |
|---|---|---|
| Direct launcher (pre-warmed Go cache) | ~19s | Five services ready within 19 seconds |
| One-click entrypoint (`START_AGRISOMPO.bat`) | ~42s | Clone-to-launch including launcher binary build |

The ~23 second difference is the Go compilation step performed by the batch entrypoint before the launcher binary runs.

---

## 🗂️ Project Structure

```
AgriSompu/
├── START_AGRISOMPO.bat      # One-click Windows entrypoint
├── .env                     # Centralized configuration
├── backend/
│   ├── launcher/            # Go bootstrap launcher (internal)
│   ├── auth-service/        # Authentication, JWT, OTP       :8001
│   ├── customer-service/    # Policies, claims, farmers      :8004
│   ├── analytics-service/   # Dashboard, analytics           :8082
│   ├── gis-report-service/  # GIS data, GeoJSON, PDF reports :8083
│   └── shared/              # Shared config, database, middleware
├── frontend/
│   └── src/
│       ├── components/      # UI components (auth, customer, dashboard, underwriter)
│       ├── services/        # API clients for each backend
│       ├── pages/           # Route pages (customer, underwriter, reports)
│       ├── hooks/           # Auth context and custom hooks
│       ├── types/           # TypeScript type definitions
│       └── utils/           # Token management helpers
├── database/
│   ├── migrations/          # 10 SQL migrations (001–010)
│   └── seeds/               # Development and demo seed data
└── docs/                    # Engineering documentation
```

### Running Services Manually

While `START_AGRISOMPO.bat` is the recommended startup path, individual services can be run directly for debugging:

```powershell
# Each in its own terminal
cd backend/auth-service;      go run ./cmd/
cd backend/customer-service;  go run ./cmd/
cd backend/analytics-service; go run ./cmd/
cd backend/gis-report-service; go run ./cmd/
cd frontend;                  npm run dev -- --host 127.0.0.1
```

The launcher flags also work from the command line after the batch file:

```powershell
.\START_AGRISOMPO.bat --reset
```

---

## 🌐 Sharing a Local Demo

For remote demonstrations, the frontend can be shared temporarily using Cloudflare Quick Tunnel:

```powershell
# Install cloudflared (one time)
winget install --id Cloudflare.cloudflared

# Start a tunnel (launcher must already be running)
cloudflared tunnel --url http://127.0.0.1:3000
```

Quick Tunnel generates a temporary HTTPS URL (like `https://something.trycloudflare.com`) that forwards traffic to your local frontend. The tunnel depends on the launcher, cloudflared, your laptop, and network connection all remaining available. The URL changes each session and is not persistent.

Vite's `allowedHosts` configuration in `vite.config.js` already allows `.trycloudflare.com` hostnames by default. If you modify the config, ensure the generated hostname is permitted.

**This is not production hosting.** Cloudflare Quick Tunnel is intended for development demonstrations only.

---

## 🐛 Troubleshooting

### Port already in use

One of the application ports (3000, 8001, 8004, 8082, 8083) may already be occupied. Check with:

```powershell
netstat -ano | findstr ":3000"
netstat -ano | findstr ":8001"
```

### Frontend does not open

Check the launcher terminal output. If readiness polling succeeds, the frontend should be accessible at `http://127.0.0.1:3000`. If the launcher reports a readiness failure, check that Go and npm are on PATH and that no other process is using the required ports.

### OTP not visible in launcher output

The OTP is logged by the auth-service with an `[auth-service]` prefix. Look for lines starting with `[auth-service]` and containing the lock emoji (🔐). If you do not see them, the auth-service may not have started correctly — check the launcher output for error messages.

### Go or npm not found

The batch file checks for `go` and `npm` before building the launcher. If you see missing-prerequisite errors, verify your PATH includes the Go and Node.js installation directories. Restart your terminal after installing.

### Cloudflare tunnel shows "host not allowed"

The `vite.config.js` file includes `.trycloudflare.com` in `allowedHosts`. If your generated hostname is rejected, update `allowedHosts` in `vite.config.js` to match. The TypeScript source (`vite.config.ts`) does not include this setting; use the JavaScript config or update both.

### Database integrity error

The launcher refuses to start when migration or seed history fails integrity verification. This is intentional — it prevents running against a corrupted or tampered database. Use `--reset` to perform a fresh bootstrap (this destroys all existing data). Do not bypass the integrity checks.

---

## Security & Development Data

- The SQLite database is local to the development environment and contains seeded demo data
- OTP codes are logged to the auth-service console for development convenience; a production deployment would use email or SMS delivery
- Cloudflare Quick Tunnel exposes your local development server to the internet — use it only for temporary demonstrations
- A production deployment should use appropriate secret management, a production database (PostgreSQL), reverse proxy configuration, structured observability, and proper OTP delivery infrastructure

---

## Engineering Highlights

- ✅ One-command multi-service startup
- ✅ Migration and seed integrity checks on every launch
- ✅ Database state-aware bootstrap (7 states)
- ✅ Frontend dependency freshness detection (SHA-256)
- ✅ Service readiness polling with configurable timeout
- ✅ Early child-exit detection and fail-fast
- ✅ Coordinated shutdown with bounded force-kill
- ✅ Windows Job Object and Unix process-group supervision
- ✅ Controlled runtime failure testing (33 scenarios)
- ✅ Cross-platform build validation (Windows + Linux amd64)
- ✅ V029 reliability defect: discovered, corrected, independently revalidated

---

## 🔭 Future Work

- Automated CI execution of launcher regression tests
- Production OTP delivery infrastructure (email/SMS)
- Secrets management and environment-specific configuration
- Structured observability (metrics, structured logging, tracing)
- Deployment packaging for Linux servers
- External production database (PostgreSQL)
- Formal production hosting with reverse proxy and HTTPS
- User registration and password reset workflows

---

> AgriSompo — Agricultural Insurance GIS & Analytics Platform
>
> [https://github.com/ArunCS1005/AgriSompu](https://github.com/ArunCS1005/AgriSompu)
