# Security Threat and BOLA/IDOR Analysis

## Part G — BOLA/IDOR Analysis

The analysis confirms a system-wide lack of authentication and authorization enforcement across all business logic domains (`analytics-service`, `customer-service`, `gis-report-service`). 

### FINDING-SEC-001
TITLE: Missing Authentication and Authorization Enables System-Wide BOLA/IDOR
CLASSIFICATION: CONFIRMED VULNERABILITY
CONFIDENCE: HIGH
SEVERITY: CRITICAL
ATTACK_PREREQUISITE: Network access to the backend API.
ATTACKER_CONTROLLED_INPUT: URL path parameters (e.g., `:id`, `:farmerID`) and query parameters (e.g., `?farmerId=`) across 27+ domain routes.
AFFECTED_ROUTE_IDS: ROUTE-013 through ROUTE-030, ROUTE-032 through ROUTE-034, ROUTE-036, ROUTE-038 through ROUTE-039, ROUTE-042, ROUTE-045, and ROUTE-004.
AUTHENTICATION_STATE: Unauthenticated (No `JWTMiddleware` is attached to these routes in their respective `cmd/main.go` files).
AUTHORIZATION_FAILURE: No ownership checks or role validation is performed in the handlers or service layers.
DATABASE_PATH: Handlers directly extract the attacker-controlled `id` from the request and pass it to service layers (e.g., `GetFarmerProfile(farmerID)`), which execute `SELECT` or `UPDATE` statements directly against the SQLite database using that ID.
ATTACK_PATH: An attacker sends an unauthenticated HTTP request (e.g., `GET /api/customer/farmers/FARM-999`). The request reaches `customer-service`, which routes it to `FarmerHandler.GetProfile`. The handler extracts `FARM-999` and queries the database. Data belonging to that specific farmer is returned, bypassing all logical boundaries.
DATA_AT_RISK: All PII (Farmers), Policies, Claims, Land Plots, and Notifications.
BUSINESS_IMPACT: Total compromise of data confidentiality and integrity. Attackers can view, modify, or withdraw claims and policies belonging to any user.
EXISTING_MITIGATION: None on the backend. (Frontend routing hides UI elements, but APIs are exposed).
MISSING_MITIGATION: Global authentication middleware and resource ownership validation (e.g., comparing the requested `farmer_id` against the `user_id` from the JWT claims).
REPOSITORY_EVIDENCE: `backend/customer-service/cmd/main.go` (lacks middleware), `backend/customer-service/internal/handlers/farmer_handler.go:GetProfile` (no token validation or ownership check before database query).

## Part H — Trust Boundary and API Security Analysis

### Verified Trust Boundaries
- **Browser → Nginx**: External traffic enters via reverse proxy.
- **Nginx → Backend Services**: Nginx routes traffic to `analytics-service`, `auth-service`, `customer-service`, and `gis-report-service` on their respective internal ports.
- **Backend → SQLite**: All services share a direct connection to `agri-insurance.db` via the filesystem.
- **Backend → Filesystem**: `customer-service` writes to `uploads/claims/` and reads from `reports/`. `gis-report-service` writes to `reports/`.
- **Backend → External Process**: `gis-report-service` executes an external Node.js process (`capture-dashboard.cjs`, `capture-map.cjs`) to generate PDFs.

### API Security Risks

**Broken Object Level Authorization (BOLA/IDOR)**
- **Status**: CONFIRMED VULNERABILITY (See FINDING-SEC-001).

**Broken Authentication**
- **Status**: CONFIRMED VULNERABILITY
- **Description**: Authentication is fundamentally broken because it is not enforced on the APIs that serve sensitive data. The `auth-service` issues tokens, but the resource services do not validate them.

**Broken Function Level Authorization**
- **Status**: CONFIRMED VULNERABILITY
- **Description**: Underwriter endpoints (e.g., `PUT /api/underwriter/claims/:id/status`) are completely public. Any user can approve or reject claims.

**Unrestricted Resource Consumption**
- **Status**: HIGH-CONFIDENCE SECURITY WEAKNESS
- **Description**: There is no rate limiting middleware in the Gin routers or explicit limits in the Nginx configuration. This enables brute-force attacks against the 6-digit OTP verification endpoint and DoS attacks via the heavy PDF generation endpoints.

**Command Injection / Process Execution**
- **Status**: POTENTIAL RISK
- **Description**: `gis-report-service` uses `os/exec.Command("node", ...)` and passes attacker-controlled input (e.g., `district`, `crop`, `farmer`) directly to the Node.js script. While Go's `exec.Command` prevents direct OS shell injection, the safety relies entirely on how the Node script handles `process.argv`. 

**CORS Configuration**
- **Status**: POTENTIAL RISK
- **Description**: CORS is configured to allow `http://localhost:3000` and `http://127.0.0.1:3000` with `AllowCredentials: true`. This is a development configuration that should not be deployed to production.

**Path Traversal**
- **Status**: SAFE BY IMPLEMENTATION
- **Description**: Static file serving (`/reports`) uses Gin's `router.Static`, which automatically cleans paths and prevents directory traversal attacks.

**JWT Weaknesses**
- **Status**: DEFENSE-IN-DEPTH GAP
- **Description**: Refresh tokens are stored in the database but are not rotated upon use. If a refresh token is compromised, an attacker can maintain access until the user explicitly logs out (which triggers revocation).

**OTP Storage**
- **Status**: HIGH-CONFIDENCE SECURITY WEAKNESS
- **Description**: OTPs are stored in plaintext in the database. An offline database compromise would expose all active OTPs, though their short 5-minute validity window partially mitigates the practical impact.
