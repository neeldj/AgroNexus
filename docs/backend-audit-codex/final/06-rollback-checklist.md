# Rollback Checklist — AgroNexus v1.0.0-rc.1

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## Pre-Rollback Preparation

- [ ] Previous working binaries or Docker images preserved and accessible
- [ ] Pre-deployment database backup available (`backup/agri-insurance.db`)
- [ ] Previous frontend `dist/` preserved
- [ ] Previous `.env` file with working JWT_SECRET preserved
- [ ] Previous nginx configuration backed up
- [ ] Rollback procedure communicated to operations team

## Rollback Triggers

- [ ] Any `/health` endpoint returns non-200 after deployment
- [ ] Any `/ready` endpoint returns 503 (DB connectivity failure)
- [ ] Login flow fails for all users
- [ ] Frontend fails to load or renders errors
- [ ] User-reported regression in core workflow (policy lookup, claim submission, report generation)
- [ ] Security vulnerability discovered post-deployment
- [ ] Database integrity failure (launcher bootstrap integrity check fails)

## Rollback Procedure

### Step 1: Stop All Services

```bash
# If using launcher
# Send SIGINT (Ctrl+C) to launcher
# Or kill the launcher process
Stop-Process -Name "launcher" -Force

# If running independently, stop each service
Stop-Process -Name "auth-service" -Force
Stop-Process -Name "customer-service" -Force
Stop-Process -Name "analytics-service" -Force
Stop-Process -Name "gis-report-service" -Force
```

- [ ] All services stopped
- [ ] Verify with: `netstat -ano | findstr :8001; netstat -ano | findstr :8004; netstat -ano | findstr :8082; netstat -ano | findstr :8083`

### Step 2: Restore Database (If Needed)

```bash
# Stop all services first (see Step 1)
Copy-Item -Path "backup/agri-insurance.db" -Destination "agri-insurance.db" -Force
Remove-Item -Path "agri-insurance.db-shm", "agri-insurance.db-wal" -Force -ErrorAction SilentlyContinue
```

- [ ] Database restored from pre-deployment backup
- [ ] WAL and SHM files cleaned up
- [ ] Database file permissions verified (readable/writable)

### Step 3: Restore Backend Binaries

```bash
# Copy previous binaries
Copy-Item -Path "backup/bin/*" -Destination "backend/*/bin/" -Recurse -Force

# OR rebuild from previous tag
git checkout v1.0.0-rc.0  # Previous version tag
go build -o bin/ ./backend/*/cmd/
```

- [ ] All 4 service binaries replaced
- [ ] Launcher binary replaced (if updated)

### Step 4: Restore Frontend

```bash
Copy-Item -Path "backup/frontend/dist/*" -Destination "frontend/dist/" -Recurse -Force
```

- [ ] Frontend static files restored
- [ ] Verify: `Test-Path "frontend/dist/index.html"`

### Step 5: Restore Configuration

- [ ] Previous `.env` file restored (especially JWT_SECRET)
- [ ] Previous nginx configuration restored (if changed)
- [ ] Environment variables verified

### Step 6: Restart Services

```bash
# Start launcher
cd backend/launcher
go run ./cmd/

# OR start individual services (in order):
# 1. auth-service (port 8001)
# 2. customer-service (port 8004)
# 3. analytics-service (port 8082)
# 4. gis-report-service (port 8083)
```

## Post-Rollback Verification

- [ ] `curl http://127.0.0.1:8001/health` → 200
- [ ] `curl http://127.0.0.1:8001/ready` → 200
- [ ] `curl http://127.0.0.1:8004/health` → 200
- [ ] `curl http://127.0.0.1:8004/ready` → 200
- [ ] `curl http://127.0.0.1:8082/health` → 200
- [ ] `curl http://127.0.0.1:8082/ready` → 200
- [ ] `curl http://127.0.0.1:8083/health` → 200
- [ ] `curl http://127.0.0.1:8083/ready` → 200
- [ ] Frontend loads: `curl http://127.0.0.1:3000/` → 200
- [ ] Login flow works end-to-end
- [ ] Customer portal loads
- [ ] Underwriter portal loads
- [ ] Analytics dashboard loads
- [ ] GIS report generation works
- [ ] No unexpected errors in service logs

## Post-Rollback Actions

- [ ] Document root cause of rollback
- [ ] Add automated test to prevent regression
- [ ] Update release checklist if gap identified
- [ ] Notify stakeholders of rollback and ETA for fix
- [ ] Schedule fix deployment with new RC version

## Docker Rollback (Alternative)

If deployed via Docker Compose:

```bash
# Stop and remove containers
docker-compose down

# Restore database
Copy-Item -Path "backup/agri-insurance.db" -Destination "agri-insurance.db" -Force

# Restore previous images or rebuild from previous tag
git checkout v1.0.0-rc.0
docker-compose build

# Restart
docker-compose up -d

# Verify
docker-compose ps
docker-compose logs --tail=20
```
