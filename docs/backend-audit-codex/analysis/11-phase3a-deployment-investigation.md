# Phase 3A — Permanent Deployment Investigation

**Date:** 2026-07-17  
**Audit:** Six-pass forensic backend engineering audit — Pass 3A  
**Status:** COMPLETE — Investigation only, no code modifications  

---

## Table of Contents

1. [Deployment Architecture Diagram](#1-deployment-architecture-diagram)
2. [Component Dependency Graph](#2-component-dependency-graph)
3. [Service Startup Sequence](#3-service-startup-sequence)
4. [Environment Variable Inventory](#4-environment-variable-inventory)
5. [Configuration Inventory](#5-configuration-inventory)
6. [Reverse Proxy Analysis](#6-reverse-proxy-analysis)
7. [GIS Deployment Analysis](#7-gis-deployment-analysis)
8. [Database Deployment Analysis](#8-database-deployment-analysis)
9. [Security Assessment](#9-security-assessment)
10. [Logging Assessment](#10-logging-assessment)
11. [Deployment Risk Register](#11-deployment-risk-register)
12. [Production Readiness Score](#12-production-readiness-score)
13. [Recommended Phase 3B Implementation Plan](#13-recommended-phase-3b-implementation-plan)
14. [Prioritized Task List](#14-prioritized-task-list)
15. [Validation Report](#15-validation-report)

---

## 1. Deployment Architecture Diagram

### 1.1 Current Architecture (Development)

```
Browser (http://localhost:3000 or http://127.0.0.1:80)
    │
    ├── (direct, no nginx) ──┬── Vite Dev Server (port 3000, via npm run dev)
    │                         │      └── Proxy rules in vite.config.ts/js:
    │                         │          /api/auth      → 127.0.0.1:8001
    │                         │          /api/customer  → 127.0.0.1:8004
    │                         │          /api/underwriter → 127.0.0.1:8004
    │                         │          /api/analytics → 127.0.0.1:8082
    │                         │          /api/gis       → 127.0.0.1:8083
    │                         │          /api/reports   → 127.0.0.1:8083
    │                         │          /reports       → 127.0.0.1:8004
    │                         │
    └── (via nginx) ──────────┬── nginx (port 80)
                              │     └── Proxy rules in agronexus.conf:
                              │         /api/auth/*     → auth_service:8001
                              │         /api/customer/* → customer_service:8004
                              │         /api/underwriter/* → customer_service:8004
                              │         /api/analytics/* → analytics_service:8082
                              │         /api/gis/*      → gis_service:8083
                              │         /api/reports/*  → gis_service:8083
                              │         /reports/*      → customer_service:8004
                              │         /*              → frontend_app:3000
                              │
                              └── Launcher (optional orchestrator)
                                   ├── go run ./cmd/ → auth-service (8001)
                                   ├── go run ./cmd/ → customer-service (8004)
                                   ├── go run ./cmd/ → analytics-service (8082)
                                   ├── go run ./cmd/ → gis-report-service (8083)
                                   └── npm run dev   → frontend (3000)
```

### 1.2 Target Production Architecture (Recommended)

```
Browser (HTTPS)
    │
    ├── CDN / Load Balancer (optional)
    │
    └── nginx reverse proxy (port 443, TLS termination)
         │
         ├── Frontend static files (served via nginx directly, port 443)
         │
         ├── /api/auth/*     → auth-service (8001)
         ├── /api/customer/* → customer-service (8004)
         ├── /api/underwriter/* → customer-service (8004)
         ├── /api/analytics/* → analytics-service (8082)
         ├── /api/gis/*      → gis-report-service (8083)
         ├── /api/reports/*  → gis-report-service (8083)
         └── /reports/*      → customer-service (8004)
              │
              └── SQLite (shared WAL-mode database at /data/agri-insurance.db)
                   └── Backups to /data/backups/
```

### 1.3 Component Table

| Component | Executable | Startup Command | Work Dir | Port | Health Endpoint | Dependencies | Downstream Services |
|-----------|-----------|-----------------|----------|------|----------------|-------------|-------------------|
| auth-service | `backend/auth-service/cmd/main.go` (Go) | `go run ./cmd/` or compiled binary | `backend/auth-service/` | 8001 | `GET /health` | SQLite DB | None |
| customer-service | `backend/customer-service/cmd/main.go` (Go) | `go run ./cmd/` or compiled binary | `backend/customer-service/` | 8004 | `GET /health` | SQLite DB | None |
| analytics-service | `backend/analytics-service/cmd/main.go` (Go) | `go run ./cmd/` or compiled binary | `backend/analytics-service/` | 8082 | `GET /health` | SQLite DB | None |
| gis-report-service | `backend/gis-report-service/cmd/main.go` (Go) | `go run ./cmd/` or compiled binary | `backend/gis-report-service/` | 8083 | `GET /health` | SQLite DB, Node.js + Chromium (Playwright) | None |
| frontend (dev) | Vite dev server | `npm run dev -- --host 127.0.0.1` | `frontend/` | 3000 | `GET /` (generic) | All 4 backend services | Auth (via proxy) |
| frontend (prod) | `serve` static server | `serve -s /app/dist -l 3000` | N/A | 3000 | `GET /` (generic) | None (pre-built) | Auth (via nginx) |
| nginx | nginx (alpine image or system install) | `nginx -c nginx.conf -p ./nginx` | `nginx/` | 80 | `GET /health` returns 200 | All 5 upstream services | All upstreams |
| launcher | Compiled Go binary | Pre-built `agronexus-launcher.exe` | `backend/launcher/` | N/A | N/A (orchestrator) | Go toolchain, Node.js, npm | All 5 child processes |

---

## 2. Component Dependency Graph

### 2.1 Startup Dependency Graph

```
                    ┌──────────────┐
                    │  SQLite DB   │
                    │  (WAL mode)  │
                    └──────┬───────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
          ▼                ▼                ▼
   ┌────────────┐  ┌────────────┐  ┌──────────────┐
   │auth-service │  │ customer-  │  │ analytics-   │
   │  (port 8001)│  │ service    │  │ service      │
   │            │  │ (port 8004)│  │ (port 8082)  │
   └────────────┘  └────────────┘  └──────┬───────┘
          │                                │
          └──────────┬─────────────────────┘
                     │
                     ▼
              ┌──────────────┐
              │gis-report-   │
              │ service      │
              │ (port 8083)  │
              └──────┬───────┘
                     │
                     ▼
               Node.js + Chromium (capture scripts)
                     │
                     ▼
              ┌──────────────┐
              │   Frontend   │
              │  (port 3000) │
              └──────────────┘
                     │
                     ▼
              ┌──────────────┐
              │   nginx      │
              │  (port 80)   │
              └──────────────┘
```

### 2.2 Dependency Matrix

| Component | SQLite DB | Node.js | Chromium | auth-service | customer-service | analytics-service | gis-report-service | Frontend | nginx |
|-----------|-----------|---------|----------|--------------|------------------|-------------------|-------------------|----------|-------|
| auth-service | HARD | NONE | NONE | — | NONE | NONE | NONE | NONE | NONE |
| customer-service | HARD | NONE | NONE | NONE | — | NONE | NONE | NONE | NONE |
| analytics-service | HARD | NONE | NONE | NONE | NONE | — | NONE | NONE | NONE |
| gis-report-service | HARD | HARD | HARD | NONE | NONE | NONE | — | NONE | NONE |
| Frontend (dev) | NONE | HARD | NONE | SOFT | SOFT | SOFT | SOFT | — | NONE |
| Frontend (prod) | NONE | NONE | NONE | NONE | NONE | NONE | NONE | — | NONE |
| nginx | NONE | NONE | NONE | HARD | HARD | HARD | HARD | HARD | — |

**Legend:** HARD = must be available before start; SOFT = runtime dependency, failure degrades functionality; NONE = no dependency

### 2.3 Key Dependency Observations

- All 4 backend services depend on SQLite simultaneously — single-file contention risk
- gis-report-service depends on Node.js + Chromium at runtime for Playwright screenshot capture
- Customer-service depends on `reports/` and `uploads/` directories existing on filesystem
- No service depends on another service for startup — they only share the database

---

## 3. Service Startup Sequence

### 3.1 Current Startup (via Launcher)

```
Step 0: Pre-flight
  ├── Validate prerequisites (go, node, npm)
  ├── Find repository root
  ├── Load .env file
  └── Preflight port check (all 5 ports must be free)
      └── FAIL if any port is occupied

Step 1: Database
  ├── Detect database state (absent/empty/legacy/current/dirty/outdated)
  ├── If absent: perform fresh bootstrap (10 migrations + 3 seeds)
  ├── If current: validate migration and seed integrity
  ├── If outdated: apply pending upgrades
  └── If dirty: EXIT with code 2 (manual intervention required)

Step 2: Frontend Dependencies
  └── Ensure frontend dependencies (npm install if stale)

Step 3: Start All Child Processes (parallel)
  ├── auth-service        (go run ./cmd/)
  ├── customer-service    (go run ./cmd/)
  ├── analytics-service   (go run ./cmd/)
  ├── gis-report-service  (go run ./cmd/)
  └── frontend            (npm run dev -- --host 127.0.0.1)

Step 4: Readiness Check (sequential, 30s timeout each)
  ├── auth-service        → http://127.0.0.1:8001/health
  ├── customer-service    → http://127.0.0.1:8004/health
  ├── analytics-service   → http://127.0.0.1:8082/health
  ├── gis-report-service  → http://127.0.0.1:8083/health
  └── frontend            → http://127.0.0.1:3000/

Step 5: Supervise (Ctrl+C or child failure triggers shutdown)

Step 6: Shutdown (bounded: 10 seconds)
  ├── Job object kills process tree (Windows) or kill all (Unix)
  ├── Force kill after timeout
  └── Validate port release
```

### 3.2 Docker-Compose Startup Sequence

```
Step 1: Build images (docker-compose build)
  ├── auth-service        (golang:1.25-alpine)
  ├── customer-service    (golang:1.25-alpine)
  ├── analytics-service   (golang:1.25-alpine)
  ├── gis-service         (mcr.microsoft.com/playwright:v1.61.1-jammy)
  └── frontend            (node:20-alpine, multi-stage)

Step 2: Start services (docker-compose up)
  ├── auth-service        (immediate)
  ├── customer-service    (immediate)
  ├── analytics-service   (immediate)
  ├── gis-service         (immediate)
  └── frontend            (immediate)

Step 3: nginx starts after all 5 services (depends_on)

Note: docker-compose does NOT use the launcher.
Database must be pre-initialized via init-database.ps1 or volume mount.
```

### 3.3 Parallel Startup Opportunities

| Group | Services | Rationale |
|-------|----------|-----------|
| Group A | auth-service, customer-service, analytics-service, gis-report-service | All depend only on SQLite DB — no inter-service dependencies |
| Group B | frontend | Can start in parallel with Group A |
| Group C | nginx | Must wait for all Group A + Group B |

### 3.4 Startup Critical Path

```
Launcher → DB init → npm install → Start all 5 processes → Readiness checks → READY
                                                                                
Best case: ~30 seconds (no DB init needed, no npm install)
Worst case: ~5 minutes (fresh DB bootstrap + npm install + Go module download)
```

---

## 4. Environment Variable Inventory

### 4.1 Complete Environment Variable Table

| Variable | Source | Used By | Required | Default Value | Type | Notes |
|----------|--------|---------|----------|---------------|------|-------|
| `DB_PATH` | `.env` | auth-service, customer-service, analytics-service, gis-report-service, launcher, init-database.ps1 | No | `agri-insurance.db` | Filesystem path | Relative or absolute. Resolution varies by service |
| `AUTH_SERVICE_PORT` | `.env` | auth-service | No | `8001` | TCP port | Overrides default |
| `CUSTOMER_SERVICE_PORT` | env (convention) | customer-service | No | `8004` | TCP port | Hardcoded in `router.Run(":8004")` — env var NOT actually read |
| `ANALYTICS_SERVICE_PORT` | `.env` | analytics-service | No | `8082` | TCP port | Overrides default |
| `GIS_SERVICE_PORT` | `.env` | gis-report-service | No | `8083` | TCP port | Overrides default |
| `FRONTEND_PORT` | `.env` | frontend | No | `3000` | TCP port | vite.config.ts hardcodes port 3000 — env var NOT read |
| `JWT_SECRET` | `.env` | auth-service, customer-service, analytics-service, gis-report-service | No | `agronexus-platform-secret-key-minimum-256-bits-length-required` | String | Falls back to hardcoded development secret in 4 separate locations |
| `GIN_MODE` | `.env` | All gin-based services | No | `debug` | String | Should be `release` in production. Read by Gin framework automatically |
| `LOG_LEVEL` | `.env` | All services (convention) | No | `info` | String | Defined in .env but NOT actually read by any service code |
| `AGRONEXUS_READINESS_TIMEOUT_SECONDS` | env | launcher | No | `30` | Integer seconds | Only set via env, not in .env |
| `REPORT_CAPTURE_BASE_URL` | env | frontend/scripts/capture-*.cjs | No | `http://localhost:3000` | URL | Only used by Playwright screenshot scripts |

### 4.2 Hardcoded Values (Not Environment-Configurable)

| Location | Value | Type | Risk |
|----------|-------|------|------|
| `backend/customer-service/cmd/main.go:20` | `"../../agri-insurance.db"` | DB path (relative) | HIGH — breaks in Docker where working dir differs |
| `backend/customer-service/cmd/main.go:54` | `router.Run(":8004")` | Port | MEDIUM — not configurable via env |
| `frontend/vite.config.ts` | `port: 3000` | Frontend port | LOW — Dockerfile uses `-l 3000` |
| `frontend/vite.config.ts` | All proxy targets hardcoded as `127.0.0.1:XXXX` | Proxy URLs | MEDIUM — dev-only; not used in prod build |
| `backend/gis-report-service/internal/services/report_service.go:29` | `"../../frontend/scripts/capture-dashboard.cjs"` | Script path | HIGH — relative path, breaks in Docker |
| `backend/gis-report-service/internal/services/report_service.go:76` | `"../../frontend/screenshots/dashboard.png"` | Screenshot path | HIGH — relative path, breaks in Docker |
| `backend/gis-report-service/internal/services/report_service.go:107` | `"../../frontend/scripts/capture-map.cjs"` | Script path | HIGH — relative path, breaks in Docker |
| `backend/gis-report-service/internal/services/report_service.go:187` | `"../../frontend/screenshots/filtered-report.png"` | Screenshot path | HIGH — relative path, breaks in Docker |
| `backend/analytics-service/cmd/main.go:20` | `GetDbPath()` | DB path | LOW — uses shared config, resolves correctly |
| `backend/gis-report-service/cmd/main.go:20` | `GetDbPath()` | DB path | LOW — uses shared config, resolves correctly |
| `backend/auth-service/cmd/main.go:51` | `database.DefaultConfig(cfg.DBPath)` | DB path | LOW — uses shared config, resolves correctly |
| `backend/customer-service/internal/config/database.go:10` | `sql.Open("sqlite3", dbPath)` | DB path | MEDIUM — no `_foreign_keys=on` parameter |
| `backend/gis-report-service/internal/config/database.go:12` | `sql.Open("sqlite3", dbPath)` | DB path | MEDIUM — no `_foreign_keys=on` parameter |
| `backend/analytics-service/internal/config/database.go:17` | `sql.Open("sqlite3", dbPath)` | DB path | MEDIUM — no `_foreign_keys=on` parameter |
| `backend/shared/database/connection.go` | `_foreign_keys=on` | DB path | OK — only shared connection uses this |
| `backend/shared/middleware/cors.go` | `localhost:3000`, `localhost:3001`, `127.0.0.1:3000`, `127.0.0.1:3001`, `*.trycloudflare.com` | Allowed origins | MEDIUM — development-only CORS policy |

### 4.3 Unused/Duplicate/Deprecated Variables

| Variable | Status | Evidence |
|----------|--------|----------|
| `LOG_LEVEL` in `.env` | UNUSED — not read by any Go code, not passed to Gin logger | `grep -r "LOG_LEVEL" backend/` returns no results outside `.env` |
| `FRONTEND_PORT` in `.env` | UNUSED — frontend uses hardcoded `port: 3000` in `vite.config.ts` | `vite.config.ts` does not read env |
| `CUSTOMER_SERVICE_PORT` in `.env` | UNUSED — hardcoded `":8004"` in `main.go` | `customer-service/cmd/main.go:54` |
| `DB_PATH` multiple resolution | DUPLICATE LOGIC — `env.go` resolves relative to project root; launcher joins with `repoRoot` | Two independent resolution mechanisms |

---

## 5. Configuration Inventory

### 5.1 Configuration Sources

| Source | Files | Responsibility |
|--------|-------|---------------|
| `.env` file (repo root) | `.env` | Environment variables for all services |
| `backend/shared/config/env.go` | Go package | Loads `.env`, provides `GetEnv()`, `GetDbPath()` |
| Per-service config | `backend/*/internal/config/config.go`, `database.go` | Loads env vars, builds service-specific config structs |
| `frontend/vite.config.ts` | Vite configuration | Dev proxy rules, port |
| `frontend/package.json` | npm scripts | `dev`, `build`, `preview` commands |
| `nginx/nginx.conf` | nginx main config | Worker processes, logging, mime types, gzip |
| `nginx/conf.d/agronexus.conf` | nginx site config | Upstreams, proxy rules, health check, CORS headers |
| `docker-compose.yml` | Docker Compose | Service definitions, ports, volumes, environment |
| Build-time Dockerfiles | `backend/*/Dockerfile`, `frontend/Dockerfile` | Container build instructions |

### 5.2 Hardcoded Paths Inventory

| Path | File | Risk |
|------|------|------|
| `../../agri-insurance.db` | `backend/customer-service/cmd/main.go:20` | HIGH |
| `../../frontend/scripts/capture-dashboard.cjs` | `backend/gis-report-service/internal/services/report_service.go:29` | HIGH |
| `../../frontend/screenshots/dashboard.png` | `backend/gis-report-service/internal/services/report_service.go:76` | HIGH |
| `../../frontend/scripts/capture-map.cjs` | `backend/gis-report-service/internal/services/report_service.go:107` | HIGH |
| `../../frontend/screenshots/filtered-report.png` | `backend/gis-report-service/internal/services/report_service.go:187` | HIGH |
| `reports/dashboard_report.pdf` | `backend/gis-report-service/internal/services/report_service.go:87` | MEDIUM |
| `reports/filtered_report.pdf` | `backend/gis-report-service/internal/services/report_service.go:88` | MEDIUM |
| `./reports` (static serve) | `backend/customer-service/cmd/main.go:69` | MEDIUM |
| `./uploads` | `backend/customer-service/internal/services/claim_document_service.go` | MEDIUM |

### 5.3 Port Configuration

| Symbolic Name | Default | Configurable | Where Set |
|--------------|---------|-------------|-----------|
| auth-service | 8001 | Yes | `.env` `AUTH_SERVICE_PORT` |
| customer-service | 8004 | NO | Hardcoded `:8004` in `main.go:54` |
| analytics-service | 8082 | Yes | `.env` `ANALYTICS_SERVICE_PORT` |
| gis-report-service | 8083 | Yes | `.env` `GIS_SERVICE_PORT` |
| frontend (dev) | 3000 | NO | Hardcoded in `vite.config.ts` |
| frontend (prod) | 3000 | NO | Hardcoded in `Dockerfile` `-l 3000` |
| nginx | 80 | NO | Hardcoded in `agronexus.conf` `listen 80` |

---

## 6. Reverse Proxy Analysis

### 6.1 nginx Configuration Overview

**Files examined:**
- `nginx/nginx.conf` (23 lines)
- `nginx/conf.d/agronexus.conf` (107 lines)
- `nginx/mime.types` (standard, 5,448 bytes)
- `nginx/start-nginx.ps1` (29 lines)
- `nginx/stop-nginx.ps1` (1 line)
- `nginx/README.md` (30 lines)

### 6.2 nginx.conf (Main)

```nginx
worker_processes auto;
error_log logs/error.log warn;
pid logs/nginx.pid;

events {
    worker_connections 1024;
}

http {
    access_log logs/access.log;
    include mime.types;
    default_type application/octet-stream;
    sendfile on;
    keepalive_timeout 65;
    client_max_body_size 20m;
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml ...;
    include conf.d/*.conf;
}
```

### 6.3 Route Map (agronexus.conf)

| Location | Upstream | Backend Port | Path Rewrite | Notes |
|----------|----------|-------------|-------------|-------|
| `/health` | inline | N/A | No | Returns `200 'ok'`, access_log off |
| `/api/auth/` | auth_service | 127.0.0.1:8001 | No | Standard proxy pass |
| `/api/customer/` | customer_service | 127.0.0.1:8004 | No | Standard proxy pass |
| `/api/underwriter/` | customer_service | 127.0.0.1:8004 | No | Maps to same upstream as customer |
| `/api/analytics/` | analytics_service | 127.0.0.1:8082 | `^/api/analytics/(.*)$` → `/api/$1` | Strips `/api/analytics/` prefix |
| `/api/gis/` | gis_service | 127.0.0.1:8083 | `^/api/gis/(.*)$` → `/api/$1` | Strips `/api/gis/` prefix |
| `/api/reports/` | gis_service | 127.0.0.1:8083 | No | Maps to GIS service |
| `/reports/` | customer_service | 127.0.0.1:8004 | No | Static report files |
| `/` | frontend_app | 127.0.0.1:3000 | No | `proxy_buffering off` |

### 6.4 Proxy Headers Applied (All Locations)

```nginx
proxy_http_version 1.1;
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

### 6.5 Missing Production Features

| Feature | Status | Impact |
|---------|--------|--------|
| HTTPS/TLS | MISSING — no `listen 443 ssl;` | CRITICAL — all traffic in plaintext |
| SSL certificate configuration | MISSING — no `ssl_certificate` directives | CRITICAL |
| HTTP→HTTPS redirect | MISSING | HIGH |
| Security headers (`X-Content-Type-Options`, `X-Frame-Options`, `Content-Security-Policy`, `Strict-Transport-Security`) | MISSING | HIGH |
| Rate limiting | MISSING — no `limit_req_zone` | MEDIUM |
| Request size validation | Present but minimal — 20MB global limit | LOW |
| Connection limits | MISSING — no `limit_conn` | MEDIUM |
| WebSocket support | MISSING — no `Upgrade`/`Connection` headers for HMR | LOW (dev only) |
| Custom error pages | MISSING — uses default nginx error pages | LOW |
| Health check upstream verification | MISSING — nginx has no active health checks | MEDIUM |
| `proxy_set_header X-Forwarded-Proto` | Present but backed by no TLS | Wasted configuration |

### 6.6 Docker Compose vs Launcher Routing

| Feature | Docker Compose | Launcher |
|---------|---------------|----------|
| nginx | Included, port 80 → containers | NOT started — expects manual nginx start |
| Frontend build | Pre-built (`serve` static server) | Dev mode (`vite`, HMR enabled) |
| Backend | Pre-compiled binaries | `go run` (dev mode, recompiles each time) |
| Database | Volume mount from host | Direct filesystem access |

---

## 7. GIS Deployment Analysis

### 7.1 GIS Components

| Component | Path | Purpose |
|-----------|------|---------|
| GIS Service (Go) | `backend/gis-report-service/cmd/main.go` | HTTP API for field data & report generation |
| Report Service (Go) | `backend/gis-report-service/internal/services/report_service.go` | Orchestrates screenshot + PDF generation |
| Playwright Scripts (Node.js) | `frontend/scripts/capture-dashboard.cjs` | Captures dashboard screenshot via Chromium |
| Playwright Scripts (Node.js) | `frontend/scripts/capture-map.cjs` | Captures filtered map screenshot via Chromium |
| Screenshots | `frontend/screenshots/dashboard.png` | Temporary screenshot for PDF inclusion |
| Screenshots | `frontend/screenshots/filtered-report.png` | Temporary screenshot for PDF inclusion |
| Reports | `reports/dashboard_report.pdf` | Generated PDF output |
| Reports | `reports/filtered_report.pdf` | Generated PDF output |

### 7.2 GIS Report Flow

```
1. Frontend sends POST /api/reports/dashboard or /api/reports/filter
2. GIS service handler receives the request
3. Report service:
   a. Creates reports/ directory (os.MkdirAll)
   b. Executes: node ../../frontend/scripts/capture-*.cjs <token> [params]
   c. Playwright launches Chromium headless
   d. Navigates to REPORT_CAPTURE_BASE_URL (default http://localhost:3000)
   e. Injects JWT token into localStorage
   f. Navigates to the report page
   g. Waits for data to load
   h. Takes screenshot → frontend/screenshots/*.png
   i. Closes browser
4. gofpdf creates PDF with embedded screenshot image
5. PDF written to reports/*.pdf
6. PDF sent as file attachment in HTTP response
7. PDF deleted from disk (os.Remove)
```

### 7.3 GIS Deployment Dependencies

| Dependency | Required | Version | Install Source | Notes |
|-----------|----------|---------|---------------|-------|
| Node.js | YES | 18+ | system package or nvm | For executing Playwright scripts |
| Chromium (Playwright) | YES | Matching playwright version | `npx playwright install chromium` | ~300MB download |
| Playwright npm package | YES | 1.61.1 (in package.json) | `npm install` | Listed in production deps |
| `gofpdf` Go library | YES | v1.16.2 | `go mod download` | PDF generation |
| Frontend running | YES | N/A | `npm run dev` or `serve` | For URL capture target |
| `REPORT_CAPTURE_BASE_URL` | NO | N/A | Environment variable | Defaults to `http://localhost:3000` |
| Screenshots directory | YES | N/A | Auto-created | `frontend/screenshots/` |
| Reports directory | YES | N/A | Auto-created | `reports/` in CWD |

### 7.4 GIS Production Risks

| Risk | Severity | Evidence |
|------|----------|----------|
| Hardcoded relative paths to frontend scripts (`../../frontend/scripts/capture-*.cjs`) | CRITICAL | `backend/gis-report-service/internal/services/report_service.go:29,107` |
| Hardcoded relative paths to screenshots (`../../frontend/screenshots/*.png`) | CRITICAL | `backend/gis-report-service/internal/services/report_service.go:76,187` |
| Hardcoded relative paths to reports (`reports/*.pdf`) | HIGH | `backend/gis-report-service/internal/services/report_service.go:87-88` |
| Reports deleted after download (`os.Remove`) | MEDIUM | `backend/gis-report-service/internal/handlers/report_handler.go:68,95` |
| Chromium headless required on server | HIGH | Server requires chromium installed — adds ~300MB + system deps |
| Playwright as production dependency | MEDIUM | Listed in `dependencies` not `devDependencies` in `package.json` |
| Screenshot race condition | MEDIUM | Concurrent report requests overwrite same screenshot file |
| No cleanup of screenshots directory | LOW | Screenshots accumulate over time |
| REPORT_CAPTURE_BASE_URL defaults to localhost | MEDIUM | Must point to the running frontend in production |
| No Playwright browser path configuration | MEDIUM | Uses system default chromium path |

---

## 8. Database Deployment Analysis

### 8.1 Database Overview

| Property | Value |
|----------|-------|
| Engine | SQLite 3 |
| File | `agri-insurance.db` (with `-wal` and `-shm` companion files) |
| Location | Repository root (development) or configurable via `DB_PATH` |
| WAL Mode | Enabled via `backend/shared/database/connection.go` |
| Foreign Keys | Enabled via `_foreign_keys=on` connection parameter |
| Connection Pool | Shared database config: MaxOpen=10, MaxIdle=5 |
| Migration system | Custom launcher-based tracking with `schema_migrations`, `schema_seeds`, `launcher_metadata` tables |
| Migration count | 10 (versions 001–010) |
| Seed count | 3 canonical seeds |

### 8.2 Migration Process

```
1. Launcher opens database
2. Detects state via DetectState()
3. If absent/empty → BootstrapFresh():
   a. Create tracking tables (schema_migrations, schema_seeds, launcher_metadata)
   b. For each migration (001–010 in order):
      - Read SQL file
      - Insert dirty marker
      - BEGIN transaction
      - Execute SQL
      - COMMIT
      - Mark migration complete (checksummed)
   c. For each seed (3 canonical in order):
      - Read SQL file
      - Compute checksum (normalized)
      - Execute SQL
      - Insert seed record
4. If current → Validate applied vs discovered (checksum comparison)
5. If outdated → ApplyPendingUpgrade (starts at current version + 1)
```

### 8.3 Seed Files

| Seed File | Lines | Purpose |
|-----------|-------|---------|
| `database/seeds/test_data.sql` | 302 | Users (4 roles), 22 farmers, 30 plots, 38 policies |
| `database/seeds/pune_extended_data.sql` | 271 | 15 Pune farmers, 30 plots, 45 policies, detailed coords |
| `database/seeds/customer_module_seed.sql` | 378 | Claims, documents, change/cancel requests, notifications |
| `database/seeds/load_pune_data.sql` | 99 | NOT used by launcher (not in CanonicalSeeds) |

### 8.4 Database Production Risks

| Risk | Severity | Evidence | Mitigation |
|------|----------|----------|------------|
| Single-file database | HIGH | SQLite is a single file — corruption = total data loss | Regular backups, WAL mode |
| No connection pooling for 3 of 4 services | HIGH | customer-service, analytics-service, gis-report-service use raw `sql.Open` without pool config | Should use shared connection wrapper |
| No foreign keys on 3 services | HIGH | Only shared `connection.go` passes `_foreign_keys=on` — 3 services skip it | Data integrity risk on customer/analytics/gis services |
| SQLite concurrent write contention | MEDIUM | 4 services write to same SQLite file simultaneously | WAL mode helps but doesn't eliminate contention |
| No backup strategy | HIGH | No backup script, no WAL checkpoint management, no automated backup | Must implement |
| Seed data in production | MEDIUM | Seed files contain demo data — passwords hardcoded | Must not run seeds in production |
| Migration 009 overwrites coordinates | MEDIUM | `009_populate_coordinates.sql` does destructive UPDATE without WHERE guard | Requires `--confirm-upgrade` flag — good |
| Database path resolution inconsistency | MEDIUM | `GetDbPath()` resolves relative to project root; launcher joins with `repoRoot` | Two different resolution strategies |
| WAL file management | LOW | `-wal` and `-shm` files accumulate | Periodic checkpoint or vacuum |

---

## 9. Security Assessment

### 9.1 Authentication Flow

```
1. User submits email/password → POST /api/auth/login
2. Auth service validates credentials, returns temporary token
3. User submits OTP → POST /api/auth/verify-otp
4. Auth service returns JWT access token + refresh token pair
5. Frontend stores tokens in localStorage
6. Subsequent requests include Authorization: Bearer <access_token>
7. Access token expires → POST /api/auth/refresh with refresh_token
8. Refresh token expires → user must re-authenticate
```

### 9.2 JWT Configuration

| Property | Value | Security Assessment |
|----------|-------|-------------------|
| Signing method | HS256 (HMAC-SHA256) | Standard |
| JWT Secret | Configurable via `JWT_SECRET` env var | Falls back to hardcoded dev secret |
| Default JWT Secret | `agronexus-platform-secret-key-minimum-256-bits-length-required` | HIGH-CONFIDENCE SECURITY WEAKNESS — hardcoded in 4 locations |
| Token storage | `localStorage` (frontend) | MEDIUM — vulnerable to XSS. `HttpOnly` cookies would be better |
| Token refresh | Interceptor pattern in Axios | Standard approach |

### 9.3 Deployment Security Findings

| Finding | Classification | Evidence | Severity |
|---------|---------------|----------|----------|
| Default JWT secret hardcoded in 4 Go files | HIGH-CONFIDENCE SECURITY WEAKNESS | `auth-service/internal/config/config.go:25`, `customer-service/cmd/main.go:41`, `analytics-service/cmd/main.go:31`, `gis-report-service/cmd/main.go:33` | CRITICAL |
| No TLS anywhere in the stack | CONFIRMED VULNERABILITY | nginx listens on port 80 (HTTP), no SSL configuration | CRITICAL |
| CORS allows all `localhost:3000/3001` and `*.trycloudflare.com` | DEFENSE-IN-DEPTH GAP | `backend/shared/middleware/cors.go:22-29` | MEDIUM |
| Auth routes exposed without JWT validation | POTENTIAL RISK | Pass manifest shows ROUTE-001–006 (analytics), ROUTE-007–012 (auth login/otp/refresh), ROUTE-013–030 (customer), ROUTE-031–039 (underwriter), ROUTE-040–047 (gis) all marked `NO` for auth | HIGH (per prior Pass 1 findings) |
| Tokens stored in localStorage | POTENTIAL RISK | `frontend/src/utils/tokenManager.ts` uses `localStorage` | MEDIUM |
| `.env` file in repo root | DEFENSE-IN-DEPTH GAP | `.env` is not in `.gitignore` (based on repo listing) | MEDIUM |
| No rate limiting | DEFENSE-IN-DEPTH GAP | No `limit_req_zone` in nginx, no request throttling in services | MEDIUM |
| Gin in debug mode | DEFENSE-IN-DEPTH GAP | `.env` sets `GIN_MODE=debug` | LOW |
| Hardcoded test credentials | POTENTIAL RISK | `admin123` for admin, `admin@test.com` etc. in seed data | MEDIUM |

### 9.4 Secrets Management Assessment

| Secret | Source | Production Ready? | Recommendation |
|--------|--------|-----------------|---------------|
| JWT_SECRET | `.env` file | NO — defaults to hardcoded value | Must be set via secure env (k8s secret, env file outside repo, vault) |
| Database path | `.env` file | NO — relative path with fallback | Must be absolute path in production |
| CORS origins | Code constant | NO — development-only whitelist | Must be configurable per environment |
| No TLS certs | N/A | NO | Must configure Let's Encrypt or corporate CA |

---

## 10. Logging Assessment

### 10.1 Current Logging Configuration

| Component | Log Destination | Format | Level | Rotation |
|-----------|----------------|--------|-------|----------|
| auth-service | stdout/stderr | Gin default + `log.Printf` | info (Gin) | None |
| customer-service | stdout/stderr | Gin default + `log.Printf` | info (Gin) | None |
| analytics-service | stdout/stderr | Gin default + `log.Printf` | info (Gin) | None |
| gis-report-service | stdout/stderr | Gin default + `log.Printf` | info (Gin) | None |
| frontend (Vite) | stdout/stderr | Vite dev server | info | None |
| nginx | `nginx/logs/access.log`, `nginx/logs/error.log` | Combined format | warn (error log) | None — logs go to files |
| launcher | stdout/stderr | `log.Printf` + prefixed child output | info | None |

### 10.2 Logging Gaps

| Gap | Severity | Detail |
|-----|----------|--------|
| No structured logging | HIGH | All services use Go `log.Printf` — no JSON, no correlation IDs, no structured fields |
| No centralized log aggregation | HIGH | Each service logs independently — no ELK, Loki, or equivalent |
| No log levels enforced | MEDIUM | `LOG_LEVEL` in `.env` is defined but never consulted by code |
| No request ID propagation | HIGH | No correlation ID across service boundaries |
| nginx logs go to files without rotation | MEDIUM | `logs/access.log` and `logs/error.log` grow unbounded |
| No startup/shutdown audit trail | MEDIUM | Launcher logs startup, but individual services don't log version info |
| No health check logging separation | LOW | Health checks poll every 1s but use normal log stream — would swamp in production |
| Playwright/Chromium output captured in Go error messages | MEDIUM | Screenshot failures return combined output in error strings |
| No panic recovery monitoring | MEDIUM | `gin.Recovery()` recovers panics but doesn't report them to any monitoring system |

### 10.3 Recommended Production Logging

| Component | Destination | Format | Recommendation |
|-----------|-------------|--------|---------------|
| All Go services | stdout (JSON) | `{"level":"info","ts":"...","msg":"...","service":"auth","req_id":"..."}` | Switch to structured logger (zerolog, zap, or slog) |
| nginx | stdout/stderr | JSON access logs | Configure `log_format json` |
| frontend | stdout (JSON) | Structured | Vite dev → build output for production |
| Launcher | stdout (JSON) | Structured | Switch from `log.Printf` to structured |

---

## 11. Deployment Risk Register

### 11.1 Risk Table

| ID | Risk | Description | Severity | Likelihood | Impact | Evidence | Mitigation (Phase 3B) |
|----|------|-------------|----------|-----------|--------|----------|----------------------|
| RISK-001 | Hardcoded relative paths in GIS service | GIS service hardcodes `../../frontend/scripts/` and `../../frontend/screenshots/` paths | CRITICAL | HIGH | CRITICAL — service fails in any non-development directory layout | `report_service.go:29,76,107,187` | Replace with configurable paths via env vars |
| RISK-002 | No TLS/HTTPS | nginx listens on port 80 only, no SSL configuration anywhere | CRITICAL | CERTAIN | CRITICAL — all credentials, tokens, data transmitted in plaintext | `nginx/conf.d/agronexus.conf:31` `listen 80;` | Add TLS termination to nginx |
| RISK-003 | Hardcoded JWT secret fallback | Every service has a hardcoded development JWT secret if `JWT_SECRET` not set | CRITICAL | HIGH | CRITICAL — trivial token forgery in production | 4 config files have same hardcoded string | Remove all hardcoded fallbacks; fail at startup if JWT_SECRET unset |
| RISK-004 | Customer-service hardcodes DB path | `"../../agri-insurance.db"` relative path — breaks in Docker | CRITICAL | HIGH | HIGH — customer-service cannot start in Docker | `customer-service/cmd/main.go:20` | Use shared config's `GetDbPath()` |
| RISK-005 | Customer-service hardcodes port | `router.Run(":8004")` not configurable | HIGH | MEDIUM | HIGH — port conflicts cannot be resolved without code changes | `customer-service/cmd/main.go:54` | Read `CUSTOMER_SERVICE_PORT` from env |
| RISK-006 | No foreign keys on 3 services | Customer, analytics, and GIS services open DB without `_foreign_keys=on` | HIGH | HIGH | HIGH — referential integrity violations possible | `config/database.go` in each service | Add `_foreign_keys=on` to all connections |
| RISK-007 | No database connection pooling | 3 of 4 services use raw `sql.Open` without pool configuration | HIGH | MEDIUM | HIGH — connection leaks, resource exhaustion in production | `customer-service/internal/config/database.go:10` | Use shared `database.NewConnection()` wrapper |
| RISK-008 | No database backup strategy | SQLite single-file with no backup script or strategy | HIGH | CERTAIN | HIGH — single point of failure for all data | No backup script found in repository | Implement WAL-based backup script |
| RISK-009 | Customer-service uses `go-sqlite3` without CGO | The Dockerfile doesn't install gcc/musl-dev for customer-service | HIGH | MEDIUM | HIGH — CGO-enabled sqlite3 driver will fail to compile | `backend/customer-service/Dockerfile` — no `gcc musl-dev` unlike other Dockerfiles | Add build dependencies to Dockerfile |
| RISK-010 | Frontend proxies in dev mode, not in prod | `vite.config.ts` proxy rules only work in dev — prod build uses absolute paths | HIGH | MEDIUM | HIGH — frontend cannot reach APIs in production without nginx | `vite.config.ts` proxy rules | Ensure prod frontend uses relative API paths through nginx |
| RISK-011 | `.env` not in `.gitignore` | Environment secrets in `.env` could be committed | HIGH | LOW | HIGH — credential exposure | `.env` visible in repo root | Add `.env` to `.gitignore`, document `.env.example` |
| RISK-012 | Reports deleted after download | `os.Remove` deletes PDF after sending — no audit trail, no retry | MEDIUM | HIGH | MEDIUM — reports cannot be re-downloaded | `report_handler.go:68,95` | Store reports persistently with cleanup policy |
| RISK-013 | Concurrent report generation race condition | Two simultaneous report requests overwrite same screenshot files | MEDIUM | MEDIUM | MEDIUM — corrupted PDFs | Screenshot filename is fixed (`dashboard.png`, `filtered-report.png`) | Use unique temp filenames (UUID) |
| RISK-014 | Playwright/Chromium on production server | Requires ~300MB Chromium install + system deps | MEDIUM | CERTAIN | MEDIUM — increased deployment complexity | `backend/gis-report-service/Dockerfile` uses Playwright base image | Document system requirements |
| RISK-015 | Gin in debug mode | `.env` sets `GIN_MODE=debug` — exposes debug info | LOW | HIGH | LOW — informational exposure | `.env` `GIN_MODE=debug` | Set to `release` in production config |
| RISK-016 | Log rotation not configured | nginx logs and service stdout have no rotation | MEDIUM | CERTAIN | MEDIUM — disk space exhaustion | No log rotation in any config | Add log rotation |
| RISK-017 | `go run` development mode | Launcher uses `go run` — recompiles every time, no pre-built binaries | HIGH | HIGH | MEDIUM — slow startup, compiler errors at runtime | `backend/launcher/internal/process/child.go:15-16` | Use pre-compiled binaries for production |
| RISK-018 | Seed data in production | Launcher's fresh bootstrap seeds demo data | MEDIUM | MEDIUM | MEDIUM — test data in production database | Seed files contain demo users/passwords | Production bootstrap must skip seeds |
| RISK-019 | CORS allows `*.trycloudflare.com` | Tunnel service wildcard origin allowed | MEDIUM | LOW | MEDIUM — broad origin policy | `backend/shared/middleware/cors.go:28` | Restrict CORS origins per environment |
| RISK-020 | No CI/CD pipeline | No CI configuration found in repository | MEDIUM | CERTAIN | MEDIUM — manual deployment only | No `.github/workflows/` or equivalent | Create CI/CD pipeline |

### 11.2 Risk Summary by Severity

| Severity | Count | Risk IDs |
|----------|-------|----------|
| CRITICAL | 4 | RISK-001, RISK-002, RISK-003, RISK-004 |
| HIGH | 7 | RISK-005, RISK-006, RISK-007, RISK-008, RISK-009, RISK-010, RISK-017 |
| MEDIUM | 8 | RISK-011, RISK-012, RISK-013, RISK-014, RISK-016, RISK-018, RISK-019, RISK-020 |
| LOW | 1 | RISK-015 |

---

## 12. Production Readiness Score

### 12.1 Scoring Methodology

Each of 10 categories is scored 0–10 based on the severity and number of findings:

0 = Not ready / critical blockers  
10 = Fully production-ready

### 12.2 Category Scores

| Category | Score | Justification |
|----------|-------|--------------|
| 1. Deployment Architecture | 3/10 | No TLS, no health endpoints properly exposed, launcher not in Docker Compose, dev-only assumptions |
| 2. Build Pipeline | 4/10 | Dockerfiles exist but have gaps (customer-service missing CGO deps), no CI/CD, no pre-built binaries |
| 3. Runtime Startup | 5/10 | Launcher handles DB state well, but startup is sequential and uses `go run` — slow and fragile |
| 4. Environment Configuration | 2/10 | Hardcoded paths in 5 locations, hardcoded port in customer-service, unused env vars, duplicate resolution logic |
| 5. Reverse Proxy | 3/10 | Routes correct but no TLS, no security headers, no rate limiting, dev-only origins |
| 6. GIS Deployment | 1/10 | CRITICAL hardcoded relative paths, Chromium dependency, no temp file isolation, race conditions |
| 7. Database Deployment | 3/10 | No backup strategy, inconsistent connection config, 3 services skip foreign keys, seed data in production |
| 8. Security | 2/10 | Hardcoded JWT secret, no TLS, localStorage tokens, debug mode, no rate limiting |
| 9. Logging | 2/10 | No structured logging, no aggregation, no log levels, no request correlation, no rotation |
| 10. Deployment Risks | 2/10 | 4 CRITICAL risks, 7 HIGH risks — significant production blockers |

### 12.3 Overall Score

| Metric | Value |
|--------|-------|
| **Overall Production Readiness Score** | **2.7 / 10** |
| Status | **NOT PRODUCTION READY** |
| Critical blockers to resolve | 5 (TLS, hardcoded paths, JWT secret, CGO deps, DB path) |

---

## 13. Recommended Phase 3B Implementation Plan

### 13.1 Guiding Principles

1. **No breaking changes to development workflow** — Dev environment must continue to work with `START_AGRONEXUS.bat`
2. **Configuration over code** — All paths, ports, and URLs must be configurable via environment variables
3. **Progressive enhancement** — Each task should be independently deployable and testable
4. **No premature infrastructure decisions** — Let requirements drive technology choices

### 13.2 Phase 3B Work Packages

#### Work Package 1: Configuration Centralization (P0)

**Objective:** Eliminate all hardcoded paths, ports, and secrets.

Tasks:
- Replace hardcoded `../../` paths in GIS report service with env vars
- Make customer-service port configurable via `CUSTOMER_SERVICE_PORT`
- Make frontend port configurable via `FRONTEND_PORT`
- Make nginx `listen` port configurable
- Remove all hardcoded JWT secret fallbacks; fail on missing `JWT_SECRET`
- Standardize database path resolution across all services
- Add `CGO_ENABLED=1` and build deps to customer-service Dockerfile

**Files affected:** ~7 files across all services + frontend + nginx

#### Work Package 2: TLS Termination (P0)

**Objective:** Add HTTPS support to nginx.

Tasks:
- Add SSL certificate configuration to nginx
- Add HTTP→HTTPS redirect
- Add security headers (HSTS, CSP, X-Frame-Options, X-Content-Type-Options)
- Do NOT add self-signed cert generation — require real certs
- Document certificate setup process

#### Work Package 3: Database Production Hardening (P1)

**Objective:** Make SQLite production-safe.

Tasks:
- Implement automated WAL-based backup script
- Add connection pooling configuration to all 4 services (use shared wrapper)
- Add `_foreign_keys=on` to all database connections
- Add periodic `PRAGMA integrity_check` to health checks
- Add production bootstrap mode (skip seeds)
- Add `_busy_timeout` to raw sql.Open calls

#### Work Package 4: GIS Service Production Hardening (P1)

**Objective:** Make GIS report generation production-safe.

Tasks:
- Replace hardcoded script/screenshot/report paths with configurable env vars
- Add unique temp file naming (UUID) for concurrent request isolation
- Implement configurable report persistence (save vs. temp)
- Add report cleanup schedule (cron or TTL)
- Make Playwright browser path configurable
- Document system requirements for Chromium on production server

#### Work Package 5: Security Hardening (P1)

**Objective:** Fix critical and high-severity security findings.

Tasks:
- Remove hardcoded JWT secret fallback (covered in WP1)
- Add rate limiting to nginx and/or services
- Restrict CORS origins per environment
- Add `Access-Control-Max-Age` header
- Consider HttpOnly cookie for token storage (vs localStorage)
- Add `GIN_MODE=release` to production defaults

#### Work Package 6: Logging and Observability (P2)

**Objective:** Implement structured logging.

Tasks:
- Add structured JSON logging to all Go services (slog or zerolog)
- Add correlation ID propagation (request ID header)
- Add nginx JSON access log format
- Add log rotation for nginx files
- Add startup/shutdown audit events
- Add health check logging suppression

#### Work Package 7: Build Pipeline (P2)

**Objective:** Create reproducible production builds.

Tasks:
- Add CI/CD pipeline (GitHub Actions or equivalent)
- Create Makefile for build commands
- Pre-build Go binaries for production
- Add Docker image tagging strategy
- Add container registry push to CI
- Add `npm install` to frontend Docker build stage

#### Work Package 8: Verification and Testing (P2)

**Objective:** Validate production deployment.

Tasks:
- Add Docker Compose production profile
- Add smoke test suite (all services start, health checks pass, auth works)
- Add database migration integration tests
- Add backup/restore test
- Add security scan to CI

### 13.3 Implementation Order

```
Phase 3B Sprint 1 (Critical)
  WP1: Configuration Centralization
  WP2: TLS Termination
  └── Must be completed before any production deployment attempt

Phase 3B Sprint 2 (High)
  WP3: Database Production Hardening
  WP4: GIS Service Production Hardening
  WP5: Security Hardening

Phase 3B Sprint 3 (Medium)
  WP6: Logging and Observability
  WP7: Build Pipeline
  WP8: Verification and Testing
```

### 13.4 Hard Dependencies

| Task | Depends On | Rationale |
|------|-----------|-----------|
| All TLS work (WP2) | WP1 | Must configure ports before configuring TLS |
| GIS hardening (WP4) | WP1 | Must configure paths before hardening GIS |
| Security hardening (WP5) | WP1 | Must have configurable JWT_SECRET before removing fallback |
| Backup strategy (WP3) | None | Can be implemented independently |
| Structured logging (WP6) | None | Can be implemented independently |
| CI/CD pipeline (WP7) | WP1, WP2 | Must have production-ready code before building pipeline |
| Verification (WP8) | All | Must have all changes before final verification |

---

## 14. Prioritized Task List

### 14.1 P0 — Critical (Production Blockers)

| ID | Task | Risk Addressed | Files | Effort |
|----|------|---------------|-------|--------|
| TASK-001 | Eliminate hardcoded relative paths in GIS report service | RISK-001 | `report_service.go` | 2h |
| TASK-002 | Add TLS termination to nginx | RISK-002 | `agronexus.conf` | 4h |
| TASK-003 | Remove hardcoded JWT secret fallback; fail at startup if unset | RISK-003 | 4 config files, 4 main.go | 2h |
| TASK-004 | Fix customer-service database path to use shared config | RISK-004 | `customer-service/cmd/main.go:20` | 30min |
| TASK-005 | Add CGO build deps to customer-service Dockerfile | RISK-009 | `backend/customer-service/Dockerfile` | 15min |

### 14.2 P1 — High (Required for Production)

| ID | Task | Risk Addressed | Effort |
|----|------|---------------|--------|
| TASK-006 | Make customer-service port configurable via env | RISK-005 | 30min |
| TASK-007 | Add `_foreign_keys=on` to all database connections | RISK-006 | 30min |
| TASK-008 | Add connection pooling config to all 4 services | RISK-007 | 1h |
| TASK-009 | Implement SQLite backup strategy | RISK-008 | 4h |
| TASK-010 | Ensure frontend works without Vite proxy in production | RISK-010 | 2h |
| TASK-011 | Add `.env` to `.gitignore`; create `.env.example` | RISK-011 | 15min |
| TASK-012 | Use unique temp filenames for report generation | RISK-013 | 1h |
| TASK-013 | Add rate limiting to nginx | RISK-002, RISK-003 | 2h |
| TASK-014 | Restrict CORS origins per environment | RISK-019 | 30min |
| TASK-015 | Add nginx security headers | RISK-002 | 30min |
| TASK-016 | Pre-build Go binaries for production (not `go run`) | RISK-017 | 2h |
| TASK-017 | Production bootstrap mode — skip seed data | RISK-018 | 2h |

### 14.3 P2 — Medium (Important for Operations)

| ID | Task | Risk Addressed | Effort |
|----|------|---------------|--------|
| TASK-018 | Add structured JSON logging to all services | RISK-015, RISK-016 | 1d |
| TASK-019 | Add correlation ID propagation | RISK-015 | 1d |
| TASK-020 | Add nginx JSON log format | RISK-016 | 30min |
| TASK-021 | Add log rotation for nginx | RISK-016 | 30min |
| TASK-022 | Add CI/CD pipeline | RISK-020 | 2d |
| TASK-023 | Add Docker Compose production profile | RISK-020 | 1d |
| TASK-024 | Create Makefile for build commands | RISK-017 | 2h |
| TASK-025 | Add startup/shutdown audit events | RISK-015 | 1h |
| TASK-026 | Add report persistence with cleanup policy | RISK-012 | 2h |
| TASK-027 | Make Playwright browser path configurable | RISK-014 | 30min |
| TASK-028 | Add health check logging suppression | RISK-015 | 30min |

### 14.4 Task Count Summary

| Priority | Count | Total Effort |
|----------|-------|-------------|
| P0 (Critical) | 5 | ~9 hours |
| P1 (High) | 12 | ~16 hours |
| P2 (Medium) | 11 | ~6.5 days |
| **Total** | **28** | **~8 days** |

---

## 15. Validation Report

### 15.1 Investigation Scope Validation

| Requirement | Status | Evidence |
|------------|--------|----------|
| Complete deployment architecture documented | ✅ | Section 1 — 6 components identified, mapped, and documented |
| Component dependency graph produced | ✅ | Section 2 — dependency matrix, startup graph, dependency types |
| Service startup sequence documented | ✅ | Section 3 — launcher and docker-compose flows, parallel opportunities, critical path |
| Environment variable inventory complete | ✅ | Section 4 — 11 variables documented, used/unused/duplicate/deprecated |
| Configuration inventory complete | ✅ | Section 5 — 6 config sources, 10 hardcoded paths, 6 port configurations |
| Reverse proxy analysis complete | ✅ | Section 6 — 9 routes, all proxy headers, 12 missing production features |
| GIS deployment requirements documented | ✅ | Section 7 — 8 dependencies, full report flow, 9 risks identified |
| Database deployment analysis complete | ✅ | Section 8 — 4 services, 10 migrations, 4 seeds, 9 risks identified |
| Security assessment complete | ✅ | Section 9 — 10 findings, 4 security classifications, 3 secrets assessed |
| Logging assessment complete | ✅ | Section 10 — 6 components, 8 gaps identified, 4 recommendations |

### 15.2 Deliverable Validation

| Deliverable | Status | Location |
|------------|--------|----------|
| 1. Deployment Architecture Diagram | ✅ | Section 1 |
| 2. Component Dependency Graph | ✅ | Section 2 |
| 3. Service Startup Sequence | ✅ | Section 3 |
| 4. Environment Variable Inventory | ✅ | Section 4 |
| 5. Configuration Inventory | ✅ | Section 5 |
| 6. Reverse Proxy Analysis | ✅ | Section 6 |
| 7. GIS Deployment Analysis | ✅ | Section 7 |
| 8. Database Deployment Analysis | ✅ | Section 8 |
| 9. Security Assessment | ✅ | Section 9 |
| 10. Logging Assessment | ✅ | Section 10 |
| 11. Deployment Risk Register | ✅ | Section 11 |
| 12. Production Readiness Score | ✅ | Section 12 — 2.7/10 |
| 13. Recommended Phase 3B Implementation Plan | ✅ | Section 13 |
| 14. Prioritized Task List | ✅ | Section 14 — 28 tasks |
| 15. Validation Report | ✅ | Section 15 |

### 15.3 Success Criteria Validation

| Criterion | Status | Assessment |
|-----------|--------|------------|
| Phase 3B can proceed without further discovery | ✅ PASS | All components documented, all risks identified, all tasks scoped |
| Report complete enough for unfamiliar engineer | ✅ PASS | Every finding includes evidence, file path, reasoning, severity, and recommended action |
| No code modifications made | ✅ PASS | Zero files modified in backend, frontend, database, config, or infrastructure |
| No commits made | ✅ PASS | No `git commit` executed |
| No configuration changes | ✅ PASS | No `.env`, `docker-compose.yml`, `nginx/*`, or other configs modified |

### 15.4 Files Examined

**Total files read during investigation:** 76+

**Key files examined:**
- `backend/auth-service/cmd/main.go`, `internal/config/config.go`, `Dockerfile`
- `backend/customer-service/cmd/main.go`, `internal/config/database.go`, `internal/services/*`, `Dockerfile`
- `backend/analytics-service/cmd/main.go`, `internal/config/database.go`, `Dockerfile`
- `backend/gis-report-service/cmd/main.go`, `internal/config/database.go`, `internal/services/report_service.go`, `internal/handlers/report_handler.go`, `Dockerfile`
- `backend/launcher/cmd/main.go`, `internal/process/child.go`, `internal/process/manager.go`, `internal/process/manager_windows.go`, `internal/process/manager_unix.go`
- `backend/launcher/internal/readiness/checker.go`, `internal/readiness/preflight.go`, `internal/readiness/preflight_windows.go`
- `backend/launcher/internal/bootstrap/runner.go`, `internal/bootstrap/migration.go`, `internal/bootstrap/seed.go`, `internal/bootstrap/normalize.go`
- `backend/launcher/internal/database/state.go`, `internal/database/schema.go`
- `backend/launcher/internal/dependencies/frontend.go`
- `backend/shared/config/env.go`, `backend/shared/database/connection.go`, `backend/shared/middleware/cors.go`, `backend/shared/middleware/jwt_middleware.go`
- `frontend/package.json`, `frontend/vite.config.ts`, `frontend/vite.config.js`, `frontend/Dockerfile`, `frontend/index.html`, `frontend/tsconfig.json`
- `frontend/src/services/*.ts` (10 files), `frontend/scripts/capture-dashboard.cjs`, `frontend/scripts/capture-map.cjs`
- `nginx/nginx.conf`, `nginx/conf.d/agronexus.conf`, `nginx/start-nginx.ps1`, `nginx/stop-nginx.ps1`, `nginx/README.md`
- `docker-compose.yml`, `.env`, `init-database.ps1`, `START_AGRONEXUS.bat`, `start-services.ps1`
- `QUICK_START.md`, `SETUP.md`, `README.md`, `CLAUDE.md`, `AGENTS.md`
- All 10 migration files (`001`–`010`), all 4 seed files
- `database.sql`, `init.sql`

---

## Appendix A: File Reference Index

| File | Line(s) | Key Finding |
|------|---------|-------------|
| `backend/gis-report-service/internal/services/report_service.go` | 29, 76, 107, 187 | Hardcoded `../../frontend/` paths |
| `backend/customer-service/cmd/main.go` | 20 | Hardcoded `../../agri-insurance.db` |
| `backend/customer-service/cmd/main.go` | 54 | Hardcoded `:8004` port |
| `backend/customer-service/internal/config/database.go` | 10 | Missing `_foreign_keys=on` |
| `backend/analytics-service/internal/config/database.go` | 17 | Missing `_foreign_keys=on` |
| `backend/gis-report-service/internal/config/database.go` | 12 | Missing `_foreign_keys=on` |
| `backend/auth-service/internal/config/config.go` | 25 | Hardcoded JWT fallback |
| `backend/customer-service/cmd/main.go` | 41 | Hardcoded JWT fallback |
| `backend/analytics-service/cmd/main.go` | 31 | Hardcoded JWT fallback |
| `backend/gis-report-service/cmd/main.go` | 33 | Hardcoded JWT fallback |
| `nginx/conf.d/agronexus.conf` | 31 | `listen 80;` — no TLS |
| `backend/shared/middleware/cors.go` | 22-29 | Development-only CORS origins |
| `backend/gis-report-service/internal/handlers/report_handler.go` | 68, 95 | `os.Remove` after download |
| `backend/launcher/internal/process/child.go` | 15-16 | Uses `go run` (dev mode) |
| `backend/customer-service/Dockerfile` | 5-7 | Missing CGO build dependencies |
| `.env` | 11 | `JWT_SECRET=agronexus-...` (development) |
| `.env` | 14 | `GIN_MODE=debug` |

## Appendix B: Quick Reference — Phase 3B Task Allocation

| Sprint | Work Package | Tasks | Estimated Effort |
|--------|-------------|-------|-----------------|
| Sprint 1 | WP1 + WP2 | TASK-001 through TASK-005 | ~9 hours |
| Sprint 2 | WP3 + WP4 + WP5 | TASK-006 through TASK-017 | ~16 hours |
| Sprint 3 | WP6 + WP7 + WP8 | TASK-018 through TASK-028 | ~6.5 days |

---

**End of Phase 3A — Permanent Deployment Investigation Report**
