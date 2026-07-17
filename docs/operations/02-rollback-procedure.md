# Rollback Procedure — AgroNexus

## Prerequisites

- Previous working binaries or Docker images preserved
- Database backup from before deployment
- Previous frontend dist preserved

## Rollback Triggers

- Health endpoints returning non-200
- Readiness check failing
- Frontend errors after deployment
- User-reported regressions

## Database Rollback

AgroNexus migrations are forward-only. To roll back:

1. Restore a pre-deployment database backup
2. Alternatively, re-bootstrap from scratch using launcher with `--reset`

## Service Rollback

1. Stop all services (Ctrl+C in launcher or kill processes)
2. Replace binaries with previous versions
3. Restore previous frontend dist
4. Restart services
5. Verify health endpoints
6. Verify frontend

## Launcher Rollback

If launcher was updated:

1. Stop launcher
2. Replace launcher binary with previous version
3. Start launcher with same flags
4. Verify all services report ready

## Quick Rollback Steps

```bash
# Stop launcher
# Replace binaries
cp -r backup/bin/ bin/
# Restore frontend
cp -r backup/frontend/dist/ frontend/dist/
# Restore database (if needed)
cp backup/agri-insurance.db agri-insurance.db
# Restart
./launcher
```

## Verification After Rollback

- `curl http://127.0.0.1:8001/health` → 200
- `curl http://127.0.0.1:8001/ready` → 200
- Frontend loads and login works
- All four services report healthy
