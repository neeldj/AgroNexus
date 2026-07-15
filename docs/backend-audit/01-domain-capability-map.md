# Domain Capability Map

| Capability | Implemented | Backend Component | Database Tables | API Endpoints | Maturity / 5 | Evidence Summary |
| --- | --- | --- | --- | --- | --- | --- |
| **Users (Roles)** | Yes | `auth-service` | `users` | `/api/auth/login` | 2/5 | Implemented but lacks IDOR protection across services. Uses bcrypt. |
| **Farmers** | Yes | `customer-service` | `farmers` | `/api/customer/farmers/*` | 1/5 | CRUD exists but `farmerId` query parameter dictates access. Completely unprotected endpoint. |
| **Land Plots (GIS)** | Yes | `gis-report-service` | `land_plots` | `/api/gis/*` | 3/5 | Valid geometry data via SpatiaLite. Lacks security on GIS boundaries. |
| **Policies** | Yes | `customer-service` | `policies` | `/api/customer/policies/*` | 1/5 | State transition constraints in schema but IDOR vulnerability on viewing/updating. |
| **Claims** | Yes | `customer-service` | `claims`, `claim_documents` | `/api/customer/claims/*` | 1/5 | Relationships tracked via foreign keys. Fully exposed endpoints. |
| **Dashboard Analytics** | Yes | `analytics-service` | N/A (Aggregations) | `/api/analytics/*` | 2/5 | Performs data aggregation. Exposed without JWT validation. |
| **OTP / MFA** | Yes | `auth-service` | `otps` | `/api/auth/verify-otp` | 1/5 | 6-digit OTP stored in plain text. Not invalidated upon failed attempts. |
| **Authentication** | Yes | `auth-service` | `users`, `refresh_tokens` | `/api/auth/*` | 2/5 | Weak JWT validation, missing refresh token rotation. |
| **Authorization / RBAC** | No | `N/A` | N/A | N/A | 0/5 | Backend fully relies on frontend enforcing roles. Customer service APIs are openly accessible. |
| **Audit Logs** | No | `N/A` | N/A | N/A | 0/5 | No tracking of actor, action, or resource modification beyond basic `updated_at`. |
| **Document Generation** | Yes | `gis-report-service` | `reports` | `/api/reports/*` | 2/5 | Basic PDF generation for GIS features but lacks storage constraints/privacy. |

## Business Invariants Analysis

* **Valid Policy Status Transitions**: Database constraints (`CHECK(status IN ('Accepted', 'Estimates & Binders', 'Open Changes', 'Cancelled'))`) exist but application-level state machine validation is missing.
* **OTP Expiration Rules**: Evaluated correctly at read-time, but OTPs are stored in plain text and not marked used until *after* success, allowing brute force.
* **Administrator Privileges**: Missing. Underwriter routes (`/api/underwriter/*`) and Customer routes (`/api/customer/*`) are equally accessible to anyone on the network.
* **Farmer Isolation**: **CRITICAL VIOLATION.** Any user can view any other user's policies or claims by simply altering the `farmerId` query parameter or `id` path parameter. Ownership checks are entirely missing.
* **Duplicate Policy Prevention**: Enforced via database `UNIQUE` constraints (`policy_number`).
* **Land Ownership Relationships**: Captured cleanly via `farmer_id` foreign key with `CASCADE` deletes in database schema.
