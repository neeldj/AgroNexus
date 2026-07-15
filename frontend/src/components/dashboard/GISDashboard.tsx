import { useEffect, useRef, useState } from 'react';
import { Box, CircularProgress, Paper, Stack, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, Typography } from '@mui/material';
import { MapContainer, TileLayer, useMap } from 'react-leaflet';
import { gisService } from '../../services/gisService';
import { ReportDownload } from './ReportDownload';
import type { FieldData } from '../../types/field';
import L from 'leaflet';

const cropColors: Record<string, string> = {
  Rice: 'green',
  Wheat: 'gold',
  Sugarcane: 'purple',
  Cotton: 'blue',
  Grapes: 'purple',
  Vegetables: 'orange',
  Onion: 'yellow',
  Soybean: 'brown',
  Strawberry: 'pink',
  
};

function PolygonRenderer({ fields }: { fields: FieldData[] }) {
  const map = useMap();
  // /const layerGroupRef = useRef<L.LayerGroup | null>(null);
  const layerGroupRef = useRef<L.FeatureGroup | null>(null);

  useEffect(() => {
    if (!map) {
      console.warn('⚠️ Map not ready');
      return;
    }

    console.log('🎨 PolygonRenderer: Map ready, fields:', fields.length);
    console.log("PolygonRenderer received:", fields.map(f => f.farmer_name));

    // Clear previous layers
    if (layerGroupRef.current) {
      map.removeLayer(layerGroupRef.current);
    }

    // Create a new layer group for all polygons
    //layerGroupRef.current = L.layerGroup().addTo(map);
    layerGroupRef.current = L.featureGroup().addTo(map);

    let polygonCount = 0;

    // Add test polygon first
    const DEBUG_POLYGON = false;

if (DEBUG_POLYGON) {
    try {
      const testCoords: L.LatLngTuple[] = [[18.678901, 73.921234], [18.678901, 73.923456], [18.680123, 73.923456], [18.680123, 73.921234]];
      const testPolygon = L.polygon(testCoords, { color: 'red', weight: 3, opacity: 1 });
      testPolygon.bindPopup('🧪 Test Polygon');
      layerGroupRef.current!.addLayer(testPolygon);
      polygonCount++;
      console.log('✅ Test polygon added');
    } catch (err) {
      console.error('❌ Error adding test polygon:', err);
    }
  }
    // Add field polygons
    fields.forEach((field, index) => {
console.log(
    field.farmer_name,
    JSON.stringify(field.coordinates, null, 2)
);      try {
        console.log(
  "Drawing polygon:",
  field.farmer_name,
  field.coordinates.length
);
        const coordinates: L.LatLngTuple[] = field.coordinates.map(([lat, lon]) => [lat, lon]);
        
        // Validate coordinates
        if (coordinates.length < 3) {
          console.warn(`⚠️ Field ${field.id} has less than 3 coordinates`);
          return;
        }

        const polygon = L.polygon(coordinates, {
          color: cropColors[field.crop_type] || 'red',
          weight: 2,
          opacity: 0.7,
          fillOpacity: 0.3,
        });

        const popupContent = `
          <strong>${field.farmer_name}</strong><br/>
          Crop: ${field.crop_type}<br/>
          Area: ${field.area_acres} acres<br/>
          District: ${field.district}
        `;
        polygon.bindPopup(popupContent);
        layerGroupRef.current!.addLayer(polygon);
        polygonCount++;
        
        if (index === 0) {
          console.log(`✅ First field polygon added: ${field.farmer_name}, coords:`, coordinates[0]);
        }
      } catch (err) {
        console.error(`❌ Error adding polygon for ${field.farmer_name}:`, err);
      }
    });

    console.log(`✅ Total polygons added: ${polygonCount}`);

    // Fit map to polygons if there are any
    if (polygonCount > 0) {
      try {
        const bounds = layerGroupRef.current!.getBounds();
        console.log("Bounds:", bounds.toBBoxString());
        if (bounds.isValid && bounds.isValid()) {
          map.fitBounds(bounds, { padding: [50, 50], maxZoom: 16 });
          console.log('✅ Map fitted to polygon bounds');
        } else {
          console.warn('⚠️ Bounds are not valid');
        }
      } catch (err) {
        console.warn('⚠️ Could not fit map bounds:', err);
      }
    }

    return () => {
      if (layerGroupRef.current && map) {
        map.removeLayer(layerGroupRef.current);
      }
    };
  }, [map, fields]);

  return null;
}

type GISDashboardProps = {
  initialFilters?: {
    district: string;
    cropType: string;
    farmerName: string;
  };
};

export function GISDashboard({
  initialFilters,
}: GISDashboardProps) {
  const [fields, setFields] = useState<FieldData[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
const [filters, setFilters] = useState(
  initialFilters ?? {
    district: "",
    cropType: "",
    farmerName: "",
  }
);
useEffect(() => {
  if (initialFilters) {
    setFilters(initialFilters);
  }
}, [initialFilters]);
const filteredFields = fields.filter((field) => {
  return (
    (!filters.district || field.district === filters.district) &&
    (!filters.cropType || field.crop_type === filters.cropType) &&
    (!filters.farmerName || field.farmer_name === filters.farmerName)
  );
});
  const mapRef = useRef<HTMLDivElement>(null);

  // useEffect(() => {
  //   gisService
  //     .getFields()
  //     .then((response) => {
  //       //const fieldData = response.data.fields || [];
  //       const fieldData = response.data;
  //       console.log('Fields loaded:', fieldData.length);
  //       setFields(fieldData);
  //     })
  //     .catch((err) => {
  //       setError(err.message || 'Failed to load field data');
  //     })
  //     .finally(() => setLoading(false));
  // }, []);
  useEffect(() => {
  gisService
    .getFields()
    .then((response) => {
      console.log("FULL AXIOS RESPONSE:", response.data);
      
      const fieldData = response.data.fields || [];

      console.log('Fields loaded:', fieldData.length);

      setFields(fieldData);
    })
    .catch((err) => {
      setError(err.message || 'Failed to load field data');
    })
    .finally(() => setLoading(false));
}, []);

  if (loading) {
    return (
      <Stack alignItems="center" justifyContent="center" sx={{ minHeight: '60vh' }}>
        <CircularProgress />
      </Stack>
    );
  }

  if (error) {
    return (
      <Typography color="error" variant="h6">
        {error}
      </Typography>
    );
  }

  return (
    <Stack spacing={3}>
      <Typography variant="h4">GIS Dashboard</Typography>
      <Typography color="text.secondary">
        Visualize crop fields and export reports from the GIS service.
      </Typography>

      <ReportDownload
  mapRef={mapRef}
  fieldsData={filteredFields}
  filters={filters}
  setFilters={setFilters}
  districts={Array.from(new Set(fields.map((f) => f.district)))}
  cropTypes={Array.from(new Set(fields.map((f) => f.crop_type)))}
  farmers={Array.from(
    new Map(fields.map((f) => [f.farmer_name, { id: f.farmer_id, name: f.farmer_name }])).values()
  )}
/>

      <Box ref={mapRef} sx={{ height: 560, borderRadius: 2, overflow: 'hidden' }}>
        {/* <MapContainer center={[18.75, 73.4]} zoom={12} style={{ height: '100%', width: '100%' }}> */}
<MapContainer
  center={[18.5814, 73.6897]}
  zoom={15}
  style={{ height: '100%', width: '100%' }}
>
          <TileLayer 
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" 
          />
          <PolygonRenderer fields={filteredFields} />
        </MapContainer>
      </Box>

      <Paper sx={{ p: 3 }}>
        <Typography variant="h6" gutterBottom>
          Field list
        </Typography>
        <TableContainer>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Farmer</TableCell>
                <TableCell>Crop</TableCell>
                <TableCell>Area</TableCell>
                <TableCell>District</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filteredFields.map((field) => (
                <TableRow key={field.id}>
                  <TableCell>{field.farmer_name}</TableCell>
                  <TableCell>{field.crop_type}</TableCell>
                  <TableCell>{field.area_acres}</TableCell>
                  <TableCell>{field.district}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      </Paper>
    </Stack>
  );
}
