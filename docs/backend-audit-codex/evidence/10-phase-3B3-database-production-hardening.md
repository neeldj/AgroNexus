# Phase 3B.3 — Database & GIS Production Hardening

## 1. Implementation Summary

This phase hardened the SQLite production configuration, connection lifecycle, connection pooling, foreign key enforcement, GIS concurrent report generation, temporary file lifecycle, and backup readiness across all four backend services.

**Approach:** All services now use the shared `github.com/agronexus/shared/database` package for opening SQLite connections, which applies consistent PRAGMAs, connection pool limits, health checks, and graceful close semantics. Previously only the auth-service used this shared library; the customer-service, analytics-service, and gis-report-service opened bare `sql.Open()` connections with no PRAGMAs and no pool limits.

---

## 2. Files Modified

| File | Change |
|---|---|
| `backend/customer-service/internal/config/database.go` | Replaced bare `sql.Open` with shared `database.NewConnection(DefaultConfig)`; added `CloseDB()` function |
| `backend/customer-service/cmd/main.go` | Added `defer config.CloseDB()`; added signal-based graceful shutdown |
| `backend/analytics-service/internal/config/database.go` | Replaced bare `sql.Open`+Ping with shared `database.NewConnection(DefaultConfig)`; added `CloseDB()` |
| `backend/analytics-service/cmd/main.go` | Changed `defer db.Close()` to `defer config.CloseDB()`; added signal-based graceful shutdown |
| `backend/gis-report-service/internal/config/database.go` | Replaced bare `sql.Open`+Ping with shared `database.NewConnection(DefaultConfig)`; added `CloseDB()` |
| `backend/gis-report-service/cmd/main.go` | Changed `defer db.Close()` to `defer config.CloseDB()`; added signal-based graceful shutdown |
| `backend/gis-report-service/internal/handlers/report_handler.go` | Replaced fixed filenames with unique temp filenames; deferred cleanup |
| `backend/gis-report-service/internal/services/report_service.go` | Added `TempFilename()` method; updated `GenerateFilteredPDF` and `GenerateDashboardPDF` to accept output path; unique filenames |
| `backend/launcher/cmd/main.go` | Added WAL + production PRAGMAs (synchronous, cache, busy_timeout, foreign_keys) to `openBootstrapDB` |

---

## 3. SQLite PRAGMAs Applied

Every service now applies the same PRAGMAs on connection:

| PRAGMA | Value | Rationale |
|---|---|---|
| `journal_mode` | `WAL` | Write-Ahead Logging for concurrent read/write without blocking readers |
| `synchronous` | `NORMAL` | Balance between durability and write performance; sufficient for WAL mode |
| `cache_size` | `-64000` (64 MiB) | Larger page cache reduces disk I/O for report/analytics queries |
| `temp_store` | `MEMORY` | Avoids disk writes for temporary tables/indexes |
| `busy_timeout` | `5000` (5s) | Prevents immediate `database is locked` errors under contention |
| `foreign_keys` | `ON` | Enforce referential integrity at the SQLite engine level |

**Service coverage:**

| Service | Before | After |
|---|---|---|
| auth-service | ✓ (via shared package) | ✓ (unchanged) |
| customer-service | ✗ (bare `sql.Open`) | ✓ (via shared package) |
| analytics-service | ✗ (bare `sql.Open`+Ping) | ✓ (via shared package) |
| gis-report-service | ✗ (bare `sql.Open`+Ping) | ✓ (via shared package) |
| launcher (bootstrap) | partial (`_foreign_keys=on` only) | ✓ (full PRAGMA set added) |

---

## 4. Connection Pool Configuration

All services now use the shared `DefaultConfig` pool limits:

| Parameter | Value | Rationale |
|---|---|---|
| `MaxOpenConns` | 10 | Limits total concurrent SQLite connections per process; prevents file-descriptor exhaustion and lock contention |
| `MaxIdleConns` | 5 | Keeps half of max connections warm for fast response to bursts |
| `ConnMaxLifetime` | 1 hour | Recycles connections periodically to release memory and WAL resources |
| `ConnMaxIdleTime` | 10 minutes | Closes idle connections sooner to conserve resources during low traffic |

**SQLite-specific rationale:** Unlike server-based databases, SQLite's concurrency model means that more open connections does not equal more throughput. With WAL mode, multiple readers can coexist with one writer. A small pool (10 max, 5 idle) avoids lock contention while providing adequate concurrency for the expected request volume (~5 simultaneous API users).

**Service coverage:**

| Service | Before | After |
|---|---|---|
| auth-service | Pools: 10/5/1h/10m | Unchanged |
| customer-service | Go defaults (unlimited MaxOpen, 2 idle) | Pools: 10/5/1h/10m |
| analytics-service | Go defaults (unlimited MaxOpen, 2 idle) | Pools: 10/5/1h/10m |
| gis-report-service | Go defaults (unlimited MaxOpen, 2 idle) | Pools: 10/5/1h/10m |

---

## 5. GIS Concurrency Changes

### Problem

`GenerateFilteredReport` and `GenerateDashboardReport` both wrote to hardcoded filenames (`filtered_report.pdf`, `dashboard_report.pdf`) in the output directory. Concurrent requests would:
1. Overwrite each other's PDF mid-generation → corrupted output
2. Delete another request's file via `os.Remove` after sending
3. Cause race conditions on `os.Remove` between concurrent requests

### Fix

Each request now gets a unique output filename generated by `ReportService.TempFilename()`:

```go
func (s *ReportService) TempFilename(prefix, suffix string) string {
    ts := time.Now().UnixNano()
    r := rand.Int63()
    return filepath.Join(s.outputDir, fmt.Sprintf("%s_%d_%d.%s", prefix, ts, r, suffix))
}
```

This produces collision-free paths like `reports/filtered_report_1689123456789000000_123456789.pdf`.

### API Compatibility

The `Content-Disposition` header in `c.FileAttachment(outputPath, "filtered_report.pdf")` still presents the canonical filename `filtered_report.pdf` to the client. The on-disk filename is the only thing that changed. The `/api/reports/dashboard` endpoint continues to return `{"message": "dashboard report generated"}` — its behavior is unchanged.

---

## 6. Temporary File Management

### Before

- `os.Remove(path)` called after `c.FileAttachment()` — if `FileAttachment` failed partway, the remove still ran
- No defer-based cleanup — if an error occurred between file creation and FileAttachment, the orphaned file was never cleaned up
- Hardcoded filenames meant concurrent requests could delete another request's output

### After

- `defer os.Remove(outputPath)` at the point of temp file creation guarantees cleanup regardless of subsequent error or success
- Unique filenames per request eliminate cross-request interference
- Output directory (`REPORT_OUTPUT_DIRECTORY`, default: `reports`) is created once in the handler, not inside the service

### Cleanup Guarantee

```
handler receives request
  → generate unique temp path
  → defer os.Remove(path)        ← cleanup queued even before PDF generation
  → generate PDF (may fail)
  → if error: return JSON error  ← defer fires, file cleaned up
  → FileAttachment to client     ← defer fires, file cleaned up
```

---

## 7. Backup Strategy

### Database File Layout

The database consists of three files when WAL mode is active:
- `agri-insurance.db` — main database file (always present)
- `agri-insurance.db-wal` — WAL file (present during/after writes)
- `agri-insurance.db-shm` — shared memory file (present during active connections)

### Online Backup (Hot Copy) Procedure

SQLite supports online backup via the `.backup` command or the `backup_api` C API. Since Go uses `mattn/go-sqlite3` with CGo, the backup API is accessible.

**Recommended approach — SQLite `.backup` command:**

```bash
sqlite3 agri-insurance.db ".backup /backup/agri-insurance-$(date +%Y%m%d-%H%M%S).db"
```

This acquires a shared lock, reads the database (including WAL content), and writes a consistent snapshot. The backup database will be a fully self-contained file with no WAL dependency.

**Alternative — file-level copy (requires service quiescence):**

```bash
# Stop all services (or ensure no writes)
# Then safely copy:
cp agri-insurance.db backup.db
cp agri-insurance.db-wal backup.db-wal 2>/dev/null
cp agri-insurance.db-shm backup.db-shm 2>/dev/null
```

**NOT RECOMMENDED** without service quiescence — a file copy during an active write transaction produces a corrupted backup.

### Restore Procedure

```bash
# Stop all services
# Replace database
cp /backup/agri-insurance-20250101-120000.db agri-insurance.db
# Remove stale WAL/SHM files (will be recreated on next connection)
rm -f agri-insurance.db-wal agri-insurance.db-shm
# Restart services
```

### Backup Consistency Requirements

- Backup must capture a consistent state (all-or-nothing across transactions)
- `.backup` command achieves this without quiescing services
- File-level copy requires zero active writers and no uncommitted transactions
- Schedule backups via external cron/systemd timer (not implemented per requirements)

### Recovery Point Objective (RPO) / Recovery Time Objective (RTO)

- RPO: Depends on backup frequency (not implemented — external scheduler needed)
- RTO: Time to restore + restart services (typically < 30 seconds for < 1 GB database)

---

## 8. Backward Compatibility Assessment

| Aspect | Compatible? | Notes |
|---|---|---|
| HTTP API signatures | ✓ Yes | All routes, methods, request/response shapes unchanged |
| Database schema | ✓ Yes | No schema changes, no migrations |
| Database file | ✓ Yes | WAL mode already set by auth-service; other services now also set it, which is idempotent |
| API response content | ✓ Yes | `filtered_report.pdf` Content-Disposition filename unchanged |
| Development workflow | ✓ Yes | Same env vars, same startup commands |
| Docker/docker-compose | ✓ Yes | No changes to Dockerfiles or compose config |
| Launcher operation | ✓ Yes | Bootstrap PRAGMAs are idempotent; applied alongside existing foreign_keys |
| Existing connections | ✓ Yes | PRAGMAs take effect per-connection; existing WAL file is reused |
| Concurrent GIS requests | ✓ Yes | Behavioral improvement only — unique temp files, same API response |

---

## 9. Testing Evidence

### go vet — All packages pass

```
backend/shared:     ok
backend/auth-service:     ok
backend/customer-service: ok
backend/analytics-service: ok
backend/gis-report-service: ok
backend/launcher:   ok
```

### go test — All tests pass

| Package | Result | Time |
|---|---|---|
| `shared/database` | ok | 6.105s |
| `shared/middleware` | ok | 5.128s |
| `auth-service/cmd` | ok | 4.867s |
| `customer-service/cmd` | ok | 5.002s |
| `analytics-service/cmd` | ok | 5.072s |
| `gis-report-service/cmd` | ok | 5.085s |
| `launcher/cmd` | ok | 28.872s |
| `launcher/internal/bootstrap` | ok | 1.899s |
| `launcher/internal/database` | ok | 2.473s |
| `launcher/internal/dependencies` | ok | 1.077s |
| `launcher/internal/readiness` | ok | 1.085s |

### Manual verification points

- ✓ `go build` succeeds for all 5 Go modules
- ✓ All service `main()` functions compile and link with the shared `database` package
- ✓ GIS report handler no longer uses hardcoded filenames
- ✓ All `defer db.Close()` patterns converted to `defer config.CloseDB()` for proper wrapper cleanup
- ✓ All main.go files now have signal-based graceful shutdown (SIGINT/SIGTERM)
- ✓ Launcher bootstrap applies full PRAGMA set

---

## 10. Remaining Limitations

1. **Single SQLite file shared across 4 processes** — This is an architectural constraint, not addressed by this phase. SQLite handles concurrent readers + one writer in WAL mode, but high write contention across processes may still produce `database is locked` errors at scale. Mitigation: `busy_timeout=5000` and controlled pool sizes.

2. **No transaction wrapping for customer-service writes** — The customer-service performs individual `db.Exec()` calls for claims, policies, etc. without explicit `tx.Begin`/`tx.Commit`. This is pre-existing and not addressed per "Do NOT redesign application architecture" guidance.

3. **GIS report Node.js scripts are process-external dependencies** — The `capture-dashboard.cjs` and `capture-map.cjs` scripts run via `exec.Command`. Failure of these scripts (missing Node modules, headless browser issues) surfaces as a service error, not a crash. The temp file defer cleanup handles orphan files correctly regardless.

4. **No database migration for this phase** — Schema changes (WAL mode, foreign keys) are applied via PRAGMAs at connection time, not via migration files. This is correct by design — these are connection-level settings, not schema modifications.

5. **Backup is documented but not scheduled** — Per requirements, no scheduler was implemented. The `.backup` command approach is documented in Section 7 for integration with external scheduling tools (cron, Windows Task Scheduler, systemd timers).

6. **Launcher bootstrap connections are short-lived** — During bootstrap, the database is opened, PRAGMAs applied, migrations run, and the connection is closed. Pool limits are not applied to bootstrap connections since they are short-lived and non-concurrent.
