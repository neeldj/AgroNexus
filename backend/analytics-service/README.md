# Analytics Service

The Analytics Service provides policy overview and filtering capabilities for the AgroNexus agricultural insurance platform.

## Features

- **Policy Dashboard**: Get aggregated policy statistics and recent policies
- **Policy Filtering**: Filter policies by status, crop type, plan type, state, district, coverage level, and insurance options
- **Filter Options**: Get available filter options for UI dropdowns
- **Policy Details**: Retrieve detailed information for a specific policy

## API Endpoints

### Dashboard Overview
**GET** `/api/dashboard`

Returns the policy overview with counts by status, recent policies, and available filter options.

Response:
```json
{
  "overview": {
    "total_policies": 15,
    "accepted_count": 10,
    "estimates_count": 2,
    "open_changes_count": 1,
    "cancelled_count": 2
  },
  "recent_policies": [...],
  "filter_options": {...}
}
```

### Get Policy Overview
**GET** `/api/overview`

Returns aggregated policy statistics.

Response:
```json
{
  "total_policies": 15,
  "accepted_count": 10,
  "estimates_count": 2,
  "open_changes_count": 1,
  "cancelled_count": 2
}
```

### Get Filtered Policies
**GET** `/api/policies?status=Accepted&crop_type=Wheat&page=1&page_size=10`

Returns paginated policies matching the filter criteria.

Query Parameters:
- `status` - Filter by policy status (Accepted, Estimates & Binders, Open Changes, Cancelled)
- `crop_type` - Filter by crop type
- `plan_type` - Filter by plan type (YP, HIP-W, RP, RA, YA)
- `state` - Filter by state
- `district` - Filter by district
- `coverage_level` - Filter by coverage level
- `insurance_options` - Filter by insurance options (partial match)
- `page` - Page number (default: 1)
- `page_size` - Number of results per page (default: 10)

Response:
```json
{
  "policies": [...],
  "total": 10,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

### Get Policy Details
**GET** `/api/policies/:id`

Returns detailed information for a specific policy.

### Get Filter Options
**GET** `/api/filter-options`

Returns all available filter options for UI dropdowns.

Response:
```json
{
  "statuses": ["Accepted", "Estimates & Binders", "Open Changes", "Cancelled"],
  "crop_types": ["Wheat", "Sugarcane", "Onion", ...],
  "plan_types": ["YP", "HIP-W", "RP", "RA", "YA"],
  "states": [...],
  "districts": [...],
  "coverage_levels": [...],
  "insurance_options": [...]
}
```

### Health Check
**GET** `/health`

Returns service health status.

## Running the Service

### Using Go
```bash
cd backend/analytics-service
go run ./cmd/main.go
```

### Environment Variables
- `PORT` - Server port (default: 8082)
- `DB_PATH` - Path to the SQLite database (default: ../../agri-insurance.db)

## Building

```bash
cd backend/analytics-service
go build -o analytics-service ./cmd
```

## Dependencies

- gin-gonic/gin - Web framework
- mattn/go-sqlite3 - SQLite3 driver
- golang-jwt/jwt - JWT authentication support
