# Pass 5 — Category Scorecard

## Metadata

| Field | Value |
|-------|-------|
| **Audit Pass** | Pass 5 — Category Scorecard |
| **Source** | 13-full-parameter-audit.md (121 parameters) |
| **Scored Categories** | 34 of 40 |
| **N/A Categories** | 6 (CAT-20, CAT-21, CAT-33, CAT-34, CAT-35, CAT-39) |
| **Total Scored Parameters** | 115 |
| **N/A Parameters** | 6 |
| **Date** | 2026-07-13 |

## Overall Maturity

| Metric | Value |
|--------|-------|
| Overall average score (115 parameters) | 1.44 / 5 |
| Overall average target score | 3.77 / 5 |
| Average gap | 2.33 |
| Lowest category average | 0.00 (CAT-26 CI/CD, CAT-36 Documentation, CAT-38 Incident Readiness) |
| Highest category average | 3.00 (CAT-02 Project Structure) |
| Median category average | 1.29 |
| Score standard deviation | 0.91 |
| Parameters scored 0 | 22 |
| Parameters scored 1 | 38 |
| Parameters scored 2 | 37 |
| Parameters scored 3 | 18 |
| Parameters scored 4 | 0 |
| Parameters scored 5 | 0 |
| Parameters scored N/A | 6 |

## Maturity Level Assessment

Per AGENTS.md rules, maturity level must consider critical security boundaries, not just arithmetic average.

| Factor | Assessment |
|--------|-----------|
| Arithmetic category average | ~1.44 / 5 → Level 1 (Initial) |
| Critical security boundary (CAT-07 OTP: 1.17, CAT-08 AuthZ: 1.25) | Level 1 |
| Critical data integrity (CAT-13 Transactions: 0.60, CAT-14 Domain: 1.25) | Level 1 |
| Production readiness (CAT-37: 1.33, CAT-27 Container: 1.75) | Level 1 |
| Testing (CAT-25: 0.67, CAT-26 CI/CD: 0.00) | Level 1 |
| Observability (CAT-17: 1.00) | Level 1 |
| **Overall Maturity Level** | **Level 1 — Initial** |

The system demonstrates basic decomposition and functional capability but lacks enforced security controls, transaction integrity, automated testing, operational readiness, and observability infrastructure.

## Category Scorecard

| Category ID | Category Name | Parameters | Scored | Avg Score | Min | Max | N/A | Confidence |
|-------------|--------------|-----------|-------|----------|-----|-----|-----|-----------|
| CAT-01 | Backend Architecture | 3 | 3 | 2.67 | 2 | 3 | 0 | HIGH |
| CAT-02 | Project Structure and Code Organization | 2 | 2 | 3.00 | 3 | 3 | 0 | HIGH |
| CAT-03 | API Design | 3 | 3 | 2.00 | 1 | 3 | 0 | HIGH |
| CAT-04 | Input Validation and Sanitization | 3 | 3 | 1.67 | 1 | 2 | 0 | MEDIUM |
| CAT-05 | Error Handling | 4 | 4 | 2.00 | 1 | 3 | 0 | HIGH |
| CAT-06 | Authentication | 7 | 7 | 2.29 | 1 | 3 | 0 | HIGH |
| CAT-07 | OTP and MFA Security | 6 | 6 | 1.17 | 0 | 2 | 0 | HIGH |
| CAT-08 | Authorization and Access Control | 4 | 4 | 1.25 | 0 | 2 | 0 | HIGH |
| CAT-09 | Application Security | 2 | 2 | 2.50 | 2 | 3 | 0 | HIGH |
| CAT-10 | Secrets and Configuration | 4 | 4 | 1.25 | 0 | 2 | 0 | HIGH |
| CAT-11 | Database Architecture | 4 | 4 | 2.25 | 1 | 3 | 0 | HIGH |
| CAT-12 | Database Migrations and Data Lifecycle | 3 | 3 | 2.00 | 1 | 3 | 0 | MEDIUM |
| CAT-13 | Transactions and Data Consistency | 5 | 5 | 0.60 | 0 | 1 | 0 | HIGH |
| CAT-14 | Insurance Domain Integrity | 4 | 4 | 1.25 | 1 | 2 | 0 | HIGH |
| CAT-15 | Audit Logging | 3 | 3 | 0.33 | 0 | 1 | 0 | MEDIUM |
| CAT-16 | Application Logging | 4 | 4 | 1.25 | 0 | 2 | 0 | HIGH |
| CAT-17 | Observability | 3 | 3 | 1.00 | 0 | 2 | 0 | HIGH |
| CAT-18 | Resilience and Fault Tolerance | 3 | 3 | 0.67 | 0 | 1 | 0 | HIGH |
| CAT-19 | Go Concurrency | 3 | 3 | 1.67 | 1 | 2 | 0 | HIGH |
| CAT-20 | Caching | 1 | 0 | N/A | N/A | N/A | 1 | HIGH |
| CAT-21 | Async Processing and Background Jobs | 1 | 0 | N/A | N/A | N/A | 1 | HIGH |
| CAT-22 | External Service Integrations | 2 | 2 | 1.50 | 1 | 2 | 0 | HIGH |
| CAT-23 | Performance Engineering | 2 | 2 | 1.00 | 1 | 1 | 0 | LOW |
| CAT-24 | Scalability | 2 | 2 | 0.50 | 0 | 1 | 0 | MEDIUM |
| CAT-25 | Testing | 3 | 3 | 0.67 | 0 | 1 | 0 | HIGH |
| CAT-26 | CI/CD | 1 | 1 | 0.00 | 0 | 0 | 0 | HIGH |
| CAT-27 | Containerization | 4 | 4 | 1.75 | 1 | 2 | 0 | HIGH |
| CAT-28 | Nginx and Reverse Proxy | 3 | 3 | 0.67 | 0 | 1 | 0 | HIGH |
| CAT-29 | Health Checks and Service Lifecycle | 3 | 3 | 1.33 | 1 | 2 | 0 | HIGH |
| CAT-30 | Dependency Management | 3 | 3 | 2.00 | 0 | 3 | 0 | HIGH |
| CAT-31 | Code Quality | 3 | 3 | 0.67 | 0 | 1 | 0 | HIGH |
| CAT-32 | Data Privacy | 4 | 4 | 1.75 | 1 | 2 | 0 | HIGH |
| CAT-33 | Feature Flags | 1 | 0 | N/A | N/A | N/A | 1 | HIGH |
| CAT-34 | Multi-Tenancy | 1 | 0 | N/A | N/A | N/A | 1 | HIGH |
| CAT-35 | Event-Driven Architecture | 1 | 0 | N/A | N/A | N/A | 1 | HIGH |
| CAT-36 | Documentation | 3 | 3 | 0.00 | 0 | 0 | 0 | HIGH |
| CAT-37 | Production Readiness | 3 | 3 | 1.33 | 1 | 2 | 0 | HIGH |
| CAT-38 | Incident Readiness | 1 | 1 | 0.00 | 0 | 0 | 0 | MEDIUM |
| CAT-39 | Cost and Resource Efficiency | 1 | 0 | N/A | N/A | N/A | 1 | LOW |
| CAT-40 | Backend Engineering Principles | 8 | 8 | 2.00 | 1 | 3 | 0 | HIGH |

## Score Distribution by Coverage Classification

| Classification | Categories | Avg Score | Assessment |
|---------------|-----------|----------|------------|
| SUFFICIENT_FOR_SCORING (19) | CAT-01,02,03,05,06,07,08,09,10,11,13,16,17,18,19,22,29,37,40 | 1.59 | Most evidence-rich categories show Level 1-2 maturity |
| PARTIALLY_COVERED (12) | CAT-04,12,14,15,24,25,27,28,30,31,32,36 | 1.11 | Partial evidence confirms low maturity; no evidence that higher scores would apply |
| INSUFFICIENT_FOR_SCORING (3 scored) | CAT-23,26,38 | 0.33 | Insufficient evidence consistent with very low scores |
| NOT_CURRENTLY_JUSTIFIED (6 N/A) | CAT-20,21,33,34,35,39 | N/A | Not scored — not applicable or insufficient evidence |

## Critical Security Boundary Assessment

Per AGENTS.md: maturity level must consider critical security boundaries, not just arithmetic average.

| Security Boundary | Avg Score | Assessment |
|------------------|----------|------------|
| **CAT-07 OTP/MFA** | 1.17 | Plaintext OTP storage, no rate limiting, no MFA — CONFIRMED VULNERABILITY |
| **CAT-08 Authorization** | 1.25 | BOLA vulnerability on 27 routes, no ownership checks — CONFIRMED VULNERABILITY |
| **CAT-06 Authentication** | 2.29 | JWT-based with bcrypt passwords but no refresh tokens, no session management |
| **CAT-09 Application Security** | 2.50 | Parameterized queries prevent SQLi, but no XSS prevention, no security headers |
| **CAT-10 Secrets/Config** | 1.25 | Plaintext secrets in docker-compose, no secrets management |
| **CAT-32 Data Privacy** | 1.75 | PII inventory exists (audit-created), but PII in logs, plaintext OTP, no encryption-at-rest |

The average across these 6 security-critical categories is **1.70** — consistent with Level 1 maturity. No security boundary achieves Level 3 or above.

## Highest-Scoring Categories

| Category | Avg Score | Strength |
|----------|----------|----------|
| CAT-02 Project Structure | 3.00 | Clean module boundaries, Go convention adherence |
| CAT-06 Authentication | 2.29 | JWT with bcrypt, centralized middleware |
| CAT-01 Backend Architecture | 2.67 | Intentional 4-service decomposition |
| CAT-09 Application Security | 2.50 | Parameterized queries structurally prevent SQLi |
| CAT-11 Database Architecture | 2.25 | Normalized schema, foreign keys enabled |

## Lowest-Scoring Categories

| Category | Avg Score | Weakness |
|----------|----------|----------|
| CAT-26 CI/CD | 0.00 | Completely absent, zero automation |
| CAT-36 Documentation | 0.00 | No OpenAPI, no ADRs, no runbooks |
| CAT-38 Incident Readiness | 0.00 | No incident response plan |
| CAT-13 Transactions | 0.60 | Zero transactions, 8 multi-step mutations unprotected |
| CAT-15 Audit Logging | 0.33 | Complete absence of audit trail |

## N/A Category Justification

| Category | Justification |
|----------|--------------|
| CAT-20 Caching | No caching requirement demonstrated; SQLite read volume within capacity |
| CAT-21 Async Processing | Low-throughput insurance domain; all operations synchronous |
| CAT-33 Feature Flags | Single-team deployment; no gradual rollout requirement |
| CAT-34 Multi-Tenancy | Single-organization deployment model |
| CAT-35 Event-Driven Architecture | Synchronous request-response sufficient for current scale |
| CAT-39 Cost & Resource Efficiency | Insufficient infrastructure data for meaningful scoring |

## Parameter-Level Score Tally

| Score | Count | % of Scored |
|-------|-------|------------|
| 0 | 22 | 19.1% |
| 1 | 38 | 33.0% |
| 2 | 37 | 32.2% |
| 3 | 18 | 15.7% |
| 4 | 0 | 0.0% |
| 5 | 0 | 0.0% |
| N/A | 6 | — |

Distribution is left-skewed (concentrated at 0-2), indicating a system that is functional but lacks maturity across nearly all dimensions.

## Confidence Distribution

| Confidence | Parameter Count | % |
|-----------|----------------|---|
| HIGH | 99 | 81.8% |
| MEDIUM | 19 | 15.7% |
| LOW | 3 | 2.5% |

High confidence in 80% of parameters reflects the strength of canonical evidence artifacts (04-09) and analysis artifacts (08-09) from Passes 3-5B.

## Maturity Level Determination

| Criterion | Result |
|----------|--------|
| Arithmetic mean of category averages | 1.44 → Level 1 |
| Security boundary assessment | 1.70 → Level 1 |
| Production readiness | 0.89 → Level 1 |
| Testing + CI/CD | 0.33 → Level 1 |
| **Final Maturity Level** | **Level 1 — Initial** |
| **Final Maturity Level** | **Level 1 — Initial** |

The system is at Level 1 (Initial): processes are undocumented, security controls are absent or ad-hoc, testing is minimal, deployment is manual, and operations are reactive. The architecture shows intentional decomposition (Level 2 characteristic for CAT-01 and CAT-02), but critical gaps across security, data integrity, and operational readiness keep the overall maturity at Level 1.
