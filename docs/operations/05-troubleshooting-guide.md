# Operational Troubleshooting Guide — AgroNexus

## Log Analysis

All services emit structured JSON logs to stdout. Format:

```json
{"timestamp":"2026-07-17T10:00:00.123456Z","level":"INFO","service":"auth-service","message":"starting service","port":"8001","request_id":"abc123"}
```

### Log Levels

| Level | Meaning |
|---|---|
| DEBUG | Development detail (not used in production) |
| INFO | Normal operation events |
| WARN | Unexpected but non-fatal conditions |
| ERROR | Operation failures (non-fatal) |
| ERROR + os.Exit | Fatal startup failure |

### Common Log Queries (PowerShell)

```powershell
# Show all ERROR level logs
Select-String '"level":"ERROR"' service.log

# Show authentication failures
Select-String '"message":"authentication failed"' service.log

# Show DB connection errors
Select-String '"message":"database ping failed"' service.log

# Show startup events
Select-String '"message":"starting service"' service.log
```

## Common Issues

### Service fails to start

1. Check if port is already in use
2. Check if DB_PATH is correct and writable
3. Check if JWT_SECRET is set (required in GIN_MODE=release)
4. Verify Go version compatibility

### Database connection refused

1. Verify DB_PATH points to a valid SQLite file
2. Check file permissions
3. Ensure enough disk space
4. Check if another process holds a lock

### Health check returns 503

1. Service process may be in startup phase
2. Database may be unavailable
3. Check service logs for specific error

### Launcher reports integrity failure

1. Database was modified outside launcher
2. Migration or seed files changed after bootstrap
3. Use `--reset` to bootstrap fresh database
4. Or restore from backup

### Correlation IDs missing from logs

1. Request may not pass through CorrelationMiddleware
2. Health, ready, and metrics endpoints include correlation IDs
3. Internal services may not propagate IDs (future enhancement)

## Diagnostic Commands

```bash
# Check if port is listening
netstat -ano | findstr :8001

# Check service is responding
curl -v http://127.0.0.1:8001/health

# Check readiness with DB ping
curl -v http://127.0.0.1:8001/ready

# Verify database file exists
Test-Path -Path "path\to\agri-insurance.db"

# Check database size
Get-Item "path\to\agri-insurance.db" | Select-Object Length
```

## Escalation Path

1. Service-level issue → Restart service
2. Database issue → Restore from backup or re-bootstrap
3. Configuration issue → Verify .env and environment variables
4. Infrastructure issue → Contact DevOps
