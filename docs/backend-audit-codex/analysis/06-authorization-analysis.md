# Authorization Reconstruction

## Part F — Authorization Reconstruction

**Identified Roles:**
- `admin` (Found in `backend/auth-service/internal/models/user.go` struct tag validation)
- `farmer` (Found in `backend/auth-service/internal/models/user.go` struct tag validation)
- Also extracted from JWT claims in `auth-service` middleware.

**Analysis of Authentication & Authorization Scope:**
Aside from the `auth-service` which contains authentication endpoints and one JWT-protected endpoint (`ROUTE-011` Logout), **NONE** of the business-logic services (`analytics-service`, `customer-service`, `gis-report-service`) implement or attach authentication or authorization middleware to their routes. The `gin.Default()` router is used globally, and `JWTMiddleware` is omitted entirely from the router groups in these services. Consequently, there is no principal available, no role checking, and no resource ownership enforcement on any domain endpoint.

### Route Security Enforcement

| Route ID | Principal Available | Resource | Client-Controlled ID | Role Check | Ownership Check | Effective Authorization |
|---|---|---|---|---|---|---|
| ROUTE-001 | NO | Health | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-002 | NO | Dashboard | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-003 | NO | Policies | query fields | NO | NO | NO AUTHORIZATION |
| ROUTE-004 | NO | Policy | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-005 | NO | Overview | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-006 | NO | FilterOptions | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-007 | NO | Auth Login | login credentials | NO | NO | NO AUTHORIZATION |
| ROUTE-008 | NO | Auth VerifyOTP | OTP / email | NO | NO | NO AUTHORIZATION |
| ROUTE-009 | NO | Auth Refresh | refresh_token | NO | NO | NO AUTHORIZATION |
| ROUTE-010 | YES (Handler validation) | Token claims | NONE | NO | NO | AUTHENTICATED ONLY |
| ROUTE-011 | YES (JWTMiddleware) | Session / Token | NONE | NO | NO | AUTHENTICATED ONLY |
| ROUTE-012 | NO | Health | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-013 | NO | Farmer Profile | user id | NO | NO | NO AUTHORIZATION |
| ROUTE-014 | NO | Reports | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-015 | NO | Claim Documents | claim id | NO | NO | NO AUTHORIZATION |
| ROUTE-016 | NO | Notifications | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-017 | NO | Claim Documents | claim id | NO | NO | NO AUTHORIZATION |
| ROUTE-018 | NO | Dashboard | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-019 | NO | Notifications | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-020 | NO | Claims | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-021 | NO | Claim | claim id | NO | NO | NO AUTHORIZATION |
| ROUTE-022 | NO | Claim | request body fields | NO | NO | NO AUTHORIZATION |
| ROUTE-023 | NO | Land Plots | user id | NO | NO | NO AUTHORIZATION |
| ROUTE-024 | NO | Profile Update | request body fields | NO | NO | NO AUTHORIZATION |
| ROUTE-025 | NO | Policies | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-026 | NO | Policy | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-027 | NO | Change Request | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-028 | NO | Cancel Request | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-029 | NO | Claim | claim id | NO | NO | NO AUTHORIZATION |
| ROUTE-030 | NO | Notification | notification id | NO | NO | NO AUTHORIZATION |
| ROUTE-031 | NO | Policies | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-032 | NO | Policy | request body fields | NO | NO | NO AUTHORIZATION |
| ROUTE-033 | NO | Policy | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-034 | NO | Policy | policy id | NO | NO | NO AUTHORIZATION |
| ROUTE-035 | NO | Claims | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-036 | NO | Claim | claim id | NO | NO | NO AUTHORIZATION |
| ROUTE-037 | NO | Farmers | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-038 | NO | Land Plots | farmer id | NO | NO | NO AUTHORIZATION |
| ROUTE-039 | NO | Dashboard | farmerId query | NO | NO | NO AUTHORIZATION |
| ROUTE-040 | NO | Health | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-041 | NO | Fields | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-042 | NO | Fields | farmer id | NO | NO | NO AUTHORIZATION |
| ROUTE-043 | NO | Fields | district | NO | NO | NO AUTHORIZATION |
| ROUTE-044 | NO | Fields GeoJSON | NONE | NO | NO | NO AUTHORIZATION |
| ROUTE-045 | NO | Fields | field id | NO | NO | NO AUTHORIZATION |
| ROUTE-046 | PARTIAL (Auth Header read, not verified) | Dashboard Report | Authorization header | NO | NO | NO AUTHORIZATION |
| ROUTE-047 | PARTIAL (Auth Header read, not verified) | Filtered Report | Authorization header | NO | NO | NO AUTHORIZATION |
| ROUTE-048 | NO | Static Report File | filepath | NO | NO | NO AUTHORIZATION |
| ROUTE-049 | NO | Static Report File | filepath | NO | NO | NO AUTHORIZATION |

### Role Capability Matrix

Since NO authorization or authentication middleware exists on any business API (ROUTE-001-006, ROUTE-013-049), all backend operations are effectively public and unconstrained. The roles below represent logical/intended roles derived from the data model, but enforcement is completely missing.

| Role | Resource | Create | Read | Update | Delete | Approve | Cancel | Special Operations | Enforcement Evidence |
|---|---|---|---|---|---|---|---|---|---|
| `admin` / `underwriter` | All resources | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | N/A | NONE (Backend APIs lack authentication and authorization logic) |
| `farmer` | Own resources | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | N/A | NONE (Backend APIs lack authentication and authorization logic) |
| `anonymous` / `public` | All resources | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | Unconstrained | N/A | NONE (Backend APIs lack authentication and authorization logic) |

*(Note: While the frontend may hide UI elements based on JWT roles, the backend does not enforce these boundaries, resulting in effective public access to all data and mutations.)*
