# Agricultural Insurance GIS Platform

A full-stack agricultural insurance management platform with GIS-based land parcel visualization, multi-role policy workflows, and a self-bootstrapping supervised runtime that replaces multi-terminal manual startup with a single command.

## Project Overview

Agricultural insurance in India faces challenges of fragmented land records, delayed claim processing, and limited access to risk analytics. This platform addresses those gaps with a role-based web application integrating policy management, claim lifecycle tracking, GIS parcel visualization with insured/uninsured differentiation, dashboard analytics, and PDF report generation.

## Project Evolution

The repository was originally started as a manually configured multi-service project requiring separate terminals for database initialization, each backend service, and the frontend. The current architecture replaces that workflow with a Go-based self-bootstrapping launcher that handles database lifecycle management, dependency validation, process supervision, readiness coordination, and controlled shutdown. A fourth Go service (customer-service) was added alongside the original three, extending the backend capability with customer and underwriter portal endpoints.

## Core Capabilities

- Role-based authentication with JWT tokens and one-time password (OTP) verification
- Customer portal: policy lookup, claim submission and tracking, notifications, profile updates
- Underwriter portal: policy creation and modification, claim processing, farmer/plot lookup
- Admin/analytics portal: dashboard metrics, policy analytics, overview reports, filter options
- GIS land parcel map with Leaflet, showing insured/uninsured field boundaries and GeoJSON overlays
- PDF dashboard and filtered report generation via Playwright
- SQLite database with foreign key enforcement
- Self-bootstrapping launcher: one-command startup, database lifecycle, readiness validation, process supervision

## System Architecture

```mermaid
graph TB
    Browser["Browser<br/>http://127.0.0.1:3000"]

    subgraph Launcher["Launcher / Bootstrap Orchestrator (Go)"]
        direction TB
        L1["Repository root detection"]
        L2["Prerequisite validation"]
        L3["Database state classification"]
        L4["Bootstrap / upgrade / validate / adopt"]
        L5["Frontend dependency freshness"]
        L6["Child process startup"]
        L7["Readiness polling + supervision"]
        L8["Coordinated shutdown + port release"]
        L1 --> L2 --> L3 --> L4 --> L5 --> L6 --> L7 --> L8
    end

    subgraph Frontend["Frontend (React + Vite)"]
        F1["Port 3000"]
    end

    subgraph Backend["Backend Services (Go + Gin)"]
        A["auth-service<br/>Port 8001"]
        C["customer-service<br/>Port 8004"]
        AN["analytics-service<br/>Port 8082"]
        G["gis-report-service<br/>Port 8083"]
    end

    DB[("SQLite Database<br/>agri-insurance.db")]

    Launcher -- starts --> Frontend
    Launcher -- starts --> Backend

    Browser -- "API requests" --> Frontend
    Frontend -- "/api/auth/*" --> A
    Frontend -- "/api/customer/*" --> C
    Frontend -- "/api/underwriter/*" --> C
    Frontend -- "/api/analytics/*" --> AN
    Frontend -- "/api/gis/*, /api/reports/*" --> G

    A --> DB
    C --> DB
    AN --> DB
    G --> DB
```

The launcher orchestrates startup, readiness, and shutdown. It does not proxy API traffic — Vite's dev server handles frontend-to-backend proxying. Each backend service connects directly to the shared SQLite database.

## Service Matrix

| Component | Port | Technology | Readiness Check |
|---|---|---|---|
| Frontend | 3000 | React 18, TypeScript, Vite 5, MUI | TCP port responds |
| auth-service | 8001 | Go 1.25, Gin, JWT, bcrypt | `GET /health` → 200 |
| customer-service | 8004 | Go 1.25, Gin | `GET /health` → 200 |
| analytics-service | 8082 | Go 1.25, Gin | `GET /health` → 200 |
| gis-report-service | 8083 | Go 1.25, Gin | `GET /health` → 200 |
| Launcher | — | Go 1.25 | Internal |

## Quick Start

### Prerequisites

- **Go** 1.25+ ([download](https://go.dev/dl/))
- **Node.js** 18+ with npm ([download](https://nodejs.org/))

No SQLite CLI, Nginx, or manual database setup required.

### Clone and Launch

```powershell
git clone <repository-url>
cd AgriSompu
.\START_AGRISOMPO.bat
```

The batch entrypoint verifies Go and npm availability, builds the Go launcher binary from `backend/launcher/` if it does not already exist, then invokes the compiled binary.

On a fresh clone the launcher will:

1. Detect that no database exists
2. Create `agri-insurance.db` with foreign keys enabled
3. Apply all 10 canonical migrations in sequential order
4. Execute 3 canonical seed files in declaration order
5. Check frontend dependency freshness and run `npm install` only when required
6. Start all four backend Go services
7. Start the Vite frontend dev server on `127.0.0.1:3000`
8. Poll for service readiness
9. Enter supervised runtime — one Ctrl+C shuts everything down

### Access

**http://127.0.0.1:3000**

### Launcher Flags

| Flag | Purpose |
|---|---|
| `--reset` | Destroy existing database and perform fresh bootstrap |
| `--adopt-legacy` | Accept a pre-launcher database with UNKNOWN provenance |
| `--confirm-upgrade` | Confirm migration 009 coordinate data overwrite |

## Bootstrap Launcher Lifecycle

The launcher (`backend/launcher/cmd/main.go`) implements a deterministic startup lifecycle:

1. **Repository root detection** — Walks up from the working directory until it finds `.git/` or `.env`.
2. **Prerequisite validation** — Verifies that `go`, `node`, and `npm` are on PATH using `exec.LookPath` (which respects `PATHEXT` on Windows).
3. **Readiness timeout configuration** — Reads `AGRISOMPO_READINESS_TIMEOUT_SECONDS` from environment (default 30s).
4. **Database state classification** — Opens the SQLite file with `_foreign_keys=on` and classifies it into one of seven states.
5. **State-specific action** — Fresh bootstrap, schema upgrade, integrity validation, legacy adoption, or refusal — depending on the detected state.
6. **Frontend dependency freshness** — Computes SHA-256 of `package-lock.json` and compares against a stored marker; runs `npm install` only when the marker is absent, malformed, or mismatched.
7. **Child process startup** — Starts four Go services via `go run ./cmd/` plus the Vite frontend with `--host 127.0.0.1`.
8. **Process supervision** — Launches a goroutine that monitors all child process exit channels.
9. **Readiness polling** — Polls `GET /health` on each backend service (1s interval, configurable timeout) and checks TCP connectivity on port 3000 for the frontend.
10. **Pre-readiness multiplexing** — Concurrently waits for signal, child failure, or readiness in a select loop. A child exit before readiness triggers immediate fail-fast.
11. **Post-readiness supervision** — After all services report ready, blocks on signal or child failure. Any unexpected child exit triggers coordinated shutdown.
12. **Coordinated shutdown** — Kills all child processes, closes the Windows Job Object (if applicable), waits up to 10 seconds, force-kills remaining processes.
13. **Port release validation** — Verifies ports 3000, 8001, 8004, 8082, and 8083 are released.

## Database State Model

The launcher classifies the SQLite database into one of seven states on every startup:

| State | Detection Logic | Launcher Action |
|---|---|---|
| `DATABASE_ABSENT` | File does not exist | Create file, run fresh bootstrap |
| `DATABASE_EMPTY` | File exists but no tables | Run fresh bootstrap |
| `DATABASE_LEGACY_UNTRACKED` | Tables exist but no `schema_migrations` or `launcher_metadata` | Refuse unless `--adopt-legacy` or `--reset` |
| `DATABASE_LEGACY_ADOPTED` | `launcher_metadata` present, `schema_migrations` absent | Warn on every startup (provenance UNKNOWN) |
| `DATABASE_CURRENT` | `schema_migrations` version >= 10, no dirty entries | Validate migration and seed integrity, start services |
| `DATABASE_SCHEMA_OUTDATED` | `schema_migrations` version < 10 | Validate history, apply pending upgrades |
| `DATABASE_DIRTY_MIGRATION` | Any dirty entry in `schema_migrations` | Exit with code 2, manual recovery required |

The launcher opens every database connection with `_foreign_keys=on`, enforcing referential integrity at the SQLite level.

## Migration Integrity

The launcher enforces a canonical migration model:

- **10 sequential migrations** numbered 001 through 010, validated for continuity with no gaps.
- **Discovery** reads the migration directory, parses numeric prefixes, and rejects duplicates.
- **Sequence validation** verifies the file set is contiguous from version 1 to 10.
- **Identity validation** compares every applied migration's recorded filename against the current file.
- **Checksum validation** computes a normalized SHA-256 (line endings normalized, whitespace trimmed) for each migration file and compares against the stored checksum.
- **Dirty migration detection** — any partially applied migration (dirty=1) causes an immediate refusal.
- **Gap detection** validates that every version from 1 through the max applied version is present in the history.
- **Migration 009 gate** — during upgrades, migration 009 (coordinate population) requires explicit `--confirm-upgrade` to proceed, because it overwrites existing coordinate data for the 11 seeded land plots.

## Seed Integrity

Three canonical seeds are defined in declaration order:

1. `database/seeds/test_data.sql` — creates users, farmers, land plots, policies, coordinates
2. `database/seeds/pune_extended_data.sql` — extends with Pune region farmer/plot data
3. `database/seeds/customer_module_seed.sql` — populates customer module tables (claims, notifications, reports, profile requests)

The launcher validates:

- **Seed identity** — Exactly these three seeds must be recorded; unexpected seeds are rejected.
- **Seed checksum** — Each applied seed's stored SHA-256 must match the current file content.
- **Seed count** — Exactly 3 canonical seed records must exist in `schema_seeds`.
- **Corruption detection** — If `schema_seeds` is absent, incomplete, or checksum-mismatched, the launcher refuses to start and prompts `--reset`.

The launcher does NOT silently re-execute or auto-repair seed history. Canonical seed ordering was corrected during development: the previous alphabetical sort (`init()` in `seed.go`) was removed to preserve the declaration order, fixing a foreign-key violation where `customer_module_seed.sql` was incorrectly executed before `test_data.sql`.

## Frontend Dependency Freshness

The launcher stores a SHA-256 hash of `frontend/package-lock.json` in `frontend/node_modules/.dependency-freshness`. On each startup:

- If the marker file is absent → run `npm install`
- If the marker file content is not a 64-character hex string → run `npm install`
- If the marker file hash does not match the current `package-lock.json` → run `npm install`
- If the marker matches → skip `npm install`
- If `npm install` fails → exit with failure, no marker written

This avoids unnecessary `npm install` on repeated startups while still detecting dependency changes.

## Readiness Contracts

Every backend service exposes a public `GET /health` endpoint:

- **auth-service**: `{"status":"healthy","service":"auth-service","version":"1.0.0"}`
- **customer-service**: `{"status":"healthy"}`
- **analytics-service**: `{"status":"healthy"}`
- **gis-report-service**: `{"status":"healthy"}`

The readiness checker polls these at 1-second intervals. The frontend is probed on TCP port 3000 (no health endpoint required).

**IPv4 loopback contract**: The frontend is launched with the explicit flag `--host 127.0.0.1`. The readiness checker probes services at `http://127.0.0.1:<port>/health`. Binding Vite to the same IPv4 loopback address ensures the readiness probe and the application are on the same network path.

## Process Supervision and Fail-Fast Behavior

The launcher monitors all child processes concurrently during both pre-readiness and post-readiness phases:

- **Monitor active during readiness** — `pm.Monitor()` is invoked in a goroutine before readiness polling. Child exit notifications are received through a dedicated channel multiplexed alongside the readiness and signal channels.
- **Early child exit detection** — If any child exits before all services report ready, the launcher immediately terminates all remaining children and exits with failure code 1.
- **Post-readiness fail-fast** — If any child exits after the system is fully ready, the launcher immediately initiates coordinated shutdown.
- **No automatic restart** — The launcher does not restart failed children.
- **Coordinated shutdown** — On SIGINT/SIGTERM (Ctrl+C) or child failure, the launcher kills all children, closes the Windows Job Object (if applicable), waits up to 10 seconds, force-kills any remaining processes, and validates port release.

### V029 Defect and Correction

Initial controlled runtime validation (V023–V033) exposed a supervision defect: when a child exited before readiness, the launcher waited for the full readiness timeout (up to 180s) instead of failing fast. The root cause was that `pm.Monitor()` was called after `waitForAllServices()` completed, so early exit events were never observed.

The fix relocated the monitor goroutine into the correct lifecycle position — before readiness waiting — and introduced concurrent channel multiplexing (signal / child failure / readiness). Corrected V029 was independently revalidated. A targeted post-correction regression suite (V028, V030–V033) confirmed the fix preserved all existing contracts: readiness timeout, post-readiness child exit, fail-fast coordination, bounded shutdown, and no-automatic-restart.

## Cross-Platform Process Handling

### Windows
- A named Job Object (`AgriSompoLauncherJob`) is created with `KILL_ON_JOB_CLOSE`.
- Every child process is assigned to the job object, ensuring the entire process tree terminates when the launcher exits.
- Children are started with `CREATE_NEW_PROCESS_GROUP` for independent process group management.

### Unix / Linux
- Children are started with `Setpgid: true`, creating a separate process group.
- Shutdown sends `Process.Kill()` to each child.
- Linux amd64 cross-compilation is validated as part of the build pipeline.

## Repository Structure

```
AgriSompo/
├── START_AGRISOMPO.bat          # One-click Windows entrypoint
├── .env                         # Centralized configuration
├── backend/
│   ├── launcher/                # Go bootstrap launcher
│   │   ├── cmd/main.go          # Entrypoint + lifecycle orchestration
│   │   └── internal/
│   │       ├── bootstrap/       # Migration/seed execution + integrity
│   │       ├── database/        # State detection + tracking tables
│   │       ├── dependencies/    # Frontend npm freshness validation
│   │       ├── process/         # Child process management (Win/Unix)
│   │       └── readiness/       # HTTP health polling
│   ├── auth-service/            # Authentication service :8001
│   ├── customer-service/        # Customer + underwriter portal :8004
│   ├── analytics-service/       # Analytics and reporting :8082
│   ├── gis-report-service/      # GIS data + PDF reports :8083
│   └── shared/                  # Shared config, db, middleware
├── frontend/                    # React + TypeScript + Vite
│   └── src/
│       ├── components/          # UI components
│       ├── services/            # API client, auth, gis
│       ├── pages/               # Route pages
│       └── contexts/            # Auth context
├── database/
│   ├── migrations/              # 10 SQL migrations (001-010)
│   └── seeds/                   # 4 seed files (3 canonical)
└── docs/
    ├── backend-audit-codex/     # Engineering audit documents
    └── backend-modernization/   # Bootstrap validation reports
```

## Authentication and OTP Demo

The platform implements a two-step login flow:

1. **POST /api/auth/login** with email/password → returns `otp_sent: true`
2. **POST /api/auth/verify-otp** with the 6-digit code → returns JWT access + refresh tokens

In the current prototype, OTP codes are **logged to the auth-service console** rather than delivered via email or SMS. The auth-service output is prefixed with `[auth-service]` in the launcher terminal:

```
[auth-service] 2026/07/15 12:34:56 🔐 OTP for farmer@test.com: 483921 (expires in 5 minutes)
```

Seeded demo accounts are created by the canonical seed data. Refer to `database/seeds/test_data.sql` and `database/seeds/customer_module_seed.sql` for the currently seeded credentials and roles.

## Optional Demo Sharing with Cloudflare Tunnel

For demonstrations, the frontend can be shared temporarily via Cloudflare Quick Tunnel (development/demo use only):

```powershell
winget install --id Cloudflare.cloudflared
cloudflared tunnel --url http://127.0.0.1:3000
```

Quick Tunnel generates a temporary HTTPS URL that forwards traffic to the local frontend. The tunnel is dependent on the launcher, cloudflared process, laptop, and network remaining available. URLs are non-persistent and change each session.

Vite's `server.allowedHosts` may need configuration to allow the generated `*.trycloudflare.com` hostname. The current `vite.config.js` contains a previously generated hostname — when using Quick Tunnel, update `allowedHosts` to `[".trycloudflare.com"]` or the specific generated hostname. The TypeScript source (`vite.config.ts`) does not include `allowedHosts` by default.

This is not production hosting.

## Validation and Engineering Confidence

The launcher and runtime were validated against 33 canonical scenarios (V001–V033) through multiple iterative passes. Key results:

| Validation Gate | Scope | Result |
|---|---|---|
| Database state detection | 7-state classification | PASS |
| Fresh bootstrap (V001/V002/V004) | DB creation, 10 migrations, 3 seeds, FK enforcement | PASS (post-correction) |
| Migration integrity (V008–V017) | Continuity, gap detection, checksum, dirty state | PASS (post-correction) |
| Seed integrity (V021/V022) | Canonical identity, checksum, count | PASS (post-correction) |
| Dependency lifecycle (V023–V027) | Freshness marker, npm install trigger/skip/fail | PASS |
| Readiness timeout (V028) | Configurable timeout, clean shutdown | PASS |
| Early child exit before readiness (V029) | Fail-fast correction (original 180s hang eliminated) | PASS (post-correction) |
| Post-readiness child exit (V030–V033) | Fail-fast, sibling coordination, shutdown bound, no restart | PASS |
| V006/V007 controlled runtime revalidation | Legacy-adopted database startup | PASS |
| Post-correction runtime regression (V028/V030–V033) | All five scenarios after V029 fix | PASS |

**Measured startup intervals** (from controlled validation in `BOOTSTRAP_FINAL_PROJECT_DELIVERY_001.md`):

- **Fresh-user runtime (direct launcher)**: 5 services ready within 19s (pre-warmed Go module cache)
- **One-click entrypoint (START_AGRISOMPO.bat)**: Clone-to-launch at 42s (includes launcher binary build, DB bootstrap, `npm install`)

These are environment-specific validation measurements, not universal performance guarantees. The ~23s difference is attributable to the Go compilation step performed by the batch entrypoint.

**Static analysis**: `go test ./...` (all services), `go vet ./...`, Windows amd64 build, Linux amd64 cross-compile — all PASS.

## Engineering Highlights

- **Deterministic bootstrap** — A single binary handles every database scenario: absent, empty, current, outdated, dirty, legacy untracked, and legacy adopted.
- **Database integrity refusal model** — The launcher validates migration continuity, filenames, and checksums on every startup. It refuses to run on corrupted history rather than silently repairing.
- **Canonical seed validation** — Seed identity, checksum, and count are enforced. History corruption is detected and refused.
- **Frontend dependency freshness** — SHA-256 of `package-lock.json` against a stored marker avoids unnecessary `npm install` while still detecting changes.
- **Cross-service readiness contracts** — All four backend services expose `GET /health`. The frontend is bound to explicit IPv4 loopback to match the launcher's probe address.
- **Fail-fast supervision** — Child exit during readiness is detected immediately (no unnecessary timeout wait). Post-readiness child exit triggers coordinated shutdown.
- **Cross-platform process ownership** — Windows Job Objects for tree termination; Unix process groups for signal-based shutdown; bounded force-kill fallback; port release verification.
- **Controlled runtime validation** — 33 scenario-based execution tests, defect discovery (V029 early-child-exit delay), surgical correction, independent revalidation, and targeted regression closure.
- **One-command developer experience** — `START_AGRISOMPO.bat` handles Go build, database lifecycle, dependency management, startup, health checking, and shutdown in a single terminal.

## Known Boundaries

- **Prototype/demo orientation** — The platform uses SQLite (single-writer), local-only development servers, and console-logged OTP codes. This is not a production deployment.
- **Report generation** — PDF reports require Playwright/headless Chromium; the report endpoint currently encounters a JavaScript error in the capture script.
- **No automatic restart** — The launcher detects child failures but does not restart them. Manual intervention is required.
- **Cloudflare Quick Tunnel** — Development/demo only; temporary non-persistent hostname; dependent on all local processes and network remaining available.
- **Production gaps** — Production deployment would require secrets management, a production database (PostgreSQL), reverse proxy configuration, observability (metrics, structured logging, tracing), user management workflows (registration, password reset), rate limiting, and HTTPS enforcement.

## Technology Stack

| Layer | Technology |
|---|---|
| Frontend | React 18, TypeScript, Vite 5, Material UI |
| Maps | Leaflet, react-leaflet |
| Charts | Chart.js, react-chartjs-2, Recharts |
| PDF (client) | jsPDF, jsPDF-AutoTable, html2canvas |
| State / Data | React Query, Axios, Zod |
| Backend | Go 1.25, Gin |
| Auth | golang-jwt, bcrypt, UUID |
| Database | SQLite via mattn/go-sqlite3 |
| Launcher | Go standard library, golang.org/x/sys (Windows) |
| Reports (server) | Playwright (headless Chromium) |

## Conclusion

The Agricultural Insurance GIS Platform demonstrates a full-stack application addressing a real-world domain need: role-based agricultural policy management with GIS visualization. The primary engineering contribution is the self-bootstrapping launcher and runtime supervision system, which transforms a multi-service Go application into a single-command deterministic startup system with database lifecycle integrity, readiness contracts, and process supervision — capabilities established through iterative validation, defect discovery, and regression closure across 33 verified scenarios.

The application itself provides role-based authentication with OTP verification, customer and underwriter policy workflows, GIS parcel visualization with insured/uninsured differentiation, and analytics dashboards, serving as a functional prototype of an agricultural insurance management system.
