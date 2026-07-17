# Release Checklist — AgroNexus v1.0.0-rc.1

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## Prerequisites

- [ ] All P0 technical debt items resolved (TECDEBT-001 through TECDEBT-006)
- [ ] All P1 technical debt items resolved (TECDEBT-007 through TECDEBT-016)
- [ ] No CONFIRMED VULNERABILITY items remain open in risk register
- [ ] No HIGH-CONFIDENCE SECURITY WEAKNESS items remain open in risk register

## Build Verification

- [ ] `go build ./...` in `backend/shared` — clean
- [ ] `go build ./...` in `backend/auth-service` — clean
- [ ] `go build ./...` in `backend/customer-service` — clean
- [ ] `go build ./...` in `backend/analytics-service` — clean
- [ ] `go build ./...` in `backend/gis-report-service` — clean
- [ ] `go build -o bin/launcher.exe ./cmd/` in `backend/launcher` — clean
- [ ] `go vet ./...` on all 6 modules — no warnings
- [ ] `npm run build` in `frontend` — clean (no errors)
- [ ] `npm run test` in `frontend` — TypeScript type check passes
- [ ] `docker-compose build` — all 5 images build successfully

## API Verification

- [ ] `POST /api/auth/login` returns 200 with valid credentials
- [ ] `POST /api/auth/login` returns 401 with invalid credentials
- [ ] `POST /api/auth/verify-otp` returns 200 with valid OTP
- [ ] `POST /api/auth/verify-otp` returns 401 with invalid OTP
- [ ] `POST /api/auth/refresh` returns 200 with valid refresh token
- [ ] `POST /api/auth/refresh` returns 401 with invalid refresh token
- [ ] `GET /api/auth/validate` returns 200 with valid token
- [ ] `POST /api/auth/logout` returns 200 (requires JWT)
- [ ] `GET /api/customer/dashboard?farmerId=X` returns 200
- [ ] `GET /api/customer/policies?farmerId=X` returns 200
- [ ] `GET /api/customer/claims?farmerId=X` returns 200
- [ ] `GET /api/customer/notifications?farmerId=X` returns 200
- [ ] `GET /api/customer/reports?farmerId=X` returns 200
- [ ] `GET /api/underwriter/policies` returns 200
- [ ] `GET /api/underwriter/claims` returns 200
- [ ] `GET /api/analytics/dashboard` returns 200
- [ ] `GET /health` returns 200 for all 4 services
- [ ] `GET /ready` returns 200 for all 4 services
- [ ] `GET /metrics` returns 200 for all 4 services

## Security Verification

- [ ] JWT secret is NOT hardcoded in source code
- [ ] `.env` is in `.gitignore`
- [ ] JWT secret is loaded from environment variable only
- [ ] All API routes (except login, verify-otp, health, ready, metrics) require valid JWT
- [ ] All handlers extract user identity from JWT context, not from query/body params
- [ ] JWT is NOT passed as CLI argument anywhere
- [ ] File upload enforces max size, extension whitelist, and MIME validation
- [ ] No raw error messages returned to client
- [ ] Rate limiting is active on auth endpoints (login, verify-otp)
- [ ] CORS configuration is restricted to known origins
- [ ] `GIN_MODE=release` is set for production

## Performance Verification

- [ ] Database connections are properly closed on shutdown (all services)
- [ ] HTTP graceful shutdown implemented in all 4 services
- [ ] File upload size limits configured
- [ ] GIS report service has concurrency protection (mutex + unique filenames)
- [ ] No goroutine leaks detected under load test
- [ ] SQLite busy timeout of 5s configured
- [ ] WAL mode enabled

## Reliability Verification

- [ ] Signal handling (SIGINT/SIGTERM) implemented in all services
- [ ] Retry logic added for DB operations
- [ ] `node` availability checked at GIS service startup
- [ ] Launcher panic recovery implemented
- [ ] Error comparisons use sentinel errors, not string matching
- [ ] `/health` checks database connectivity (not just static response)

## Documentation

- [ ] `JWT_SECRET` documented as required production env var
- [ ] All required env vars documented in README
- [ ] Deployment guide updated with JWT secret rotation procedure
- [ ] Rollback procedure includes JWT secret change considerations
- [ ] Known limitations document reviewed and current
- [ ] CHANGELOG or release notes prepared

## Infrastructure

- [ ] TLS certificates obtained and configured
- [ ] HTTPS nginx config validated
- [ ] `JWT_SECRET` propagated in `docker-compose.yml` or orchestration config
- [ ] Database backup procedure documented and verified
- [ ] Log aggregation configured (if applicable)
- [ ] Monitoring/alerting configured (if applicable)
- [ ] Resource limits set in Docker Compose (memory, CPU)

## Deployment

- [ ] Version tag created (`v1.0.0-rc.1`)
- [ ] Release binaries built and tagged
- [ ] Database migration plan confirmed (forward-only, checksum-verified)
- [ ] Rollback binaries preserved
- [ ] Pre-deployment database backup created
- [ ] Staged deployment passes all API verification checks
- [ ] Production deployment scheduled with maintenance window

## Post-Deployment

- [ ] All `/health` endpoints return 200
- [ ] All `/ready` endpoints return 200
- [ ] Login flow end-to-end verified
- [ ] Customer portal loads correctly
- [ ] Underwriter portal loads correctly
- [ ] Analytics dashboard loads correctly
- [ ] GIS map renders correctly
- [ ] Report generation works (dashboard + filtered)
- [ ] File upload works
- [ ] No unexpected errors in logs after 15 minutes of operation
