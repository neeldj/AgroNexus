# Agricultural Insurance GIS Platform - Setup & Configuration Guide

## Overview

This is a comprehensive guide to set up and run the Agricultural Insurance GIS Platform. The platform consists of:
- **Backend**: Go microservices (Auth, Analytics, GIS Report)
- **Frontend**: React + TypeScript with Vite
- **Database**: SQLite
- **Configuration**: Centralized via `.env` file

## Project Structure

```
AgroNexus/
├── .env                                # ✓ Configuration file (created)
├── start-services.ps1                  # ✓ Main startup script
├── backend/
│   ├── auth-service/                   # Authentication & Authorization
│   │   ├── internal/config/config.go   # ✓ Updated to use .env
│   │   └── cmd/main.go
│   ├── analytics-service/              # Analytics & Reporting
│   │   ├── cmd/main.go                 # ✓ Updated to use .env
│   │   └── ...
│   ├── gis-report-service/             # GIS Field Data
│   │   ├── cmd/main.go                 # ✓ Updated to use .env
│   │   └── ...
│   └── shared/                         # Shared utilities
│       ├── config/env.go               # ✓ New centralized env loader
│       └── go.mod
├── frontend/
│   ├── src/
│   │   ├── components/dashboard/GISDashboard.tsx  # ✓ Fixed polygon rendering
│   │   └── ...
│   └── package.json
└── database/
    ├── init.ps1                        # ✓ Updated to use .env & all migrations
    ├── migrations/
    │   ├── 001_create_users.sql
    │   ├── 002_create_otps.sql
    │   ├── 003_create_refresh_tokens.sql
    │   ├── 004_create_farmers.sql
    │   ├── 005_create_land_plots.sql
    │   ├── 006_create_policies.sql
    │   ├── 007_create_reports.sql
    │   ├── 008_add_coordinates_to_land_plots.sql   # ✓ Coordinate support
    │   └── 009_populate_coordinates.sql            # ✓ Test data with coords
    └── seeds/
        └── test_data.sql
```

## Configuration (.env file)

The `.env` file contains all configuration needed for the platform:

```env
# DATABASE
DB_PATH=agri-insurance.db

# SERVICE PORTS
AUTH_SERVICE_PORT=8001
ANALYTICS_SERVICE_PORT=8082
GIS_SERVICE_PORT=8083
FRONTEND_PORT=3000

# SECURITY
JWT_SECRET=agronexus-platform-secret-key-minimum-256-bits-length-required

# DEVELOPMENT
GIN_MODE=debug
LOG_LEVEL=info
```

### Key Changes from Previous Setup:
- ✓ **Auth Service**: Port changed from 8089 → 8001
- ✓ **GIS Service**: Port changed from 8090 → 8083
- ✓ **Database Path**: Centralized instead of scattered relative paths
- ✓ **All Services**: Now use environment-based configuration

## Prerequisites

1. **Go 1.18+**: Install from [golang.org](https://golang.org)
2. **Node.js 18+**: Install from [nodejs.org](https://nodejs.org)
3. **SQLite3**: Install from [sqlite.org](https://www.sqlite.org/download.html)
   - On Windows: Download pre-compiled binary
   - Add to PATH so `sqlite3` command is available in terminal
4. **Git**: For version control

### Verify Prerequisites

```powershell
# Check Go
go version

# Check Node.js
node --version
npm --version

# Check SQLite3
sqlite3 --version
```

## Quick Start (5 minutes)

### Option 1: Automatic Setup (Recommended)

```powershell
# 1. Open PowerShell in project root
cd E:\Tech Mahindra\AgriSompu

# 2. Initialize database and start all services
powershell -ExecutionPolicy Bypass -File start-services.ps1 -InitDb

# 4. Frontend will be at http://localhost:3000
# 5. Login with:
#    Email: admin@test.com
#    Password: admin123
```

### Option 2: Manual Setup

#### Step 1: Initialize Database

```powershell
# From project root
powershell -ExecutionPolicy Bypass -File database/init.ps1
```

Expected output:
```
✓ sqlite3 found
✓ Database file created
✓ All migrations applied successfully
✓ Seed data loaded successfully
✓ Database initialization complete!
```

#### Step 2: Start Auth Service

```powershell
cd backend/auth-service
go run cmd/main.go
```

Expected output:
```
[GIN-debug] Loaded HTML Templates (0): 
Auth service listening on port 8001
```

#### Step 3: Start Analytics Service

Open new terminal:
```powershell
cd backend/analytics-service
go run cmd/main.go
```

#### Step 4: Start GIS Service

Open new terminal:
```powershell
cd backend/gis-report-service
go run cmd/main.go
```

Expected output:
```
GIS Report service starting on port 8083
```

#### Step 5: Start Frontend

Open new terminal:
```powershell
cd frontend
npm install  # First time only
npm run dev
```

Access at: http://localhost:3000

## Default Test Credentials

```
Email: admin@test.com
Password: admin123
```

```
Email: farmer@test.com
Password: farmer123
```

After login, you'll have OTP-based authentication and access to the GIS dashboard.

## Service Endpoints

| Service | Port | Base URL | Purpose |
|---------|------|----------|---------|
| Auth Service | 8001 | http://localhost:8001 | Authentication & JWT tokens |
| Analytics Service | 8082 | http://localhost:8082 | Dashboards & reporting |
| GIS Service | 8083 | http://localhost:8083 | Field boundaries & geographic data |
| Frontend Dev | 3000 | http://localhost:3000 | React application |

### Key Endpoints

**Auth Service (8001)**
- `POST /auth/login` - Login with email/password
- `POST /auth/verify-otp` - Verify OTP
- `POST /auth/refresh` - Refresh JWT token

**GIS Service (8083)**
- `GET /api/fields` - Get all fields
- `GET /api/fields/farmer/:farmerID` - Get fields for farmer
- `GET /api/fields/geojson` - Get fields as GeoJSON
- `POST /api/fields/:id/coordinates` - Update field coordinates

**Analytics Service (8082)**
- `GET /api/dashboard` - Dashboard data
- `GET /api/policies` - All policies
- `GET /api/overview` - System overview

## Troubleshooting

### Issue: "no such table: users"
**Solution**: Database hasn't been initialized. Run:
```powershell
powershell -ExecutionPolicy Bypass -File database/init.ps1
```

### Issue: Port already in use
**Solution**: Another process is using the port. Kill it:
```powershell
# Find process on port (e.g., 8001)
netstat -ano | findstr :8001

# Kill process by PID
taskkill /PID <PID> /F
```

### Issue: sqlite3 command not found
**Solution**: 
1. Download SQLite from https://www.sqlite.org/download.html
2. Extract and add to PATH
3. Verify: `sqlite3 --version`

### Issue: "failed to load .env file"
**Solution**: Make sure `.env` exists in project root:
```powershell
# Check
Test-Path .env

# View
Get-Content .env
```

### Issue: Polygon coordinates not showing on map
**Solution**: Already fixed! But if issue persists:
1. Check browser console for errors (F12 → Console)
2. Check network tab to verify GIS API returns data
3. Verify coordinates are valid numbers in database

## Development Workflow

### Making Changes

**Backend (Go)**
1. Edit code
2. Restart service: `go run cmd/main.go`

**Frontend (React)**
1. Edit code
2. Changes auto-refresh with Vite HMR
3. Verify in browser console (F12)

### Running Tests

```powershell
# Backend tests (from service directory)
go test ./...

# Frontend tests
npm test
```

### Database Migrations

To add new migrations:
1. Create `database/migrations/NNN_description.sql`
2. Update `database/init.ps1` to include in migrations list
3. Run: `powershell -ExecutionPolicy Bypass -File database/init.ps1 -Clean`

## Production Considerations

Before deploying to production:

1. **Security**
   - Change `JWT_SECRET` to a strong random value
   - Change admin password
   - Use `GIN_MODE=release`

2. **Database**
   - Use PostgreSQL instead of SQLite
   - Set up regular backups
   - Use absolute paths for database files

3. **Environment**
   - Set all environment variables in production platform
   - Use secrets management (not .env in production)
   - Use proper logging (send logs to service)

4. **API Security**
   - Add API rate limiting
   - Implement CORS properly (not */**)
   - Add request validation

## Common Commands

```powershell
# View all running services
Get-Job

# Stop a service
Stop-Job -Id <JobId>

# View service output
Receive-Job -Id <JobId>

# Restart database
powershell -ExecutionPolicy Bypass -File database/init.ps1 -Clean

# View database
sqlite3 agri-insurance.db

# List all tables
sqlite3 agri-insurance.db ".tables"

# View table structure
sqlite3 agri-insurance.db ".schema users"
```

## Support & Documentation

- **Database Schema**: See `database/migrations/`
- **API Documentation**: See `docs/design.md`
- **Requirements**: See `docs/requirements.md`
- **Tasks/Issues**: See `docs/tasks.md`

## Summary of Configuration Changes

✓ **Fixed**: 
- Auth Service port: 8089 → 8001
- GIS Service port: 8090 → 8083
- Database paths: Relative → Absolute via .env
- Config loading: Scattered → Centralized in shared/config/env.go
- Database migrations: Missing 008, 009 → All included
- Polygon rendering: Not visible → Now displaying correctly

✓ **New Files**:
- `.env` - Centralized configuration
- `backend/shared/config/env.go` - Environment loader
- `start-services.ps1` - One-command startup
- `SETUP.md` - This guide

✓ **Updated Files**:
- `backend/auth-service/internal/config/config.go`
- `backend/analytics-service/cmd/main.go`
- `backend/gis-report-service/cmd/main.go`
- `database/init.ps1`
