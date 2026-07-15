# Requirements Document

## Introduction

The Agricultural Insurance GIS Reporting Platform is a web-based system designed for agricultural insurance companies to manage farmer land parcels, track insurance policies, visualize geographic data, and generate comprehensive reports. The system enables administrators to authenticate securely, view business metrics on interactive dashboards, explore insured and uninsured agricultural plots on interactive maps, and generate professional PDF reports with embedded map snapshots and detailed land ownership information.

The platform targets agricultural insurance company administrators, insurance agents reviewing land parcels, and business analysts tracking coverage metrics. The system must provide accurate spatial calculations using PostGIS, secure authentication with two-factor verification, and professional reporting capabilities to support business decision-making and policy management.

## Glossary

- **System**: The Agricultural Insurance GIS Reporting Platform
- **Auth_Service**: The authentication microservice responsible for user login, OTP generation, and JWT token management
- **Analytics_Service**: The analytics microservice responsible for dashboard metrics, farmer lists, and business intelligence
- **GIS_Service**: The GIS reporting microservice responsible for map data, spatial calculations, and PDF report generation
- **Frontend**: The React-based user interface application
- **Administrator**: A user with admin role who can access all system features
- **OTP**: One-Time Password, a 6-digit code sent via email for two-factor authentication
- **JWT**: JSON Web Token used for authenticated API requests
- **Land_Plot**: A geographic polygon representing an agricultural parcel with ownership and insurance information
- **Policy**: An insurance policy covering a specific land plot
- **PostGIS**: PostgreSQL extension enabling spatial data operations and calculations
- **GeoJSON**: Geographic data format used for representing land plot geometries
- **Acreage**: Land area measured in hectares, calculated using PostGIS spatial functions
- **Survey_Number**: Unique identifier for a land parcel within a village and district
- **Insured_Plot**: A land plot covered by an active insurance policy
- **Uninsured_Plot**: A land plot without active insurance coverage

## Requirements

### Requirement 1: User Authentication with Email and Password

**User Story:** As an administrator, I want to log in with my email and password, so that I can access the agricultural insurance platform securely.

#### Acceptance Criteria

1. WHEN an administrator enters a valid email and password, THE Auth_Service SHALL verify the credentials against the database
2. WHEN credentials are valid, THE Auth_Service SHALL generate a 6-digit OTP code
3. WHEN the OTP is generated, THE Auth_Service SHALL send the OTP to the administrator's email via SMTP
4. WHEN an administrator enters invalid credentials, THE Auth_Service SHALL return an error without revealing whether the email or password was incorrect
5. IF credentials are valid, THEN THE Auth_Service SHALL store the OTP in the database with a 5-minute expiry timestamp
6. THE Auth_Service SHALL hash all passwords using bcrypt with cost factor 12
7. THE Auth_Service SHALL NOT store or log passwords in plain text

### Requirement 2: Two-Factor Authentication with OTP

**User Story:** As an administrator, I want to verify my login with an OTP code sent to my email, so that my account has an additional layer of security.

#### Acceptance Criteria

1. WHEN an administrator receives an OTP via email, THE System SHALL accept a 6-digit numeric code for verification
2. WHEN an administrator enters the correct OTP within 5 minutes, THE Auth_Service SHALL mark the OTP as used
3. WHEN an administrator enters an incorrect OTP, THE Auth_Service SHALL return an error and NOT mark the OTP as used
4. IF the current time exceeds the OTP expiry timestamp, THEN THE Auth_Service SHALL reject the OTP as expired
5. WHEN an OTP has been used once, THE Auth_Service SHALL reject subsequent verification attempts with the same OTP code
6. THE Auth_Service SHALL limit OTP generation to 3 requests per 15 minutes per user
7. WHEN OTP verification succeeds, THE Auth_Service SHALL generate a JWT access token and refresh token pair


### Requirement 3: Farmer Data Management

**User Story:** As an administrator, I want to view farmer information with filtering and pagination, so that I can find specific farmers efficiently.

#### Acceptance Criteria

1. THE Analytics_Service SHALL provide a list of all farmers with pagination support
2. WHEN an administrator requests farmer data, THE Analytics_Service SHALL return name, email, phone, address, village, and district
3. THE Analytics_Service SHALL support filtering farmers by village and district
4. THE Analytics_Service SHALL support pagination with configurable page size and offset
5. THE System SHALL enforce unique email addresses across all farmer records
6. THE System SHALL require name, village, and district fields for all farmer records
7. THE System SHALL index farmers by village and district for efficient search queries

### Requirement 4: Land Plot Storage and Retrieval

**User Story:** As an administrator, I want to store and retrieve agricultural land parcel data with geographic boundaries, so that I can manage insured properties.

#### Acceptance Criteria

1. THE GIS_Service SHALL store land plot geometries as PostGIS polygons with SRID 4326
2. WHEN a land plot is stored, THE GIS_Service SHALL validate the geometry using PostGIS ST_IsValid function
3. THE GIS_Service SHALL reject land plots with invalid or self-intersecting geometries
4. THE System SHALL associate each land plot with a farmer_id referencing a valid farmer
5. THE System SHALL store survey_number, village, and district for each land plot
6. THE System SHALL enforce survey_number uniqueness within each village and district combination
7. WHEN land plot data is requested, THE GIS_Service SHALL return plot details including geometry, acreage, crop type, and farmer information

### Requirement 5: Acreage Calculation Using PostGIS

**User Story:** As an administrator, I want land parcel acreage to be calculated accurately from geographic boundaries, so that insurance coverage is based on precise measurements.

#### Acceptance Criteria

1. WHEN a land plot geometry is stored, THE GIS_Service SHALL calculate acreage using PostGIS ST_Area function on geography type
2. THE GIS_Service SHALL convert square meters to hectares by dividing ST_Area result by 10,000
3. THE GIS_Service SHALL round calculated acreage to 2 decimal places
4. THE GIS_Service SHALL store the calculated acreage_ha value in the land_plots table
5. WHEN acreage is recalculated, THE GIS_Service SHALL return identical results for the same geometry
6. THE System SHALL create a GIST spatial index on land plot geometries for efficient spatial queries
7. THE GIS_Service SHALL validate that all calculated acreage values are non-negative

### Requirement 6: Dashboard Metrics and Analytics

**User Story:** As an administrator, I want to view aggregated business metrics on a dashboard, so that I can monitor insurance coverage and make informed decisions.

#### Acceptance Criteria

1. THE Analytics_Service SHALL calculate total count of farmers in the system
2. THE Analytics_Service SHALL calculate total count of active insurance policies
3. THE Analytics_Service SHALL calculate total acreage across all land plots by summing acreage_ha values
4. THE Analytics_Service SHALL calculate total insured acreage by summing acreage_ha for plots with active policies
5. THE Analytics_Service SHALL calculate insurance coverage percentage as (insured_acreage / total_acreage) × 100
6. THE Analytics_Service SHALL provide coverage breakdown by district
7. THE Analytics_Service SHALL cache dashboard metrics in Redis with 5-minute expiry
8. WHEN cached metrics exist, THE Analytics_Service SHALL return cached values without database queries

### Requirement 7: GIS Map Visualization

**User Story:** As an administrator, I want to view land plots on an interactive map with visual differentiation between insured and uninsured plots, so that I can understand geographic coverage patterns.

#### Acceptance Criteria

1. THE GIS_Service SHALL provide land plot data in GeoJSON FeatureCollection format
2. WHEN map data is requested, THE GIS_Service SHALL include geometry, properties, and insurance status for each plot
3. THE Frontend SHALL render land plot polygons on a Leaflet map using OpenStreetMap tiles
4. THE Frontend SHALL display insured plots with green polygon styling
5. THE Frontend SHALL display uninsured plots with red polygon styling
6. THE Frontend SHALL set polygon fill opacity to 40% and stroke weight to 2 pixels
7. WHEN an administrator clicks a polygon, THE Frontend SHALL display a popup with survey number, farmer name, acreage, and insurance status

### Requirement 8: Plot Search and Filtering on Map

**User Story:** As an administrator, I want to filter and search land plots on the map, so that I can focus on specific geographic areas or insurance statuses.

#### Acceptance Criteria

1. THE GIS_Service SHALL support filtering plots by village and district
2. THE GIS_Service SHALL support filtering plots by insurance status (insured/uninsured)
3. THE GIS_Service SHALL support searching plots by survey number
4. WHEN filters are applied, THE GIS_Service SHALL return only matching plots in GeoJSON format
5. THE Frontend SHALL update the map display to show only filtered plots
6. THE Frontend SHALL provide a map bounds fitting function to center on filtered results
7. THE GIS_Service SHALL use spatial indexes to optimize filtered queries

### Requirement 9: PDF Report Generation

**User Story:** As an administrator, I want to generate comprehensive PDF reports for land plots with embedded maps, so that I can provide documentation for insurance purposes.

#### Acceptance Criteria

1. WHEN an administrator requests a report for a land plot, THE GIS_Service SHALL generate a PDF document
2. THE GIS_Service SHALL include an executive summary section with plot description and ownership overview
3. THE GIS_Service SHALL include a land ownership information section with farmer name, survey number, location, acreage, and crop type
4. THE GIS_Service SHALL include an insurance information section with policy number, coverage amount, policy period, and status
5. IF the land plot is uninsured, THEN THE GIS_Service SHALL display "UNINSURED" status in red text
6. THE GIS_Service SHALL embed a static map image showing the land plot boundaries
7. THE GIS_Service SHALL include polygon coordinate listings with latitude and longitude for each vertex
8. THE GIS_Service SHALL add a timestamp showing when the report was generated
9. THE GIS_Service SHALL save the generated PDF to the filesystem
10. THE GIS_Service SHALL store a report record in the database with land_plot_id, file_path, and generated_by user_id

### Requirement 10: Report Download and Retrieval

**User Story:** As an administrator, I want to download generated reports, so that I can share insurance documentation with stakeholders.

#### Acceptance Criteria

1. WHEN a report is generated, THE GIS_Service SHALL return a report_id and download URL
2. THE Frontend SHALL provide a download button for generated reports
3. WHEN an administrator clicks download, THE Frontend SHALL request the PDF from the GIS_Service using the report_id
4. THE GIS_Service SHALL read the PDF file from the filesystem using the stored file_path
5. THE GIS_Service SHALL return the PDF as a binary blob with content-type "application/pdf"
6. THE Frontend SHALL trigger a browser download with an appropriate filename
7. THE System SHALL ensure report records are immutable after creation

### Requirement 11: API Request Authentication

**User Story:** As a system architect, I want all API requests to protected endpoints to be authenticated, so that unauthorized users cannot access sensitive data.

#### Acceptance Criteria

1. THE System SHALL require a valid JWT access token in the Authorization header for all protected endpoints
2. WHEN a request includes a valid JWT token, THE Auth_Service SHALL extract user_id and role from token claims
3. WHEN a request includes an expired JWT token, THE System SHALL return HTTP 401 Unauthorized
4. WHEN a request includes an invalid JWT token signature, THE System SHALL return HTTP 401 Unauthorized
5. WHEN a request is missing an Authorization header, THE System SHALL return HTTP 401 Unauthorized for protected endpoints
6. THE Auth_Service SHALL provide a token validation endpoint for other microservices
7. THE Analytics_Service and GIS_Service SHALL validate tokens by calling the Auth_Service validation endpoint

### Requirement 12: Error Handling and User Feedback

**User Story:** As an administrator, I want clear error messages when operations fail, so that I understand what went wrong and how to recover.

#### Acceptance Criteria

1. WHEN an authentication error occurs, THE System SHALL return HTTP 401 with a descriptive error message
2. WHEN a resource is not found, THE System SHALL return HTTP 404 with entity type information
3. WHEN input validation fails, THE System SHALL return HTTP 400 with field-specific error details
4. WHEN a server error occurs, THE System SHALL return HTTP 500 without exposing internal implementation details
5. WHEN a service is unavailable, THE System SHALL return HTTP 503 with retry-after information
6. THE System SHALL log all errors with request context for debugging
7. THE System SHALL NOT include sensitive information (passwords, tokens, PII) in error responses or logs

### Requirement 17: Database Connection Management

**User Story:** As a system operator, I want database connections to be managed efficiently, so that the system performs well under load and recovers from connection failures.

#### Acceptance Criteria

1. THE System SHALL use connection pooling with a maximum of 25 connections per microservice
2. THE System SHALL set idle connection timeout to 10 minutes
3. THE System SHALL set maximum connection lifetime to 1 hour
4. WHEN a database connection fails, THE System SHALL retry with exponential backoff
5. WHEN all retries are exhausted, THE System SHALL return HTTP 503 Service Unavailable
6. THE System SHALL validate database connections before executing queries
7. THE System SHALL close database connections gracefully on application shutdown


### Requirement 18: CORS Configuration

**User Story:** As a system operator, I want Cross-Origin Resource Sharing to be configured securely, so that only the authorized frontend can access the API.

#### Acceptance Criteria

1. THE System SHALL whitelist the specific frontend origin for CORS requests
2. THE System SHALL NOT allow wildcard (*) origins in production
3. THE System SHALL allow credentials (cookies, authorization headers) only for whitelisted origins
4. THE System SHALL include appropriate CORS headers in preflight OPTIONS responses
5. THE System SHALL allow HTTP methods: GET, POST, PUT, DELETE, OPTIONS
6. THE System SHALL allow headers: Authorization, Content-Type, Accept
7. WHEN a request comes from a non-whitelisted origin, THE System SHALL reject the request

### Requirement 22: Input Validation and Sanitization

**User Story:** As a security administrator, I want all user inputs to be validated and sanitized, so that the system is protected from injection attacks.

#### Acceptance Criteria

1. THE System SHALL validate all request payloads against defined schemas before processing
2. THE System SHALL reject requests with missing required fields
3. THE System SHALL reject requests with invalid field types or formats
4. THE System SHALL use parameterized queries for all database operations
5. THE System SHALL NOT construct SQL queries using string concatenation
6. THE System SHALL validate UUID fields match UUID v4 format
7. THE System SHALL validate email fields match standard email format


### Requirement 24: Service Health Monitoring

**User Story:** As a system operator, I want health check endpoints for all services, so that I can monitor system status and detect failures.

#### Acceptance Criteria

1. THE Auth_Service SHALL provide a /health endpoint returning HTTP 200 when healthy
2. THE Analytics_Service SHALL provide a /health endpoint returning HTTP 200 when healthy
3. THE GIS_Service SHALL provide a /health endpoint returning HTTP 200 when healthy
4. THE health endpoints SHALL check database connectivity
5. THE health endpoints SHALL check Redis connectivity
6. WHEN a dependency is unavailable, THE health endpoint SHALL return HTTP 503
7. THE health endpoints SHALL return response time metrics


### Requirement 26: Frontend Responsive Design

**User Story:** As an administrator, I want the user interface to be responsive and usable on different screen sizes, so that I can access the system from various devices.

#### Acceptance Criteria

1. THE Frontend SHALL use Material UI components for consistent styling
2. THE Frontend SHALL adapt layout for desktop, tablet, and mobile screen sizes
3. THE Frontend SHALL ensure form inputs are appropriately sized for touch interaction
4. THE Frontend SHALL ensure map controls are accessible on touch devices
5. THE Frontend SHALL use responsive breakpoints at 600px, 900px, and 1200px widths
6. THE Frontend SHALL maintain readable text sizing across all screen sizes
7. THE Frontend SHALL ensure dashboard metrics display appropriately on small screens

### Requirement 27: Frontend State Management

**User Story:** As a frontend developer, I want efficient state management and data caching, so that the application performs well and provides a smooth user experience.

#### Acceptance Criteria

1. THE Frontend SHALL use React Query for server state management and caching
2. THE Frontend SHALL cache API responses with appropriate stale-time configurations
3. THE Frontend SHALL automatically refetch data when cache becomes stale
4. THE Frontend SHALL provide loading states during data fetching
5. THE Frontend SHALL provide error states when requests fail
6. THE Frontend SHALL implement optimistic updates for better perceived performance
7. THE Frontend SHALL store JWT tokens in localStorage with secure access patterns

### Requirement 28: Map Rendering Performance

**User Story:** As an administrator, I want the map to render quickly even with many land plots, so that I can interact with geographic data efficiently.

#### Acceptance Criteria

1. THE Frontend SHALL limit initial map rendering to 1000 land plots maximum
2. THE Frontend SHALL use GeoJSON layer clustering for high-density areas
3. THE Frontend SHALL implement viewport-based loading for large datasets
4. THE GIS_Service SHALL simplify geometries using PostGIS ST_Simplify for zoomed-out views
5. THE GIS_Service SHALL increase simplification tolerance as zoom level decreases
6. THE System SHALL compress GeoJSON responses using gzip
7. THE Frontend SHALL render map updates within 2 seconds for datasets under 1000 plots

### Requirement 29: Asynchronous Report Generation

**User Story:** As an administrator, I want report generation to not block my interaction with the system, so that I can continue working while reports are created.

#### Acceptance Criteria

1. WHEN an administrator requests a report, THE GIS_Service SHALL return a report_id immediately
2. THE GIS_Service SHALL generate the PDF asynchronously in a background process
3. THE Frontend SHALL provide a loading indicator while report generation is in progress
4. THE Frontend SHALL poll the report status endpoint until generation completes
5. WHEN report generation completes, THE Frontend SHALL display a download button
6. THE GIS_Service SHALL use a worker pool with 5 concurrent report generators
7. IF report generation exceeds 60 seconds, THEN THE GIS_Service SHALL timeout and return an error

### Requirement 30: Data Seeding for Development

**User Story:** As a developer, I want sample data to be available for development and testing, so that I can work with realistic scenarios.

#### Acceptance Criteria

1. THE System SHALL provide a data seeding script for development environments
2. THE seeding script SHALL create sample users with known credentials
3. THE seeding script SHALL create sample farmers across multiple villages and districts
4. THE seeding script SHALL create sample land plots with valid geometries in SRID 4326
5. THE seeding script SHALL create sample policies with varying status values
6. THE seeding script SHALL ensure referential integrity between farmers, plots, and policies
7. THE seeding script SHALL NOT run automatically in production environments
