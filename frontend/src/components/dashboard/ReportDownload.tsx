import React, { useState, useRef } from 'react';
import { jsPDF } from 'jspdf';
import html2canvas from 'html2canvas';
import { Chart as ChartJS, ArcElement, Tooltip, Legend, CategoryScale, LinearScale, BarElement, Title } from 'chart.js';
import { Pie, Bar } from 'react-chartjs-2';
import {
  Box,
  Button,
  Card,
  CardContent,
  CardHeader,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  Grid,
  InputLabel,
  MenuItem,
  Select,
  TextField,
  Alert,
  CircularProgress,
  Stack,
} from '@mui/material';
import DownloadIcon from '@mui/icons-material/Download';
import { getAccessToken } from '../../utils/tokenManager';
import { gisService } from '../../services/gisService';

interface ReportFilters {
  district: string;
  cropType: string;
  farmerName: string;
}

interface FieldData {
  id: string;
  farmer_id: string;
  farmer_name: string;
  survey_number: string;
  village: string;
  district: string;
  area_acres: number;
  crop_type: string;
  coordinates: [number, number][];
}

// Register Chart.js components
ChartJS.register(ArcElement, Tooltip, Legend, CategoryScale, LinearScale, BarElement, Title);

// Helper function to generate chart as image
const captureChartImage = async (element: HTMLElement | null): Promise<string | null> => {
  if (!element) return null;
  try {
    const canvas = await html2canvas(element, {
      scale: 2,
      useCORS: true,
      allowTaint: true,
      logging: false,
    });
    return canvas.toDataURL('image/png');
  } catch (error) {
    console.error('Error capturing chart:', error);
    return null;
  }
};

export const ReportDownload: React.FC<{
  mapRef: React.RefObject<HTMLDivElement>;
  fieldsData: FieldData[];
  filters: ReportFilters;
  setFilters: React.Dispatch<React.SetStateAction<ReportFilters>>;
  districts: string[];
  cropTypes: string[];
  farmers: Array<{ id: string; name: string }>;
}> = ({
  mapRef,
  fieldsData,
  filters,
  setFilters,
  districts,
  cropTypes,
  farmers,
}) => {
  const [openDialog, setOpenDialog] = useState(false);
  const [loading, setLoading] = useState(false);
  const chartContainerRef = useRef<HTMLDivElement>(null);

  const filteredFields = fieldsData.filter((field) => {
    return (
      (!filters.district || field.district === filters.district) &&
      (!filters.cropType || field.crop_type === filters.cropType) &&
      (!filters.farmerName || field.farmer_name === filters.farmerName)
    );
  });

 const downloadReport = async () => {
  setLoading(true);

  try {
    const token = getAccessToken();

    const response = await fetch("/api/reports/filter", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({
        district: filters.district,
        crop: filters.cropType,
        farmer: filters.farmerName,
      }),
    });

    if (!response.ok) {
      throw new Error("Failed to generate report");
    }

    const blob = await response.blob();

    const url = window.URL.createObjectURL(blob);

    const a = document.createElement("a");
    a.href = url;
    a.download = "filtered_report.pdf";
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);

    window.URL.revokeObjectURL(url);
  } catch (err) {
    console.error("Report generation failed:", err);
    alert("Failed to generate report.");
  } finally {
    setLoading(false);
  }
};

  return (
    <>
      <Button
        variant="contained"
        startIcon={<DownloadIcon />}
        onClick={() => setOpenDialog(true)}
        sx={{ mb: 2 }}
      >
        Download Report
      </Button>

      <Dialog open={openDialog} onClose={() => setOpenDialog(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Generate Field Report</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 2 }}>
            <Alert severity="info">
              Select filters to include specific fields in your report. Leave blank for all fields.
            </Alert>

            <FormControl fullWidth>
              <InputLabel>District</InputLabel>
              <Select
                value={filters.district}
                onChange={(e) => setFilters({ ...filters, district: e.target.value })}
                label="District"
              >
                <MenuItem value="">All Districts</MenuItem>
                {districts.map((district) => (
                  <MenuItem key={district} value={district}>
                    {district}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <FormControl fullWidth>
              <InputLabel>Crop Type</InputLabel>
              <Select
                value={filters.cropType}
                onChange={(e) => setFilters({ ...filters, cropType: e.target.value })}
                label="Crop Type"
              >
                <MenuItem value="">All Crops</MenuItem>
                {cropTypes.map((crop) => (
                  <MenuItem key={crop} value={crop}>
                    {crop}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <FormControl fullWidth>
              <InputLabel>Farmer</InputLabel>
              <Select
                value={filters.farmerName}
                onChange={(e) => setFilters({ ...filters, farmerName: e.target.value })}
                label="Farmer"
              >
                <MenuItem value="">All Farmers</MenuItem>
                {farmers.map((farmer) => (
                  <MenuItem key={farmer.id} value={farmer.name}>
                    {farmer.name}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <Alert severity="success">
              {filteredFields.length} field(s) will be included in the report
            </Alert>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpenDialog(false)}>Cancel</Button>
          <Button
            onClick={downloadReport}
            variant="contained"
            disabled={loading || filteredFields.length === 0}
            startIcon={loading ? <CircularProgress size={20} /> : <DownloadIcon />}
          >
            {loading ? 'Generating...' : 'Generate PDF'}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
};
