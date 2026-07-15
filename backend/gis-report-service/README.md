# GIS Report Service

The GIS Report Service provides geospatial data and mapping capabilities for agricultural fields in the AgriSompo platform.

## Features

- **Field Mapping**: Retrieve all agricultural fields with geographic coordinates
- **Farmer Fields**: Get all fields belonging to a specific farmer
- **District-based Queries**: Query fields by geographic region (district)
- **GeoJSON Support**: Export fields in standard GeoJSON format for web mapping
- **Coordinate Management**: Update field coordinates for precision mapping

## API Endpoints

### Get All Fields
**GET** `/api/fields`

Returns all fields with their geographic coordinates and details.

Response:
```json
{
  "fields": [
    {
      "id": "plot-001",
      "farmer_id": "farmer-001",
      "farmer_name": "John Doe",
      "crop_type": "Wheat",
      "area_acres": 5.0,
      "coordinates": [[18.5, 73.8], [18.5, 73.9], [18.6, 73.9]],
      "village": "Shirur",
      "district": "Pune",
      "state": "Maharashtra"
    }
  ],
  "total": 10
}
```

### Get Fields by Farmer
**GET** `/api/fields/farmer/:farmerID`

Returns all fields belonging to a specific farmer.

### Get Fields by District
**GET** `/api/fields/district/:district`

Returns all fields in a specific district.

### Get Fields as GeoJSON
**GET** `/api/fields/geojson`

Returns all fields in GeoJSON FeatureCollection format for mapping applications.

Response:
```json
{
  "type": "FeatureCollection",
  "features": [
    {
      "type": "Feature",
      "geometry": {
        "type": "Polygon",
        "coordinates": [[[73.8, 18.5], [73.9, 18.5], [73.9, 18.6], [73.8, 18.6], [73.8, 18.5]]]
      },
      "properties": {
        "id": "plot-001",
        "farmer_id": "farmer-001",
        "farmer_name": "John Doe",
        "crop_type": "Wheat",
        "area_acres": 5.0,
        "village": "Shirur",
        "district": "Pune"
      }
    }
  ]
}
```

### Update Field Coordinates
**POST** `/api/fields/:id/coordinates`

Updates the geographic coordinates for a field.

Request Body:
```json
{
  "coordinates": [[18.5, 73.8], [18.5, 73.9], [18.6, 73.9], [18.6, 73.8]]
}
```

### Health Check
**GET** `/health`

Returns service health status.

## Coordinate Format

Coordinates are stored as a JSON array of `[latitude, longitude]` pairs:
```
[[18.746, 73.397], [18.747, 73.401], [18.751, 73.400], [18.750, 73.396]]
```

## Running the Service

### Using Go
```bash
cd backend/gis-report-service
go run ./cmd/main.go
```

### Environment Variables
- `PORT` - Server port (default: 8083)
- `DB_PATH` - Path to the SQLite database (default: ../../agri-insurance.db)

## Building

```bash
cd backend/gis-report-service
go build -o gis-report-service ./cmd
```

## Integration with Frontend

The GIS endpoints provide data in standard formats suitable for mapping libraries:
- **GeoJSON** format for Leaflet, Mapbox, OpenLayers
- **Coordinate arrays** for custom map implementations
- **District-based filtering** for regional analytics

## Database Schema

The service uses the `land_plots` table with the following key columns:
- `id` - Plot identifier
- `farmer_id` - Reference to farmer
- `coordinates` - JSON array of [lat, lon] pairs
- `crop_type` - Type of crop
- `acreage_ha` - Area in hectares
- `village` - Village name
- `district` - District name

## Dependencies

- gin-gonic/gin - Web framework
- mattn/go-sqlite3 - SQLite3 driver
