# AgroNexus Quick Start

## Prerequisites

- **Go** (1.25+): [https://go.dev/dl/](https://go.dev/dl/)
- **Node.js / npm**: [https://nodejs.org/](https://nodejs.org/)

No SQLite CLI, Nginx, or administrator privileges required.

## Startup

Run from the repository root:

```
START_AGRONEXUS.bat
```

This single command:

1. Verifies Go and npm are available on PATH
2. Builds the Go launcher binary if needed
3. Validates or bootstraps the SQLite database (`agri-insurance.db`)
   - **Fresh clone**: Creates the database, runs all 10 migrations, executes 3 canonical seed files
   - **Existing**: Validates migration integrity and starts normally (no data loss)
4. Installs frontend dependencies if required (checks `package-lock.json` hash)
5. Starts all four backend services:
   - auth-service (port 8001)
   - customer-service (port 8004)
   - analytics-service (port 8082)
   - gis-report-service (port 8083)
6. Starts the frontend dev server (port 3000)
7. Supervises all processes in a single terminal window

## Access

Open [http://127.0.0.1:3000](http://127.0.0.1:3000) in your browser.

## Seeded Accounts

| Email | Password | Role |
|-------|----------|------|
| admin@test.com | admin123 | Admin |
| farmer@test.com | farmer123 | Farmer |
| underwriter@test.com | underwriter123 | Underwriter |
| customer@test.com | admin123 | Customer |

## Shutdown

Press **Ctrl+C** in the launcher terminal window. All services shut down cleanly.

## Reset

To destroy the database and start fresh:

```
START_AGRONEXUS.bat --reset
```

**WARNING**: This permanently deletes `agri-insurance.db` and all its data.

## Migration 009 Confirmation

If upgrading from a schema below migration 009:

```
START_AGRONEXUS.bat --confirm-upgrade
```

This confirms that you accept the coordinate data overwrite in migration 009.

## Legacy Database

If you have a database created by the old `init-database.ps1` script:

```
START_AGRONEXUS.bat --adopt-legacy
```
