# Design Document: Agricultural Insurance GIS Reporting Platform

## Overview

The Agricultural Insurance GIS Reporting Platform is a simplified proof-of-concept system designed for agricultural insurance companies to manage land parcels, track insurance policies, and generate comprehensive GIS reports. This POC/demo version focuses on core functionality without production complexity, featuring console-logged OTP authentication (no email), interactive map visualization of insured agricultural plots, analytics dashboards for business intelligence, and professional PDF report generation with embedded map snapshots.

The architecture follows a simplified microservice pattern with three independent services (authentication, analytics, GIS reporting) built on Golang/Gin with a React/TypeScript frontend, routed through Nginx reverse proxy. SQLite with SpatiaLite extension provides a single-file database with spatial calculations for land acreage and boundary management. This POC version prioritizes rapid development and demonstration over production-grade features like Redis caching, HTTPS/TLS encryption, or SMTP email delivery. The system targets local development and demo environments only.

## Architecture

### System Architecture Overview (POC/Demo Version)

```mermaid
graph TB
    subgraph "Client Layer"
        UI[React Frontend<br/>Material UI + Leaflet<br/>Port 3000]
    end
    
    subgraph "Nginx Reverse Proxy"
        NGINX[Nginx<br/>:80<br/>HTTP Router]
    end
    
    subgraph "Microservices Layer"
        AUTH[Auth Service<br/>:8089<br/>JWT + Console OTP]
        ANALYTICS[Analytics Service<br/>:8002<br/>Dashboards]
        GIS[GIS Report Service<br/>:8003<br/>Maps + PDFs]
    end
    
    subgraph "Data Layer"
        SQLITE[(SQLite + SpatiaLite<br/>File: agri-insurance.db)]
    end
    
    subgraph "External Services"
        OSM[OpenStreetMap<br/>Tile Server]
    end
    
    UI -->|HTTP :80| NGINX
    NGINX -->|/api/auth/*| AUTH
    NGINX -->|/api/analytics/*| ANALYTICS
    NGINX -->|/api/gis/*| GIS
    NGINX -->|/* static files| UI
    
    AUTH -->|Read/Write| SQLITE
    ANALYTICS -->|Read| SQLITE
    GIS -->|SpatiaLite Queries| SQLITE
    
    UI -->|Fetch Tiles| OSM
```

**Key POC Simplifications:**
- **Nginx Reverse Proxy**: Simple HTTP routing (no HTTPS/TLS)
- **No Redis**: All data fetched from SQLite, no caching layer
- **No Email**: OTP logged to console instead of SMTP delivery
- **SQLite Database**: Single file-based database with SpatiaLite extension
- **No Rate Limiting**: Simplified authentication without security hardening
- **No CORS Complexity**: Basic configuration for demo environment

### Deployment Architecture (Local Development POC)

```mermaid
graph TB
    subgraph "Docker Compose Environment"
        subgraph "Nginx Container"
            NGINX[Nginx<br/>Port 80]
        end
        
        subgraph "Backend Containers"
            AUTH_C[auth-service<br/>Port 8089]
            ANALYTICS_C[analytics-service<br/>Port 8002]
            GIS_C[gis-report-service<br/>Port 8003]
        end
        
        subgraph "Frontend Container"
            REACT[React Static Build<br/>Served by Nginx]
        end
        
        subgraph "Data Volume"
            SQLITE_FILE[agri-insurance.db<br/>SQLite + SpatiaLite<br/>Shared Volume]
        end
    end
    
    NGINX -->|Proxy /api/auth| AUTH_C
    NGINX -->|Proxy /api/analytics| ANALYTICS_C
    NGINX -->|Proxy /api/gis| GIS_C
    NGINX -->|Serve static| REACT
    
    AUTH_C -->|Volume Mount| SQLITE_FILE
    ANALYTICS_C -->|Volume Mount| SQLITE_FILE
    GIS_C -->|Volume Mount| SQLITE_FILE
```

**POC Deployment Notes:**
- All services run as Docker containers orchestrated by Docker Compose
- SQLite database file mounted as shared volume across all services
- Nginx serves both as reverse proxy and static file server
- No separate database container needed (SQLite is file-based)
- Simple HTTP on port 80 (no TLS/HTTPS configuration)
- No external dependencies except OpenStreetMap tiles

## Components and Interfaces

### Component 1: Authentication Service

**Purpose**: Manages user authentication, authorization, JWT token lifecycle, and console-logged OTP two-factor authentication (no email for POC).

**Interface**:
```go
// REST API Endpoints
type AuthServiceAPI interface {
    // POST /api/auth/login - Initial login request
    Login(ctx *gin.Context)
    
    // POST /api/auth/verify-otp - Verify OTP and issue tokens
    VerifyOTP(ctx *gin.Context)
    
    // POST /api/auth/refresh - Refresh access token
    RefreshToken(ctx *gin.Context)
    
    // POST /api/auth/logout - Invalidate tokens
    Logout(ctx *gin.Context)
    
    // GET /api/auth/validate - Validate JWT token (internal)
    ValidateToken(ctx *gin.Context)
}

// Service Layer
type AuthService interface {
    AuthenticateUser(email, password string) (*User, error)
    GenerateOTP(userID string) (string, error)
    VerifyOTP(userID, otp string) (bool, error)
    GenerateTokenPair(user *User) (*TokenPair, error)
    RefreshAccessToken(refreshToken string) (*TokenPair, error)
    InvalidateSession(userID string) error
}
```

**Responsibilities**:
- Validate user credentials against SQLite database
- Generate 6-digit OTP codes and log to console (no email sending)
- Issue and validate JWT access tokens (15-minute expiry)
- Issue and manage refresh tokens (7-day expiry)
- Store active sessions in SQLite (no Redis caching)
- Provide token validation endpoint for other microservices
- Enforce role-based access control (Admin role for POC)

### Component 2: Analytics Service

**Purpose**: Aggregates and exposes business metrics including farmer counts, policy statistics, acreage calculations, and filtered data views (no caching for POC).

**Interface**:
```go
// REST API Endpoints
type AnalyticsServiceAPI interface {
    // GET /api/analytics/dashboard - Main dashboard metrics
    GetDashboardMetrics(ctx *gin.Context)
    
    // GET /api/analytics/farmers - List farmers with pagination
    ListFarmers(ctx *gin.Context)
    
    // GET /api/analytics/policies - List policies with filters
    ListPolicies(ctx *gin.Context)
    
    // GET /api/analytics/charts/coverage - Coverage by district
    GetCoverageChart(ctx *gin.Context)
    
    // GET /api/analytics/charts/trends - Monthly trend data
    GetTrendChart(ctx *gin.Context)
    
    // GET /api/analytics/search - Global search endpoint
    Search(ctx *gin.Context)
}

// Service Layer
type AnalyticsService interface {
    GetDashboardSummary() (*DashboardSummary, error)
    ListFarmersWithPagination(offset, limit int, filters FarmerFilters) ([]Farmer, int, error)
    ListPoliciesWithFilters(filters PolicyFilters) ([]Policy, error)
    GetCoverageByDistrict() ([]DistrictCoverage, error)
    GetMonthlyTrends(months int) ([]TrendData, error)
    SearchGlobal(query string) (*SearchResults, error)
}
```

**Responsibilities**:
- Calculate aggregate metrics (total farmers, policies, acreage) directly from SQLite
- Provide paginated and filtered list views
- Generate chart data for visualization components
- No caching layer - all queries hit SQLite directly (acceptable for POC)
- Support search across farmers, villages, districts, survey numbers
- Calculate insured vs uninsured land ratios

### Component 3: GIS Report Service

**Purpose**: Manages geospatial data for agricultural land parcels using SpatiaLite, provides map visualization data, and generates comprehensive PDF reports with map snapshots.

**Interface**:
```go
// REST API Endpoints
type GISServiceAPI interface {
    // GET /api/gis/plots - Get all plots with boundaries
    GetPlots(ctx *gin.Context)
    
    // GET /api/gis/plots/:id - Get single plot details
    GetPlotByID(ctx *gin.Context)
    
    // GET /api/gis/plots/search - Search plots by criteria
    SearchPlots(ctx *gin.Context)
    
    // POST /api/gis/reports/generate - Generate PDF report
    GenerateReport(ctx *gin.Context)
    
    // GET /api/gis/reports/:id - Download generated report
    DownloadReport(ctx *gin.Context)
}

// Service Layer
type GISService interface {
    GetAllPlots(filters PlotFilters) ([]LandPlot, error)
    GetPlotByID(plotID string) (*LandPlotDetail, error)
    SearchPlots(criteria SearchCriteria) ([]LandPlot, error)
    CalculateAcreage(geometry geojson.Geometry) (float64, error)
    GeneratePDFReport(plotID string) ([]byte, error)
    GetInsuranceStatus(plotID string) (*InsuranceStatus, error)
}

// SpatiaLite Operations
type SpatiaLiteService interface {
    CalculateArea(polygon geojson.Polygon) (float64, error)
    GetBoundingBox(polygon geojson.Polygon) (*BoundingBox, error)
    CheckIntersection(poly1, poly2 geojson.Polygon) (bool, error)
    SimplifyGeometry(geometry geojson.Geometry, tolerance float64) (geojson.Geometry, error)
}
```

**Responsibilities**:
- Store and retrieve land parcel geometries as SpatiaLite polygons in SQLite
- Calculate accurate acreage using SpatiaLite spatial functions (Area() function)
- Provide GeoJSON data for Leaflet map rendering
- Differentiate insured vs uninsured plots for visual highlighting
- Generate professional PDF reports with embedded map snapshots
- Include executive summary, ownership info, insurance details in reports
- Capture and embed static map images in PDF
- Store polygon coordinates and metadata in reports
- Add timestamps and professional formatting to reports
- No tile caching - queries processed directly from SQLite (acceptable for POC)

### Component 4: Frontend Application

**Purpose**: Provides user interface for authentication, analytics dashboards, interactive maps, and report downloads using React and Material UI, routed through Nginx.

**Interface**:
```typescript
// Authentication Module
interface AuthModule {
  login(email: string, password: string): Promise<OTPResponse>;
  verifyOTP(email: string, otp: string): Promise<AuthResponse>;
  refreshToken(): Promise<AuthResponse>;
  logout(): Promise<void>;
}

// Analytics Module
interface AnalyticsModule {
  getDashboardMetrics(): Promise<DashboardMetrics>;
  getFarmers(page: number, filters: FarmerFilters): Promise<PaginatedFarmers>;
  getPolicies(filters: PolicyFilters): Promise<Policy[]>;
  getCoverageChart(): Promise<ChartData>;
  getTrendChart(months: number): Promise<ChartData>;
  search(query: string): Promise<SearchResults>;
}

// GIS Module
interface GISModule {
  getPlots(filters?: PlotFilters): Promise<GeoJSONFeatureCollection>;
  getPlotDetails(plotId: string): Promise<PlotDetail>;
  searchPlots(criteria: SearchCriteria): Promise<GeoJSONFeatureCollection>;
  generateReport(plotId: string): Promise<Blob>;
}

// Map Component
interface MapComponent {
  displayPlots(plots: GeoJSONFeatureCollection): void;
  highlightInsured(insuredPlotIds: string[]): void;
  setCenter(lat: number, lng: number, zoom: number): void;
  fitBounds(bounds: LatLngBounds): void;
}
```

**Responsibilities**:
- Implement login flow with console-logged OTP verification
- Display analytics dashboard with summary cards and charts
- Render interactive Leaflet map with OpenStreetMap tiles
- Visualize land plot polygons with color coding (insured/uninsured)
- Provide search and filter UI components
- Handle PDF report download and display
- Manage JWT tokens and refresh logic
- Implement React Query for state management (no Redis caching)
- Ensure responsive Material UI design
- Make HTTP calls to backend services through Nginx reverse proxy

## Data Models

### User Model

```go
type User struct {
    ID           string    `json:"id" db:"id"`
    Email        string    `json:"email" db:"email"`
    PasswordHash string    `json:"-" db:"password_hash"`
    Role         string    `json:"role" db:"role"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
```

**Validation Rules**:
- Email must be valid format and unique
- Password must be hashed using bcrypt (cost 12)
- Role must be from enum: "admin" (only role for POC)
- ID is UUID v4 generated by application (SQLite does not auto-generate UUIDs)

### OTP Model


```go
type OTP struct {
    ID        string    `json:"id" db:"id"`
    UserID    string    `json:"user_id" db:"user_id"`
    Code      string    `json:"code" db:"code"`
    ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
    Used      bool      `json:"used" db:"used"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

**Validation Rules**:
- Code must be 6 digits
- ExpiresAt must be 5 minutes from creation
- OTP can only be used once (Used flag)
- UserID must reference valid User
- OTP is logged to console instead of emailed (POC simplification)

### Token Model

```go
type RefreshToken struct {
    ID        string    `json:"id" db:"id"`
    UserID    string    `json:"user_id" db:"user_id"`
    Token     string    `json:"token" db:"token"`
    ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
    Revoked   bool      `json:"revoked" db:"revoked"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

**Validation Rules**:
- Token must be cryptographically random (32 bytes)
- ExpiresAt must be 7 days from creation
- Token can be revoked but not deleted
- UserID must reference valid User

### Farmer Model


```go
type Farmer struct {
    ID          string    `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Email       string    `json:"email" db:"email"`
    Phone       string    `json:"phone" db:"phone"`
    Address     string    `json:"address" db:"address"`
    Village     string    `json:"village" db:"village"`
    District    string    `json:"district" db:"district"`
    State       string    `json:"state" db:"state"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
```

**Validation Rules**:
- Name is required and non-empty
- Email must be unique if provided
- Phone must match format if provided
- Village and District are required for search/filtering
- State defaults to system configuration

### LandPlot Model

```go
type LandPlot struct {
    ID           string    `json:"id" db:"id"`
    FarmerID     string    `json:"farmer_id" db:"farmer_id"`
    SurveyNumber string    `json:"survey_number" db:"survey_number"`
    Village      string    `json:"village" db:"village"`
    District     string    `json:"district" db:"district"`
    Geometry     string    `json:"geometry" db:"geometry"` // GeoJSON text
    AcreageHa    float64   `json:"acreage_ha" db:"acreage_ha"`
    CropType     string    `json:"crop_type" db:"crop_type"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
```

**Validation Rules**:
- FarmerID must reference valid Farmer
- SurveyNumber is unique per village/district combination
- Geometry stored as GeoJSON text in SQLite TEXT column
- Geometry must be valid polygon in WGS84 (SRID 4326)
- AcreageHa is calculated using SpatiaLite Area() function and stored
- SpatiaLite functions used for all spatial operations (Area, ST_IsValid, etc.)

### Policy Model

```go
type Policy struct {
    ID              string    `json:"id" db:"id"`
    LandPlotID      string    `json:"land_plot_id" db:"land_plot_id"`
    PolicyNumber    string    `json:"policy_number" db:"policy_number"`
    StartDate       time.Time `json:"start_date" db:"start_date"`
    EndDate         time.Time `json:"end_date" db:"end_date"`
    PremiumAmount   float64   `json:"premium_amount" db:"premium_amount"`
    CoverageAmount  float64   `json:"coverage_amount" db:"coverage_amount"`
    Status          string    `json:"status" db:"status"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
```

**Validation Rules**:
- LandPlotID must reference valid LandPlot
- PolicyNumber is unique and auto-generated
- EndDate must be after StartDate
- Status must be from enum: "active", "expired", "cancelled"
- PremiumAmount and CoverageAmount must be positive
- One active policy per land plot at a time

### Report Model


```go
type Report struct {
    ID         string    `json:"id" db:"id"`
    LandPlotID string    `json:"land_plot_id" db:"land_plot_id"`
    FilePath   string    `json:"file_path" db:"file_path"`
    GeneratedBy string   `json:"generated_by" db:"generated_by"`
    CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
```

**Validation Rules**:
- LandPlotID must reference valid LandPlot
- FilePath points to generated PDF in filesystem
- GeneratedBy references User ID who requested report
- Reports are immutable once generated

## Main Algorithm/Workflow

### Authentication Flow

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Nginx
    participant AuthService
    participant SQLite
    participant Console
    
    User->>Frontend: Enter email/password
    Frontend->>Nginx: POST /api/auth/login
    Nginx->>AuthService: Forward request
    AuthService->>SQLite: Verify credentials
    SQLite-->>AuthService: User found
    AuthService->>AuthService: Generate 6-digit OTP
    AuthService->>SQLite: Store OTP with 5min expiry
    AuthService->>Console: Log OTP (no email)
    AuthService-->>Nginx: OTP sent response
    Nginx-->>Frontend: OTP sent response
    Frontend->>User: Display OTP input
    
    User->>Frontend: Enter OTP code (from console/logs)
    Frontend->>Nginx: POST /api/auth/verify-otp
    Nginx->>AuthService: Forward request
    AuthService->>SQLite: Verify OTP valid & unused
    SQLite-->>AuthService: OTP valid
    AuthService->>AuthService: Generate JWT + Refresh Token
    AuthService->>SQLite: Mark OTP as used
    AuthService->>SQLite: Store refresh token
    AuthService-->>Nginx: Return tokens
    Nginx-->>Frontend: Return tokens
    Frontend->>Frontend: Store tokens in localStorage
    Frontend->>User: Navigate to dashboard
```


### Report Generation Flow

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Nginx
    participant GISService
    participant SQLite
    participant SpatiaLite
    participant PDFGenerator
    participant FileSystem
    
    User->>Frontend: Click "Generate Report" on plot
    Frontend->>Nginx: POST /api/gis/reports/generate {plotId}
    Nginx->>GISService: Forward request
    GISService->>SQLite: Fetch plot details
    SQLite-->>GISService: Plot + Geometry
    GISService->>SQLite: Fetch farmer details
    SQLite-->>GISService: Farmer info
    GISService->>SQLite: Fetch policy details
    SQLite-->>GISService: Policy info
    GISService->>SpatiaLite: Calculate acreage (Area function)
    SpatiaLite-->>GISService: Area in hectares
    GISService->>GISService: Generate static map image
    GISService->>PDFGenerator: Create PDF with data + map
    PDFGenerator-->>GISService: PDF bytes
    GISService->>FileSystem: Save PDF file
    GISService->>SQLite: Store report record
    GISService-->>Nginx: Report ID + download URL
    Nginx-->>Frontend: Report ID + download URL
    Frontend->>User: Display download button
    User->>Frontend: Click download
    Frontend->>Nginx: GET /api/gis/reports/:id
    Nginx->>GISService: Forward request
    GISService->>FileSystem: Read PDF file
    GISService-->>Nginx: PDF blob
    Nginx-->>Frontend: PDF blob
    Frontend->>User: Browser download PDF
```

### GIS Map Display Flow

```mermaid
sequenceDiagram
    participant User
    participant Frontend
    participant Nginx
    participant Leaflet
    participant GISService
    participant SpatiaLite
    participant OSM
    
    User->>Frontend: Navigate to GIS page
    Frontend->>Nginx: GET /api/gis/plots
    Nginx->>GISService: Forward request
    GISService->>SpatiaLite: Query all plots with geometries
    SpatiaLite-->>GISService: GeoJSON FeatureCollection
    GISService->>GISService: Add insurance status to features
    GISService-->>Nginx: Enhanced GeoJSON
    Nginx-->>Frontend: Enhanced GeoJSON
    Frontend->>Leaflet: Initialize map component
    Leaflet->>OSM: Fetch base map tiles
    OSM-->>Leaflet: Map tiles
    Frontend->>Leaflet: Add polygon layers
    Leaflet->>Leaflet: Color polygons (green=insured, red=uninsured)
    Leaflet-->>User: Display interactive map
    
    User->>Leaflet: Click on polygon
    Leaflet->>Frontend: Polygon click event
    Frontend->>Nginx: GET /api/gis/plots/:id
    Nginx->>GISService: Forward request
    GISService->>SpatiaLite: Query plot details
    SpatiaLite-->>GISService: Full plot data
    GISService-->>Nginx: Plot details + insurance
    Nginx-->>Frontend: Plot details + insurance
    Frontend-->>User: Display popup with details
```

## Database Schema

### Entity Relationship Diagram

```mermaid
erDiagram
    users ||--o{ refresh_tokens : has
    users ||--o{ otps : has
    users ||--o{ reports : generates
    
    farmers ||--o{ land_plots : owns
    land_plots ||--o| policies : covered_by
    land_plots ||--o{ reports : subject_of
    
    users {
        text id PK
        text email UK
        text password_hash
        text role
        text created_at
        text updated_at
    }
    
    otps {
        text id PK
        text user_id FK
        text code
        text expires_at
        integer used
        text created_at
    }
    
    refresh_tokens {
        text id PK
        text user_id FK
        text token UK
        text expires_at
        integer revoked
        text created_at
    }
    
    farmers {
        text id PK
        text name
        text email UK
        text phone
        text address
        text village
        text district
        text state
        text created_at
        text updated_at
    }
    
    land_plots {
        text id PK
        text farmer_id FK
        text survey_number
        text village
        text district
        text geometry
        real acreage_ha
        text crop_type
        text created_at
        text updated_at
    }
    
    policies {
        text id PK
        text land_plot_id FK
        text policy_number UK
        text start_date
        text end_date
        real premium_amount
        real coverage_amount
        text status
        text created_at
        text updated_at
    }
    
    reports {
        text id PK
        text land_plot_id FK
        text file_path
        text generated_by FK
        text created_at
    }
```

### SpatiaLite Schema Design

**Spatial Reference System**: EPSG:4326 (WGS84) - Standard GPS coordinates

**SpatiaLite Functions Used**:
```sql
-- Load SpatiaLite extension
SELECT load_extension('mod_spatialite');

-- Initialize spatial metadata
SELECT InitSpatialMetadata(1);

-- Add geometry column to land_plots table
SELECT AddGeometryColumn('land_plots', 'geom', 4326, 'POLYGON', 'XY');

-- Calculate area in hectares
SELECT Area(geom) / 10000.0 AS acreage_ha
FROM land_plots;

-- Validate geometry
SELECT ST_IsValid(geom) FROM land_plots;

-- Get bounding box for map fitBounds
SELECT Extent(geom) FROM land_plots;

-- Check if point is within polygon (for click detection)
SELECT * FROM land_plots 
WHERE Contains(geom, MakePoint(lon, lat, 4326));

-- Simplify geometry for faster rendering
SELECT SimplifyPreserveTopology(geom, 0.0001) FROM land_plots;

-- Find nearby plots (within 1km)
SELECT * FROM land_plots 
WHERE Distance(geom, MakePoint(lon, lat, 4326), 1) < 1000;
```

**Spatial Indexes**:
```sql
-- Create spatial index on geometry column
SELECT CreateSpatialIndex('land_plots', 'geom');

-- Create regular indexes for searches
CREATE INDEX idx_land_plots_survey ON land_plots (survey_number, village, district);
CREATE INDEX idx_land_plots_farmer ON land_plots (farmer_id);
```

## Key Functions with Formal Specifications

### Function 1: GenerateJWT()

```go
func GenerateJWT(user *User, secret string, expiry time.Duration) (string, error)
```

**Preconditions:**
- `user` is non-null and has valid ID and Role
- `secret` is non-empty string (minimum 32 characters)
- `expiry` is positive duration

**Postconditions:**
- Returns valid JWT string or error
- JWT contains claims: user_id, email, role, exp, iat
- JWT is signed with HS256 algorithm
- Token expiry is set to `time.Now() + expiry`
- No side effects on input parameters

**Loop Invariants:** N/A (no loops)

### Function 2: CalculateAcreageSpatiaLite()

```go
func CalculateAcreageSpatiaLite(db *sql.DB, plotID string) (float64, error)
```

**Preconditions:**
- `db` is valid SQLite database connection with SpatiaLite extension loaded
- `plotID` is valid UUID string
- Plot with `plotID` exists in database
- Plot geometry is valid SpatiaLite polygon

**Postconditions:**
- Returns acreage in hectares (float64) or error
- Acreage is calculated using SpatiaLite Area(geom) function / 10000
- Result is accurate to 2 decimal places
- No mutations to database state

**Loop Invariants:** N/A (single query execution)

### Function 3: VerifyOTP()

```go
func VerifyOTP(db *gorm.DB, userID string, code string) (bool, error)
```

**Preconditions:**
- `db` is valid database connection
- `userID` is valid UUID string
- `code` is 6-digit numeric string
- OTP record exists for userID

**Postconditions:**
- Returns `true` if and only if OTP is valid, unused, and not expired
- Returns `false` if OTP is invalid, used, or expired
- Marks OTP as `used=true` if verification succeeds
- Transaction rollback on error
- No side effects if verification fails

**Loop Invariants:** N/A (single transaction)

### Function 4: GeneratePDFReport()


```go
func GeneratePDFReport(plotID string, farmerData *Farmer, policyData *Policy, mapImage []byte) ([]byte, error)
```

**Preconditions:**
- `plotID` is valid UUID string
- `farmerData` is non-null with valid fields
- `policyData` is non-null with valid policy information (can be nil if uninsured)
- `mapImage` is valid PNG/JPEG byte array

**Postconditions:**
- Returns PDF byte array or error
- PDF contains: executive summary, farmer info, policy details, acreage, map image, coordinates, timestamp
- PDF is professionally formatted with insurance company branding
- File size is reasonable (<5MB)
- No side effects on input parameters

**Loop Invariants:** N/A (sequential processing)

## Algorithmic Pseudocode

### Main Authentication Algorithm

```go
func AuthenticateWithOTP(email, password, otp string) (*TokenPair, error) {
    // Step 1: Validate input format
    if !isValidEmail(email) {
        return nil, ErrInvalidEmail
    }
    
    // Step 2: Verify user credentials
    user, err := db.FindUserByEmail(email)
    if err != nil {
        return nil, ErrUserNotFound
    }
    
    if !bcrypt.CompareHashAndPassword(user.PasswordHash, password) {
        return nil, ErrInvalidPassword
    }
    
    // Step 3: Verify OTP if provided
    if otp != "" {
        otpRecord, err := db.FindLatestOTP(user.ID)
        if err != nil || otpRecord.Used {
            return nil, ErrInvalidOTP
        }
        
        if time.Now().After(otpRecord.ExpiresAt) {
            return nil, ErrOTPExpired
        }
        
        if otpRecord.Code != otp {
            return nil, ErrInvalidOTP
        }
        
        // Mark OTP as used
        db.MarkOTPUsed(otpRecord.ID)
    } else {
        // Generate and log new OTP (no email sending)
        otpCode := generateRandomOTP() // 6 digits
        expiresAt := time.Now().Add(5 * time.Minute)
        
        db.CreateOTP(user.ID, otpCode, expiresAt)
        
        // Log OTP to console for POC (no email service)
        log.Printf("OTP for user %s: %s (expires in 5 minutes)", email, otpCode)
        
        return nil, ErrOTPRequired
    }
    
    // Step 4: Generate token pair
    accessToken, err := GenerateJWT(user, jwtSecret, 15*time.Minute)
    if err != nil {
        return nil, err
    }
    
    refreshToken := generateRandomToken(32)
    refreshExpiry := time.Now().Add(7 * 24 * time.Hour)
    
    db.StoreRefreshToken(user.ID, refreshToken, refreshExpiry)
    
    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    900, // 15 minutes in seconds
    }, nil
}
```

**Preconditions:**
- Database connection is established
- JWT secret is set in environment
- Console logging is enabled

**Postconditions:**
- Returns valid token pair if authentication succeeds
- Returns appropriate error for each failure case
- OTP is marked as used after successful verification
- OTP is logged to console instead of emailed (POC simplification)
- All database operations are transactional

### SpatiaLite Acreage Calculation Algorithm

```go
func CalculateAcreageWithValidation(plotID string) (float64, error) {
    // Step 1: Fetch plot geometry
    var plot LandPlot
    query := "SELECT * FROM land_plots WHERE id = ?"
    err := db.QueryRow(query, plotID).Scan(&plot)
    if err != nil {
        return 0, ErrPlotNotFound
    }
    
    // Step 2: Validate geometry using SpatiaLite
    var isValid int
    validateQuery := "SELECT ST_IsValid(GeomFromText(?, 4326))"
    db.QueryRow(validateQuery, plot.Geometry).Scan(&isValid)
    
    if isValid == 0 {
        return 0, ErrInvalidGeometry
    }
    
    // Step 3: Calculate area using SpatiaLite Area() function
    // Area() returns square meters for geographic coordinates
    var areaSquareMeters float64
    areaQuery := `
        SELECT Area(GeomFromText(?, 4326))
    `
    err = db.QueryRow(areaQuery, plot.Geometry).Scan(&areaSquareMeters)
    if err != nil {
        return 0, err
    }
    
    // Step 4: Convert to hectares (1 hectare = 10,000 square meters)
    acreageHa := areaSquareMeters / 10000.0
    
    // Step 5: Round to 2 decimal places
    acreageHa = math.Round(acreageHa*100) / 100
    
    // Step 6: Update cached value in database
    updateQuery := "UPDATE land_plots SET acreage_ha = ? WHERE id = ?"
    db.Exec(updateQuery, acreageHa, plotID)
    
    return acreageHa, nil
}
```

**Preconditions:**
- SpatiaLite extension is loaded in SQLite database
- Plot exists with valid geometry
- Geometry is in SRID 4326 (WGS84)

**Postconditions:**
- Returns accurate acreage in hectares
- Acreage is cached in land_plots table
- Geometry validation is performed using ST_IsValid
- Result rounded to 2 decimal places

**Loop Invariants:** N/A

### Report Generation Algorithm


```go
func GenerateComprehensiveReport(plotID string, userID string) (string, error) {
    // Step 1: Gather all required data
    plot, err := db.GetPlotByID(plotID)
    if err != nil {
        return "", ErrPlotNotFound
    }
    
    farmer, err := db.GetFarmerByID(plot.FarmerID)
    if err != nil {
        return "", ErrFarmerNotFound
    }
    
    policy, err := db.GetActivePolicyForPlot(plotID)
    // Policy may be nil for uninsured land
    
    acreage, err := CalculateAcreageWithValidation(plotID)
    if err != nil {
        return "", err
    }
    
    // Step 2: Generate static map image
    mapImage, err := generateStaticMapImage(plot.Geometry)
    if err != nil {
        return "", err
    }
    
    // Step 3: Create PDF document
    pdf := gofpdf.New("P", "mm", "A4", "")
    pdf.AddPage()
    
    // Add header with company logo
    pdf.SetFont("Arial", "B", 16)
    pdf.Cell(0, 10, "Agricultural Insurance Report")
    pdf.Ln(15)
    
    // Executive Summary
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(0, 10, "Executive Summary")
    pdf.Ln(8)
    pdf.SetFont("Arial", "", 10)
    
    summary := fmt.Sprintf(
        "This report provides comprehensive information for land parcel %s owned by %s. "+
        "The land spans %.2f hectares located in %s, %s district.",
        plot.SurveyNumber, farmer.Name, acreage, plot.Village, plot.District,
    )
    pdf.MultiCell(0, 5, summary, "", "", false)
    pdf.Ln(10)
    
    // Land Ownership Information
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(0, 10, "Land Ownership Information")
    pdf.Ln(8)
    pdf.SetFont("Arial", "", 10)
    pdf.Cell(60, 6, "Owner Name:")
    pdf.Cell(0, 6, farmer.Name)
    pdf.Ln(6)
    pdf.Cell(60, 6, "Survey Number:")
    pdf.Cell(0, 6, plot.SurveyNumber)
    pdf.Ln(6)
    pdf.Cell(60, 6, "Location:")
    pdf.Cell(0, 6, fmt.Sprintf("%s, %s, %s", plot.Village, plot.District, farmer.State))
    pdf.Ln(6)
    pdf.Cell(60, 6, "Total Acreage:")
    pdf.Cell(0, 6, fmt.Sprintf("%.2f hectares", acreage))
    pdf.Ln(6)
    pdf.Cell(60, 6, "Crop Type:")
    pdf.Cell(0, 6, plot.CropType)
    pdf.Ln(10)
    
    // Insurance Information
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(0, 10, "Insurance Information")
    pdf.Ln(8)
    pdf.SetFont("Arial", "", 10)
    
    if policy != nil {
        pdf.Cell(60, 6, "Policy Number:")
        pdf.Cell(0, 6, policy.PolicyNumber)
        pdf.Ln(6)
        pdf.Cell(60, 6, "Coverage Amount:")
        pdf.Cell(0, 6, fmt.Sprintf("$%.2f", policy.CoverageAmount))
        pdf.Ln(6)
        pdf.Cell(60, 6, "Policy Period:")
        pdf.Cell(0, 6, fmt.Sprintf("%s to %s", 
            policy.StartDate.Format("2006-01-02"), 
            policy.EndDate.Format("2006-01-02")))
        pdf.Ln(6)
        pdf.Cell(60, 6, "Status:")
        pdf.Cell(0, 6, strings.ToUpper(policy.Status))
    } else {
        pdf.SetTextColor(255, 0, 0)
        pdf.Cell(0, 6, "This land parcel is currently UNINSURED")
        pdf.SetTextColor(0, 0, 0)
    }
    pdf.Ln(10)
    
    // Map Section
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(0, 10, "Land Parcel Map")
    pdf.Ln(8)
    
    // Save map image temporarily and embed
    tmpFile := fmt.Sprintf("/tmp/map_%s.png", plotID)
    os.WriteFile(tmpFile, mapImage, 0644)
    pdf.Image(tmpFile, 10, pdf.GetY(), 190, 0, false, "", 0, "")
    os.Remove(tmpFile)
    pdf.Ln(100)
    
    // Polygon Coordinates
    pdf.AddPage()
    pdf.SetFont("Arial", "B", 12)
    pdf.Cell(0, 10, "Polygon Coordinates")
    pdf.Ln(8)
    pdf.SetFont("Arial", "", 9)
    
    coordinates := extractCoordinatesFromGeometry(plot.Geometry)
    for i, coord := range coordinates {
        pdf.Cell(0, 5, fmt.Sprintf("Point %d: Lat %.6f, Lng %.6f", i+1, coord.Lat, coord.Lng))
        pdf.Ln(5)
    }
    
    // Footer with timestamp
    pdf.Ln(10)
    pdf.SetFont("Arial", "I", 8)
    pdf.Cell(0, 5, fmt.Sprintf("Generated on: %s", time.Now().Format("2006-01-02 15:04:05")))
    
    // Step 4: Save PDF to filesystem
    reportID := uuid.New().String()
    filePath := fmt.Sprintf("/reports/%s.pdf", reportID)
    err = pdf.OutputFileAndClose(filePath)
    if err != nil {
        return "", err
    }
    
    // Step 5: Store report record in database
    report := &Report{
        ID:          reportID,
        LandPlotID:  plotID,
        FilePath:    filePath,
        GeneratedBy: userID,
        CreatedAt:   time.Now(),
    }
    db.Create(report)
    
    return reportID, nil
}
```

**Preconditions:**
- Plot, farmer, and user exist in database
- Map image generation service is available
- Filesystem has write permissions for /reports directory
- PDF library is properly initialized

**Postconditions:**
- PDF file is created and saved to filesystem
- Report record is stored in database
- Returns report ID for download
- Temporary files are cleaned up
- All data is formatted professionally

**Loop Invariants:**
- For coordinate listing: All previously processed coordinates are valid and formatted correctly

## Example Usage

### Frontend: Authentication Flow

```typescript
// Login and OTP verification
import { useMutation } from '@tanstack/react-query';
import { authService } from './services/authService';

function LoginComponent() {
  const [step, setStep] = useState<'login' | 'otp'>('login');
  const [email, setEmail] = useState('');
  
  const loginMutation = useMutation({
    mutationFn: (data: { email: string; password: string }) => 
      authService.login(data.email, data.password),
    onSuccess: () => {
      setStep('otp');
      toast.success('OTP sent to your email');
    },
  });
  
  const verifyOTPMutation = useMutation({
    mutationFn: (otp: string) => authService.verifyOTP(email, otp),
    onSuccess: (data) => {
      localStorage.setItem('accessToken', data.accessToken);
      localStorage.setItem('refreshToken', data.refreshToken);
      navigate('/dashboard');
    },
  });
  
  if (step === 'login') {
    return (
      <form onSubmit={(e) => {
        e.preventDefault();
        const formData = new FormData(e.currentTarget);
        loginMutation.mutate({
          email: formData.get('email') as string,
          password: formData.get('password') as string,
        });
      }}>
        <TextField name="email" label="Email" type="email" />
        <TextField name="password" label="Password" type="password" />
        <Button type="submit">Login</Button>
      </form>
    );
  }
  
  return (
    <form onSubmit={(e) => {
      e.preventDefault();
      const formData = new FormData(e.currentTarget);
      verifyOTPMutation.mutate(formData.get('otp') as string);
    }}>
      <TextField name="otp" label="Enter 6-digit OTP" maxLength={6} />
      <Button type="submit">Verify</Button>
    </form>
  );
}
```

### Frontend: GIS Map Display

```typescript
import { MapContainer, TileLayer, GeoJSON, Popup } from 'react-leaflet';
import { useQuery } from '@tanstack/react-query';
import { gisService } from './services/gisService';

function GISMapComponent() {
  const { data: plots } = useQuery({
    queryKey: ['plots'],
    queryFn: () => gisService.getPlots(),
  });
  
  const getPolygonColor = (feature: GeoJSONFeature) => {
    return feature.properties.isInsured ? '#4CAF50' : '#f44336';
  };
  
  return (
#     <MapContainer center={[20.5937, 78.9629]} zoom={5} style={{ height: '600px' }}>
<MapContainer
  center={[18.5865, 73.6945]}
  zoom={15}
  style={{ height: '100%', width: '100%' }}
>
      <TileLayer
        url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        attribution='&copy; OpenStreetMap contributors'
      />
      {plots && (
        <GeoJSON
          data={plots}
          style={(feature) => ({
            color: getPolygonColor(feature),
            weight: 2,
            fillOpacity: 0.4,
          })}
          onEachFeature={(feature, layer) => {
            layer.bindPopup(`
              <div>
                <h3>${feature.properties.surveyNumber}</h3>
                <p>Owner: ${feature.properties.farmerName}</p>
                <p>Area: ${feature.properties.acreage} ha</p>
                <p>Status: ${feature.properties.isInsured ? 'Insured' : 'Uninsured'}</p>
                <button onclick="generateReport('${feature.properties.id}')">
                  Generate Report
                </button>
              </div>
            `);
          }}
        />
      )}
    </MapContainer>
  );
}
```


### Backend: API Handler Example

```go
// GIS Service: Generate Report Handler
func (h *GISHandler) GenerateReport(c *gin.Context) {
    var req struct {
        PlotID string `json:"plot_id" binding:"required,uuid"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Extract user ID from JWT claims
    userID := c.GetString("user_id")
    
    // Generate report
    reportID, err := h.service.GenerateComprehensiveReport(req.PlotID, userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "report_id": reportID,
        "download_url": fmt.Sprintf("/api/gis/reports/%s", reportID),
        "message": "Report generated successfully",
    })
}

// Analytics Service: Dashboard Metrics Handler
func (h *AnalyticsHandler) GetDashboardMetrics(c *gin.Context) {
    var metrics struct {
        TotalFarmers      int64   `json:"total_farmers"`
        TotalPolicies     int64   `json:"total_policies"`
        TotalAcreage      float64 `json:"total_acreage"`
        TotalInsuredLand  float64 `json:"total_insured_land"`
        InsuranceCoverage float64 `json:"insurance_coverage_percent"`
    }
    
    // Calculate metrics from database (no caching for POC)
    db.QueryRow("SELECT COUNT(*) FROM farmers").Scan(&metrics.TotalFarmers)
    db.QueryRow("SELECT COUNT(*) FROM policies WHERE status = 'active'").Scan(&metrics.TotalPolicies)
    
    db.QueryRow("SELECT COALESCE(SUM(acreage_ha), 0) FROM land_plots").Scan(&metrics.TotalAcreage)
    
    db.QueryRow(`
        SELECT COALESCE(SUM(land_plots.acreage_ha), 0)
        FROM land_plots
        INNER JOIN policies ON policies.land_plot_id = land_plots.id
        WHERE policies.status = 'active'
    `).Scan(&metrics.TotalInsuredLand)
    
    if metrics.TotalAcreage > 0 {
        metrics.InsuranceCoverage = (metrics.TotalInsuredLand / metrics.TotalAcreage) * 100
    }
    
    c.JSON(http.StatusOK, metrics)
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: OTP Single-Use Enforcement (No Replay Attacks)

*For any* OTP in the system, once the OTP has been successfully verified and marked as used, all subsequent verification attempts with that OTP code shall fail with an error.

**Validates: Requirement 2.5**

### Property 2: JWT Token Expiry Enforcement

*For any* JWT access token in the system, if the current time exceeds the token's expiry timestamp, then token validation shall return false and authentication shall fail.

**Validates: Requirement 14.3**

### Property 3: Unique Email Constraint

*For any* two users in the system, if the users have different user IDs, then they must have different email addresses.

**Validates: Requirement 4.5**

### Property 4: OTP Time-Bound Validity

*For any* OTP in the system with an expiry timestamp in the past, verification shall fail regardless of whether the OTP code matches.

**Validates: Requirement 2.4**

### Property 5: Refresh Token Revocation Security

*For any* refresh token that has been marked as revoked, attempts to use that token for refreshing the access token shall return an error and not issue new tokens.

**Validates: Requirement 3.7**

### Property 6: Geometry Validity Enforcement

*For any* land plot submitted to the system, the geometry must pass PostGIS ST_IsValid validation before being stored in the database.

**Validates: Requirements 5.2, 5.3, 19.1**

### Property 7: Acreage Calculation Idempotence

*For any* land plot geometry in the system, calculating the acreage multiple times shall return identical results.

**Validates: Requirement 6.5**

### Property 8: Non-Negative Acreage Invariant

*For any* land plot in the system, the calculated acreage value shall be greater than or equal to zero.

**Validates: Requirement 6.7**

### Property 9: Survey Number Uniqueness Per Location

*For any* two land plots with the same village and district, if the plots have different plot IDs, then they must have different survey numbers.

**Validates: Requirement 5.6**

### Property 10: SRID Consistency

*For any* land plot geometry in the system, the Spatial Reference Identifier (SRID) shall be 4326 (WGS84).

**Validates: Requirement 5.1, 19.4**

### Property 11: Policy Date Period Validity

*For any* insurance policy in the system, the policy end date must be strictly after the policy start date.

**Validates: Requirement 7.3**

### Property 12: Single Active Policy Per Plot

*For any* land plot in the system, there shall be at most one insurance policy with status "active" associated with that plot at any given time.

**Validates: Requirement 7.6**

### Property 13: Positive Policy Amounts

*For any* insurance policy in the system, both the premium amount and coverage amount must be strictly greater than zero.

**Validates: Requirement 7.4**

### Property 14: Valid Policy-Plot Reference

*For any* insurance policy in the system, there must exist a corresponding land plot in the database with matching land_plot_id.

**Validates: Requirement 7.1**

### Property 15: Policy Status Enumeration

*For any* insurance policy in the system, the status field must be one of the values: "active", "expired", or "cancelled".

**Validates: Requirement 7.5**

### Property 16: Report Immutability

*For any* report in the system, once the report record is created in the database, the report fields cannot be modified through any update operation.

**Validates: Requirement 13.7**

### Property 17: Report File Existence

*For any* report record in the database, the file referenced by file_path must exist in the filesystem at that location.

**Validates: Requirement 12.9**

### Property 18: Valid Report User Reference

*For any* report in the system, there must exist a user in the database with matching generated_by user_id.

**Validates: Requirement 12.10**

### Property 19: Valid Report Plot Reference

*For any* report in the system, there must exist a land plot in the database with matching land_plot_id.

**Validates: Requirement 12.10**

### Property 20: JWT Signature Validation

*For any* JWT token with an invalid or tampered signature, token validation shall fail and authentication shall be rejected.

**Validates: Requirement 14.4**

### Property 21: Password Hashing with Bcrypt

*For any* user password stored in the system, the password_hash field must be a valid bcrypt hash with cost factor 12.

**Validates: Requirement 1.6**

### Property 22: OTP Format Validation

*For any* OTP generated by the system, the OTP code must be exactly 6 numeric digits.

**Validates: Requirement 1.2, 2.1**

### Property 23: JWT Token Generation Correctness

*For any* successful OTP verification, the system shall generate both a JWT access token with 15-minute expiry and a refresh token with 7-day expiry, with the JWT signed using HS256 algorithm.

**Validates: Requirements 3.1, 3.2, 3.4**

### Property 24: Search Case Insensitivity

*For any* search query string, searching with different letter cases (uppercase, lowercase, mixed) shall return the same set of results.

**Validates: Requirement 9.4**

### Property 25: GeoJSON Format Validity

*For any* set of land plots requested from the system, the GIS service shall return data in valid GeoJSON FeatureCollection format.

**Validates: Requirement 10.1**

### Property 26: Report Content Completeness

*For any* land plot in the system, a generated PDF report shall contain all required sections: executive summary, land ownership information, insurance information, embedded map image, polygon coordinates, and generation timestamp.

**Validates: Requirements 12.2, 12.3, 12.4, 12.6, 12.7, 12.8**

### Property 27: UUID Format Validation

*For any* UUID field submitted to the system, the value must match valid UUID v4 format or the request shall be rejected.

**Validates: Requirement 22.6**

### Property 28: Email Format Validation

*For any* email field submitted to the system, the value must match standard email format or the request shall be rejected.

**Validates: Requirement 22.7**

### Property 29: Geometry Simplification Preserves Validity

*For any* valid land plot geometry that is simplified using PostGIS ST_Simplify, the resulting simplified geometry shall also pass ST_IsValid validation.

**Validates: Requirement 28.4**

### Property 30: Coverage Percentage Calculation Correctness

*For any* set of land plots and policies in the system, the insurance coverage percentage shall be calculated as (total insured acreage / total acreage) × 100, where total insured acreage is the sum of acreage_ha for plots with active policies.

**Validates: Requirement 8.5**

## Error Handling

### Error Scenario 1: Invalid OTP

**Condition**: User enters incorrect OTP code or OTP has expired
**Response**: 
- Return HTTP 401 Unauthorized
- Error message: "Invalid or expired OTP. Please request a new one."
- Do not reveal whether OTP was wrong vs expired (security)
**Recovery**: 
- User can request new OTP by re-initiating login
- Previous OTP is invalidated
- New OTP is generated and sent

### Error Scenario 2: Database Connection Failure

**Condition**: SQLite database file is locked, corrupted, or unreachable
**Response**:
- Return HTTP 503 Service Unavailable
- Error message: "Service temporarily unavailable. Please try again."
- Log detailed error for debugging
**Recovery**:
- Service implements connection retry with exponential backoff
- SQLite WAL mode reduces lock contention for concurrent access
- Health check endpoint reports degraded status
- Frontend shows retry button to user

### Error Scenario 3: Invalid Geometry Data

**Condition**: Land plot geometry fails SpatiaLite validation (self-intersecting polygon, invalid coordinates)
**Response**:
- Return HTTP 400 Bad Request
- Error message: "Invalid land parcel geometry. Please check coordinates."
- Include details about which validation failed
**Recovery**:
- User/admin must correct geometry data
- Provide tool to visualize and fix geometry issues
- Validate geometry on frontend before submission

### Error Scenario 4: Report Generation Failure

**Condition**: PDF generation fails due to missing data or system error
**Response**:
- Return HTTP 500 Internal Server Error
- Error message: "Failed to generate report. Please try again."
- Create error log entry with plot ID and error details
**Recovery**:
- Retry mechanism with up to 3 attempts
- If all retries fail, queue for manual review
- Notify admin of repeated failures
- User can retry from UI

### Error Scenario 5: JWT Token Expiry

**Condition**: Access token expires during user session
**Response**:
- Frontend receives HTTP 401 Unauthorized
- Automatically attempt token refresh using refresh token
- If refresh succeeds, retry original request
- If refresh fails, redirect to login
**Recovery**:
- Automatic and transparent to user if refresh token is valid
- User only needs to re-login if refresh token is also expired
- Show "Session expired" message only if auto-refresh fails

### Error Scenario 6: Database Connection Failure (SQLite)

**Condition**: SQLite database file is locked, corrupted, or inaccessible
**Response**:
- Return HTTP 503 Service Unavailable
- Error message: "Service temporarily unavailable. Please try again."
- Log detailed error for debugging
**Recovery**:
- Service implements connection retry with exponential backoff
- SQLite WAL mode reduces lock contention
- Health check endpoint reports degraded status
- Frontend shows retry button to user

## Testing Strategy

### Unit Testing Approach

**Framework**: Go standard testing package + testify for assertions

**Key Test Areas**:
1. **Authentication Logic**
   - Password hashing and verification
   - JWT generation and validation
   - OTP generation and expiry logic (console logging)
   - Refresh token rotation

2. **SpatiaLite Calculations**
   - Acreage calculation accuracy
   - Geometry validation
   - Coordinate transformations
   - Spatial query correctness

3. **Business Logic**
   - Policy validation rules
   - Survey number uniqueness checks
   - Dashboard metric calculations
   - Search and filter logic

**Coverage Goal**: >80% code coverage for service layer

**Example Test**:
```go
func TestCalculateAcreage(t *testing.T) {
    // Setup: Create test SQLite database with SpatiaLite
    db := setupTestDB()
    loadSpatiaLite(db)
    plot := createTestPlot(db, squareGeometry(1000, 1000)) // 1km x 1km = 100 hectares
    
    // Execute
    acreage, err := CalculateAcreageWithValidation(plot.ID)
    
    // Assert
    assert.NoError(t, err)
    assert.InDelta(t, 100.0, acreage, 0.1) // Allow 0.1 hectare tolerance
}
```

### Property-Based Testing Approach

**Property Test Library**: rapid (Go property testing library)

**Properties to Test**:

1. **Idempotent Acreage Calculation**
   - Property: ∀ geometry g, CalculateAcreage(g) = CalculateAcreage(g)
   - Generator: Random valid polygon geometries
   - Assertion: Two consecutive calculations yield identical results

2. **JWT Round-Trip**
   - Property: ∀ user u, ValidateToken(GenerateJWT(u)) = u
   - Generator: Random user objects
   - Assertion: Generated token decodes back to original user data

3. **OTP Expiry**
   - Property: ∀ otp o, if current_time > o.expires_at, then VerifyOTP(o) = false
   - Generator: OTPs with random creation times
   - Assertion: Expired OTPs always fail verification

4. **Policy Date Validity**
   - Property: ∀ policy p, CreatePolicy(p) succeeds ⟹ p.end_date > p.start_date
   - Generator: Random policy objects
   - Assertion: Invalid date ranges rejected

**Example Property Test**:
```go
func TestAcreageCalculationIdempotent(t *testing.T) {
    rapid.Check(t, func(t *rapid.T) {
        // Generate random valid polygon
        coords := rapid.SliceOfN(rapid.Custom(generateValidCoordinate), 4, 100).Draw(t, "coordinates")
        geometry := createPolygonFromCoords(coords)
        
        // Calculate acreage twice
        acreage1, err1 := CalculateAcreage(geometry)
        acreage2, err2 := CalculateAcreage(geometry)
        
        // Assert identical results
        assert.NoError(t, err1)
        assert.NoError(t, err2)
        assert.Equal(t, acreage1, acreage2)
    })
}
```


### Integration Testing Approach

**Framework**: Standard Go testing with in-memory SQLite + SpatiaLite

**Test Scenarios**:

1. **End-to-End Authentication Flow**
   - Start: User credentials
   - Steps: Login → OTP generation → Console log → OTP verification → Token issuance
   - End: Valid JWT token that can access protected endpoints
   - Assertions: All database records created correctly, tokens valid, OTP logged

2. **GIS Report Generation Flow**
   - Start: Plot ID
   - Steps: Fetch plot → Fetch farmer → Fetch policy → Calculate acreage → Generate map → Create PDF → Store report
   - End: Downloadable PDF file
   - Assertions: PDF contains all sections, file exists on disk, database record created

3. **Dashboard Metrics Calculation**
   - Start: Database with known test data
   - Steps: Calculate farmers, policies, acreage, coverage percentage
   - End: Dashboard metrics JSON
   - Assertions: All counts match expected values from test data (no caching)

4. **Map Data Retrieval**
   - Start: Database with multiple plots
   - Steps: Query plots → Transform to GeoJSON → Add insurance status
   - End: Valid GeoJSON FeatureCollection
   - Assertions: All plots included, geometries valid, insurance status correct

**Example Integration Test**:
```go
func TestReportGenerationE2E(t *testing.T) {
    // Setup: Create in-memory SQLite database with SpatiaLite
    db := setupInMemoryDB()
    loadSpatiaLite(db)
    seedTestData(db) // Create farmer, plot, policy
    
    // Execute: Generate report
    service := NewGISService(db)
    plotID := getTestPlotID(db)
    reportID, err := service.GenerateComprehensiveReport(plotID, "test-user-id")
    
    // Assert: Report created successfully
    assert.NoError(t, err)
    assert.NotEmpty(t, reportID)
    
    // Verify report in database
    var report Report
    db.QueryRow("SELECT * FROM reports WHERE id = ?", reportID).Scan(&report)
    assert.Equal(t, plotID, report.LandPlotID)
    assert.NotEmpty(t, report.FilePath)
    
    // Verify file exists
    assert.FileExists(t, report.FilePath)
    
    // Verify PDF content
    pdfData, _ := os.ReadFile(report.FilePath)
    assert.Greater(t, len(pdfData), 1000) // PDF should be substantial
    assert.Contains(t, string(pdfData), "Executive Summary")
}
```

## Performance Considerations

### Database Query Optimization

1. **Spatial Indexes**
   - Create spatial indexes on geometry columns using SpatiaLite CreateSpatialIndex
   - Index on (survey_number, village, district) for search queries
   - Index on farmer_id for plot lookups

2. **No Caching Layer (POC Simplification)**
   - All queries hit SQLite directly without caching
   - Acceptable performance for POC with limited data
   - SQLite WAL mode enables concurrent reads
   - Future enhancement: Add Redis caching for production

3. **Connection Management**
   - Single SQLite file shared via volume mount
   - WAL mode for better concurrency
   - Connection pooling per service (max 10 connections each)
   - Read-only connections where applicable

### Map Rendering Performance

1. **Geometry Simplification**
   - Use SimplifyPreserveTopology for plots at high zoom levels
   - Tolerance increases with zoom out level
   - Balance detail vs performance

2. **Pagination for Large Datasets**
   - Limit initial map load to visible viewport bounds
   - Load additional plots as user pans/zooms
   - Maximum 1000 plots rendered simultaneously

3. **GeoJSON Optimization**
   - Minimize property payload in GeoJSON features
   - Fetch full details only on polygon click
   - Compress responses with gzip

### PDF Generation Performance

1. **Synchronous Generation (POC Simplification)**
   - Report generation happens synchronously
   - Simple for POC but blocks request
   - Acceptable for demo with small dataset
   - Future enhancement: Move to background job queue

2. **Image Optimization**
   - Use reasonable resolution for map snapshots
   - Compress images before embedding in PDF
   - Lazy load images in PDF

**Performance Targets (POC)**:
- API response time: <500ms (acceptable for demo)
- Dashboard load time: <2 seconds
- Map initial render: <3 seconds
- Report generation: <15 seconds
- Database queries: <100ms average (no caching)

## Security Considerations

### Authentication Security (Simplified for POC)

1. **Password Security**
   - Bcrypt hashing with cost factor 12
   - Minimum password length: 8 characters
   - No plain text password storage or logging

2. **JWT Security**
   - Short-lived access tokens (15 minutes)
   - Signed with HS256 and secret key (minimum 256 bits)
   - Include only necessary claims (no sensitive data)
   - Refresh token rotation on each use

3. **OTP Security (Console-Logged for POC)**
   - Cryptographically random 6-digit codes
   - 5-minute expiry window
   - Single-use enforcement
   - **POC**: OTP logged to console instead of emailed
   - **POC**: No rate limiting on OTP generation

4. **Session Management**
   - Session data stored in SQLite (no Redis for POC)
   - Automatic session cleanup on logout
   - Session timeout after 15 minutes of inactivity

### API Security (Simplified for POC)

1. **HTTP Only (No HTTPS for POC)**
   - **POC**: Plain HTTP on port 80
   - **POC**: No TLS/SSL certificates
   - **POC**: No HSTS headers
   - Production: Should enable HTTPS/TLS 1.3

2. **CORS Configuration (Permissive for POC)**
   - **POC**: Allow all origins for local development
   - **POC**: Simplified CORS headers
   - Production: Whitelist specific frontend origin only

3. **No Rate Limiting (POC Simplification)**
   - **POC**: No rate limiting implemented
   - **POC**: All endpoints unrestricted
   - Production: Should implement rate limiting

4. **Input Validation**
   - Validate all request payloads against schemas
   - Sanitize user inputs to prevent injection
   - Validate geometry data before SpatiaLite queries

### Data Security

1. **SQL Injection Prevention**
   - Use parameterized queries exclusively
   - No string concatenation for SQL queries
   - SQLite driver provides automatic escaping

2. **Access Control (Simplified for POC)**
   - JWT required for all protected endpoints
   - **POC**: Single admin role only
   - Production: Implement role-based access control

3. **Data Privacy**
   - No PII in logs or error messages
   - Sensitive fields excluded from JSON serialization
   - **POC**: No audit logging (production should add)

4. **File Upload Security**
   - Validate file types and sizes
   - **POC**: No malware scanning
   - Store files outside web root

### Infrastructure Security (POC vs Production)

1. **Container Security**
   - Run containers as non-root user
   - Minimal base images (alpine)
   - **POC**: No regular security updates process

2. **Network Security (Simplified for POC)**
   - **POC**: Internal Docker network for service communication
   - **POC**: Nginx exposed on port 80 (HTTP)
   - **POC**: SQLite file shared via volume mount
   - Production: Should use HTTPS, network isolation

3. **Secrets Management (Simplified for POC)**
   - **POC**: Environment variables for secrets
   - **POC**: Secrets in docker-compose.yml acceptable
   - Production: Use Docker secrets or external vault

4. **Logging and Monitoring (Minimal for POC)**
   - **POC**: Log all authentication attempts
   - **POC**: No alerting system
   - Production: Should add monitoring and alerts

**POC Security Disclaimer**: This architecture prioritizes rapid demonstration over production security. Do NOT deploy to production without implementing proper HTTPS, rate limiting, comprehensive authentication, and security hardening.ented)
   - Validate file types and sizes
   - Scan uploaded files for malware
   - Store files outside web root

### Infrastructure Security

1. **Container Security**
   - Run containers as non-root user
   - Minimal base images (alpine)
   - Regular security updates for dependencies

2. **Network Security**
   - Internal Docker network for service communication
   - Only Nginx exposed to public internet
   - Database and Redis not publicly accessible

3. **Secrets Management**
   - Environment variables for secrets
   - No secrets in source code or Docker images
   - Use Docker secrets or external vault in production

4. **Logging and Monitoring**
   - Log all authentication attempts
   - Alert on repeated failed logins
   - Monitor for unusual API patterns

## Dependencies

### Backend Dependencies (Go)

**Core Framework**:
- `github.com/gin-gonic/gin` v1.9+ - Web framework
- `github.com/mattn/go-sqlite3` v1.14+ - SQLite driver with CGO
- `database/sql` (standard library) - Database interface

**Authentication**:
- `github.com/golang-jwt/jwt/v5` v5.0+ - JWT implementation
- `golang.org/x/crypto/bcrypt` - Password hashing
- `github.com/google/uuid` v1.3+ - UUID generation

**GIS & PDF**:
- `github.com/paulmach/orb` v0.10+ - GeoJSON handling
- `github.com/jung-kurt/gofpdf` v1.16+ - PDF generation
- SpatiaLite extension for SQLite (system dependency)

**Testing**:
- `github.com/stretchr/testify` v1.8+ - Test assertions

### Frontend Dependencies (React/TypeScript)

**Core Framework**:
- `react` v18.2+ - UI library
- `react-dom` v18.2+ - React DOM rendering
- `typescript` v5.0+ - Type safety
- `vite` v5.0+ - Build tool

**UI Components**:
- `@mui/material` v5.14+ - Material UI components
- `@mui/icons-material` v5.14+ - Material UI icons
- `@emotion/react` v11.11+ - CSS-in-JS (required by MUI)
- `@emotion/styled` v11.11+ - Styled components

**GIS & Maps**:
- `leaflet` v1.9+ - Map library
- `react-leaflet` v4.2+ - React wrapper for Leaflet
- `@types/leaflet` v1.9+ - TypeScript definitions

**Data Fetching & State**:
- `@tanstack/react-query` v5.0+ - Data fetching and caching
- `axios` v1.6+ - HTTP client

**Forms & Validation**:
- `react-hook-form` v7.48+ - Form management
- `zod` v3.22+ - Schema validation

**Routing**:
- `react-router-dom` v6.20+ - Client-side routing

**Charts**:
- `recharts` v2.10+ - Chart library for analytics

### Database

**SQLite**: v3.35.0+
**SpatiaLite Extension**: v5.0.1+

**System Dependencies (for SpatiaLite)**:
- libsqlite3-mod-spatialite (Debian/Ubuntu)
- spatialite-tools (for command-line utilities)
- proj (projection library)
- geos (geometry engine)

**Extensions Required**:
```sql
-- Load SpatiaLite extension
SELECT load_extension('mod_spatialite');

-- Initialize spatial metadata
SELECT InitSpatialMetadata(1);
```

### Infrastructure

**Docker**: v24.0+
**Docker Compose**: v2.20+
**Nginx**: v1.25+ (alpine image)

**No External Services Required**:
- ~~PostgreSQL~~ - Replaced with SQLite
- ~~PostGIS~~ - Replaced with SpatiaLite
- ~~Redis~~ - Removed (no caching)
- ~~SMTP Server~~ - Removed (console-logged OTP)

### External Services

**OpenStreetMap**: Tile server for map rendering (no API key required)
**Docker Compose**: v2.20+
**Nginx**: v1.25+ (alpine image)
**Redis**: v7.2+ (alpine image)

### External Services

**OpenStreetMap**: Tile server for map rendering (no API key required)
**SMTP Server**: For OTP email delivery (configure any SMTP service)

## Folder Structure

```
agricultural-insurance-gis/
├── frontend/
│   ├── public/
│   │   ├── index.html
│   │   └── assets/
│   ├── src/
│   │   ├── components/
│   │   │   ├── auth/
│   │   │   │   ├── LoginForm.tsx
│   │   │   │   └── OTPVerification.tsx
│   │   │   ├── dashboard/
│   │   │   │   ├── MetricsCard.tsx
│   │   │   │   ├── ChartWidget.tsx
│   │   │   │   └── SearchBar.tsx
│   │   │   ├── gis/
│   │   │   │   ├── MapContainer.tsx
│   │   │   │   ├── PlotLayer.tsx
│   │   │   │   └── PlotPopup.tsx
│   │   │   └── common/
│   │   │       ├── Layout.tsx
│   │   │       └── ProtectedRoute.tsx
│   │   ├── services/
│   │   │   ├── authService.ts
│   │   │   ├── analyticsService.ts
│   │   │   ├── gisService.ts
│   │   │   └── apiClient.ts
│   │   ├── hooks/
│   │   │   ├── useAuth.ts
│   │   │   └── useMap.ts
│   │   ├── types/
│   │   │   ├── auth.types.ts
│   │   │   ├── analytics.types.ts
│   │   │   └── gis.types.ts
│   │   ├── utils/
│   │   │   ├── tokenManager.ts
│   │   │   └── formatters.ts
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   └── vite-env.d.ts
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   └── Dockerfile
├── backend/
│   ├── auth-service/
│   │   ├── cmd/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handlers/
│   │   │   │   └── auth_handler.go
│   │   │   ├── services/
│   │   │   │   ├── auth_service.go
│   │   │   │   ├── otp_service.go
│   │   │   │   └── email_service.go
│   │   │   ├── models/
│   │   │   │   ├── user.go
│   │   │   │   ├── otp.go
│   │   │   │   └── token.go
│   │   │   ├── middleware/
│   │   │   │   ├── jwt_middleware.go
│   │   │   │   └── rate_limiter.go
│   │   │   └── config/
│   │   │       └── config.go
│   │   ├── tests/
│   │   │   ├── auth_test.go
│   │   │   └── integration_test.go
│   │   ├── go.mod
│   │   ├── go.sum
│   │   └── Dockerfile
│   ├── analytics-service/
│   │   ├── cmd/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handlers/
│   │   │   │   └── analytics_handler.go
│   │   │   ├── services/
│   │   │   │   ├── metrics_service.go
│   │   │   │   ├── search_service.go
│   │   │   │   └── cache_service.go
│   │   │   ├── models/
│   │   │   │   ├── farmer.go
│   │   │   │   └── policy.go
│   │   │   └── config/
│   │   │       └── config.go
│   │   ├── tests/
│   │   │   └── analytics_test.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── gis-report-service/
│   │   ├── cmd/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handlers/
│   │   │   │   └── gis_handler.go
│   │   │   ├── services/
│   │   │   │   ├── gis_service.go
│   │   │   │   ├── postgis_service.go
│   │   │   │   ├── pdf_service.go
│   │   │   │   └── map_image_service.go
│   │   │   ├── models/
│   │   │   │   ├── land_plot.go
│   │   │   │   └── report.go
│   │   │   └── config/
│   │   │       └── config.go
│   │   ├── tests/
│   │   │   ├── gis_test.go
│   │   │   └── postgis_test.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── shared/
│   │   ├── database/
│   │   │   ├── connection.go
│   │   │   └── migrations.go
│   │   ├── redis/
│   │   │   └── client.go
│   │   ├── middleware/
│   │   │   ├── cors.go
│   │   │   └── logger.go
│   │   └── utils/
│   │       ├── response.go
│   │       └── errors.go
│   └── docker/
│       └── docker-compose.services.yml
├── database/
│   ├── migrations/
│   │   ├── 001_create_users.sql
│   │   ├── 002_create_otps.sql
│   │   ├── 003_create_farmers.sql
│   │   ├── 004_create_land_plots.sql
│   │   ├── 005_create_policies.sql
│   │   └── 006_create_reports.sql
│   ├── seeds/
│   │   └── test_data.sql
│   └── init.sql
├── docs/
│   ├── API.md
│   ├── SETUP.md
│   ├── ARCHITECTURE.md
│   └── DEPLOYMENT.md
├── nginx/
│   ├── nginx.conf
│   └── Dockerfile
├── .env.example
├── docker-compose.yml
├── Makefile
└── README.md
```

## Inter-Service Communication Design

### Communication Pattern

All services communicate via **synchronous HTTP REST APIs** through the Nginx reverse proxy. Services do not communicate directly with each other.

### API Gateway Pattern (Nginx)

```
Client → Nginx :80 → Route based on path prefix
                  ├── /api/auth/*       → auth-service:8089
                  ├── /api/analytics/*  → analytics-service:8002
                  ├── /api/gis/*        → gis-report-service:8003
                  └── /*                → frontend static files
```

**Nginx Configuration Example**:
```nginx
server {
    listen 80;
    server_name localhost;
    
    # Frontend static files
    location / {
        root /usr/share/nginx/html;
        try_files $uri $uri/ /index.html;
    }
    
    # Auth service proxy
    location /api/auth/ {
        proxy_pass http://auth-service:8089;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    
    # Analytics service proxy
    location /api/analytics/ {
        proxy_pass http://analytics-service:8002;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    
    # GIS service proxy
    location /api/gis/ {
        proxy_pass http://gis-report-service:8003;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Authentication Flow Across Services

```mermaid
sequenceDiagram
    participant Client
    participant Nginx
    participant AnalyticsService
    participant AuthService
    participant SQLite
    
    Client->>Nginx: GET /api/analytics/dashboard<br/>Authorization: Bearer <token>
    Nginx->>AnalyticsService: Forward request with token
    AnalyticsService->>AnalyticsService: Extract JWT token
    AnalyticsService->>AnalyticsService: Validate token locally (shared secret)
    AnalyticsService->>SQLite: Query dashboard data
    SQLite-->>AnalyticsService: Dashboard metrics
    AnalyticsService-->>Nginx: Dashboard data
    Nginx-->>Client: Dashboard data
```

### Service Dependencies

```mermaid
graph TD
    subgraph "Services"
        AUTH[Auth Service<br/>Port 8089]
        ANALYTICS[Analytics Service<br/>Port 8002]
        GIS[GIS Report Service<br/>Port 8003]
    end
    
    subgraph "Shared Resources"
        SQLITE[(SQLite + SpatiaLite<br/>Shared Volume)]
    end
    
    AUTH -->|Read/Write| SQLITE
    ANALYTICS -->|Read| SQLITE
    GIS -->|Read/Write| SQLITE
```

### Token Validation Strategy

**Shared Secret Validation (POC Implementation)**
- Each service has same JWT secret from environment variable
- Services validate tokens locally without calling auth service
- Faster, no network overhead
- Suitable for POC with single secret
- All services share same JWT_SECRET environment variable

### Database Access Pattern

**Shared SQLite Database with Volume Mount**:
- All services connect to same SQLite database file
- Database file mounted as shared Docker volume
- Each service has logical table ownership:
  - Auth service: `users`, `otps`, `refresh_tokens`
  - Analytics service: `farmers`, `policies` (read-mostly)
  - GIS service: `land_plots`, `reports`
- SQLite WAL mode enables concurrent readers
  
**Database Connection Configuration**:
```go
// Each service configures SQLite connection
db, err := sql.Open("sqlite3", "/data/agri-insurance.db?_journal_mode=WAL")
if err != nil {
    log.Fatal(err)
}

// Set connection pool limits
db.SetMaxOpenConns(10)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(time.Hour)
```

### Session Storage

**SQLite-Based Sessions (No Redis)**:
- Session data stored in SQLite `sessions` table
- No external caching layer
- Simpler architecture for POC
- Acceptable performance for demo scale

```
sessions table structure:
- id (TEXT, PRIMARY KEY)
- user_id (TEXT)
- access_token (TEXT)
- expires_at (TEXT)
- created_at (TEXT)
```

## Development Roadmap (1 Week Implementation)

### Day 1-2: Foundation & Database

**Tasks**:
1. Setup monorepo folder structure
2. Initialize Go modules for all three services
3. Create SQLite + SpatiaLite database schema
4. Write and test database migrations
5. Create seed data for testing
6. Setup Docker Compose for local development with Nginx
7. Implement shared utilities (SQLite connection, volume mounts)
8. Configure Nginx reverse proxy routing

**Deliverables**:
- SQLite database with SpatiaLite extension loaded
- All tables created with indexes and spatial indexes
- Seed data loaded
- Nginx reverse proxy configured

**Testing**:
- Verify SpatiaLite functions work correctly
- Test spatial queries on sample data
- Validate database connections from all services
- Test Nginx routing to backend services

### Day 3: Authentication Service

**Tasks**:
1. Implement user model and CRUD operations (SQLite)
2. Create password hashing with bcrypt
3. Implement JWT generation and validation
4. Build OTP generation and console logging (no email)
5. Create authentication endpoints (login, verify-otp, refresh, logout)
6. Add JWT middleware for protected routes
7. Configure Nginx to route /api/auth/* requests

**Deliverables**:
- Fully functional auth service running on port 8089
- All authentication endpoints tested through Nginx
- Console OTP logging working

**Testing**:
- Unit tests for auth logic
- Integration tests for full auth flow
- Test token expiry and refresh
- Verify Nginx routing works correctly

### Day 4: Analytics Service

**Tasks**:
1. Implement farmer and policy models (SQLite)
2. Create dashboard metrics calculation (no caching)
3. Build pagination for farmer/policy lists
4. Implement search functionality
5. Create analytics endpoints
6. Integrate with shared JWT validation
7. Configure Nginx to route /api/analytics/* requests

**Deliverables**:
- Analytics service running on port 8002
- Dashboard metrics endpoint working through Nginx
- Search and filtering operational

**Testing**:
- Unit tests for metric calculations
- Integration tests with test SQLite database
- Verify no caching layer needed for POC performance

### Day 5: GIS Report Service

**Tasks**:
1. Implement land plot model with SpatiaLite geometry
2. Create SpatiaLite service for spatial calculations
3. Build plot retrieval and GeoJSON conversion
4. Implement PDF generation with gofpdf
5. Create static map image generation
6. Build report generation workflow
7. Create GIS endpoints (plots, search, generate report)
8. Configure Nginx to route /api/gis/* requests

**Deliverables**:
- GIS service running on port 8003
- GeoJSON endpoints returning valid data through Nginx
- PDF report generation working

**Testing**:
- Unit tests for SpatiaLite calculations
- Property tests for acreage accuracy
- Integration tests for report generation
- Verify PDF content and formatting

### Day 6: Frontend Development & Nginx Integration

**Tasks**:
1. Setup Vite + React + TypeScript project
2. Implement login and OTP verification pages
3. Create dashboard with Material UI components
4. Build analytics widgets and charts
5. Implement Leaflet map component
6. Add plot visualization with color coding
7. Create report download functionality
8. Setup React Query for data fetching
9. Implement JWT token management
10. Configure frontend to use Nginx proxy (relative URLs)

**Deliverables**:
- React app built and served by Nginx
- All pages implemented and styled
- Map displaying plots correctly
- Authentication flow working end-to-end through Nginx

**Testing**:
- Component testing with React Testing Library
- Integration testing with Cypress
- Manual testing of all user flows through Nginx
- Test OTP retrieval from container logs

### Day 7: Integration, Testing & Documentation

**Tasks**:
1. Full Docker Compose integration with Nginx
2. Connect all services through Nginx reverse proxy
3. End-to-end testing of complete system
4. Performance testing and optimization
5. Security review (note POC limitations)
6. Write API documentation
7. Create deployment guide for Docker Compose
8. Prepare demo data and walkthrough
9. Code cleanup and refactoring
10. Final bug fixes

**Deliverables**:
- Fully integrated system working with Docker Compose
- All services communicating through Nginx
- API documentation complete
- Deployment documentation ready
- Demo-ready application

**Testing**:
- End-to-end test scenarios through Nginx
- Load testing with sample data
- Security review documentation
- Cross-browser testing

### Daily Standup Structure

**Format**: 15-minute sync at start of each day

**Questions**:
1. What did you complete yesterday?
2. What are you working on today?
3. Any blockers or questions?

**Success Metrics**:
- All services running in Docker Compose
- Nginx routing working correctly
- Authentication working with console-logged OTP
- Map displaying plots correctly
- Reports generating with proper formatting
- Dashboard showing accurate metrics
- System ready for demo presentation

**POC Limitations to Document**:
- No HTTPS/TLS (HTTP only)
- No Redis caching
- No email delivery (console OTP)
- No rate limiting
- No production security hardening
- SQLite may have concurrency limitations at scale
- Suitable for demo/POC only, not production
