# 🌾 AgriSompo

### Agricultural Insurance GIS & Analytics Platform

AgriSompo is a full-stack agricultural insurance management platform that brings together secure authentication, role-based portals, policy and customer workflows, analytics dashboards, geospatial field visualization, and reporting into a single integrated web application. Built as an internship prototype project, the platform demonstrates how agricultural insurance data — farmer records, policy information, land parcel boundaries, claim histories, and operational analytics — can be unified through a modular multi-service architecture and an interactive geographic interface.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go) ![React](https://img.shields.io/badge/React-18-61DAFB?logo=react) ![TypeScript](https://img.shields.io/badge/TypeScript-5.5-3178C6?logo=typescript) ![Vite](https://img.shields.io/badge/Vite-5-646CFF?logo=vite) ![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite) ![Leaflet](https://img.shields.io/badge/Leaflet-1.9-199900?logo=leaflet)

> **Demo-ready**: Run one command, open a browser, and explore the application with seeded development data.

---

## 📖 Project Overview

Agricultural insurance involves multiple interconnected data domains: farmer identities and contact information, land parcel records with survey numbers and geographic boundaries, insurance policies with coverage terms and premium calculations, claim submissions with loss assessments and document attachments, and operational analytics that inform business decisions. In practice, these data sets are often managed through disconnected spreadsheets, separate software applications, or paper records, making it difficult to see the complete picture of a farmer's relationship with an insurer or to understand the geographic distribution of insured crops and risks.

AgriSompo addresses this challenge by providing a unified digital interface where users can work with farmer and land information, manage insurance policies and claims, view dashboard-level analytics, and explore agricultural field boundaries on an interactive map — all from a single web application. The platform is organized around three role-specific portals: a customer portal for farmers and policyholders, an underwriter portal for insurance professionals managing policies and reviewing claims, and an admin dashboard for system-wide analytics and geographic data visualization.

The project was developed as an internship prototype implementation. It demonstrates a modular full-stack architecture using four independent Go backend services, a React and TypeScript frontend, SQLite for local persistence, and an automated bootstrap launcher that orchestrates the entire environment from a single command. While the platform is not production-ready, it provides a functionally complete and demonstrable implementation of the core agricultural insurance workflows.

---

## 🎯 Project Objectives

The following objectives guided the development of the AgriSompo platform:

- Develop a secure, role-aware authentication system that supports distinct user roles within an agricultural insurance context
- Implement two-step verification using time-limited one-time passwords as a second authentication factor
- Provide digital workflows for managing farmer profiles, land plot records, insurance policies, and claim submissions
- Visualize agricultural land parcels on an interactive geographic map with field boundary polygons and crop-type color coding
- Deliver dashboard-level analytics and chart-based visualizations of policy distributions, field statistics, and insurance metrics
- Support policy change requests, cancellation requests, and claim document uploads as part of customer-facing workflows
- Enable underwriters to create and edit policies, review and act on claims, and access farmer and land plot reference data
- Generate downloadable GIS reports and data exports in formats including GeoJSON and PDF
- Support notification delivery with read tracking for customer-facing updates
- Reduce the complexity of starting and running a multi-service development environment through automated bootstrap and orchestration
- Maintain database migration and seed data integrity across successive startups through automated validation
- Improve runtime reliability through readiness polling, process supervision, and fail-fast behavior
- Create a modular, independently runnable backend architecture suitable for continued development and extension

---

## 🔍 Problem Statement

Organizations dealing with agricultural insurance must manage information that spans several distinct but related domains: who the farmer is, what land they cultivate, what crops are grown, what insurance policies cover those crops, what claims have been filed, and how all of this relates geographically. When these data sets are handled in separate systems or through manual records, several difficulties arise.

Operational visibility suffers when a farmer's policy status, claim history, and land information cannot be viewed together. Geographic interpretation — understanding where insured fields are located, what crops are being grown in which areas, and how risks are distributed across a region — becomes impractical without spatial data and map-based tools. Generating reports that combine policy data with field geometry requires manual effort across multiple tools.

AgriSompo addresses these difficulties through an integrated web platform that combines farmer and land information, insurance policy management, claim workflows, dashboard analytics, and geographic field visualization in a single application with role-appropriate interfaces for different users.

---

## 📌 Scope of the Project

The current implementation of AgriSompo covers the following areas:

- **Authentication and Authorization**: email and password login, bcrypt password hashing, role-based access control
- **Two-Factor Verification**: OTP-based second-factor step with 5-minute expiry and single-use enforcement
- **Customer Portal**: policy lookup, claim submission and tracking, change and cancellation requests, notifications, profile management
- **Underwriter Portal**: policy creation and editing, claim review with status decisions, farmer and land plot reference data
- **Admin Dashboard**: system-wide analytics, GIS map visualization, field boundary rendering, report generation
- **Farmer and Land Plot Information**: profiles with contact and location data, survey numbers, acreage, geographic coordinates, and polygon geometry
- **Policy Management**: full policy lifecycle from creation through status transitions, coverage and premium tracking
- **Claim Workflows**: claim submission, document uploads, status tracking, underwriter review and approval or rejection
- **Analytics Dashboards**: summary statistics, pie and bar chart distributions, field metrics, recent activity tables
- **GIS Field Visualization**: interactive Leaflet-based map with OpenStreetMap tiles, crop-color-coded field polygons, filterable data
- **Data Export and Reporting**: GeoJSON field data export, server-side PDF report generation via Playwright
- **Data Persistence**: SQLite relational database with 13 tables, migration-based schema evolution, seeded demonstration data
- **Runtime Orchestration**: automated bootstrap launcher handling database initialization, migration application, seed execution, dependency freshness checks, process startup, readiness polling, supervision, and coordinated shutdown

The project is a prototype and development implementation. Production concerns such as external OTP email or SMS delivery, production secrets management, managed database infrastructure, formal CI/CD pipelines, and cloud deployment remain outside the current scope and are identified as future work.

---

## 👥 User Roles and Workflows

AgriSompo supports four user roles, each with a dedicated interface and set of capabilities aligned to their responsibilities within the agricultural insurance workflow.

### Customer

The customer portal is designed for farmers and policyholders who need to view their insurance information, manage claims, and interact with their policies.

**Capabilities:**
- Dashboard overview showing policy counts, claim counts, report counts, and unread notifications
- Policy listing with detailed view, change request submission, and cancellation request submission
- Claim listing, creation (with loss type, description, estimated loss), and withdrawal
- Claim detail view with document upload and document list
- Report listing with download capability
- Notification listing with mark-as-read functionality and unread count badge
- Farmer profile viewing and update request submission

**Typical workflow:** A farmer logs in, views their dashboard to see active policies and pending claims, navigates to a specific policy to request a change, checks notifications for updates, and submits a new claim with supporting documentation when needed.

### Underwriter

The underwriter portal serves insurance professionals responsible for managing policies and evaluating claims.

**Capabilities:**
- Dashboard with summary statistics (total policies, premium totals, coverage amounts, claim counts) and distribution charts
- Policy listing with search and status filtering
- Policy creation with farmer selection, land plot assignment, crop type, plan type, coverage dates, and premium amounts
- Policy editing for existing policies
- Claim listing with search and filtering
- Claim status updates with approval, rejection, and status progression decisions
- Farmer listing and land plot reference data for policy creation

**Typical workflow:** An underwriter reviews their dashboard for pending items, creates a new policy by selecting a farmer and their land plot, sets coverage terms, then moves to the claim review section to evaluate and decide on submitted claims.

### Admin

The admin interface provides system-wide oversight through analytics and geographic visualization.

**Capabilities:**
- Analytics dashboard with summary cards (total and active policies, premium totals, pending claims)
- Pie chart distribution of policies by status
- Bar charts for policies by district and crop type by field count
- Field statistics including total acreage, average field size, and farmer count
- Recent policies table with sortable columns
- GIS map with interactive field boundary polygons, color-coded by crop type
- Popup field information showing farmer name, crop, area, and district
- District, crop type, and farmer name filters for map data
- GeoJSON field data export
- PDF report generation for filtered GIS data
- Dashboard PDF report generation

### Farmer

The farmer role exists within the data model and authentication system as a distinct role. Farmer profile data (name, contact details, village, district, land plot records) is managed through the system and is accessible within customer-facing workflows. A dedicated farmer-only portal is not separately implemented; farmers access the system through the customer portal interface.

---

## ✨ Major Functional Modules

The implemented functionality of AgriSompo is organized into the following major modules, each contributing to the agricultural insurance workflow.

### 🔐 Authentication and Access Control

This module handles user identity verification and session management. It controls which parts of the application each user can access based on their assigned role.

- Email and password login with bcrypt password hashing at cost 12
- Two-step authentication flow: credential verification, followed by OTP verification, followed by JWT token issuance
- Cryptographic random 6-digit OTP codes with 5-minute expiry and single-use enforcement (logged to console for development)
- Role-aware access control supporting admin, underwriter, customer, and farmer roles
- JWT access tokens (15-minute expiry) and refresh tokens (7-day expiry) with auto-refresh support
- Token validation endpoint and server-side logout with token revocation

### 👨‍🌾 Farmer and Land Information Management

This module manages the core agricultural data entities: the farmers who cultivate land and the land parcels they work on.

- Farmer profiles with name, email, phone, address, village, district, and state information
- Land plot records with survey numbers, village and district location, acreage in hectares, and crop type classification
- Geographic coordinate storage for land plot boundary polygons
- Farmer-to-land-plot ownership relationships with tracking
- Plot-level crop type classification across multiple crop varieties
- Profile update request submission with review workflow
- Seeded sample data covering the Pune district

### 📋 Policy Management

This module handles insurance policies from creation through lifecycle transitions, serving both customers and underwriters.

- Full policy lifecycle: creation, viewing, updating, and status management
- Policy data model including policy number, crop type, plan type, coverage level, insurance options, agency and agent information
- Premium and coverage amount tracking with validation
- Status tracking with states: Accepted, Estimates and Binders, Open Changes, Cancelled
- Farmer-facing policy listing with detail views
- Policy change request submission (field, current value, requested value, reason)
- Policy cancellation request submission with reason
- Underwriter policy creation with farmer selection, land plot assignment, and coverage parameter configuration
- Policy search and status filtering for underwriters

### 🧾 Claims Management

This module provides the workflow for submitting, tracking, and reviewing insurance claims.

- Claim submission with policy selection, loss type, description, and estimated loss amount
- Claim status tracking through states: Submitted, Under Review, Survey Assigned, Field Verification, Approved, Rejected, Paid, Withdrawn
- Customer claim listing with detail views and withdrawal capability
- Document upload and listing for individual claims
- Underwriter claim review interface with approve and reject actions
- Claim status update with decision tracking
- Search and filtering for claim management

### 📊 Dashboard and Analytics

This module provides aggregated views of insurance data through summary statistics and visual charts.

- Summary stat cards: total policies, active policies, total premium, pending claims
- Pie chart distribution of policies by status
- Bar charts for policies by district and crop type by field count
- Field statistics: total acreage, average field size, total farmer count
- Recent policies table with sortable columns
- Filtered and paginated policy listing with query parameters
- Aggregated overview endpoint returning policy counts and total premium
- Distinct filter options endpoint for dynamic filter UI population

### 🗺️ GIS Visualization

This module enables geographic exploration of agricultural land parcels on an interactive map.

- Interactive map powered by Leaflet with OpenStreetMap tile layer
- Field boundary polygons rendered on the map, color-coded by crop type
- Popup information for each field polygon: farmer name, crop type, area in hectares, district
- District, crop type, and farmer name filters for map data
- API endpoints for field data, per-farmer fields, per-district fields, and GeoJSON format
- Coordinate update endpoint for field boundary editing
- Fields with geographic coordinates are queryable through REST endpoints

### 📄 Reporting and Data Export

This module provides downloadable outputs combining insurance data with geographic information.

- GeoJSON field data export for use in GIS applications
- Server-side PDF dashboard report generation using Playwright and gofpdf
- Filtered GIS report generation with district, crop type, and farmer filters
- PDF reports include summary cards (total fields, total area, average area, top crop) and field details table
- Customer-facing report listing with download capability for generated reports
- Customer report listing with download capability

### 🔔 Notifications and Profile Workflows

This module handles user-facing notifications and profile management processes.

- Notification creation and delivery with title, message, and timestamp
- Read and unread tracking with unread count endpoint
- Mark-as-read functionality for individual notifications
- Farmer profile viewing with editable fields (name, phone, email, village)
- Profile update request submission with field name, current value, requested value, and reason
- Profile update request status tracking (Pending, Approved, Rejected)

---

## 🧭 System Workflow

```mermaid
flowchart LR
    A[Landing Page] --> B[Login]
    B --> C[OTP Verification]
    C --> D{Dashboard}
    D --> E[Policy / Farmer Data]
    D --> F[Analytics & Charts]
    D --> G[GIS Map & Reports]
```

A visitor lands on the portal selection screen and chooses their role — Customer, Underwriter, or Admin. They enter their email and password in the first authentication step, then complete a second-factor OTP verification using the six-digit code displayed in the auth-service output. After successful authentication, the system issues JWT access and refresh tokens, and the user is directed to their role-appropriate dashboard.

Once inside the application, available functions depend on the authenticated role. A customer can view their policies and claims, submit new claims, upload documents, request policy changes or cancellations, and check notifications. An underwriter can browse all policies, create new ones, edit existing policies, and review and decide on claims. An admin has access to system-wide analytics charts and the interactive GIS map with field boundary visualization, filtering, and report generation.

The workflow represents a complete end-to-end path: portal selection, login, OTP verification, JWT-authenticated session, role-specific dashboard navigation, policy or customer or claim operations, analytics or GIS visualization, and reporting or data export.

---

## 🏗️ System Architecture

```mermaid
graph TB
    Browser["Browser<br/>http://127.0.0.1:3000"]

    subgraph Frontend["Frontend (React + TypeScript + Vite)"]
        F1["Port 3000"]
    end

    subgraph Backend["Backend Services (Go + Gin)"]
        A["auth-service<br/>Port 8001"]
        C["customer-service<br/>Port 8004"]
        AN["analytics-service<br/>Port 8082"]
        G["gis-report-service<br/>Port 8083"]
    end

    DB[("SQLite Database<br/>agri-insurance.db")]

    L["Bootstrap Launcher (Go)<br/>Orchestrates startup, readiness, shutdown"]

    L -- starts --> Frontend
    L -- starts --> Backend
    L -- monitors --> Frontend
    L -- monitors --> Backend

    Browser -- "API requests" --> Frontend
    Frontend -- "/api/auth/*" --> A
    Frontend -- "/api/customer/*, /api/underwriter/*" --> C
    Frontend -- "/api/analytics/*" --> AN
    Frontend -- "/api/gis/*, /api/reports/*" --> G

    A --> DB
    C --> DB
    AN --> DB
    G --> DB
```

The architecture is organized into four layers:

**Presentation Layer.** The frontend is a React application written in TypeScript, built and served by Vite's development server on port 3000. It uses Material UI for the component library, Leaflet for the interactive map, and Chart.js and Recharts for dashboard charts. API communication is handled through Axios-based service clients with automatic JWT token attachment and refresh. The Vite dev server proxies API requests to the appropriate backend service based on URL prefix routing.

**Service Layer.** Four independent Go services, each built with the Gin web framework, provide REST APIs for their respective domains. The auth-service (port 8001) handles login, OTP generation and verification, and JWT token management. The customer-service (port 8004) manages policies, claims, farmers, notifications, reports, and underwriter operations. The analytics-service (port 8082) serves dashboard metrics, policy analytics, and aggregated overviews. The gis-report-service (port 8083) provides field and GeoJSON data endpoints and generates PDF reports. Each service is independently runnable and has its own Go module.

**Data Layer.** All services share a single SQLite database file (`agri-insurance.db`) with foreign key enforcement. The database schema is managed through 10 numbered migration files that create 13 tables covering users, OTPs, refresh tokens, farmers, land plots, policies, reports, claims, documents, change requests, cancellation requests, profile update requests, and notifications. Seed data populates the database with demonstration accounts and sample records.

**Runtime Orchestration Layer.** The bootstrap launcher is a Go program that manages the entire application lifecycle. It handles database state detection and initialization, migration and seed integrity validation, frontend dependency freshness checking, child process startup, readiness polling with configurable timeout, concurrent failure detection during startup, post-readiness supervision, and coordinated shutdown. The launcher orchestrates startup and monitors processes, but does not proxy API traffic — that responsibility belongs to Vite's development server.

---

## 🛠️ Implementation Methodology

AgriSompo was implemented as a modular full-stack application with clear separation between the frontend presentation layer, the backend service layer, the data persistence layer, and the runtime orchestration layer.

**Frontend Implementation.** The user interface was built with React and TypeScript using the Vite build tool for fast development iteration. Material UI provides the component system and visual consistency across role-specific portals. Each role — customer, underwriter, and admin — has its own layout, navigation structure, and page set, protected by route guards that check authentication state and role claims. API communication is structured through dedicated service client modules that attach JWT bearer tokens automatically and handle token refresh on 401 responses. The GIS map interface uses Leaflet with react-leaflet bindings to render OpenStreetMap tile layers and field boundary polygon overlays with crop-type color coding. Dashboard charts use Chart.js and Recharts for policy distributions and field statistics. Form validation is handled through Zod schemas.

**Backend Implementation.** Four Go services were implemented independently, each with its own Go module, entry point, and set of route handlers. The auth-service manages the complete authentication flow including password verification with bcrypt, cryptographic OTP generation and verification, and JWT access and refresh token issuance. The customer-service implements the largest set of endpoints, covering farmer profiles, policies, claims with document uploads, notifications, and underwriter operations. The analytics-service provides read-only aggregated queries for dashboard metrics and policy analysis. The gis-report-service handles geographic data serving and server-side PDF report generation using Playwright for map capture and gofpdf for PDF composition. All services use a shared library for configuration loading, database connection management, and JWT middleware.

**Data Implementation.** SQLite was chosen as the persistence layer for its simplicity — no database server setup is needed. The schema evolves through numbered migration files that are applied in sequence. Ten migrations create 13 tables with foreign key relationships, check constraints, indexes, and triggers. Seed data files populate the database with demonstration accounts (admin, farmer, underwriter, and 21 customer accounts), 15 farmer profiles, 30 land plots with geographic coordinates and polygon geometry, 45 insurance policies, 6 claims with documents, policy change and cancellation requests, profile update requests, and notifications.

**GIS Implementation.** Geographic data is stored as JSON coordinate arrays in the land_plots table. The gis-report-service exposes this data through REST endpoints that return fields with full geometry information, and a dedicated GeoJSON endpoint that formats the data as a FeatureCollection for direct consumption by Leaflet and other GIS tools. The frontend renders field boundaries as colored polygons on the map, with popup information and filtering by district, crop type, and farmer name.

**Authentication Implementation.** Authentication follows a two-step flow. The first step verifies the email and password against bcrypt-hashed credentials. On success, a cryptographically random six-digit OTP is generated, stored with a five-minute expiry, and logged to the auth-service console. The second step accepts the OTP and, upon successful verification, issues a JWT access token (15-minute validity) and a refresh token (7-day validity). Tokens encode the user ID, email, and role, and are validated by middleware in each backend service. The refresh token endpoint allows obtaining new access tokens without re-authentication.

**Runtime Implementation.** The bootstrap launcher is a Go program that serves as the single entrypoint for the entire application environment. It performs repository root detection, prerequisite validation, database state classification into one of seven possible states, migration and seed integrity verification, frontend dependency freshness checking via SHA-256 hash comparison, child process startup for all four backend services and the frontend, readiness polling against health endpoints, concurrent failure detection, post-readiness supervision, and coordinated shutdown with bounded force-kill and port release verification. The launcher is invoked through a thin batch file, `START_AGRISOMPO.bat`, which builds the launcher binary if needed before executing it.

---

## 💻 Technology Stack

| Layer | Technology | Purpose |
|---|---|---|
| Frontend | React 18, TypeScript | Component-based UI framework |
| Build | Vite 5 | Fast dev server and bundling |
| UI Library | Material UI 5 | Design system and components |
| Maps | Leaflet, react-leaflet | Interactive field boundary visualization |
| Charts | Chart.js, react-chartjs-2, Recharts | Dashboard graphs and analytics |
| State and Data | React Query, Axios, Zod | API calls, caching, validation |
| Backend | Go 1.25, Gin | REST API services |
| Auth | golang-jwt, bcrypt, UUID | Token management and password hashing |
| Database | SQLite (mattn/go-sqlite3) | Local embedded persistence |
| PDF Reports | Playwright (headless Chromium) | Server-side dashboard report generation |
| Runtime | Go standard library, golang.org/x/sys | Bootstrap launcher and process supervision |

React was chosen for the frontend due to its component model and ecosystem support for charting, mapping, and form libraries. Go was selected for the backend services because its compiled binaries, standard library HTTP support, and goroutine-based concurrency model are well suited for independent service processes that must start quickly and communicate over HTTP. SQLite provides embedded persistence that requires no server installation or configuration, making it appropriate for a prototype development environment. Leaflet provides lightweight, open-source map rendering with good support for GeoJSON data and polygon overlays.

---

## 🚀 Quick Start

### Prerequisites

- **Go** 1.25 or later — [download](https://go.dev/dl/)
- **Node.js** 18 or later with npm — [download](https://nodejs.org/)

No SQLite CLI, database server, or manual configuration needed.

### One Command to Start

```powershell
git clone --branch agrisompu-final-submission-v2 --single-branch https://github.com/ArunCS1005/AgriSompu.git
cd AgriSompu
.\START_AGRISOMPO.bat
```

That is all. On a fresh clone the launcher will:

1. Detect that no database exists
2. Create `agri-insurance.db` with foreign keys enabled
3. Apply all 10 database migrations in order
4. Execute the 3 seed files with demo data
5. Check frontend dependencies and install if needed
6. Start all four backend Go services
7. Start the Vite frontend dev server
8. Wait for every service to report healthy
9. Let you know when the application is ready

Open **http://127.0.0.1:3000** in your browser.

### What Gets Started

| Component | Port | Purpose |
|---|---|---|
| Frontend | 3000 | React + TypeScript web application |
| Auth Service | 8001 | Login, OTP, JWT tokens |
| Customer Service | 8004 | Policy, claim, farmer, notification APIs |
| Analytics Service | 8082 | Dashboard data, policy analytics |
| GIS Report Service | 8083 | Field data, GeoJSON, PDF reports |

---

## 🔐 Login & OTP

Authentication uses a two-step flow:

1. **POST /api/auth/login** — send email and password, receive `otp_sent: true`
2. **POST /api/auth/verify-otp** — send the 6-digit code, receive JWT access and refresh tokens

### Where Does the OTP Appear?

In the current development setup, OTP codes are logged to the **auth-service output** rather than delivered by email or SMS. When using the launcher, auth-service output appears in the launcher terminal with an `[auth-service]` prefix:

```
[auth-service] 2026/07/15 12:34:56 OTP for farmer@test.com: 483921 (expires in 5 minutes)
```

### Development Accounts

Seeded demo accounts are created by the seed files in `database/seeds/test_data.sql` and `database/seeds/customer_module_seed.sql`. Key roles include:

| Role | Email | Notes |
|---|---|---|
| Admin | admin@test.com | Full system access, analytics dashboard |
| Farmer | farmer@test.com | Farmer profile and land data |
| Underwriter | underwriter@test.com | Policy creation and claim review |
| Customer | customer@test.com | Customer portal access |

An additional 19 customer accounts (customer1@test.com through customer21@test.com) are seeded for multi-user testing. Refer to the seed files for the full list.

---

## ⚡ One-Command Runtime

Before the bootstrap launcher existed, running AgriSompo meant opening multiple terminal windows to manually start each backend service, initialize the database, and launch the frontend separately. That workflow was replaced with a Go-based launcher that handles everything from database creation through coordinated shutdown.

**`START_AGRISOMPO.bat`** is a thin batch entrypoint. It verifies Go and npm are on PATH, builds the launcher binary from `backend/launcher/` if it does not already exist, then hands control to the compiled binary.

<details>
<summary><strong>What happens after you run the batch file</strong></summary>

The launcher binary executes a startup lifecycle in sequence:

1. **Repository root detection** — Walks up the working directory looking for `.git/` or `.env`.
2. **Prerequisite validation** — Confirms `go`, `node`, and `npm` are available.
3. **Readiness timeout** — Reads `AGRISOMPO_READINESS_TIMEOUT_SECONDS` from the environment (default 30s).
4. **Database classification** — Opens the SQLite file and classifies it into one of seven states.
5. **State action** — Fresh bootstrap, upgrade, integrity validation, legacy adoption, or refusal depending on the state.
6. **Dependency freshness** — Checks whether `npm install` is needed by comparing a SHA-256 hash of `package-lock.json` against a stored marker.
7. **Process startup** — Starts the four backend Go services with `go run ./cmd/` and the frontend with `npm run dev -- --host 127.0.0.1`.
8. **Process supervision** — A goroutine monitors all child process exit channels.
9. **Readiness polling** — Polls `GET /health` on each backend service (1s interval) and checks TCP connectivity on port 3000 for the frontend.
10. **Pre-readiness multiplexing** — Concurrently waits for signal, child failure, or readiness. A child exit before readiness triggers immediate fail-fast.
11. **Post-readiness supervision** — Once all services are ready, blocks on signal or child failure. Any unexpected child exit triggers coordinated shutdown.
12. **Coordinated shutdown** — Kills all child processes, closes the Windows Job Object (if applicable), waits up to 10 seconds, then force-kills any remaining processes.
13. **Port release** — Verifies all ports (3000, 8001, 8004, 8082, 8083) are released.

### Launcher Flags

| Flag | Purpose |
|---|---|
| `--reset` | Destroy the existing database and perform a fresh bootstrap |
| `--adopt-legacy` | Accept a database created before the launcher with UNKNOWN provenance |
| `--confirm-upgrade` | Confirm migration 009 coordinate data overwrite during upgrades |

</details>

---

## 🗄️ Database Bootstrap & Integrity

AgriSompo uses SQLite for local persistence. Instead of running SQL scripts on every launch, the launcher first determines the database state and verifies the history it is about to trust.

### Seven Database States

| State | What It Means | What the Launcher Does |
|---|---|---|
| `DATABASE_ABSENT` | No database file exists | Create file, run fresh bootstrap |
| `DATABASE_EMPTY` | File exists but no tables | Run fresh bootstrap |
| `DATABASE_LEGACY_UNTRACKED` | Tables exist but no launcher tracking | Refuse unless `--adopt-legacy` or `--reset` |
| `DATABASE_LEGACY_ADOPTED` | Adopted via `--adopt-legacy`, provenance UNKNOWN | Warn on every startup, start services |
| `DATABASE_CURRENT` | All 10 migrations applied, no dirty entries | Validate migration and seed integrity, start services |
| `DATABASE_SCHEMA_OUTDATED` | Migrations applied but below version 10 | Validate history, apply pending upgrades |
| `DATABASE_DIRTY_MIGRATION` | A migration is marked dirty | Exit with code 2, manual recovery needed |

### Migration Integrity

Every database connection opens with `_foreign_keys=on`, enforcing referential integrity at the SQLite level. The launcher also validates:

- **Sequence** — 10 migrations numbered 001–010 with no gaps or duplicates
- **Identity** — Every applied migration's recorded filename matches the current file
- **Checksum** — Normalized SHA-256 of each migration file compared against stored checksums
- **Dirty detection** — Any partially applied migration causes immediate refusal
- **Gap detection** — Every version from 1 through the maximum applied version is present in the history
- **Migration 009 gate** — Coordinate population requires explicit `--confirm-upgrade` to proceed

### Seed Integrity

Three seeds are enforced:

1. `database/seeds/test_data.sql` — users, farmers, land plots, policies, coordinates
2. `database/seeds/pune_extended_data.sql` — extended Pune region data
3. `database/seeds/customer_module_seed.sql` — claims, notifications, reports, profile requests

The launcher validates seed identity, checksum, and count on every startup. If `schema_seeds` is absent, incomplete, or checksum-mismatched, the launcher refuses to start and recommends `--reset`. It never silently re-executes or auto-repairs seed history.

### Frontend Dependency Freshness

The launcher stores a SHA-256 hash of `frontend/package-lock.json` in `frontend/node_modules/.dependency-freshness`. On each startup:

- Marker absent -> run `npm install`
- Marker not a valid 64-character hex string -> run `npm install`
- Hash mismatch -> run `npm install`
- Marker matches -> skip `npm install`

If `npm install` fails, the launcher exits without writing a marker.

---

## 🩺 Runtime Reliability and Process Supervision

The launcher does not assume a process is ready just because it started. Every backend service exposes a `GET /health` endpoint that must return HTTP 200:

| Service | Health Response | Probe |
|---|---|---|
| auth-service | `{"status":"healthy","service":"auth-service","version":"1.0.0"}` | GET /health |
| customer-service | `{"status":"healthy"}` | GET /health |
| analytics-service | `{"status":"healthy"}` | GET /health |
| gis-report-service | `{"status":"healthy"}` | GET /health |

The frontend is probed by checking TCP connectivity on port 3000. The frontend binds explicitly to `127.0.0.1` so the readiness probe and the application share the same network path.

### Fail-Fast Behavior

- **Supervision is active during readiness** — The monitor goroutine starts before readiness polling. If a child exits during startup, the launcher catches it immediately.
- **Early exit** -> immediate termination of all remaining children + exit code 1 (no unnecessary timeout wait)
- **Post-readiness exit** -> immediate coordinated shutdown of all children
- **No automatic restart** — Failed children are not restarted; manual intervention is required
- **Coordinated shutdown** — On Ctrl+C or child failure, all children are killed, the Windows Job Object is closed (if applicable), a 10-second bounded wait begins, any remaining processes are force-killed, and port release is verified

### Cross-Platform Process Handling

- **Windows**: A named Job Object (`AgriSompoLauncherJob`) with `KILL_ON_JOB_CLOSE` ensures the entire process tree terminates when the launcher exits. Children start with `CREATE_NEW_PROCESS_GROUP`.
- **Unix / Linux**: Children start with `Setpgid: true` for independent process group management. Shutdown sends `Process.Kill()` to each child.

---

## 🧩 Engineering Challenge: Early Child Exit Detection

During runtime failure testing, an important reliability defect was discovered and corrected. A service was intentionally terminated before the system finished starting up. The launcher originally waited for the full readiness timeout (up to 180 seconds) instead of failing immediately. The root cause was that process monitoring started after the readiness wait, so early exit events were never observed.

The fix moved the monitor goroutine before the readiness polling and introduced concurrent channel multiplexing for signal, child failure, and readiness events. The failed scenario (V029) was independently revalidated against the corrected launcher and passed. A targeted regression suite covering readiness timeout, post-readiness child exit, fail-fast coordination, bounded shutdown, and no-automatic-restart (V028, V030 through V033) confirmed the fix preserved all existing behavior.

This challenge demonstrates a real engineering problem encountered during implementation: the timing dependency between process supervision and readiness polling, and the need for concurrent event handling to ensure no failure signal is missed.

---

## 🧪 Testing and Validation

The launcher and runtime were validated against 33 scenarios through multiple execution passes.

| Area | What Was Tested |
|---|---|
| Database bootstrap | Fresh creation, empty file, legacy detection, full adopt/upgrade cycle |
| Migration integrity | Sequence, gaps, checksums, dirty state detection |
| Seed integrity | Canonical identity, checksum matching, count enforcement |
| Dependency freshness | Marker creation, npm install trigger/skip, failure handling |
| Readiness | Configurable timeout, health endpoint polling, clean timeout shutdown |
| Early process failure | Child exit before readiness (V029 defect, corrected, revalidated) |
| Post-readiness failure | Fail-fast, sibling coordination, bounded shutdown, no restart |
| Build | `go test ./...`, `go vet ./...`, Windows amd64 build, Linux amd64 cross-compile |

<details>
<summary><strong>Detailed validation references</strong></summary>

- **V001–V033**: 33 controlled runtime validation scenarios
- **I001–I010**: Migration and seed integrity scenarios
- **FRC001–FRC010**: Frontend readiness contract scenarios
- **D001–D003**: Dependency lifecycle scenarios
- **V029**: Original early-child-exit defect (FAIL), corrected and independently revalidated (PASS)
- **Post-correction regression**: V028, V030–V033 all PASS after V029 fix

</details>

### Measured Startup Intervals

These are environment-specific measurements from the development validation workstation, not performance guarantees:

| Scenario | Time | Notes |
|---|---|---|
| Direct launcher (pre-warmed Go cache) | ~19s | Five services ready within 19 seconds |
| One-click entrypoint (`START_AGRISOMPO.bat`) | ~42s | Clone-to-launch including launcher binary build |

The ~23 second difference is the Go compilation step performed by the batch entrypoint before the launcher binary runs.

---

## 📈 Results and Benefits

The AgriSompo implementation produced several tangible outcomes relevant to agricultural insurance data management:

**Unified Information Access.** Farmer profiles, land plot records, insurance policies, claim histories, and notification data are accessible through a single web interface rather than being distributed across separate systems or records. Role-appropriate portals ensure that each user group sees only the information and actions relevant to their responsibilities.

**Geographic Visualization.** Agricultural land parcels are rendered as interactive polygon overlays on a map, color-coded by crop type, and filterable by district, crop type, and farmer name. This makes it possible to understand the spatial distribution of insured fields without specialized GIS software.

**Dashboard-Level Analytics.** Policy distributions, field statistics, and insurance metrics are presented through summary cards and chart visualizations, providing an at-a-glance view of operational data.

**Digital Claim and Policy Workflows.** Customers can submit claims with document attachments, request policy changes or cancellations, and track the status of their requests. Underwriters can create and edit policies, review claims, and make status decisions — all within the application.

**Report and Export Capabilities.** Field data can be exported as GeoJSON for use in external GIS tools. Server-side PDF report generation produces dashboard summary reports and filtered GIS field reports with summary cards and field detail tables.

**Reproducible Database Bootstrap.** The launcher automatically detects the database state, applies all necessary migrations, seeds demonstration data, and validates the integrity of the migration and seed history on every startup. A fresh clone can go from repository checkout to running application with a single command.

**Reliable Multi-Service Runtime.** The launcher orchestrates startup of four backend services and the frontend, polls health endpoints to confirm readiness, detects child process failures during and after startup, and performs coordinated shutdown with port release verification. The early child exit detection defect was discovered, corrected, and independently revalidated through controlled testing.

**Improved Development Reproducibility.** The automated bootstrap eliminates the manual steps of database initialization, separate service startup, and dependency management, making the application consistently reproducible across different development environments.

### Key Benefits

- Single-command environment setup from a fresh clone
- Role-oriented interfaces reduce cognitive overhead for different user groups
- Geographic field visualization makes spatial insurance data accessible without GIS expertise
- Migration and seed integrity protection prevents silent data corruption across startups
- Automated process supervision catches service failures during startup and runtime
- Coordinated shutdown prevents orphan processes and port conflicts
- Seeded demonstration data allows immediate exploration without manual data entry

---

## ⚠️ Challenges Faced and Solutions

| Challenge | Engineering Response |
|---|---|
| Coordinating four independent Go services and a frontend into a single startup sequence | Implemented a Go-based bootstrap launcher that manages child process lifecycle, readiness polling, and coordinated shutdown |
| Database initialization on a fresh clone requiring multiple manual steps | Launcher detects database state (absent, empty, legacy, current, outdated, dirty) and performs the appropriate bootstrap or upgrade action automatically |
| Protecting migration history from corruption across successive startups | Launcher validates migration sequence, identity, and SHA-256 checksums on every startup, refusing to start on mismatch |
| Protecting seed data history from accidental re-execution or modification | Seed identity, checksum, and count are validated before services start; the launcher never silently re-executes seeds |
| Avoiding unnecessary npm install on every startup | SHA-256 hash of package-lock.json is compared against a stored marker to determine whether node_modules is fresh |
| Determining when each service is actually ready rather than just started | Health endpoint polling (GET /health) on each backend service with configurable timeout; TCP connectivity check for the frontend |
| Detecting a child process failure that occurs before readiness polling begins | Monitor goroutine is started before readiness polling; concurrent channel multiplexing handles signal, child failure, and readiness events |
| Ensuring all child processes are cleaned up when the launcher exits or a child fails | Coordinated shutdown kills all children, closes Windows Job Object, waits up to 10 seconds, then force-kills remaining processes and verifies port release |
| Windows child process tree cleanup when a parent process terminates | Named Job Object (AgriSompoLauncherJob) with KILL_ON_JOB_CLOSE ensures the entire process tree terminates |
| GIS field visualization requiring polygon geometry rendering on a web map | Leaflet with react-leaflet renders GeoJSON polygon overlays on OpenStreetMap tiles, color-coded by crop type with popup information |
| Integrating role-specific frontend workflows into a single codebase | React Router with role-guarded route components and separate page sets for customer, underwriter, and admin portals |

---

## 🗂️ Project Structure

```
AgriSompu/
├── START_AGRISOMPO.bat      # One-click Windows entrypoint
├── .env                     # Centralized configuration
├── backend/
│   ├── launcher/            # Go bootstrap launcher (internal)
│   ├── auth-service/        # Authentication, JWT, OTP       :8001
│   ├── customer-service/    # Policies, claims, farmers      :8004
│   ├── analytics-service/   # Dashboard, analytics           :8082
│   ├── gis-report-service/  # GIS data, GeoJSON, PDF reports :8083
│   └── shared/              # Shared config, database, middleware
├── frontend/
│   └── src/
│       ├── components/      # UI components (auth, customer, dashboard, underwriter)
│       ├── services/        # API clients for each backend
│       ├── pages/           # Route pages (customer, underwriter, reports)
│       ├── hooks/           # Auth context and custom hooks
│       ├── types/           # TypeScript type definitions
│       └── utils/           # Token management helpers
├── database/
│   ├── migrations/          # 10 SQL migrations (001–010)
│   └── seeds/               # Development and demo seed data
└── docs/                    # Engineering documentation
```

### Running Services Manually

While `START_AGRISOMPO.bat` is the recommended startup path, individual services can be run directly for debugging:

```powershell
# Each in its own terminal
cd backend/auth-service;      go run ./cmd/
cd backend/customer-service;  go run ./cmd/
cd backend/analytics-service; go run ./cmd/
cd backend/gis-report-service; go run ./cmd/
cd frontend;                  npm run dev -- --host 127.0.0.1
```

The launcher flags also work from the command line after the batch file:

```powershell
.\START_AGRISOMPO.bat --reset
```

---

## 🌐 Sharing a Local Demo

For remote demonstrations, the frontend can be shared temporarily using Cloudflare Quick Tunnel:

```powershell
# Install cloudflared (one time)
winget install --id Cloudflare.cloudflared

# Start a tunnel (launcher must already be running)
cloudflared tunnel --url http://127.0.0.1:3000
```

Quick Tunnel generates a temporary HTTPS URL (like `https://something.trycloudflare.com`) that forwards traffic to your local frontend. The tunnel depends on the launcher, cloudflared, your laptop, and network connection all remaining available. The URL changes each session and is not persistent.

Vite's `allowedHosts` configuration in `vite.config.js` already allows `.trycloudflare.com` hostnames by default. If you modify the config, ensure the generated hostname is permitted.

**This is not production hosting.** Cloudflare Quick Tunnel is intended for development demonstrations only.

---

## 🐛 Troubleshooting

### Port already in use

One of the application ports (3000, 8001, 8004, 8082, 8083) may already be occupied. Check with:

```powershell
netstat -ano | findstr ":3000"
netstat -ano | findstr ":8001"
```

### Frontend does not open

Check the launcher terminal output. If readiness polling succeeds, the frontend should be accessible at `http://127.0.0.1:3000`. If the launcher reports a readiness failure, check that Go and npm are on PATH and that no other process is using the required ports.

### OTP not visible in launcher output

The OTP is logged by the auth-service with an `[auth-service]` prefix. Look for lines starting with `[auth-service]` and containing the lock emoji. If you do not see them, the auth-service may not have started correctly — check the launcher output for error messages.

### Go or npm not found

The batch file checks for `go` and `npm` before building the launcher. If you see missing-prerequisite errors, verify your PATH includes the Go and Node.js installation directories. Restart your terminal after installing.

### Cloudflare tunnel shows "host not allowed"

The `vite.config.js` file includes `.trycloudflare.com` in `allowedHosts`. If your generated hostname is rejected, update `allowedHosts` in `vite.config.js` to match. The TypeScript source (`vite.config.ts`) does not include this setting; use the JavaScript config or update both.

### Database integrity error

The launcher refuses to start when migration or seed history fails integrity verification. This is intentional — it prevents running against a corrupted or tampered database. Use `--reset` to perform a fresh bootstrap (this destroys all existing data). Do not bypass the integrity checks.

---

## 🔒 Security and Development Data

- The SQLite database is local to the development environment and contains seeded demo data
- OTP codes are logged to the auth-service console for development convenience; a production deployment would use email or SMS delivery
- Cloudflare Quick Tunnel exposes your local development server to the internet — use it only for temporary demonstrations
- A production deployment should use appropriate secret management, a production database (PostgreSQL), reverse proxy configuration, structured observability, and proper OTP delivery infrastructure

---

## 🔭 Future Enhancements

The following areas are identified as future work beyond the current prototype scope:

- Production OTP delivery infrastructure using email or SMS gateways
- User registration and password reset workflows
- Formal secrets management with environment-specific configuration
- PostgreSQL or other production-grade managed database integration
- Automated CI execution of launcher regression tests
- Structured observability with metrics, structured logging, and distributed tracing
- Formal production deployment architecture with reverse proxy and persistent HTTPS
- Deployment packaging for Linux server environments
- Advanced GIS analytics including risk visualization layers and heat maps
- Richer policy and claim analytics with trend charts and predictive views
- Role-based permission granularity at the individual endpoint level
- Frontend unit and integration testing coverage

---

## 🏁 Conclusion

AgriSompo demonstrates the integration of agricultural insurance workflows, role-based web interfaces, geospatial field visualization, dashboard analytics, and reporting capabilities within a single full-stack application platform. The project combines four independent Go backend services with a React and TypeScript frontend, using SQLite for local persistence and an automated bootstrap launcher for runtime orchestration.

The implementation covers the complete cycle of agricultural insurance data management: farmer and land plot records, policy creation and lifecycle management, claim submission and review, notification delivery, dashboard-level analytics with chart visualizations, and interactive geographic rendering of field boundaries on a map with filtering and export capabilities. Role-specific portals for customers, underwriters, and administrators ensure that each user group works with an interface appropriate to their responsibilities.

A significant portion of the development effort went into the runtime reliability and developer experience aspects of the platform. The bootstrap launcher automates database initialization, migration and seed integrity validation, dependency freshness checking, multi-service process startup, readiness polling, failure detection, and coordinated shutdown. A real reliability defect — where an early child process exit was not detected because monitoring began after readiness polling — was discovered during testing, corrected, and independently revalidated against a regression suite.

The platform provides a functionally complete prototype foundation for continued agricultural insurance and GIS application development. While production deployment concerns such as external OTP delivery, managed databases, secrets management, and formal CI/CD remain as future work, the current implementation demonstrates that a modular multi-service architecture, combined with automated runtime orchestration, can provide a reproducible and reliable development environment for an agricultural insurance information system.

---

> AgriSompo — Agricultural Insurance GIS & Analytics Platform
>
> [https://github.com/ArunCS1005/AgriSompu](https://github.com/ArunCS1005/AgriSompu)
