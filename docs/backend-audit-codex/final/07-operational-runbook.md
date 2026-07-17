# Operational Runbook — AgroNexus

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## 1. Service Map

| Service | Port | Executable | Health | Ready | Metrics |
|---------|------|------------|--------|-------|---------|
| auth-service | 8001 | `backend/auth-service/cmd/main.go` | GET /health | GET /ready | GET /metrics |
| customer-service | 8004 | `backend/customer-service/cmd/main.go` | GET /health | GET /ready | GET /metrics |
| analytics-service | 8082 | `backend/analytics-service/cmd/main.go` | GET /health | GET /ready | GET /metrics |
| gis-report-service | 8083 | `backend/gis-report-service/cmd/main.go` | GET /health | GET /ready | GET /metrics |
| frontend | 3000 | Vite dev server / static files | — | — | — |
| launcher | — | `backend/launcher/cmd/main.go` | — | — | — |
| nginx | 80/443 | nginx:alpine | — | — | — |

## 2. Startup Sequence

### 2.1 Direct (Development)

```powershell
# Option A: Launcher (recommended)
cd backend/launcher
go run ./cmd/

# Option B: Individual terminals
cd backend/auth-service && go run ./cmd/
cd backend/customer-service && go run ./cmd/
cd backend/analytics-service && go run ./cmd/
cd backend/gis-report-service && go run ./cmd/
cd frontend && npm run dev
```

### 2.2 Docker

```powershell
docker-compose up --build -d
```

### 2.3 Startup Order (Launcher)

```
1. Load .env → validate DB_PATH, ports, JWT_SECRET
2. Detect database state → bootstrap/validate
3. Start children (sequential):
   a. auth-service (8001)
   b. customer-service (8004)
   c. analytics-service (8082)
   d. gis-report-service (8083)
   e. frontend (3000)
4. Poll /health on each until 200 (default timeout: 30s)
5. Declare all services ready → log message
```

## 3. Shutdown Sequence

### 3.1 Graceful Shutdown

```powershell
# Launcher: Send SIGINT (Ctrl+C)
# Launcher will:
# 1. Signal all children to stop (10s bounded wait)
# 2. Force kill remaining after timeout
# 3. Validate port release

# Independent services: Send SIGINT per terminal
```

### 3.2 Forced Shutdown

```powershell
# Kill all service processes
Get-Process | Where-Object { $_.ProcessName -match "agri|auth|customer|analytics|gis" } | Stop-Process -Force

# Kill by port
$ports = @(8001, 8004, 8082, 8083, 3000)
foreach ($port in $ports) {
    $conn = netstat -ano | findstr ":$port "
    if ($conn) {
        $pid = $conn.Trim().Split()[-1]
        Stop-Process -Id $pid -Force
    }
}
```

## 4. Health Checks

```powershell
# Quick check all services
$services = @(8001, 8004, 8082, 8083)
foreach ($port in $services) {
    try {
        $health = Invoke-RestMethod -Uri "http://127.0.0.1:$port/health" -TimeoutSec 5
        $ready = Invoke-RestMethod -Uri "http://127.0.0.1:$port/ready" -TimeoutSec 5
        Write-Output "Service $port - Health: $($health.status) Ready: $($ready.status)"
    } catch {
        Write-Output "Service $port - UNREACHABLE"
    }
}
```

## 5. Logs

### 5.1 Log Format (JSON)

```json
{"timestamp":"2026-07-17T10:00:00.123456Z","level":"INFO","service":"auth-service","message":"starting service","port":"8001","request_id":"abc123"}
```

### 5.2 Log Query Commands

```powershell
# Errors
Select-String '"level":"ERROR"' *.log

# Auth failures
Select-String '"message":"authentication failed"' auth-output.txt

# DB ping failures
Select-String '"message":"database ping failed"' *.log

# Startup events
Select-String '"message":"starting service"' *.log

# Shutdown events
Select-String '"message":"shutting down"' *.log
```

## 6. Database Operations

### 6.1 Check Database State

```powershell
# Launcher bootstrap check
cd backend/launcher && go run ./cmd/ --check

# Manual: Check WAL mode
sqlite3 agri-insurance.db "PRAGMA journal_mode;"
```

### 6.2 Backup

```powershell
Copy-Item agri-insurance.db "backup/agri-insurance.db_$(Get-Date -Format 'yyyyMMdd_HHmmss').db"
```

### 6.3 Restore

```powershell
# Stop all services first
Copy-Item "backup/agri-insurance.db_YYYYMMDD_HHMMSS.db" agri-insurance.db -Force
Remove-Item agri-insurance.db-shm, agri-insurance.db-wal -Force -ErrorAction SilentlyContinue
```

### 6.4 Reset (from scratch)

```powershell
cd backend/launcher && go run ./cmd/ --reset
```

## 7. Common Incidents

### 7.1 Service Crash

**Symptoms:** Launcher reports child exit; service unavailable

**Actions:**
1. Check service logs for exit code and error message
2. Check for port conflicts: `netstat -ano | findstr :PORT`
3. Check DB_PATH validity
4. Restart service (launcher may auto-restart)

### 7.2 Readiness Failure (503)

**Symptoms:** `/ready` returns 503

**Actions:**
1. Check logs for DB connection errors
2. Verify DB file exists and has correct permissions
3. Check disk space: `Get-PSDrive -PSProvider FileSystem`
4. Verify DB_PATH environment variable

### 7.3 Database Integrity Failure

**Symptoms:** "BOOTSTRAP INTEGRITY FAILURE" in launcher output

**Actions:**
1. Database modified outside launcher or migration/seed files changed
2. Options:
   - `--reset`: Destroys and recreates database from scratch
   - `--adopt-legacy`: Skips migration checksum verification
   - Restore from known-good backup

### 7.4 Authentication Failures

**Symptoms:** Users cannot log in; tokens rejected

**Actions:**
1. Verify JWT_SECRET is consistent across all services
2. Check if JWT_SECRET was rotated (all services must use same secret)
3. Check auth-service logs for JWT validation errors
4. After secret rotation: restart all services; users must re-authenticate

### 7.5 Port Conflict

**Symptoms:** "address already in use" on service startup

**Actions:**
1. `netstat -ano | findstr :PORT`
2. Identify the holding process
3. Kill the process or change the service port in `.env`

### 7.6 GIS Report Generation Failure

**Symptoms:** Report PDF generation returns 500

**Actions:**
1. Check Node.js availability: `node --version`
2. Check Playwright/Chromium installation: `npx playwright --version`
3. Check screenshots directory exists and is writable
4. Check reports directory exists and is writable
5. Check disk space for PDF output
6. Review gis-report-service logs for `exec` errors

## 8. Configuration Reference

### 8.1 Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DB_PATH` | Yes | `agri-insurance.db` | Path to SQLite database file |
| `JWT_SECRET` | Yes (prod) | Dev fallback | JWT signing key (min 256 bits) |
| `AUTH_SERVICE_PORT` | No | `8001` | Auth service listen port |
| `CUSTOMER_SERVICE_PORT` | No | `8004` | Customer service listen port |
| `ANALYTICS_SERVICE_PORT` | No | `8082` | Analytics service listen port |
| `GIS_SERVICE_PORT` | No | `8083` | GIS service listen port |
| `FRONTEND_PORT` | No | `3000` | Frontend listen port |
| `GIN_MODE` | No | `debug` | Set to `release` for production |
| `LOG_LEVEL` | No | `info` | Log level (debug, info, warn, error) |
| `AGRONEXUS_READINESS_TIMEOUT_SECONDS` | No | `30` | Launcher readiness poll timeout |

### 8.2 File Paths

| Path | Purpose |
|------|---------|
| `agri-insurance.db` | SQLite database (shared across services) |
| `backend/customer-service/reports/` | Generated PDF reports |
| `backend/customer-service/uploads/claims/` | Uploaded claim documents |
| `backend/gis-report-service/reports/` | GIS-generated reports |
| `frontend/scripts/` | Playwright screenshot scripts |
| `frontend/screenshots/` | Playwright screenshot output |
| `nginx/ssl/` | TLS certificates |

## 9. Monitoring Commands

```powershell
# All services health
foreach ($p in @(8001,8004,8082,8083)) {
    $r = Invoke-WebRequest -Uri "http://127.0.0.1:$p/health" -UseBasicParsing
    Write-Output ":$p $($r.StatusCode) $($r.Content)"
}

# All services readiness
foreach ($p in @(8001,8004,8082,8083)) {
    $r = Invoke-WebRequest -Uri "http://127.0.0.1:$p/ready" -UseBasicParsing
    Write-Output ":$p $($r.StatusCode) $($r.Content)"
}

# Metrics
foreach ($p in @(8001,8004,8082,8083)) {
    $r = Invoke-WebRequest -Uri "http://127.0.0.1:$p/metrics" -UseBasicParsing
    Write-Output ":$p $($r.Content)"
}

# Database size
Get-Item agri-insurance.db | Select-Object Length

# Disk space
Get-PSDrive -PSProvider FileSystem | Where-Object Used
```
