# Remaining Technical Debt — AgroNexus

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## P0 — Production Blockers (Must Fix Before Go-Live)

| ID | Item | File(s) | Effort |
|----|------|---------|--------|
| TECDEBT-001 | Add JWT auth middleware to all 47 unprotected routes | All 4 service `cmd/main.go` | 1 day |
| TECDEBT-002 | Replace hardcoded JWT secret with env-only loading | `shared/config/env.go:115`, `.env` | 2 hours |
| TECDEBT-003 | Add resource-ownership validation (extract user from JWT, validate farmerId) | 5 handler files in customer-service | 1 day |
| TECDEBT-004 | Stop passing JWT as CLI argument; use env var or stdin | `gis-report-service/report_service.go:65,143` | 4 hours |
| TECDEBT-005 | Add file upload validation (size limit, extension, MIME, sanitize filename) | `customer-service/claim_document_handler.go` | 4 hours |
| TECDEBT-006 | Add rate limiting (Gin middleware + nginx) | All services + nginx config | 1 day |

## P1 — High Priority

| ID | Item | File(s) | Effort |
|----|------|---------|--------|
| TECDEBT-007 | Add graceful HTTP shutdown to auth-service (use Shutdown not Close) | `auth-service/cmd/main.go:46` | 2 hours |
| TECDEBT-008 | Add graceful HTTP shutdown to customer-service | `customer-service/cmd/main.go:77-81` | 2 hours |
| TECDEBT-009 | Add graceful HTTP shutdown to analytics-service | `analytics-service/cmd/main.go:54-59` | 2 hours |
| TECDEBT-010 | Add graceful HTTP shutdown to gis-report-service | `gis-report-service/cmd/main.go:56-61` | 2 hours |
| TECDEBT-011 | Close auth-service DB connection on shutdown | `auth-service/cmd/main.go:55-57` | 1 hour |
| TECDEBT-012 | Add mutex to `ReportService` + unique per-request screenshot filenames | `gis-report-service/report_service.go` | 4 hours |
| TECDEBT-013 | Add retry logic for DB operations and external process calls | All services | 1 day |
| TECDEBT-014 | Replace `fmt.Sprintf` pagination with parameterized query | `analytics-service/analytics_service.go:109` | 1 hour |
| TECDEBT-015 | Remove raw error messages from API responses | 20+ handler locations across all services | 4 hours |
| TECDEBT-016 | Add startup check for `node` availability in GIS service | `gis-report-service/cmd/main.go` | 1 hour |

## P2 — Medium Priority

| ID | Item | File(s) | Effort |
|----|------|---------|--------|
| TECDEBT-017 | Add context-cancellation propagation to DB queries | All service files | 1 day |
| TECDEBT-018 | Add prepared statement caching for high-traffic queries | All service files | 2 days |
| TECDEBT-019 | Add OTP brute-force protection (account lockout, rate limiting) | `auth-service/auth_service.go` | 4 hours |
| TECDEBT-020 | Add context timeout to `exec.Command` for Node.js scripts | `gis-report-service/report_service.go` | 2 hours |
| TECDEBT-021 | Remove sensitive data from logs (user existence, email enumeration) | `auth-service/auth_service.go:39,48,52` | 2 hours |
| TECDEBT-022 | Add panic recovery to launcher | `launcher/cmd/main.go` | 1 hour |
| TECDEBT-023 | Replace string-based error comparison with sentinel errors | `gis_handler.go:103`, `analytics_handler.go:79` | 2 hours |
| TECDEBT-024 | Fix `http.ErrServerClosed` handling in customer-service | `customer-service/cmd/main.go:78` | 1 hour |

## P3 — Low Priority / Enhancement

| ID | Item | File(s) | Effort |
|----|------|---------|--------|
| TECDEBT-025 | Add HTTPS/TLS to default nginx configuration | nginx configs + `.env` | 1 day |
| TECDEBT-026 | Propagate JWT_SECRET env var in docker-compose.yml | `docker-compose.yml` | 1 hour |
| TECDEBT-027 | Tighten CORS policy (remove trycloudflare wildcard) | `shared/middleware/cors.go:27-30` | 1 hour |
| TECDEBT-028 | Add transaction to VerifyOTP flow | `auth-service/auth_service.go:78-111` | 2 hours |
| TECDEBT-029 | Add dependency graph to launcher readiness checks | `launcher/cmd/main.go:594-619` | 1 day |
| TECDEBT-030 | Add context timeout to `db.Begin()` | `shared/database/connection.go:248` | 1 hour |
| TECDEBT-031 | Add `MaxMultipartMemory` for file uploads | `customer-service/claim_document_handler.go` | 1 hour |
| TECDEBT-032 | Make `/health` endpoint check database connectivity | All service health handlers | 2 hours |
| TECDEBT-033 | Protect `/reports/` static file serving with auth or disable | `customer-service/cmd/main.go:102` | 2 hours |
| TECDEBT-034 | Add file upload cleanup mechanism (stale files) | `customer-service` | 1 day |
| TECDEBT-035 | Replace `math/rand` with `crypto/rand` in TempFilename | `gis-report-service/report_service.go:35` | 1 hour |

---

## Summary

| Priority | Count | Estimated Effort |
|----------|-------|-----------------|
| P0 (Production Blockers) | 6 | ~3 days |
| P1 (High) | 10 | ~3 days |
| P2 (Medium) | 8 | ~5 days |
| P3 (Low/Enhancement) | 11 | ~5 days |
| **Total** | **35** | **~16 days** |
