import { useEffect, useState } from "react";
import {
  Box,
  Typography,
  Paper,
  Grid,
  Button,
  Stack,
} from "@mui/material";
import { useNavigate } from "react-router-dom";
import {
  PieChart,
  Pie,
  Cell,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from "recharts";
import { getAllPolicies, getAllClaims } from "../../services/underwriterApi";
import DescriptionOutlinedIcon from "@mui/icons-material/DescriptionOutlined";
import GavelOutlinedIcon from "@mui/icons-material/GavelOutlined";
import AttachMoneyOutlinedIcon from "@mui/icons-material/AttachMoneyOutlined";
import TrendingUpOutlinedIcon from "@mui/icons-material/TrendingUpOutlined";
import AddOutlinedIcon from "@mui/icons-material/AddOutlined";
import ListAltOutlinedIcon from "@mui/icons-material/ListAltOutlined";

const STATUS_COLORS: Record<string, string> = {
  Accepted: "#22c55e",
  "Estimates & Binders": "#f59e0b",
  "Open Changes": "#3b82f6",
  Cancelled: "#ef4444",
};

const CLAIM_COLORS: Record<string, string> = {
  Submitted: "#f59e0b",
  "Under Review": "#3b82f6",
  "Survey Assigned": "#8b5cf6",
  "Field Verification": "#06b6d4",
  Approved: "#22c55e",
  Rejected: "#ef4444",
  Paid: "#10b981",
  Withdrawn: "#6b7280",
};

interface StatCardProps {
  title: string;
  value: string | number;
  subtitle: string;
  icon: React.ReactNode;
  gradient: string;
}

function StatCard({ title, value, subtitle, icon, gradient }: StatCardProps) {
  return (
    <Paper
      elevation={0}
      sx={{
        p: 3,
        borderRadius: "16px",
        background: "rgba(30, 41, 59, 0.6)",
        border: "1px solid rgba(99, 102, 241, 0.12)",
        backdropFilter: "blur(10px)",
        transition: "all 0.3s ease",
        "&:hover": {
          transform: "translateY(-2px)",
          border: "1px solid rgba(99, 102, 241, 0.3)",
          boxShadow: "0 8px 32px rgba(99, 102, 241, 0.1)",
        },
      }}
    >
      <Box display="flex" justifyContent="space-between" alignItems="flex-start">
        <Box>
          <Typography
            variant="caption"
            sx={{ color: "#94a3b8", fontSize: "0.75rem", fontWeight: 500 }}
          >
            {title}
          </Typography>
          <Typography
            variant="h4"
            sx={{
              fontWeight: 700,
              mt: 0.5,
              background: gradient,
              backgroundClip: "text",
              WebkitBackgroundClip: "text",
              WebkitTextFillColor: "transparent",
            }}
          >
            {value}
          </Typography>
          <Typography
            variant="caption"
            sx={{ color: "#64748b", fontSize: "0.7rem" }}
          >
            {subtitle}
          </Typography>
        </Box>
        <Box
          sx={{
            p: 1.2,
            borderRadius: "12px",
            background: gradient,
            opacity: 0.15,
            display: "flex",
          }}
        >
          {icon}
        </Box>
      </Box>
    </Paper>
  );
}

export default function UnderwriterDashboard() {
  const navigate = useNavigate();
  const [policies, setPolicies] = useState<any[]>([]);
  const [claims, setClaims] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const [p, c] = await Promise.all([getAllPolicies(), getAllClaims()]);
        setPolicies(p || []);
        setClaims(c || []);
      } catch (e) {
        console.error("Dashboard load error:", e);
      } finally {
        setLoading(false);
      }
    }
    load();
  }, []);

  // Compute stats
  const totalPolicies = policies.length;
  const activePolicies = policies.filter((p) => p.status === "Accepted").length;
  const totalPremium = policies.reduce((s, p) => s + (p.premium_amount || 0), 0);
  const totalCoverage = policies.reduce((s, p) => s + (p.coverage_amount || 0), 0);
  const totalClaims = claims.length;
  const pendingClaims = claims.filter(
    (c) => c.status === "Submitted" || c.status === "Under Review"
  ).length;

  // Policy status distribution
  const statusCounts: Record<string, number> = {};
  policies.forEach((p) => {
    statusCounts[p.status] = (statusCounts[p.status] || 0) + 1;
  });
  const statusData = Object.entries(statusCounts).map(([name, value]) => ({
    name,
    value,
  }));

  // Crop type distribution
  const cropCounts: Record<string, number> = {};
  policies.forEach((p) => {
    cropCounts[p.crop_type] = (cropCounts[p.crop_type] || 0) + 1;
  });
  const cropData = Object.entries(cropCounts).map(([name, value]) => ({
    name,
    value,
  }));

  // Claim status distribution
  const claimStatusCounts: Record<string, number> = {};
  claims.forEach((c) => {
    claimStatusCounts[c.status] = (claimStatusCounts[c.status] || 0) + 1;
  });
  const claimStatusData = Object.entries(claimStatusCounts).map(
    ([name, value]) => ({ name, value })
  );

  if (loading) {
    return (
      <Box
        display="flex"
        justifyContent="center"
        alignItems="center"
        minHeight="60vh"
      >
        <Typography sx={{ color: "#94a3b8" }}>
          Loading dashboard...
        </Typography>
      </Box>
    );
  }

  return (
    <Box>
      <Box display="flex" justifyContent="space-between" alignItems="center" mb={3}>
        <Typography
          variant="h5"
          sx={{ fontWeight: 700, color: "#f1f5f9" }}
        >
          Underwriter Dashboard
        </Typography>
        
        <Stack direction="row" spacing={2}>
          <Button
            variant="contained"
            startIcon={<AddOutlinedIcon />}
            onClick={() => navigate("/underwriter/policies/create")}
            sx={{
              background: "linear-gradient(135deg, #6366f1, #8b5cf6)",
              borderRadius: "8px",
              textTransform: "none",
              fontWeight: 600,
            }}
          >
            Create New Policy
          </Button>
          <Button
            variant="outlined"
            startIcon={<ListAltOutlinedIcon />}
            onClick={() => navigate("/underwriter/policies")}
            sx={{
              borderColor: "rgba(99, 102, 241, 0.5)",
              color: "#f1f5f9",
              borderRadius: "8px",
              textTransform: "none",
              fontWeight: 600,
              "&:hover": {
                borderColor: "#6366f1",
                background: "rgba(99, 102, 241, 0.1)",
              }
            }}
          >
            Manage Policies
          </Button>
          <Button
            variant="outlined"
            startIcon={<GavelOutlinedIcon />}
            onClick={() => navigate("/underwriter/claims")}
            sx={{
              borderColor: "rgba(245, 158, 11, 0.5)",
              color: "#f1f5f9",
              borderRadius: "8px",
              textTransform: "none",
              fontWeight: 600,
              "&:hover": {
                borderColor: "#f59e0b",
                background: "rgba(245, 158, 11, 0.1)",
              }
            }}
          >
            Review Claims
          </Button>
        </Stack>
      </Box>

      {/* Stat Cards */}
      <Grid container spacing={2.5} sx={{ mb: 4 }}>
        <Grid item xs={12} sm={6} md={3}>
          <StatCard
            title="Total Policies"
            value={totalPolicies}
            subtitle={`${activePolicies} active`}
            icon={<DescriptionOutlinedIcon sx={{ color: "#6366f1" }} />}
            gradient="linear-gradient(135deg, #6366f1, #8b5cf6)"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <StatCard
            title="Total Premium"
            value={`₹${(totalPremium / 100000).toFixed(1)}L`}
            subtitle="across all policies"
            icon={<AttachMoneyOutlinedIcon sx={{ color: "#22c55e" }} />}
            gradient="linear-gradient(135deg, #22c55e, #10b981)"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <StatCard
            title="Total Coverage"
            value={`₹${(totalCoverage / 100000).toFixed(1)}L`}
            subtitle="total insured value"
            icon={<TrendingUpOutlinedIcon sx={{ color: "#3b82f6" }} />}
            gradient="linear-gradient(135deg, #3b82f6, #06b6d4)"
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <StatCard
            title="Claims"
            value={totalClaims}
            subtitle={`${pendingClaims} pending review`}
            icon={<GavelOutlinedIcon sx={{ color: "#f59e0b" }} />}
            gradient="linear-gradient(135deg, #f59e0b, #f97316)"
          />
        </Grid>
      </Grid>

      {/* Charts */}
      <Grid container spacing={2.5}>
        {/* Policy Status Distribution */}
        <Grid item xs={12} md={4}>
          <Paper
            elevation={0}
            sx={{
              p: 3,
              borderRadius: "16px",
              background: "rgba(30, 41, 59, 0.6)",
              border: "1px solid rgba(99, 102, 241, 0.12)",
              height: 360,
            }}
          >
            <Typography
              variant="subtitle1"
              sx={{ fontWeight: 600, color: "#e2e8f0", mb: 2 }}
            >
              Policy Status Distribution
            </Typography>
            <ResponsiveContainer width="100%" height={280}>
              <PieChart>
                <Pie
                  data={statusData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={90}
                  paddingAngle={4}
                  dataKey="value"
                  label={({ name, value }) => `${name}: ${value}`}
                >
                  {statusData.map((entry) => (
                    <Cell
                      key={entry.name}
                      fill={STATUS_COLORS[entry.name] || "#6b7280"}
                    />
                  ))}
                </Pie>
                <Tooltip
                  contentStyle={{
                    background: "#1e293b",
                    border: "1px solid rgba(99,102,241,0.2)",
                    borderRadius: 8,
                    color: "#e2e8f0",
                  }}
                />
              </PieChart>
            </ResponsiveContainer>
          </Paper>
        </Grid>

        {/* Crop Type Distribution */}
        <Grid item xs={12} md={4}>
          <Paper
            elevation={0}
            sx={{
              p: 3,
              borderRadius: "16px",
              background: "rgba(30, 41, 59, 0.6)",
              border: "1px solid rgba(99, 102, 241, 0.12)",
              height: 360,
            }}
          >
            <Typography
              variant="subtitle1"
              sx={{ fontWeight: 600, color: "#e2e8f0", mb: 2 }}
            >
              Policies by Crop Type
            </Typography>
            <ResponsiveContainer width="100%" height={280}>
              <BarChart data={cropData} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" stroke="rgba(99,102,241,0.1)" />
                <XAxis type="number" tick={{ fill: "#94a3b8", fontSize: 11 }} />
                <YAxis
                  type="category"
                  dataKey="name"
                  width={80}
                  tick={{ fill: "#94a3b8", fontSize: 11 }}
                />
                <Tooltip
                  contentStyle={{
                    background: "#1e293b",
                    border: "1px solid rgba(99,102,241,0.2)",
                    borderRadius: 8,
                    color: "#e2e8f0",
                  }}
                />
                <Bar dataKey="value" fill="#6366f1" radius={[0, 6, 6, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </Paper>
        </Grid>

        {/* Claim Status Distribution */}
        <Grid item xs={12} md={4}>
          <Paper
            elevation={0}
            sx={{
              p: 3,
              borderRadius: "16px",
              background: "rgba(30, 41, 59, 0.6)",
              border: "1px solid rgba(99, 102, 241, 0.12)",
              height: 360,
            }}
          >
            <Typography
              variant="subtitle1"
              sx={{ fontWeight: 600, color: "#e2e8f0", mb: 2 }}
            >
              Claims by Status
            </Typography>
            {claimStatusData.length > 0 ? (
              <ResponsiveContainer width="100%" height={280}>
                <PieChart>
                  <Pie
                    data={claimStatusData}
                    cx="50%"
                    cy="50%"
                    innerRadius={60}
                    outerRadius={90}
                    paddingAngle={4}
                    dataKey="value"
                    label={({ name, value }) => `${name}: ${value}`}
                  >
                    {claimStatusData.map((entry) => (
                      <Cell
                        key={entry.name}
                        fill={CLAIM_COLORS[entry.name] || "#6b7280"}
                      />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{
                      background: "#1e293b",
                      border: "1px solid rgba(99,102,241,0.2)",
                      borderRadius: 8,
                      color: "#e2e8f0",
                    }}
                  />
                  <Legend
                    wrapperStyle={{ color: "#94a3b8", fontSize: 11 }}
                  />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <Box
                display="flex"
                justifyContent="center"
                alignItems="center"
                height={280}
              >
                <Typography sx={{ color: "#64748b" }}>
                  No claims data available
                </Typography>
              </Box>
            )}
          </Paper>
        </Grid>
      </Grid>
    </Box>
  );
}
