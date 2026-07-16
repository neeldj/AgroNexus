import React, { useEffect, useState } from 'react';
import {
  Box,
  Card,
  CardContent,
  CircularProgress,
  Grid,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
  Alert,
} from '@mui/material';
import { Pie, Bar, Line } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  ArcElement,
  Tooltip,
  Legend,
  Filler,
} from 'chart.js';
import axios from 'axios';
import { getAccessToken } from '../../utils/tokenManager';
import { gisService } from '../../services/gisService';

const analyticsClient = axios.create({
  baseURL: '/api/analytics',
  headers: { 'Content-Type': 'application/json' },
});

analyticsClient.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Register ChartJS components
ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, BarElement, ArcElement, Tooltip, Legend, Filler);

interface PolicyOverview {
  totalPolicies: number;
  activePolicies: number;
  totalPremium: number;
  claimsPending: number;
}

interface PolicyData {
  id: string;
  policy_number: string;
  insured_name: string;
  crop_type: string;
  premium_amount: number;
  status: string;
  district?: string;
}

interface DashboardData {
  overview: PolicyOverview;
  policies: PolicyData[];
  policyByDistrict: Record<string, number>;
  policyByStatus: Record<string, number>;
  policyByDistrictData?: Array<{ district: string; count: number }>;
  cropByCount?: Array<{ crop: string; count: number }>;
  totalAcreage?: number;
  avgAcreage?: number;
  totalFields?: number;
  farmerCount?: number;
}

export function Dashboard() {
  const [data, setData] = useState<DashboardData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        setLoading(true);

        // Fetch analytics dashboard via authenticated client
        const analyticsResponse = await analyticsClient.get('/dashboard');
        console.log('Analytics response:', analyticsResponse.data);
        const analyticsData = analyticsResponse.data;

        // Fetch GIS fields via authenticated client
        const gisResponse = await gisService.getFields();
        console.log('GIS response:', gisResponse.data);
        const gisData = gisResponse.data.fields || [];

        // Calculate field statistics
        const totalAcreage = gisData.reduce((sum: number, field: any) => sum + (field.area_acres || 0), 0);
        const avgAcreage = gisData.length > 0 ? totalAcreage / gisData.length : 0;

        // Get crop distribution
        const cropCount: Record<string, number> = {};
        gisData.forEach((field: any) => {
          const crop = field.crop_type || 'Unknown';
          cropCount[crop] = (cropCount[crop] || 0) + 1;
        });
        const cropByCount = Object.entries(cropCount).map(([crop, count]) => ({ crop, count }));

        // Get unique farmer count
        const uniqueFarmers = new Set(gisData.map((field: any) => field.farmer_id));

        // Transform analytics data
        const policies = analyticsData.recent_policies || [];
        const overview = analyticsData.overview || {
          total_policies: 0,
          accepted_count: 0,
          estimates_count: 0,
          open_changes_count: 0,
          cancelled_count: 0,
        };

        // Build proper overview object with renamed fields
        const transformedOverview: PolicyOverview = {
          totalPolicies: overview.total_policies || 0,
          activePolicies: overview.accepted_count || 0,
          totalPremium: overview.total_premium || 0,
          claimsPending: 0,
        };

        // Get policy status distribution
        const policyByStatus: Record<string, number> = {
          'Accepted': overview.accepted_count || 0,
          'Estimates & Binders': overview.estimates_count || 0,
          'Open Changes': overview.open_changes_count || 0,
          'Cancelled': overview.cancelled_count || 0,
        };

        // Get district distribution from recent policies
        const policyByDistrict: Record<string, number> = {};
        policies.forEach((policy: any) => {
          if (policy.district) {
            policyByDistrict[policy.district] = (policyByDistrict[policy.district] || 0) + 1;
          }
        });

        console.log('Transformed data:', {
          overview: transformedOverview,
          policyByStatus,
          policyByDistrict,
          totalAcreage,
          avgAcreage,
          totalFields: gisData.length,
          farmerCount: uniqueFarmers.size,
        });

        setData({
          overview: transformedOverview,
          policies: policies.slice(0, 10),
          policyByDistrict,
          policyByStatus,
          policyByDistrictData: Object.entries(policyByDistrict).map(([district, count]) => ({ district, count })),
          cropByCount: cropByCount.sort((a, b) => b.count - a.count),
          totalAcreage,
          avgAcreage,
          totalFields: gisData.length,
          farmerCount: uniqueFarmers.size,
        });
      } catch (err) {
        console.error('Error fetching dashboard data:', err);
        setError(err instanceof Error ? err.message : 'Failed to load dashboard data');
      } finally {
        setLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

  if (loading) {
    return (
      <Stack alignItems="center" justifyContent="center" sx={{ minHeight: '60vh' }}>
        <CircularProgress />
      </Stack>
    );
  }

  if (error) {
    return <Alert severity="error">Error loading dashboard: {error}</Alert>;
  }

  if (!data) {
    return <Alert severity="warning">No dashboard data available</Alert>;
  }

  // Prepare chart data
  const statusChartData = {
    labels: Object.keys(data.policyByStatus),
    datasets: [
      {
        label: 'Policies by Status',
        data: Object.values(data.policyByStatus),
        backgroundColor: ['#4b7bec', '#fc6262', '#ffa502', '#8b9dc3'],
        borderColor: '#fff',
        borderWidth: 1,
      },
    ],
  };

  const districtChartData = {
    labels: data.policyByDistrictData?.map((d) => d.district) || [],
    datasets: [
      {
        label: 'Policies by District',
        data: data.policyByDistrictData?.map((d) => d.count) || [],
        backgroundColor: '#7c8db0',
        borderColor: '#5a6d8f',
        borderWidth: 1,
      },
    ],
  };

  const chartOptions = {
    responsive: true,
    maintainAspectRatio: true,
    plugins: {
      legend: {
        position: 'bottom' as const,
        labels: {
          font: { size: 12, weight: 'bold' as const },
          padding: 15,
          boxPadding: 5,
        },
      },
      tooltip: {
        backgroundColor: 'rgba(0, 0, 0, 0.8)',
        padding: 12,
        cornerRadius: 4,
        titleFont: { size: 13, weight: 'bold' as const },
        bodyFont: { size: 12 },
      },
    },
    scales: {
      y: {
        beginAtZero: true,
        ticks: { stepSize: 1 },
      },
    },
  };

  const pieChartOptions = {
    responsive: true,
    maintainAspectRatio: true,
    plugins: {
      legend: {
        position: 'bottom' as const,
        labels: {
          font: { size: 12 },
          padding: 15,
          boxPadding: 5,
        },
      },
      tooltip: {
        backgroundColor: 'rgba(0, 0, 0, 0.7)',
        padding: 10,
        cornerRadius: 3,
        callbacks: {
          label: function (context: any) {
            const label = context.label || '';
            const value = context.parsed || 0;
            const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0);
            const percentage = ((value / total) * 100).toFixed(1);
            return `${label}: ${value} (${percentage}%)`;
          },
        },
      },
    },
  };

  return (
    <Stack spacing={3} sx={{ p: 0 }}>
      <Box>
        <Typography variant="h4" sx={{ fontWeight: '600', color: '#2c3e50', mb: 0.5 }}>
          Dashboard
        </Typography>
        <Typography variant="body2" sx={{ color: '#7f8c8d' }}>
          Agricultural Insurance Policy Overview
        </Typography>
      </Box>

      {/* Key Metrics Cards */}
      <Grid container spacing={2}>
        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Total Policies
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {data.overview.totalPolicies}
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#ecf0f1', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>📋</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Active Policies
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {data.overview.activePolicies}
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#dfe6e9', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>✓</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Total Premium
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  ₹{(data.overview.totalPremium / 100000).toFixed(1)}L
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#e8f5e9', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>💰</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Claims Pending
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {data.overview.claimsPending}
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#fce4ec', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>⏳</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>
      </Grid>

      {/* Charts Section */}
      <Grid container spacing={2}>
        <Grid item xs={12} md={6}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Typography variant="subtitle1" sx={{ fontWeight: '600', color: '#2c3e50', mb: 2 }}>
              Policies by Status
            </Typography>
            <Box sx={{ height: 300 }}>
              <Pie data={statusChartData} options={chartOptions} />
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} md={6}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Typography variant="subtitle1" sx={{ fontWeight: '600', color: '#2c3e50', mb: 2 }}>
              Policies by District
            </Typography>
            <Box sx={{ height: 300 }}>
              <Bar data={districtChartData} options={chartOptions} />
            </Box>
          </Card>
        </Grid>
      </Grid>

      {/* Field & Crop Statistics */}
      <Grid container spacing={2}>
        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Total Fields
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {data.totalFields || 0}
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#ecf0f1', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>🌾</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Total Acreage
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {(data.totalAcreage || 0).toFixed(1)} ac
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#dfe6e9', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>📍</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Avg Field Size
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {(data.avgAcreage || 0).toFixed(2)} ac
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#e8f5e9', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>📐</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>

        <Grid item xs={12} sm={6} md={3}>
          <Card sx={{ 
            borderRadius: 1,
            boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
            border: '1px solid #ecf0f1',
            p: 2
          }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Box>
                <Typography variant="caption" sx={{ color: '#7f8c8d', textTransform: 'uppercase', fontWeight: '500', letterSpacing: '0.5px' }}>
                  Farmers
                </Typography>
                <Typography variant="h4" sx={{ fontWeight: 'bold', color: '#2c3e50', mt: 1 }}>
                  {data.farmerCount || 0}
                </Typography>
              </Box>
              <Box sx={{ p: 1.5, backgroundColor: '#fce4ec', borderRadius: 1 }}>
                <Typography sx={{ fontSize: '1.5rem' }}>👨‍🌾</Typography>
              </Box>
            </Box>
          </Card>
        </Grid>
      </Grid>

      {/* Crop Distribution Chart */}
      {data.cropByCount && data.cropByCount.length > 0 && (
        <Card sx={{ 
          borderRadius: 1,
          boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
          border: '1px solid #ecf0f1',
          p: 2
        }}>
          <Typography variant="subtitle1" sx={{ fontWeight: '600', color: '#2c3e50', mb: 2 }}>
            Top Crops by Field Count
          </Typography>
          <Box sx={{ height: 300 }}>
            <Bar 
              data={{
                labels: data.cropByCount.map(c => c.crop),
                datasets: [{
                  label: 'Number of Fields',
                  data: data.cropByCount.map(c => c.count),
                  backgroundColor: '#95a5a6',
                  borderColor: '#7f8c8d',
                  borderWidth: 1,
                }]
              }}
              options={chartOptions}
            />
          </Box>
        </Card>
      )}

      {/* Recent Policies Table */}
      <Card sx={{ 
        borderRadius: 1,
        boxShadow: '0 1px 3px rgba(0,0,0,0.08)',
        border: '1px solid #ecf0f1',
      }}>
        <Box sx={{ p: 2, borderBottom: '1px solid #ecf0f1' }}>
          <Typography variant="subtitle1" sx={{ fontWeight: '600', color: '#2c3e50' }}>
            Recent Policies
          </Typography>
        </Box>
        <TableContainer sx={{ maxHeight: 400 }}>
          <Table stickyHeader>
            <TableHead>
              <TableRow sx={{ backgroundColor: '#f8f9fa' }}>
                <TableCell sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  Policy Number
                </TableCell>
                <TableCell sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  Insured Name
                </TableCell>
                <TableCell sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  Crop Type
                </TableCell>
                <TableCell align="right" sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  Premium
                </TableCell>
                <TableCell sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  Status
                </TableCell>
                <TableCell sx={{ fontWeight: '600', color: '#2c3e50', fontSize: '0.9rem', borderBottom: '2px solid #ecf0f1' }}>
                  District
                </TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {data.policies.map((policy, index) => (
                <TableRow 
                  key={policy.id}
                  sx={{
                    backgroundColor: index % 2 === 0 ? '#fff' : '#f8f9fa',
                    '&:hover': { backgroundColor: '#f0f2f5' },
                    borderBottom: '1px solid #ecf0f1',
                  }}
                >
                  <TableCell sx={{ color: '#2c3e50', fontSize: '0.9rem' }}>
                    {policy.policy_number}
                  </TableCell>
                  <TableCell sx={{ color: '#2c3e50', fontSize: '0.9rem' }}>
                    {policy.insured_name}
                  </TableCell>
                  <TableCell sx={{ color: '#2c3e50', fontSize: '0.9rem' }}>
                    {policy.crop_type}
                  </TableCell>
                  <TableCell align="right" sx={{ color: '#2c3e50', fontSize: '0.9rem', fontWeight: '500' }}>
                    ₹{(policy.premium_amount || 0).toLocaleString()}
                  </TableCell>
                  <TableCell sx={{ fontSize: '0.9rem' }}>
                    <Box
                      sx={{
                        display: 'inline-block',
                        padding: '4px 10px',
                        borderRadius: '3px',
                        fontSize: '0.85rem',
                        fontWeight: '500',
                        backgroundColor: 
                          policy.status === 'Accepted' ? '#d4edda' :
                          policy.status === 'Estimates & Binders' ? '#fff3cd' :
                          policy.status === 'Open Changes' ? '#f8d7da' :
                          '#e2e3e5',
                        color:
                          policy.status === 'Accepted' ? '#155724' :
                          policy.status === 'Estimates & Binders' ? '#856404' :
                          policy.status === 'Open Changes' ? '#721c24' :
                          '#383d41',
                      }}
                    >
                      {policy.status}
                    </Box>
                  </TableCell>
                  <TableCell sx={{ color: '#2c3e50', fontSize: '0.9rem' }}>
                    {policy.district}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      </Card>
    </Stack>
  );
}
