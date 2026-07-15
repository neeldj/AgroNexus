# Implementation Plan: Agricultural Insurance GIS Reporting Platform

## Overview

This plan implements a proof-of-concept Agricultural Insurance GIS Reporting Platform with simplified architecture for rapid demonstration. The system includes three microservices (auth, analytics, GIS reporting) built with Go/Gin, a React/TypeScript frontend with Leaflet maps, SQLite with SpatiaLite for spatial data, and Nginx reverse proxy for HTTP routing. The implementation follows a 1-week roadmap focusing on core functionality without production complexities like HTTPS, Redis caching, or email delivery.

## Tasks

- [ ] 1. Setup project foundation and database infrastructure
  - [x] 1.1 Create monorepo folder structure with backend and frontend directories
    - Create root directory structure: `backend/`, `frontend/`, `database/`, `nginx/`, `docs/`
    - Create service directories: `backend/auth-service/`, `backend/analytics-service/`, `backend/gis-report-service/`
    - Create internal structure for each service: `cmd/`, `internal/handlers/`, `internal/services/`, `internal/models/`, `tests/`
    - Create frontend structure: `frontend/src/components/`, `frontend/src/services/`, `frontend/src/hooks/`, `frontend/src/types/`
    - Create database directory: `database/migrations/`, `database/seeds/`
    - _Requirements: Foundation for all components_

  - [x] 1.2 Initialize Go modules for all three microservices
    - Run `go mod init` in auth-service, analytics-service, and gis-report-service directories
    - Add core dependencies: gin-gonic/gin, mattn/go-sqlite3, golang-jwt/jwt, google/uuid
    - Add GIS dependencies for gis-service: paulmach/orb, jung-kurt/gofpdf
    - Add testing dependencies: stretchr/testify
    - _Requirements: Backend development environment_

  - [-] 1.3 Create SQLite database schema with SpatiaLite extension
    - Write migration 001_create_users.sql with users table (id, email, password_hash, role, timestamps)
    - Write migration 002_create_otps.sql with otps table (id, user_id, code, expires_at, used, created_at)
    - Write migration 003_create_refresh_tokens.sql with tokens table (id, user_id, token, expires_at, revoked, created_at)
    - Write migration 004_create_farmers.sql with farmers table (id, name, email, phone, address, village, district, state, timestamps)
    - Write migration 005_create_land_plots.sql with land_plots table (id, farmer_id, survey_number, village, district, geometry TEXT, acreage_ha, crop_type, timestamps)
    - Write migration 006_create_policies.sql with policies table (id, land_plot_id, policy_number, start_date, end_date, premium_amount, coverage_amount, status, timestamps)
    - Write migration 007_create_reports.sql with reports table (id, land_plot_id, file_path, generated_by, created_at)
    - Add unique constraints: email on users, token on refresh_tokens, policy_number on policies
    - Add composite unique constraint on (survey_number, village, district) for land_plots
    - _Requirements: 1.1, 1.6, 2.5, 4.5, 5.6, 7.6_


  - [~] 1.4 Initialize SpatiaLite extension and create spatial indexes
    - Create init.sql script to load SpatiaLite extension: SELECT load_extension('mod_spatialite')
    - Initialize spatial metadata: SELECT InitSpatialMetadata(1)
    - Add geometry column to land_plots: SELECT AddGeometryColumn('land_plots', 'geom', 4326, 'POLYGON', 'XY')
    - Create spatial index on geometry: SELECT CreateSpatialIndex('land_plots', 'geom')
    - Create regular indexes: idx_land_plots_survey, idx_land_plots_farmer, idx_farmers_location
    - Write shared/database/connection.go to handle SpatiaLite loading on connection
    - _Requirements: 5.1, 5.2, 6.1, 6.6, 19.4_

  - [ ]* 1.5 Write property test for SRID consistency validation
    - **Property 10: SRID Consistency**
    - **Validates: Requirements 5.1, 19.4**
    - Generate random valid polygon geometries
    - Insert into database and verify SRID is always 4326
    - Test with various coordinate sets

  - [-] 1.6 Create seed data for testing and development
    - Create seeds/test_data.sql with sample users (admin@test.com with bcrypt hash)
    - Add sample farmers across multiple villages (5-10 farmers in different locations)
    - Add sample land plots with valid GeoJSON polygons in SRID 4326
    - Add sample policies with varying statuses (active, expired, cancelled)
    - Ensure referential integrity between all entities
    - Calculate and populate acreage_ha values using SpatiaLite Area() function
    - _Requirements: 30.2, 30.3, 30.4, 30.5, 30.6_

  - [-] 1.7 Setup shared database connection utilities
    - Implement backend/shared/database/connection.go with SQLite connection pooling
    - Add SpatiaLite extension loading in connection initialization
    - Configure WAL mode for better concurrency: PRAGMA journal_mode=WAL
    - Set connection pool limits: max 10 connections per service
    - Implement connection health check function
    - Add graceful connection close on shutdown
    - _Requirements: 17.1, 17.2, 17.3, 17.4, 17.6, 17.7_

- [~] 2. Checkpoint - Verify database foundation
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 3. Implement Authentication Service core functionality
  - [~] 3.1 Create user model and database operations
    - Implement internal/models/user.go with User struct matching database schema
    - Add validation functions for email format and UUID format
    - Implement CreateUser() function with bcrypt password hashing (cost 12)
    - Implement FindUserByEmail() and FindUserByID() functions
    - Add UpdateUser() function for user modifications
    - Ensure password_hash is never serialized to JSON (use json:"-" tag)
    - _Requirements: 1.1, 1.6, 1.7, 4.5, 22.6, 22.7_

  - [ ]* 3.2 Write property test for password hashing with bcrypt
    - **Property 21: Password Hashing with Bcrypt**
    - **Validates: Requirement 1.6**
    - Generate random passwords
    - Hash with bcrypt cost 12
    - Verify all hashes are valid bcrypt format
    - Verify original password validates against hash

  - [ ]* 3.3 Write property test for unique email constraint
    - **Property 3: Unique Email Constraint**
    - **Validates: Requirement 4.5**
    - Generate multiple users with random emails
    - Verify no two users can have the same email
    - Test database constraint enforcement

  - [~] 3.4 Implement OTP generation and storage
    - Implement internal/services/otp_service.go with GenerateOTP() function
    - Generate cryptographically random 6-digit numeric codes
    - Set expiry to 5 minutes from creation
    - Store OTP in database with user_id, code, expires_at, used=false
    - Implement console logging: log.Printf("OTP for user %s: %s", email, code)
    - Add VerifyOTP() function to check code, expiry, and used status
    - Mark OTP as used after successful verification
    - _Requirements: 1.2, 1.3, 2.1, 2.2, 2.3, 2.5_

  - [ ]* 3.5 Write property test for OTP format validation
    - **Property 22: OTP Format Validation**
    - **Validates: Requirements 1.2, 2.1**
    - Generate multiple OTPs
    - Verify all are exactly 6 numeric digits
    - Verify no invalid formats accepted

  - [ ]* 3.6 Write property test for OTP expiry enforcement
    - **Property 4: OTP Time-Bound Validity**
    - **Validates: Requirement 2.4**
    - Generate OTPs with various expiry times (past, present, future)
    - Verify expired OTPs always fail verification
    - Verify non-expired OTPs can succeed

  - [ ]* 3.7 Write property test for OTP single-use enforcement
    - **Property 1: OTP Single-Use Enforcement**
    - **Validates: Requirement 2.5**
    - Generate OTP and verify successfully
    - Attempt to verify same OTP again
    - Verify second attempt always fails


  - [~] 3.8 Implement JWT token generation and validation
    - Implement internal/services/auth_service.go with GenerateJWT() function
    - Use HS256 algorithm with JWT secret from environment (min 256 bits)
    - Include claims: user_id, email, role, exp (15 minutes), iat
    - Implement ValidateJWT() function to verify signature and expiry
    - Extract user information from valid tokens
    - Return appropriate errors for invalid/expired tokens
    - _Requirements: 2.7, 3.1, 3.2, 14.2, 14.3, 14.4_

  - [ ]* 3.9 Write property test for JWT token expiry enforcement
    - **Property 2: JWT Token Expiry Enforcement**
    - **Validates: Requirement 14.3**
    - Generate tokens with various expiry times
    - Verify expired tokens always fail validation
    - Verify non-expired tokens pass validation

  - [ ]* 3.10 Write property test for JWT signature validation
    - **Property 20: JWT Signature Validation**
    - **Validates: Requirement 14.4**
    - Generate valid tokens
    - Tamper with token signature
    - Verify tampered tokens always fail validation

  - [~] 3.11 Implement refresh token management
    - Create internal/models/token.go with RefreshToken struct
    - Implement GenerateRefreshToken() with cryptographically random 32-byte token
    - Set refresh token expiry to 7 days from creation
    - Store refresh token in database linked to user_id
    - Implement RefreshAccessToken() to validate refresh token and issue new JWT
    - Add RevokeRefreshToken() to mark token as revoked
    - _Requirements: 3.1, 3.2, 3.3, 3.5, 3.6, 3.7_

  - [ ]* 3.12 Write property test for JWT token generation correctness
    - **Property 23: JWT Token Generation Correctness**
    - **Validates: Requirements 3.1, 3.2, 3.4**
    - Generate tokens for various users
    - Verify JWT has 15-minute expiry
    - Verify refresh token has 7-day expiry
    - Verify HS256 algorithm used

  - [ ]* 3.13 Write property test for refresh token revocation security
    - **Property 5: Refresh Token Revocation Security**
    - **Validates: Requirement 3.7**
    - Generate and revoke refresh tokens
    - Attempt to use revoked tokens
    - Verify revoked tokens never issue new access tokens


  - [~] 3.14 Create authentication HTTP handlers
    - Implement internal/handlers/auth_handler.go with Gin handler functions
    - POST /api/auth/login - validate credentials, generate OTP, log to console, return "OTP sent"
    - POST /api/auth/verify-otp - validate OTP, mark as used, generate JWT + refresh token, return tokens
    - POST /api/auth/refresh - validate refresh token, generate new JWT, return new access token
    - POST /api/auth/logout - revoke refresh token, return success
    - GET /api/auth/validate - validate JWT from Authorization header, return user info (for other services)
    - Add input validation for all endpoints
    - Return appropriate HTTP status codes (200, 400, 401, 500)
    - _Requirements: 1.1, 1.4, 2.1, 2.2, 2.3, 3.1, 3.5, 14.1, 14.2, 14.3, 14.4, 14.5_

  - [~] 3.15 Implement JWT middleware for protected routes
    - Create internal/middleware/jwt_middleware.go
    - Extract JWT from Authorization header (Bearer token format)
    - Validate JWT signature and expiry
    - Extract user_id and role from claims
    - Attach user info to Gin context for handlers
    - Return 401 Unauthorized for missing/invalid tokens
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.7_

  - [~] 3.16 Setup auth service main application and routing
    - Create cmd/main.go with Gin router initialization
    - Register all auth handler routes
    - Load configuration from environment variables
    - Initialize database connection with SpatiaLite
    - Add CORS middleware for frontend access
    - Add error logging middleware
    - Start HTTP server on port 8089
    - Add graceful shutdown handling
    - _Requirements: 18.1, 18.2, 18.3, 18.4, 18.5, 18.6_

  - [~] 3.17 Create Dockerfile for auth service
    - Use golang:1.21-alpine as base image
    - Install SpatiaLite dependencies: spatialite-libs, sqlite
    - Copy go.mod and go.sum, run go mod download
    - Copy source code
    - Build Go binary
    - Use multi-stage build for smaller final image
    - Expose port 8089
    - Set non-root user for security
    - _Requirements: Infrastructure setup_

- [~] 4. Checkpoint - Test authentication service
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 5. Implement Analytics Service for dashboard metrics
  - [~] 5.1 Create farmer and policy models
    - Implement internal/models/farmer.go with Farmer struct matching database schema
    - Implement internal/models/policy.go with Policy struct matching database schema
    - Add validation functions for email format, phone format
    - Implement CRUD operations for farmers
    - Implement CRUD operations for policies
    - Ensure unique email constraint on farmers
    - _Requirements: 4.1, 4.2, 4.3, 4.5, 4.6, 4.7_

  - [~] 5.2 Implement dashboard metrics calculation service
    - Create internal/services/metrics_service.go
    - Implement GetDashboardSummary() to calculate total farmers count
    - Calculate total active policies count (status = 'active')
    - Calculate total acreage by summing acreage_ha from land_plots
    - Calculate total insured acreage by summing acreage_ha where policies are active
    - Calculate coverage percentage: (insured_acreage / total_acreage) × 100
    - Fetch all metrics directly from SQLite (no caching for POC)
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.7_

  - [ ]* 5.3 Write property test for coverage percentage calculation
    - **Property 30: Coverage Percentage Calculation Correctness**
    - **Validates: Requirement 8.5**
    - Generate random sets of plots and policies
    - Calculate coverage percentage
    - Verify formula: (insured_acreage / total_acreage) × 100
    - Test edge cases: 0% coverage, 100% coverage

  - [~] 5.4 Implement pagination and filtering for farmer lists
    - Create ListFarmersWithPagination() in metrics_service.go
    - Accept offset, limit parameters for pagination
    - Support filtering by village and district
    - Return farmer array and total count
    - Use SQL LIMIT and OFFSET for pagination
    - Add indexes for efficient queries
    - _Requirements: 4.1, 4.3, 4.4, 4.7_

  - [~] 5.5 Implement search functionality across entities
    - Create internal/services/search_service.go
    - Implement GlobalSearch() function accepting search query string
    - Search across farmers (name, email, village, district)
    - Search across land plots (survey_number, village, district)
    - Use LIKE queries for partial matching
    - Return aggregated results with entity type labels
    - _Requirements: 9.1, 9.2, 9.3, 9.4_

  - [ ]* 5.6 Write property test for search case insensitivity
    - **Property 24: Search Case Insensitivity**
    - **Validates: Requirement 9.4**
    - Generate random search queries
    - Search with uppercase, lowercase, mixed case
    - Verify all return same result set


  - [~] 5.7 Implement coverage breakdown by district
    - Add GetCoverageByDistrict() function to metrics_service.go
    - Group land plots by district
    - Calculate total acreage and insured acreage per district
    - Calculate coverage percentage per district
    - Return array of district coverage data for charts
    - _Requirements: 8.6_

  - [~] 5.8 Create analytics HTTP handlers
    - Implement internal/handlers/analytics_handler.go with Gin handlers
    - GET /api/analytics/dashboard - return dashboard summary metrics
    - GET /api/analytics/farmers - return paginated farmer list with filters
    - GET /api/analytics/policies - return policy list with filters
    - GET /api/analytics/charts/coverage - return coverage by district
    - GET /api/analytics/search - return global search results
    - Add JWT middleware to all endpoints
    - Validate query parameters
    - _Requirements: 4.1, 8.1, 9.1, 14.1, 14.7_

  - [~] 5.9 Setup analytics service main application
    - Create cmd/main.go with Gin router
    - Register all analytics handler routes
    - Load configuration from environment
    - Initialize database connection with SpatiaLite
    - Add JWT validation middleware (call auth-service /api/auth/validate)
    - Add CORS and logging middleware
    - Start HTTP server on port 8002
    - Add graceful shutdown
    - _Requirements: 14.7, 18.1, 18.2_

  - [~] 5.10 Create Dockerfile for analytics service
    - Use golang:1.21-alpine base image
    - Install SpatiaLite dependencies
    - Copy and build Go application
    - Multi-stage build for optimization
    - Expose port 8002
    - Run as non-root user
    - _Requirements: Infrastructure setup_

- [~] 6. Checkpoint - Test analytics service
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 7. Implement GIS Report Service with SpatiaLite spatial operations
  - [~] 7.1 Create land plot model with geometry support
    - Implement internal/models/land_plot.go with LandPlot struct
    - Store geometry as TEXT in database (GeoJSON format)
    - Add validation for survey_number uniqueness per village/district
    - Implement CreateLandPlot() with geometry validation
    - Implement GetLandPlotByID() and GetAllLandPlots() functions
    - Add farmer_id foreign key constraint validation
    - _Requirements: 5.4, 5.5, 5.6, 5.7_

  - [ ]* 7.2 Write property test for survey number uniqueness per location
    - **Property 9: Survey Number Uniqueness Per Location**
    - **Validates: Requirement 5.6**
    - Generate multiple plots in same village/district
    - Verify no two plots can have same survey_number
    - Verify plots in different locations can reuse survey_numbers

  - [~] 7.3 Implement SpatiaLite service for spatial calculations
    - Create internal/services/spatialite_service.go
    - Implement CalculateArea() using SpatiaLite Area(geom) function
    - Convert GeoJSON TEXT to SpatiaLite geometry: GeomFromText(json, 4326)
    - Convert area from square meters to hectares (divide by 10,000)
    - Round to 2 decimal places
    - Implement ValidateGeometry() using ST_IsValid function
    - Implement GetBoundingBox() for map fitting
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.7, 19.1_

  - [ ]* 7.4 Write property test for geometry validity enforcement
    - **Property 6: Geometry Validity Enforcement**
    - **Validates: Requirements 5.2, 5.3, 19.1**
    - Generate valid and invalid geometries
    - Verify invalid geometries rejected by ST_IsValid
    - Verify valid geometries accepted

  - [ ]* 7.5 Write property test for acreage calculation idempotence
    - **Property 7: Acreage Calculation Idempotence**
    - **Validates: Requirement 6.5**
    - Generate random valid polygon geometries
    - Calculate acreage multiple times
    - Verify identical results every time

  - [ ]* 7.6 Write property test for non-negative acreage invariant
    - **Property 8: Non-Negative Acreage Invariant**
    - **Validates: Requirement 6.7**
    - Generate various polygon geometries
    - Calculate acreage for each
    - Verify all results >= 0


  - [~] 7.7 Implement policy validation and management
    - Create internal/models/policy.go with Policy struct
    - Implement CreatePolicy() with validation: end_date > start_date
    - Validate premium_amount and coverage_amount > 0
    - Enforce single active policy per land plot constraint
    - Implement status enum validation: 'active', 'expired', 'cancelled'
    - Add foreign key validation for land_plot_id
    - _Requirements: 7.1, 7.3, 7.4, 7.5, 7.6_

  - [ ]* 7.8 Write property tests for policy validation rules
    - **Property 11: Policy Date Period Validity**
    - **Validates: Requirement 7.3**
    - Generate policies with various date ranges
    - Verify end_date always after start_date

  - [ ]* 7.9 Write property test for single active policy per plot
    - **Property 12: Single Active Policy Per Plot**
    - **Validates: Requirement 7.6**
    - Generate multiple policies for same plot
    - Verify only one can be active at a time

  - [ ]* 7.10 Write property test for positive policy amounts
    - **Property 13: Positive Policy Amounts**
    - **Validates: Requirement 7.4**
    - Generate policies with various amounts
    - Verify premium and coverage always > 0

  - [ ]* 7.11 Write property test for policy status enumeration
    - **Property 15: Policy Status Enumeration**
    - **Validates: Requirement 7.5**
    - Generate policies with various statuses
    - Verify only 'active', 'expired', 'cancelled' accepted

  - [~] 7.12 Implement GeoJSON conversion for map display
    - Create ConvertToGeoJSON() function in spatialite_service.go
    - Query all land plots with geometries
    - Convert each plot to GeoJSON Feature
    - Add properties: plot_id, survey_number, farmer_name, acreage_ha, crop_type
    - Add insurance_status property by joining with policies table
    - Return GeoJSON FeatureCollection
    - _Requirements: 10.1, 10.2, 10.3_

  - [ ]* 7.13 Write property test for GeoJSON format validity
    - **Property 25: GeoJSON Format Validity**
    - **Validates: Requirement 10.1**
    - Generate various plot datasets
    - Convert to GeoJSON
    - Verify valid FeatureCollection format
    - Verify all features have geometry and properties


  - [~] 7.14 Implement plot search and filtering
    - Add SearchPlots() function accepting village, district, insurance_status filters
    - Support searching by survey_number (partial match)
    - Return filtered GeoJSON FeatureCollection
    - Use spatial indexes for efficient queries
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.7_

  - [~] 7.15 Implement static map image generation
    - Create internal/services/map_image_service.go
    - Implement GenerateStaticMap() using a headless rendering approach or external API
    - Accept plot geometry and generate PNG/JPEG map snapshot
    - Include plot boundaries, surrounding context, scale bar
    - Optimize image size and resolution for PDF embedding
    - Return image as byte array
    - _Requirements: 12.6_

  - [~] 7.16 Implement PDF report generation
    - Create internal/services/pdf_service.go using jung-kurt/gofpdf
    - Implement GeneratePDFReport() accepting plot_id
    - Fetch plot details, farmer info, policy info from database
    - Create PDF with professional formatting and branding
    - Add Executive Summary section with plot description
    - Add Land Ownership Information: farmer name, survey number, location, acreage, crop type
    - Add Insurance Information: policy number, coverage amount, dates, status (or "UNINSURED" in red)
    - Embed static map image
    - Add polygon coordinates listing (all vertices)
    - Add generation timestamp
    - Save PDF to filesystem and return file path
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8_

  - [ ]* 7.17 Write property test for report content completeness
    - **Property 26: Report Content Completeness**
    - **Validates: Requirements 12.2, 12.3, 12.4, 12.6, 12.7, 12.8**
    - Generate reports for various plots (insured and uninsured)
    - Parse PDF content
    - Verify all required sections present
    - Verify map image embedded
    - Verify timestamp present

  - [~] 7.18 Create report model and storage
    - Implement internal/models/report.go with Report struct
    - Store report records in database with land_plot_id, file_path, generated_by, created_at
    - Implement CreateReport() to save report metadata
    - Implement GetReportByID() to fetch report record
    - Add validation for foreign keys (land_plot_id, generated_by)
    - Enforce report immutability (no update operations)
    - _Requirements: 12.9, 12.10, 16.7_

  - [ ]* 7.19 Write property tests for report integrity
    - **Property 16: Report Immutability**
    - **Validates: Requirement 16.7**
    - Create reports
    - Attempt to modify report records
    - Verify modifications rejected


  - [~] 7.20 Create GIS HTTP handlers
    - Implement internal/handlers/gis_handler.go with Gin handlers
    - GET /api/gis/plots - return all plots as GeoJSON with optional filters
    - GET /api/gis/plots/:id - return single plot details with full information
    - GET /api/gis/plots/search - search plots by criteria
    - POST /api/gis/reports/generate - generate PDF report, return report_id and download URL
    - GET /api/gis/reports/:id - download generated PDF file
    - Add JWT middleware to all endpoints
    - Validate inputs and return appropriate errors
    - Set correct content-type headers for PDF downloads
    - _Requirements: 10.7, 11.1, 12.1, 13.1, 13.2, 13.3, 13.4, 13.5, 13.6_

  - [~] 7.21 Setup GIS service main application
    - Create cmd/main.go with Gin router
    - Register all GIS handler routes
    - Load configuration from environment (database path, report directory)
    - Initialize database connection with SpatiaLite
    - Create reports directory if not exists
    - Add JWT validation middleware
    - Add CORS and logging middleware
    - Start HTTP server on port 8003
    - Add graceful shutdown
    - _Requirements: 14.7, 18.1_

  - [~] 7.22 Create Dockerfile for GIS service
    - Use golang:1.21-alpine base image
    - Install SpatiaLite dependencies and image processing libraries
    - Copy and build Go application
    - Create /app/reports directory for PDF storage
    - Multi-stage build for optimization
    - Expose port 8003
    - Run as non-root user
    - _Requirements: Infrastructure setup_

- [~] 8. Checkpoint - Test GIS service
  - Ensure all tests pass, ask the user if questions arise.


- [ ] 9. Setup Nginx reverse proxy and Docker Compose orchestration
  - [~] 9.1 Create Nginx configuration
    - Create nginx/nginx.conf with HTTP server listening on port 80
    - Configure location / to serve frontend static files
    - Configure location /api/auth/ to proxy to auth-service:8089
    - Configure location /api/analytics/ to proxy to analytics-service:8002
    - Configure location /api/gis/ to proxy to gis-report-service:8003
    - Add proxy headers: Host, X-Real-IP, X-Forwarded-For
    - Configure client_max_body_size for file uploads
    - Add gzip compression for responses
    - _Requirements: Nginx routing, POC HTTP-only_

  - [~] 9.2 Create Nginx Dockerfile
    - Use nginx:1.25-alpine base image
    - Copy nginx.conf to /etc/nginx/nginx.conf
    - Expose port 80
    - Run as nginx user
    - _Requirements: Infrastructure setup_

  - [~] 9.3 Create Docker Compose configuration
    - Create docker-compose.yml in project root
    - Define auth-service container: build backend/auth-service, port 8089, environment variables
    - Define analytics-service container: build backend/analytics-service, port 8002
    - Define gis-report-service container: build backend/gis-report-service, port 8003
    - Define nginx container: build nginx/, port 80:80
    - Create shared volume for SQLite database: ./data/agri-insurance.db
    - Mount database volume to all services at /app/data
    - Create volume for PDF reports: ./data/reports
    - Mount reports volume to gis-service at /app/reports
    - Configure internal Docker network for service communication
    - Add health checks for all services
    - _Requirements: Docker Compose deployment, SQLite volume sharing_

  - [~] 9.4 Add environment variable configuration
    - Create .env.example with template values
    - Add JWT_SECRET for token signing
    - Add DATABASE_PATH=/app/data/agri-insurance.db
    - Add REPORTS_PATH=/app/reports
    - Add service ports and host configuration
    - Add CORS_ALLOWED_ORIGINS for frontend
    - Document all environment variables in README
    - _Requirements: Configuration management_

  - [~] 9.5 Create database initialization script
    - Create database/init.sh to run migrations on startup
    - Load SpatiaLite extension
    - Run all migration SQL files in order
    - Run seed data for development
    - Add error handling and logging
    - Make script idempotent (check if already initialized)
    - _Requirements: Database initialization_


- [ ] 10. Implement React frontend with Material UI and Leaflet maps
  - [~] 10.1 Initialize frontend project with Vite and TypeScript
    - Run `npm create vite@latest frontend -- --template react-ts`
    - Install core dependencies: react, react-dom, typescript
    - Install Material UI: @mui/material, @mui/icons-material, @emotion/react, @emotion/styled
    - Install Leaflet: leaflet, react-leaflet, @types/leaflet
    - Install data fetching: @tanstack/react-query, axios
    - Install routing: react-router-dom
    - Install forms: react-hook-form, zod
    - Install charts: recharts
    - Configure tsconfig.json for strict type checking
    - _Requirements: Frontend framework setup_

  - [~] 10.2 Create TypeScript type definitions
    - Create src/types/auth.types.ts with User, OTPResponse, AuthResponse, TokenPair types
    - Create src/types/analytics.types.ts with DashboardMetrics, Farmer, Policy, ChartData types
    - Create src/types/gis.types.ts with LandPlot, GeoJSONFeatureCollection, PlotDetail, Report types
    - Match backend Go struct definitions
    - Add validation schemas with Zod
    - _Requirements: Type safety_

  - [~] 10.3 Implement authentication service module
    - Create src/services/authService.ts with API client
    - Implement login(email, password) → POST /api/auth/login
    - Implement verifyOTP(email, otp) → POST /api/auth/verify-otp
    - Implement refreshToken() → POST /api/auth/refresh
    - Implement logout() → POST /api/auth/logout
    - Use axios for HTTP requests with base URL from Nginx
    - _Requirements: 1.1, 2.1, 3.5, 14.1_

  - [~] 10.4 Implement token management utilities
    - Create src/utils/tokenManager.ts
    - Implement saveTokens() to store JWT and refresh token in localStorage
    - Implement getAccessToken() to retrieve JWT
    - Implement clearTokens() to remove tokens on logout
    - Implement axios interceptor to add Authorization header to requests
    - Implement axios interceptor to handle 401 and auto-refresh
    - _Requirements: 27.7, 3.1, 3.5_


  - [~] 10.5 Create login and OTP verification components
    - Create src/components/auth/LoginForm.tsx with Material UI TextField and Button
    - Accept email and password inputs with validation
    - Call authService.login() on submit
    - Display success message and prompt for OTP entry
    - Create src/components/auth/OTPVerification.tsx with 6-digit input field
    - Instruct user to check server console logs for OTP code
    - Call authService.verifyOTP() on submit
    - Save tokens and navigate to dashboard on success
    - Display error messages for invalid credentials or OTP
    - _Requirements: 1.1, 2.1, 2.2, 2.3, 15.1, 15.2_

  - [~] 10.6 Implement protected route wrapper
    - Create src/components/common/ProtectedRoute.tsx
    - Check for valid JWT token in localStorage
    - Redirect to login if token missing or expired
    - Render children components if authenticated
    - _Requirements: 14.1, 14.2_

  - [~] 10.7 Implement analytics service module
    - Create src/services/analyticsService.ts
    - Implement getDashboardMetrics() → GET /api/analytics/dashboard
    - Implement getFarmers(page, filters) → GET /api/analytics/farmers
    - Implement getPolicies(filters) → GET /api/analytics/policies
    - Implement getCoverageChart() → GET /api/analytics/charts/coverage
    - Implement search(query) → GET /api/analytics/search
    - Use axios with authentication headers
    - _Requirements: 4.1, 8.1, 9.1_

  - [~] 10.8 Create dashboard page with summary metrics
    - Create src/components/dashboard/DashboardPage.tsx
    - Use React Query to fetch dashboard metrics
    - Display MetricsCard components for: total farmers, total policies, total acreage, insured acreage, coverage %
    - Use Material UI Grid for responsive layout
    - Add loading and error states
    - Style with Material UI Card components
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 26.1, 26.7, 27.2, 27.4, 27.5_

  - [~] 10.9 Create chart widgets for analytics
    - Create src/components/dashboard/ChartWidget.tsx using recharts
    - Implement bar chart for coverage by district
    - Fetch data from analyticsService.getCoverageChart()
    - Use Material UI Paper for chart container
    - Add responsive breakpoints for chart sizing
    - _Requirements: 8.6, 26.5_


  - [~] 10.10 Implement GIS service module
    - Create src/services/gisService.ts
    - Implement getPlots(filters) → GET /api/gis/plots
    - Implement getPlotDetails(plotId) → GET /api/gis/plots/:id
    - Implement searchPlots(criteria) → GET /api/gis/plots/search
    - Implement generateReport(plotId) → POST /api/gis/reports/generate
    - Implement downloadReport(reportId) → GET /api/gis/reports/:id returns Blob
    - _Requirements: 10.1, 11.1, 12.1, 13.1, 13.3_

  - [~] 10.11 Create map container with Leaflet
    - Create src/components/gis/MapContainer.tsx
    - Initialize Leaflet map with OpenStreetMap tiles
    - Set default center and zoom level
    - Add zoom controls and scale bar
    - Use React Leaflet components: MapContainer, TileLayer
    - Ensure map renders responsively
    - _Requirements: 10.3, 26.4, 28.1_

  - [~] 10.12 Implement plot layer rendering on map
    - Create src/components/gis/PlotLayer.tsx
    - Fetch GeoJSON data using gisService.getPlots()
    - Render polygons using React Leaflet GeoJSON component
    - Style insured plots with green fill (40% opacity, 2px stroke)
    - Style uninsured plots with red fill (40% opacity, 2px stroke)
    - Implement onClick handler for polygons
    - Use fitBounds to center map on all plots
    - _Requirements: 10.2, 10.3, 10.4, 10.5, 10.6, 28.2, 28.3, 28.7_

  - [~] 10.13 Create plot popup component
    - Create src/components/gis/PlotPopup.tsx
    - Display when user clicks a polygon
    - Show survey number, farmer name, acreage, crop type, insurance status
    - Add "Generate Report" button
    - Use Material UI Card for popup styling
    - _Requirements: 10.7, 11.5_

  - [~] 10.14 Implement plot search and filter UI
    - Create src/components/gis/PlotFilters.tsx with Material UI form components
    - Add filter inputs: village (dropdown), district (dropdown), insurance status (radio)
    - Add search input for survey number
    - Apply filters by calling gisService.searchPlots()
    - Update map display with filtered results
    - Use fitBounds to center on filtered plots
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 11.6_


  - [~] 10.15 Implement report generation and download
    - Add report generation button in PlotPopup component
    - Call gisService.generateReport(plotId) on button click
    - Show loading spinner during generation
    - Display download button when report_id is returned
    - Call gisService.downloadReport(reportId) to fetch PDF Blob
    - Trigger browser download with appropriate filename
    - Show success/error messages
    - _Requirements: 12.1, 13.1, 13.2, 13.3, 13.4, 13.5, 13.6_

  - [~] 10.16 Create navigation layout and routing
    - Create src/components/common/Layout.tsx with Material UI AppBar and Drawer
    - Add navigation menu with links: Dashboard, GIS Map, Logout
    - Implement logout handler to clear tokens and redirect to login
    - Create src/App.tsx with React Router setup
    - Define routes: /login, /dashboard, /gis-map
    - Wrap protected routes with ProtectedRoute component
    - Add 404 not found page
    - _Requirements: Navigation, user experience_

  - [~] 10.17 Setup React Query for state management
    - Create src/services/apiClient.ts with axios instance and interceptors
    - Create src/main.tsx with QueryClientProvider setup
    - Configure default stale time and cache time
    - Configure retry logic for failed requests
    - Add error handling and logging
    - _Requirements: 27.1, 27.2, 27.3, 27.4, 27.5, 27.6_

  - [~] 10.18 Implement responsive design with Material UI
    - Use Material UI Grid and breakpoints throughout
    - Set responsive breakpoints at 600px, 900px, 1200px
    - Ensure form inputs sized for touch interaction
    - Test layout on desktop, tablet, mobile screen sizes
    - Adjust map controls for touch devices
    - Ensure dashboard metrics display well on small screens
    - Maintain readable text sizing across devices
    - _Requirements: 26.1, 26.2, 26.3, 26.4, 26.5, 26.6, 26.7_

  - [~] 10.19 Build frontend for production
    - Configure vite.config.ts with build options
    - Set base URL for assets
    - Configure build output directory
    - Run `npm run build` to create production bundle
    - Optimize bundle size with code splitting
    - _Requirements: Frontend build process_


  - [~] 10.20 Create Dockerfile for frontend
    - Use node:18-alpine for build stage
    - Copy package.json and package-lock.json
    - Run npm install
    - Copy source code and run npm run build
    - Use nginx:alpine for production stage
    - Copy build output to /usr/share/nginx/html
    - Copy custom nginx config if needed
    - Expose port 80
    - _Requirements: Frontend containerization_

- [~] 11. Checkpoint - Test frontend integration
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 12. Integration testing and deployment preparation
  - [~] 12.1 Write end-to-end authentication flow test
    - Test complete login flow: enter credentials → receive OTP → verify OTP → get tokens → access dashboard
    - Test token refresh when access token expires
    - Test logout and token clearing
    - Test protected route redirects
    - _Requirements: 1.1, 2.1, 2.2, 3.1, 3.5, 14.1_

  - [~] 12.2 Write end-to-end GIS report generation test
    - Test complete flow: select plot → generate report → download PDF
    - Verify PDF contains all required sections
    - Verify map image embedded
    - Verify file saved to filesystem
    - Verify database record created
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.6, 12.7, 12.8, 12.9, 12.10_

  - [~] 12.3 Write integration test for dashboard metrics calculation
    - Seed known test data in database
    - Fetch dashboard metrics through API
    - Verify all counts match expected values
    - Verify coverage percentage calculated correctly
    - Test with 0%, 50%, 100% coverage scenarios
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

  - [~] 12.4 Write integration test for map data retrieval
    - Create test plots in database with known geometries
    - Fetch GeoJSON through API
    - Verify all plots included in FeatureCollection
    - Verify geometries are valid GeoJSON
    - Verify insurance status correct for each plot
    - _Requirements: 10.1, 10.2, 10.3_


  - [~] 12.5 Test Docker Compose integration
    - Start all services with `docker-compose up -d`
    - Verify all containers running: auth-service, analytics-service, gis-report-service, nginx
    - Test Nginx routing to all backend services
    - Verify SQLite database accessible from all services
    - Test volume mounts for database and reports
    - Verify health check endpoints responding
    - _Requirements: Docker Compose deployment_

  - [~] 12.6 Create API documentation
    - Document all authentication endpoints with request/response examples
    - Document all analytics endpoints with query parameters
    - Document all GIS endpoints with GeoJSON format examples
    - Include authentication requirements (JWT in Authorization header)
    - Document error responses and status codes
    - Create docs/API.md with complete API reference
    - _Requirements: Documentation_

  - [~] 12.7 Create deployment documentation
    - Write docs/SETUP.md with prerequisites: Docker, Docker Compose
    - Document environment variable configuration
    - Provide step-by-step deployment instructions
    - Document how to access console logs for OTP codes
    - Include troubleshooting section for common issues
    - Document POC limitations: no HTTPS, no email, no Redis
    - Add security warnings about production deployment
    - _Requirements: Deployment documentation_

  - [~] 12.8 Perform security review and document POC limitations
    - Document HTTP-only limitation (no HTTPS/TLS)
    - Document console-logged OTP instead of email
    - Document lack of rate limiting
    - Document simplified CORS configuration
    - Document SQLite concurrency limitations
    - Create security checklist for production hardening
    - Add disclaimer: "POC/Demo only - NOT for production use"
    - _Requirements: Security documentation_

  - [~] 12.9 Create demo data and walkthrough
    - Ensure seed data includes diverse scenarios: insured/uninsured plots, multiple districts
    - Create demo script with step-by-step walkthrough
    - Document demo user credentials
    - Include sample OTP codes in documentation
    - Create screenshots for documentation
    - Prepare demo presentation slides
    - _Requirements: Demo preparation_


  - [~] 12.10 Create comprehensive README
    - Add project overview and architecture description
    - Add technology stack section: Go, React, TypeScript, SQLite, SpatiaLite, Leaflet, Material UI
    - Include architecture diagram (copy from design document)
    - Add quick start guide referencing SETUP.md
    - Document folder structure
    - Add development workflow instructions
    - Include links to API documentation and deployment guide
    - Add license and contribution guidelines
    - Add POC disclaimer
    - _Requirements: Project documentation_

  - [~] 12.11 Final code cleanup and refactoring
    - Remove unused imports and dead code
    - Ensure consistent code formatting (run gofmt, prettier)
    - Add missing comments and documentation
    - Verify all error handling is appropriate
    - Check for hardcoded values that should be in environment variables
    - Ensure consistent naming conventions
    - Run linters and fix warnings
    - _Requirements: Code quality_

  - [~] 12.12 Verify all health check endpoints
    - Implement /health endpoint for auth-service checking database connectivity
    - Implement /health endpoint for analytics-service checking database connectivity
    - Implement /health endpoint for gis-report-service checking database and filesystem
    - Return HTTP 200 when healthy, HTTP 503 when dependencies unavailable
    - Include response time metrics
    - _Requirements: 24.1, 24.2, 24.3, 24.4, 24.5, 24.6, 24.7_

- [~] 13. Final checkpoint - System verification
  - Ensure all tests pass, ask the user if questions arise.


## Notes

- Tasks marked with `*` are optional property-based tests that can be skipped for faster MVP delivery
- Each task references specific requirements from requirements.md for traceability
- Checkpoints ensure incremental validation of major components before proceeding
- Property tests validate universal correctness properties defined in the design document
- The implementation follows a 1-week roadmap: Days 1-2 (foundation), Day 3 (auth), Day 4 (analytics), Day 5 (GIS), Day 6 (frontend), Day 7 (integration)
- All services communicate through Nginx reverse proxy on HTTP port 80
- SQLite database with SpatiaLite extension is shared across all services via Docker volume
- OTP codes are logged to console instead of emailed (POC simplification)
- No Redis caching layer - all queries hit SQLite directly (acceptable for POC)
- No HTTPS/TLS - plain HTTP only (POC limitation, not for production)
- Docker Compose orchestrates all containers for easy local development and demo

## POC Limitations to Remember

- **No HTTPS**: Plain HTTP on port 80 only
- **No Email**: OTP logged to console (check container logs with `docker-compose logs auth-service`)
- **No Redis**: No caching layer, direct SQLite queries
- **No Rate Limiting**: Endpoints unrestricted
- **Simplified Security**: Not production-grade
- **SQLite Concurrency**: May have limitations under high concurrent load
- **Demo Only**: Suitable for proof-of-concept and demonstration, NOT for production deployment


## Task Dependency Graph

```json
{
  "waves": [
    {
      "id": 0,
      "tasks": ["1.1", "1.2"]
    },
    {
      "id": 1,
      "tasks": ["1.3", "1.6", "1.7"]
    },
    {
      "id": 2,
      "tasks": ["1.4", "1.5"]
    },
    {
      "id": 3,
      "tasks": ["3.1", "5.1", "7.1", "9.1", "9.2", "10.1", "10.2"]
    },
    {
      "id": 4,
      "tasks": ["3.2", "3.3", "3.4", "7.3", "9.4", "10.3", "10.4"]
    },
    {
      "id": 5,
      "tasks": ["3.5", "3.6", "3.7", "3.8", "5.2", "7.2", "7.4", "7.5", "7.6", "7.7", "10.7"]
    },
    {
      "id": 6,
      "tasks": ["3.9", "3.10", "3.11", "5.3", "5.4", "5.5", "7.8", "7.9", "7.10", "7.11", "7.12"]
    },
    {
      "id": 7,
      "tasks": ["3.12", "3.13", "3.14", "5.6", "5.7", "7.13", "7.14", "10.8", "10.10", "10.11"]
    },
    {
      "id": 8,
      "tasks": ["3.15", "3.16", "5.8", "7.15", "7.16", "10.5", "10.12"]
    },
    {
      "id": 9,
      "tasks": ["3.17", "5.9", "7.17", "7.18", "10.6", "10.9", "10.13"]
    },
    {
      "id": 10,
      "tasks": ["5.10", "7.19", "7.20", "9.3", "10.14", "10.15"]
    },
    {
      "id": 11,
      "tasks": ["7.21", "9.5", "10.16", "10.17", "10.18"]
    },
    {
      "id": 12,
      "tasks": ["7.22", "10.19"]
    },
    {
      "id": 13,
      "tasks": ["10.20", "12.1", "12.6", "12.7"]
    },
    {
      "id": 14,
      "tasks": ["12.2", "12.3", "12.4", "12.8", "12.9"]
    },
    {
      "id": 15,
      "tasks": ["12.5", "12.10", "12.11"]
    },
    {
      "id": 16,
      "tasks": ["12.12"]
    }
  ]
}
```
