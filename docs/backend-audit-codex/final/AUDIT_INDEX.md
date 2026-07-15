# Complete Audit Index

## All Artifacts Under docs/backend-audit-codex/

### Evidence (Pass 1)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| evidence/00-evidence-manifest.md | Compact index of services, routes, flows, assets | Pass 1 | SERVICE-001-004, ROUTE-001-049, REQUEST_FLOW-001-006 | 4 services, 49 routes, 213 files | CANONICAL |
| evidence/01-repository-inventory.md | Full file-by-file repository inventory | Pass 1 | File classification table | 213 files, 50 Go files | CANONICAL |
| evidence/02-service-architecture.md | Per-service architecture reconstruction | Pass 1 | SERVICE-001-004 architecture fields | 4 services | CANONICAL |
| evidence/03-route-security-matrix.md | 49-route security matrix | Pass 1 | ROUTE-001-049 security fields | 49 routes, 27 client-controlled ID routes | CANONICAL |
| evidence/04-input-validation-matrix.md | Input validation coverage per route | Pass 1 | Route validation status | 49 routes: 15 VERIFIED, 8 PARTIAL, 14 ABSENT, 12 NO_INPUT | CANONICAL |
| evidence/05-domain-lifecycle-evidence.md | Policy/claim lifecycle evidence | Pass 1 | Domain lifecycle findings | 8 claim statuses, 4 policy statuses | CANONICAL |
| evidence/06-testing-code-quality-evidence.md | Test inventory and code quality | Pass 1 | Test symbols | 17 test symbols, 1 test file | CANONICAL |
| evidence/07-container-quality-evidence.md | Docker/container quality evidence | Pass 1 | CA-001-005 | 5 Dockerfiles | CANONICAL |
| evidence/08-data-privacy-evidence.md | PII inventory and data privacy | Pass 1 | PII fields | 32 PII fields, 3 log exposures | CANONICAL |
| evidence/09-supporting-verifications.md | Cross-cutting verification evidence | Pass 1 | Verification records | TLS CONFIRMED_ABSENCE, CI/CD CONFIRMED_ABSENCE | CANONICAL |

### Analysis (Passes 2-5)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| analysis/04-authentication-analysis.md | Authentication flow reconstruction | Pass 2 | AUTH-STEP-001-012, JWT forensics | 12 auth steps | CANONICAL |
| analysis/05-otp-mfa-analysis.md | OTP state machine and storage design | Pass 2 | OTP states (INITIAL, PENDING, VERIFIED, EXPIRED) | 3 states, 4 transitions | CANONICAL |
| analysis/06-authorization-analysis.md | Authorization reconstruction | Pass 2 | Role capability matrix | 3 roles, 0 authorization on business routes | CANONICAL |
| analysis/07-security-threat-analysis.md | BOLA/IDOR, trust boundaries | Pass 2 | FINDING-SEC-001, trust boundaries | 1 CONFIRMED VULNERABILITY | CANONICAL |
| analysis/08-architecture-data-reliability-analysis.md | Architecture, transactions, concurrency, reliability | Pass 3 | MUT-001-008, CONC-001-006, IDEM-001-008, ERR-001-003, RSRC-001-010, OP-001-004, CFG-001-010, INV-SCH-001-004, FINDING-ARCH-001-012 | 8 mutations, 12 findings | CANONICAL_AFTER_CORRECTION |
| analysis/09-api-contract-integration-analysis.md | API contracts, routing, frontend-backend integration | Pass 4 | R-001-049, FC-001-034, FINDING-CONTRACT-001-007 | 49 routes, 34 frontend calls | CANONICAL_AFTER_CORRECTION |
| analysis/10-pass-5a-evidence-coverage-reconciliation.md | Evidence coverage reconciliation for scoring | Pass 5A | Category coverage classification | 40 categories classified | CANONICAL |

### Scoring (Pass 5)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| scoring/13-full-parameter-audit.md | Complete 121-parameter maturity scoring | Pass 5 | PARAM-001-121, CAT-01-40 | 121 parameters, 115 scored, 6 N/A | CANONICAL |
| scoring/14-category-scorecard.md | Aggregated category scorecard | Pass 5 | Category scores | 34 scored + 6 N/A categories, 1.44/5 overall | CANONICAL |

### Validation (Passes 1-6)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| validation/pass-1-validation.md | 11-check validation of Pass 1 | Pass 1 | CHECK-P1-001-011 | 11/11 checks PASS | VALIDATION_ARTIFACT |
| validation/pass-2-validation.md | 15-check validation of Pass 2 | Pass 2 | CHECK-P2-001-015 | 15/15 checks PASS | VALIDATION_ARTIFACT |
| validation/pass-2-reconciliation.md | Source reconciliation of 8 disputed claims | Pass 2 | CONTROL-AUTH-ENFORCEMENT, CONTROL-OWNERSHIP-AUTHZ, CONTROL-ROLE-AUTHZ, FINDING-REC-001-007 | 14 claims REJECTED | VALIDATION_ARTIFACT |
| validation/PASS_2_ADVERSARIAL_REVIEW.md | Adversarial challenge (external Copilot) | Pass 2 | N/A | 14 rejected route fabrications | SUPERSEDED_INTERPRETATION |
| validation/pass-3-validation.md | 16-section validation of Pass 3 with corrections | Pass 3 | CORRECTION-001-006 | 6 corrections, 12/12 findings revalidated | VALIDATION_ARTIFACT |
| validation/pass-4-validation.md | 20-section validation of Pass 4 with corrections | Pass 4 | CORRECTION-P4-001-003 | 3 corrections, 7/7 findings cross-validated | VALIDATION_ARTIFACT |
| validation/pass-5-validation.md | 20-check adversarial validation of Pass 5 | Pass 5 | CHECK-VAL-P5-001-020, CORRECTION-P5-CONSISTENCY-001-002 | 20/20 checks PASS (original), then 2 score corrections | VALIDATION_ARTIFACT |
| validation/pass-5a-validation.md | Pass 5A validation | Pass 5A | Validation records | N/A | VALIDATION_ARTIFACT |
| validation/pass-5b-validation.md | Pass 5B validation | Pass 5B | Validation records | N/A | VALIDATION_ARTIFACT |
| validation/FINAL_VALIDATION_REPORT.md | 40-check final reconciliation (Pass 6) | Pass 6 | CHECK-FINAL-001-040 | 40 checks | VALIDATION_ARTIFACT |

### Final (Pass 6)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| final/15-master-improvement-backlog.md | Complete 30-task improvement backlog | Pass 6 | BACKEND-CODEX-P0-001-003, P1-001-005, P2-001-005, P3-001-007, P4-001-007, P5-001-002, P6-001 | 30 tasks | CANONICAL |
| final/16-task-dependency-analysis.md | Dependency graph and classification | Pass 6 | Dependency records | 6 HARD, 14 SOFT, 13 SEQUENCING_PREFERENCE | CANONICAL |
| final/17-prioritization-analysis.md | Priority value model and implementation ordering | Pass 6 | PriorityValue assignments, implementation positions | 30 positions | CANONICAL |
| final/18-previous-gemini-audit-comparison.md | Comparison with previous Gemini audit | Pass 6 | N/A | 22 comparison rows | CANONICAL |
| final/AI_HANDOFF_REPORT_CODEX.md | Self-contained handoff (Sections A-N) | Pass 6 | Handoff report | 14 sections | CANONICAL |
| final/AUDIT_INDEX.md | Complete audit index (this file) | Pass 6 | N/A | N/A | CANONICAL |

### Prompts (Supporting)

| FILE | PURPOSE | PASS_OF_ORIGIN | ID_CLASSES_OWNED | KNOWN_COUNTS | CANONICAL_STATUS |
|---|---|---|---|---|---|
| prompts/PASS_2_HYBRID.md | Prompt template for Pass 2 | Supporting | N/A | N/A | SUPPORTING_CONTEXT |
| prompts/PASS_2_ADVERSARIAL_REVIEW.md | Prompt template for adversarial review | Supporting | N/A | N/A | SUPPORTING_CONTEXT |
| prompts/PASS_2_RECONCILIATION.md | Prompt template for reconciliation | Supporting | N/A | N/A | SUPPORTING_CONTEXT |
| prompts/PASS_3_ARCHITECTURE_DATA_RELIABILITY.md | Prompt template for Pass 3 | Supporting | N/A | N/A | SUPPORTING_CONTEXT |
| prompts/PASS_6_FINAL_EXECUTION.md | Prompt template for Pass 6 | Supporting | N/A | N/A | SUPPORTING_CONTEXT |

---

## Count Summary

| Artifact Type | Count |
|---|---|
| Evidence (Pass 1) | 10 |
| Analysis (Passes 2-5) | 7 |
| Scoring (Pass 5) | 2 |
| Validation (Passes 1-6) | 10 |
| Final (Pass 6) | 6 |
| Prompts (Supporting) | 5 |
| **Total** | **40** |
