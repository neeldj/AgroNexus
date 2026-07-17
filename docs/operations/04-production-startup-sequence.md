# Production Startup Sequence — AgroNexus

## Sequence Diagram

```
1. Load .env file
2. Initialize structured logger (JSON output)
3. Validate required environment variables (fail fast)
4. Connect to database (with WAL mode, connection pooling)
5. Initialize services and handlers
6. Register routes:
   - Public: /api/auth/login, /api/auth/verify-otp, etc.
   - Protected: /api/customer/*, /api/underwriter/*, /api/*
   - Observability: GET /health, GET /ready, GET /metrics
7. Start HTTP server on configured port
8. Signal readiness (log message, /ready returns 200)

Launcher coordinates startup:
1. Detect database state → bootstrap/validate
2. Start child processes in parallel
3. Poll /health on each service until 200
4. Declare all services ready
```

## Startup Order

```
1. Database (must exist or be created by launcher bootstrap)
2. auth-service (port 8001)
3. customer-service (port 8004)
4. analytics-service (port 8082)
5. gis-report-service (port 8083)
6. frontend (port 3000)
```

Note: Services are independent and can start in any order. The launcher starts all backend services simultaneously and waits for each to become healthy.

## Startup Verification

```bash
# Check all services report healthy
for port in 8001 8004 8082 8083; do
  curl -s http://127.0.0.1:$port/health
  echo ""
done

# Check all services report ready
for port in 8001 8004 8082 8083; do
  curl -s http://127.0.0.1:$port/ready
  echo ""
done

# Check metrics
for port in 8001 8004 8082 8083; do
  curl -s http://127.0.0.1:$port/metrics
  echo ""
done
```

## Expected Metrics Output

```json
{
  "active_requests": 0,
  "startup_time": "2026-07-17T10:00:00Z",
  "total_requests": 0,
  "uptime_seconds": 42.5
}
```
