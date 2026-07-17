# Known Limitations — AgroNexus

**Date:** 2026-07-17
**Classification:** Phase 3C

---

## Architectural Limitations

| ID | Limitation | Impact | Notes |
|----|-----------|--------|-------|
| LIM-001 | SQLite single-file database shared across 4 services | Write contention under concurrent load; no horizontal scaling | 40 connection pool connections contending for one file |
| LIM-002 | No repository layer or ORM | Raw SQL string manipulation; fragile schema changes | All services use `*sql.DB` directly |
| LIM-003 | No event bus or message queue | Synchronous inter-service coupling; no async workflows | Currently not required, but limits future extensibility |
| LIM-004 | No API versioning | Breaking changes affect all clients simultaneously | All routes are unversioned (`/api/...`) |
| LIM-005 | No service discovery or configuration server | Hardcoded ports and addresses; manual reconfiguration | Nginx acts as static reverse proxy |
| LIM-006 | No read-replica or database sharding | Single point of failure for all services | SQLite limitation |
| LIM-007 | Forward-only migrations | No down migrations; rollback requires DB restore | Documented in rollback procedure |

## Security Limitations

| ID | Limitation | Impact | Notes |
|----|-----------|--------|-------|
| LIM-008 | No authentication on 47/49 routes | Full data access to anyone with network access | P0 blocker |
| LIM-009 | Hardcoded JWT secret in source | Anyone with repo access can forge tokens | P0 blocker |
| LIM-010 | No authorization model beyond JWT claims | No resource-level access control | `farmerId` pattern bypasses auth |
| LIM-011 | No rate limiting on any endpoint | Unlimited brute-force on login, OTP, API | P0 blocker |
| LIM-012 | 6-digit numeric OTP with no rate limiting | 1M keyspace brute-forceable within validity window | No account lockout |
| LIM-013 | JWT tokens exposed as CLI arguments | Visible in process listings | P0 blocker |
| LIM-014 | No TLS on service-to-service communication | Plain HTTP between nginx and services | Defense-in-depth gap |
| LIM-015 | No input schema versioning or migration | API contract changes break existing clients | |
| LIM-016 | No Content Security Policy headers | Potential XSS vector (no explicit CSP) | |

## Performance Limitations

| ID | Limitation | Impact | Notes |
|----|-----------|--------|-------|
| LIM-017 | No connection pooling tuning per service | All services use default pool (10 max open) | May need tuning per workload |
| LIM-018 | No prepared statement caching | Full prepare-execute cycle on every query | Acceptable for low-to-medium traffic |
| LIM-019 | PDF generation buffers entirely in memory | Memory proportional to PDF content size | Acceptable for small-to-medium reports |
| LIM-020 | Node.js/Chromium spawned per PDF request | Resource-intensive; no process pool | 500MB+ RAM per Chromium instance |
| LIM-021 | No database query context cancellation | Queries continue even if client disconnects | Wasted resources under high concurrency |

## Reliability Limitations

| ID | Limitation | Impact | Notes |
|----|-----------|--------|-------|
| LIM-022 | No graceful shutdown in 3 services | In-flight requests terminated on restart | P1 debt |
| LIM-023 | No retry logic anywhere | Transient failures fail immediately | P1 debt |
| LIM-024 | GIS report generation has race conditions | Concurrent requests produce incorrect PDFs | P1 debt |
| LIM-025 | No health check dependency verification | `/health` returns 200 even if DB is down | Minor gap |
| LIM-026 | No structured error types | String-based comparison is fragile | P2 debt |

## Operational Limitations

| ID | Limitation | Impact | Notes |
|----|-----------|--------|-------|
| LIM-027 | No monitoring or alerting | No visibility into service health, performance, errors | No Prometheus, Grafana, or equivalent |
| LIM-028 | No centralized logging | Each service logs to stdout independently | Correlation IDs exist but limited propagation |
| LIM-029 | No backup automation | Database backup is manual | Documented but not automated |
| LIM-030 | No CI/CD pipeline | No automated testing, building, or deployment | Manual build + deploy only |
| LIM-031 | No container orchestration | Docker Compose only; no Kubernetes, swarm, or similar | Hand-rolled launcher replaces orchestration |
| LIM-032 | Windows-only launcher features | Job objects, port detection are Windows-specific | Unix fallback exists but is simpler |

## Feature Limitations

| ID | Limitation | Notes |
|----|-----------|-------|
| LIM-033 | No email/SMS delivery for OTP | OTPs displayed in UI only; no external notification |
| LIM-034 | No production secrets management | Secrets in `.env` file; no Vault, AWS Secrets Manager, etc. |
| LIM-035 | No user registration flow | Users created via seed data only |
| LIM-036 | No pagination on list endpoints | Claims, notifications lists return all rows |
| LIM-037 | No search functionality | No full-text search on policies, farmers, claims |
| LIM-038 | No export formats beyond PDF/GeoJSON | No CSV, XLSX, or other common formats |
| LIM-039 | No multi-language/i18n support | UI and data are English-only |
| LIM-040 | No accessibility compliance | No WCAG, ARIA, or screen-reader testing |
| LIM-041 | No audit log | No record of who performed what action and when |
| LIM-042 | No soft-delete | Records are hard-deleted from DB |
