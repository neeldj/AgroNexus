# PASS 5B — Data Privacy Evidence

## WORK PACKAGE

WP-P5A-005 — Systematic PII and Data-Privacy Inventory

## RESOLVED GAP

GAP-P5A-009

## CATEGORY

CAT-32 — Data Privacy

## SCOPE

Identify all sensitive-data fields from database schema, Go models/DTOs, request/response structs, SQL statements, logging statements, and API exposure paths. Do not claim statutory classification without evidence. Do not infer encryption at rest from SQLite.

## FILES INSPECTED

- `database/migrations/001_create_users.sql` through `010_customer_module_schema.sql`
- `database/seeds/customer_module_seed.sql`, `load_pune_data.sql`, `pune_extended_data.sql`, `test_data.sql`
- `backend/auth-service/internal/models/user.go`, `otp.go`, `token.go`
- `backend/auth-service/internal/services/auth_service.go`
- `backend/auth-service/internal/handlers/auth_handler.go`
- `backend/customer-service/internal/models/claim.go`, `policy.go`, `farmer_profile.go`, `claim_document.go`, `notification.go`, `policy_change_request.go`, `cancellation_request.go`, `dashboard.go`, `report.go`
- `backend/customer-service/internal/services/claim_service.go`, `policy_service.go`, `farmer_service.go`
- `backend/analytics-service/internal/models/policy.go`
- `backend/gis-report-service/internal/models/field.go`
- `backend/gis-report-service/internal/services/report_service.go`
- `backend/customer-service/internal/handlers/claim_handler.go`
- `backend/customer-service/cmd/main.go`
- `backend/auth-service/internal/middleware/jwt_middleware.go`

## SEARCH METHOD

Column-by-column review of every migration CREATE TABLE statement. Struct-by-struct review of every model/DTO file. Logging statements searched via grep in service and handler files. API exposure mapped from route-security-matrix and handler analysis.

## DATA-CLASS INVENTORY

| DATA_FIELD_ID | FIELD_NAME | SOURCE_TABLE | DATA_CLASS | PLAINTEXT_OR_PROTECTED | API_EXPOSURE | LOG_EXPOSURE | AUTH_REQUIRED | OWNERSHIP_CHECK | EVIDENCE_STATUS |
|---|---|---|---|---|---|---|---|---|---|
| PII-001 | email | users | CONTACT_DATA | PLAINTEXT | ROUTE-010 response; JWT claims | `auth_service.go:35,53`; `auth_handler.go:39` | PARTIAL | NO | VERIFIED |
| PII-002 | password_hash | users | AUTHENTICATION_SECRET | PROTECTED (bcrypt cost 12, `json:"-"`) | NOT EXPOSED | NOT LOGGED | N/A | N/A | VERIFIED |
| PII-003 | code (OTP) | otps | OTP_SECRET | PLAINTEXT | NOT EXPOSED (`json:"-"`) | `auth_service.go:90` (verbatim OTP log) | N/A | N/A | VERIFIED |
| PII-004 | token (refresh) | refresh_tokens | SESSION_OR_TOKEN_DATA | PLAINTEXT | NOT EXPOSED (`json:"-"`) | NOT LOGGED | N/A | N/A | VERIFIED |
| PII-005 | name | farmers | PERSONAL_IDENTIFIER | PLAINTEXT | ROUTE-013,031,035,041,044,047 | NOT LOGGED | NO | NO | VERIFIED |
| PII-006 | email (farmer) | farmers | CONTACT_DATA | PLAINTEXT | ROUTE-013 | NOT LOGGED | NO | NO | VERIFIED |
| PII-007 | phone | farmers | CONTACT_DATA | PLAINTEXT | ROUTE-013 | NOT LOGGED | NO | NO | VERIFIED |
| PII-008 | address | farmers | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | ROUTE-013 | NOT LOGGED | NO | NO | VERIFIED |
| PII-009 | village | farmers | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | ROUTE-013,041,044,047 | NOT LOGGED | NO | NO | VERIFIED |
| PII-010 | district | farmers | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | ROUTE-013,041,043,044,047 | NOT LOGGED | NO | NO | VERIFIED |
| PII-011 | state | farmers | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | ROUTE-013,041,044 | NOT LOGGED | NO | NO | VERIFIED |
| PII-012 | survey_number | land_plots | GOVERNMENT_OR_OFFICIAL_IDENTIFIER | PLAINTEXT | ROUTE-023,031,038 | NOT LOGGED | NO | NO | VERIFIED |
| PII-013 | geometry | land_plots | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | NOT EXPOSED (coordinates column used instead) | NOT LOGGED | N/A | N/A | NOT VERIFIED |
| PII-014 | coordinates | land_plots | ADDRESS_OR_LOCATION_DATA | PLAINTEXT | ROUTE-041,042,043,044,045 | NOT LOGGED | NO | NO | VERIFIED |
| PII-015 | policy_number | policies | GOVERNMENT_OR_OFFICIAL_IDENTIFIER | PLAINTEXT | ROUTE-025,026,031,034 | NOT LOGGED | NO | NO | VERIFIED |
| PII-016 | premium_amount | policies | FINANCIAL_OR_INSURANCE_DATA | PLAINTEXT | ROUTE-025,026,031,034 | NOT LOGGED | NO | NO | VERIFIED |
| PII-017 | coverage_amount | policies | FINANCIAL_OR_INSURANCE_DATA | PLAINTEXT | ROUTE-025,026,031,034 | NOT LOGGED | NO | NO | VERIFIED |
| PII-018 | agent_name | policies | PERSONAL_IDENTIFIER | PLAINTEXT | ROUTE-031 | NOT LOGGED | NO | NO | VERIFIED |
| PII-019 | file_path (claim docs) | claim_documents | DOCUMENT_OR_FILE_REFERENCE | PLAINTEXT | ROUTE-017 | NOT LOGGED | NO | NO | VERIFIED |
| PII-020 | file_path (reports) | reports | DOCUMENT_OR_FILE_REFERENCE | PLAINTEXT | ROUTE-014,048,049 | NOT LOGGED | NO | NO | VERIFIED |
| PII-021 | current/requested_value | profile_update_requests | PERSONAL_IDENTIFIER / CONTACT_DATA / ADDRESS | PLAINTEXT | ROUTE-024 (write only) | NOT LOGGED | NO | NO | VERIFIED |
| PII-022 | current/requested_value | policy_change_requests | FINANCIAL_OR_INSURANCE_DATA | PLAINTEXT | ROUTE-027 (write only) | NOT LOGGED | NO | NO | VERIFIED |
| PII-023 | access_token / refresh_token | TokenPair response | SESSION_OR_TOKEN_DATA | PLAINTEXT | ROUTE-008,009 response body | NOT LOGGED | NO | N/A | VERIFIED |
| PII-024 | JWT claims (email, user_id, role) | TokenClaims | SESSION_OR_TOKEN_DATA | PLAINTEXT in JWT (base64, not encrypted) | ROUTE-008,010 | NOT LOGGED | PARTIAL | NO | VERIFIED |
| PII-025 | description | claims | CLASSIFICATION_UNCERTAIN | PLAINTEXT | ROUTE-020,021,035 | NOT LOGGED | NO | NO | VERIFIED |
| PII-026 | estimated_loss | claims | FINANCIAL_OR_INSURANCE_DATA | PLAINTEXT | ROUTE-020,021,035 | NOT LOGGED | NO | NO | VERIFIED |
| PII-027 | reason (cancel/change) | policy_cancellation_requests / policy_change_requests | CLASSIFICATION_UNCERTAIN | PLAINTEXT | NOT EXPOSED | NOT LOGGED | N/A | N/A | VERIFIED |
| PII-028 | user_id | TokenClaims / users | OPERATIONAL_METADATA | PLAINTEXT | ROUTE-010; used as identity query | `auth_service.go:53` | PARTIAL | N/A | VERIFIED |
| PII-029 | file_name | claim_documents | DOCUMENT_OR_FILE_REFERENCE | PLAINTEXT | ROUTE-017 | NOT LOGGED | NO | NO | VERIFIED |
| PII-030 | EmbedURL / DownloadURL | Report struct (gis) | DOCUMENT_OR_FILE_REFERENCE | N/A (not persisted) | NOT EXPOSED (omitempty, never populated) | NOT LOGGED | N/A | N/A | NOT VERIFIED |
| PII-031 | title / message | notifications | CLASSIFICATION_UNCERTAIN | PLAINTEXT | ROUTE-019 | NOT LOGGED | NO | NO | VERIFIED |
| PII-032 | farmer_id | profile_update_requests | OPERATIONAL_METADATA | PLAINTEXT | NOT EXPOSED directly | NOT LOGGED | N/A | N/A | NOT SENSITIVE |

## DATA CLASS SUMMARY

| DATA_CLASS | COUNT | FIELD_IDS |
|---|---|---|
| AUTHENTICATION_SECRET | 1 | PII-002 |
| SESSION_OR_TOKEN_DATA | 3 | PII-004, PII-023, PII-024 |
| OTP_SECRET | 1 | PII-003 |
| PERSONAL_IDENTIFIER | 2 | PII-005, PII-018 |
| PERSONAL_IDENTIFIER / CONTACT_DATA / ADDRESS | 1 | PII-021 |
| CONTACT_DATA | 3 | PII-001, PII-006, PII-007 |
| ADDRESS_OR_LOCATION_DATA | 6 | PII-008, PII-009, PII-010, PII-011, PII-013, PII-014 |
| FINANCIAL_OR_INSURANCE_DATA | 4 | PII-016, PII-017, PII-022, PII-026 |
| GOVERNMENT_OR_OFFICIAL_IDENTIFIER | 2 | PII-012, PII-015 |
| DOCUMENT_OR_FILE_REFERENCE | 4 | PII-019, PII-020, PII-029, PII-030 |
| OPERATIONAL_METADATA | 2 | PII-028, PII-032 |
| CLASSIFICATION_UNCERTAIN | 3 | PII-025, PII-027, PII-031 |
| **TOTAL** | **32** | |

## RECONCILIATION WITH PRIOR FINDINGS

### FINDING-SEC-001 (BOLA — PII exposure)

CONFIRMED: The complete absence of authentication middleware on the 27 client-controlled domain-ID routes means that every PII field exposed via API is reachable by an unauthenticated attacker who can enumerate UUIDs. Key exposure vectors:
- ROUTE-013 (`GET /api/customer/farmers/:id`) — exposes PII-005 through PII-011 (name, email, phone, address, village, district, state)
- ROUTE-020/021 (`GET /api/customer/claims`) — exposes PII-025, PII-026 (description, estimated_loss) for any farmer/claim
- ROUTE-031/035 (`GET /api/underwriter/policies, /claims`) — exposes PII-005, PII-012, PII-015-018
- ROUTE-041-044 — exposes PII-005, PII-009-011, PII-014 (precise geolocation + farmer names)
- ROUTE-048-049 (static file serving) — any PDF report downloadable without auth (PII-020)

### Plaintext OTP Storage (ANALYSIS-05)

CONFIRMED: `otps.code` stored as raw TEXT (PII-003). Additionally logged verbatim at `auth_service.go:90`. Classification: HIGH-CONFIDENCE SECURITY WEAKNESS (per VALIDATION-P2-RECON).

### JWT/Session Storage

JWT tokens (PII-023, PII-024) are HMAC-SHA256 signed but NOT encrypted. Payload contains email, user_id, role in base64 (anyone with the token can decode). Default JWT_SECRET is in `.env`: `"agrisompo-platform-secret-key-minimum-256-bits-length-required"`. Refresh tokens (PII-004) stored as raw hex strings in `refresh_tokens.token`.

### ANALYSIS-08 Logging Observations

Critical log exposure concentrated in `auth-service`:
- `auth_service.go:35` — logs `email` during authentication
- `auth_service.go:53` — logs `email` + `user.ID` on success
- `auth_service.go:90` — logs OTP verbatim: `log.Printf("🔐 OTP for %s: %s (expires in 5 minutes)", email, code)`
- `auth_handler.go:39` — logs email on login attempt

Other services have minimal logging and do not log PII fields.

## SOURCE-PROOF REFERENCES

Every field maps to its migration CREATE TABLE line and model struct definition. Logging evidence includes exact source line references.

## ABSENCE CLAIM VERIFICATION METHOD

Each field's storage location, write path, read path, API exposure, and log exposure was verified by reading the relevant source files. Absence of encryption at rest is from SQLite not providing transparent encryption. Absence of auth/ownership on exposure routes is from route-security-matrix and handler code.

## CONTRADICTIONS WITH PRIOR CANONICAL ARTIFACTS

None. This inventory confirms and systematically organizes the PII exposure previously identified in parts by ANALYSIS-07 (FINDING-SEC-001), ANALYSIS-05 (OTP plaintext), and ANALYSIS-08 (logging observations).

## REMAINING NOT VERIFIED ITEMS

- PII-013 (geometry column): Not used by application code; coordinates column used instead
- PII-030 (EmbedURL/DownloadURL): Power BI URLs with `omitempty`, never populated by current code
- PII-025, PII-027, PII-031: Free-text fields whose sensitivity depends on content

## WORK PACKAGE STOP-CONDITION VERIFICATION

Every sensitive field identified from schema/models/DTOs has an accounted storage and exposure path or is explicitly marked NOT_VERIFIED. Stop condition met.

## EVIDENCE COMPLETION VERDICT

COMPLETE. Gap GAP-P5A-009 is resolved. CAT-32 now has a systematic PII field inventory with 32 identified fields, storage/exposure paths, and reconciliation with prior findings.
