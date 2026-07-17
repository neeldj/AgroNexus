# Deployment Checklist — AgroNexus

## Pre-Deployment

- [ ] Verify Go version >= 1.25.0 (`go version`)
- [ ] Verify Node.js >= 18 and npm >= 9
- [ ] Verify `.env` file exists at project root with all required variables
- [ ] Run `go vet ./...` on all backend services (no warnings)
- [ ] Run `go test ./...` on all backend services (all pass)
- [ ] Run launcher tests: `go test ./backend/launcher/...` (all pass)
- [ ] Build all binaries: `go build -o bin/ ./backend/*/cmd/`

## Environment Variables

| Variable | Required | Default | Service |
|---|---|---|---|
| `DB_PATH` | Yes | `agri-insurance.db` | All |
| `JWT_SECRET` | Yes (release) | Dev fallback | All |
| `GIN_MODE` | No | `debug` | All |
| `AUTH_SERVICE_PORT` | No | `8001` | auth-service |
| `CUSTOMER_SERVICE_PORT` | No | `8004` | customer-service |
| `ANALYTICS_SERVICE_PORT` | No | `8082` | analytics-service |
| `GIS_SERVICE_PORT` | No | `8083` | gis-report-service |
| `AGRONEXUS_READINESS_TIMEOUT_SECONDS` | No | `30` | launcher |

## Service Ports

| Service | Port | Protocol |
|---|---|---|
| auth-service | 8001 | HTTP |
| customer-service | 8004 | HTTP |
| analytics-service | 8082 | HTTP |
| gis-report-service | 8083 | HTTP |
| frontend | 3000 | HTTP |

## Health Check Endpoints

- `GET /health` — Liveness probe (returns 200 if process is alive)
- `GET /ready` — Readiness probe (includes database ping)
- `GET /metrics` — Operational metrics (request count, latency, uptime)

## Deployment Steps

1. Build all services: `go build -o bin/ ./backend/*/cmd/`
2. Copy binaries, frontend dist, and database/ directory to target
3. Set environment variables (see above)
4. Verify database state with launcher: `./launcher --check`
5. Start services (prefer launcher for coordinated startup)
6. Verify health: `curl http://127.0.0.1:8001/health`
7. Verify readiness: `curl http://127.0.0.1:8001/ready`
8. Verify frontend: `curl http://127.0.0.1:3000/`

## Post-Deployment

- [ ] All /health endpoints return 200
- [ ] All /ready endpoints return 200
- [ ] Frontend loads without errors
- [ ] Login flow works
- [ ] Nginx reverse proxy is configured and reachable (if applicable)
- [ ] TLS certificates are valid (if using HTTPS)
