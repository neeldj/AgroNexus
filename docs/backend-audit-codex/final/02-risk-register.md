# Risk Register — AgroNexus

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## RISK-001: Unauthenticated API Access

| Field | Value |
|-------|-------|
| **Risk** | 47 of 49 API routes have no authentication middleware |
| **Likelihood** | Certain |
| **Impact** | Catastrophic — any network-level access grants full CRUD on all data |
| **CVSS-style** | 9.8 (Critical) |
| **Status** | Open |
| **Mitigation** | Add `JWTMiddleware` to all protected route groups in all 4 services |

---

## RISK-002: Hardcoded JWT Secret

| Field | Value |
|-------|-------|
| **Risk** | JWT signing secret hardcoded in `shared/config/env.go` and `.env` committed to Git |
| **Impact** | Anyone with repo access can forge valid JWT tokens for any user, including admin |
| **Likelihood** | Certain |
| **CVSS-style** | 9.1 (Critical) |
| **Status** | Open |
| **Mitigation** | Remove from source; load only from environment variable; rotate secret; add `.env` to `.gitignore` |

---

## RISK-003: Authorization Bypass (Horizontal Privilege Escalation)

| Field | Value |
|-------|-------|
| **Risk** | 5+ customer handlers use `c.Query("farmerId")` instead of extracting user identity from JWT |
| **Impact** | Any authenticated user can access any other farmer's policies, claims, notifications, reports |
| **Likelihood** | High (trivially exploitable once authenticated) |
| **CVSS-style** | 8.1 (High) |
| **Status** | Open |
| **Mitigation** | Extract user ID from JWT context; validate resource ownership server-side |

---

## RISK-004: JWT Token Exposure via Process Listing

| Field | Value |
|-------|-------|
| **Risk** | Full `Authorization: Bearer <token>` passed as CLI argument to `exec.Command("node", token)` |
| **Impact** | JWT visible in `ps aux`, `/proc/*/cmdline`, shell history, error logs |
| **Likelihood** | High |
| **CVSS-style** | 7.5 (High) |
| **Status** | Open |
| **Mitigation** | Pass JWT via environment variable or stdin, never as CLI argument |

---

## RISK-005: No Rate Limiting

| Field | Value |
|-------|-------|
| **Risk** | No rate limiting at any layer (Gin, nginx, or infra) |
| **Impact** | Unlimited brute-force on OTP (6-digit = 1M keyspace), passwords, and API enumeration |
| **Likelihood** | High |
| **CVSS-style** | 7.5 (High) |
| **Status** | Open |
| **Mitigation** | Add `gin-contrib/ratelimit` middleware; add `limit_req_zone` to nginx |

---

## RISK-006: File Upload No Validation

| Field | Value |
|-------|-------|
| **Risk** | No file size limit, no extension validation, no content-type check, no traversal protection |
| **Impact** | Arbitrary file upload (malware/webshell); disk exhaustion |
| **Likelihood** | Medium |
| **CVSS-style** | 7.2 (High) |
| **Status** | Open |
| **Mitigation** | Add `ParseMultipartForm(maxBytes)`; validate extension and MIME type; sanitize filename |

---

## RISK-007: GIS Report Race Conditions

| Field | Value |
|-------|-------|
| **Risk** | `ReportService` has no mutex; hardcoded screenshot PNG paths overwritten by concurrent requests |
| **Impact** | Concurrent report generation produces incorrect PDFs (wrong screenshots) |
| **Likelihood** | Medium (high under concurrent load) |
| **CVSS-style** | 6.5 (Medium) |
| **Status** | Open |
| **Mitigation** | Add per-request unique screenshot filenames; add `sync.Mutex` around Node.js execution |

---

## RISK-008: No Graceful Shutdown

| Field | Value |
|-------|-------|
| **Risk** | 3 of 4 services use `router.Run()` and have no `server.Shutdown()` call on SIGINT/SIGTERM |
| **Impact** | In-flight requests abruptly terminated; potential partial DB writes |
| **Likelihood** | Medium |
| **CVSS-style** | 5.9 (Medium) |
| **Status** | Open |
| **Mitigation** | Refactor to use explicit `http.Server` with `Shutdown(ctx)` on signal |

---

## RISK-009: Zero Retry Logic

| Field | Value |
|-------|-------|
| **Risk** | No retry loops, backoff, or circuit breakers anywhere in the codebase |
| **Impact** | Transient SQLite `SQLITE_BUSY` or Node.js failure causes immediate request failure |
| **Likelihood** | Medium |
| **CVSS-style** | 5.0 (Medium) |
| **Status** | Open |
| **Mitigation** | Add retry with exponential backoff for DB operations and external process calls |

---

## RISK-010: SQL Injection via fmt.Sprintf Pagination

| Field | Value |
|-------|-------|
| **Risk** | `analytics_service.go:109` uses `fmt.Sprintf(" LIMIT %d OFFSET %d", ...)` |
| **Impact** | Integer overflow or future type change could introduce SQL injection |
| **Likelihood** | Low (currently int-typed) |
| **CVSS-style** | 3.7 (Low) |
| **Status** | Open |
| **Mitigation** | Use parameterized `?` placeholders for LIMIT/OFFSET |

---

## Risk Summary

| ID | Severity | Status | Area |
|----|----------|--------|------|
| RISK-001 | CRITICAL (9.8) | Open | Auth |
| RISK-002 | CRITICAL (9.1) | Open | Secrets |
| RISK-003 | HIGH (8.1) | Open | AuthZ |
| RISK-004 | HIGH (7.5) | Open | Secrets |
| RISK-005 | HIGH (7.5) | Open | Rate Limiting |
| RISK-006 | HIGH (7.2) | Open | File Upload |
| RISK-007 | MEDIUM (6.5) | Open | Concurrency |
| RISK-008 | MEDIUM (5.9) | Open | Reliability |
| RISK-009 | MEDIUM (5.0) | Open | Reliability |
| RISK-010 | LOW (3.7) | Open | SQL |

**Total open risks: 10** (2 Critical, 4 High, 3 Medium, 1 Low)
