import { useEffect, useState } from "react";
import {
  Box,
  Typography,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Chip,
  Button,
  TextField,
  InputAdornment,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
} from "@mui/material";
import SearchOutlinedIcon from "@mui/icons-material/SearchOutlined";
import AddOutlinedIcon from "@mui/icons-material/AddOutlined";
import EditOutlinedIcon from "@mui/icons-material/EditOutlined";
import { useNavigate } from "react-router-dom";
import { getAllPolicies } from "../../services/underwriterApi";

const STATUS_CHIP: Record<string, { color: string; bg: string }> = {
  Accepted: { color: "#22c55e", bg: "rgba(34, 197, 94, 0.1)" },
  "Estimates & Binders": { color: "#f59e0b", bg: "rgba(245, 158, 11, 0.1)" },
  "Open Changes": { color: "#3b82f6", bg: "rgba(59, 130, 246, 0.1)" },
  Cancelled: { color: "#ef4444", bg: "rgba(239, 68, 68, 0.1)" },
};

const cellStyle = {
  color: "#cbd5e1",
  borderBottom: "1px solid rgba(99, 102, 241, 0.08)",
  fontSize: "0.82rem",
  py: 1.5,
};

const headerCellStyle = {
  color: "#94a3b8",
  borderBottom: "1px solid rgba(99, 102, 241, 0.15)",
  fontWeight: 600,
  fontSize: "0.75rem",
  textTransform: "uppercase" as const,
  letterSpacing: "0.5px",
  py: 1.5,
};

export default function PolicyManagementPage() {
  const navigate = useNavigate();
  const [policies, setPolicies] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");

  useEffect(() => {
    loadPolicies();
  }, []);

  async function loadPolicies() {
    try {
      const data = await getAllPolicies();
      setPolicies(data || []);
    } catch (e) {
      console.error("Failed to load policies:", e);
    } finally {
      setLoading(false);
    }
  }

  const filtered = policies.filter((p) => {
    const matchSearch =
      !search ||
      p.policy_number?.toLowerCase().includes(search.toLowerCase()) ||
      p.farmer_name?.toLowerCase().includes(search.toLowerCase()) ||
      p.crop_type?.toLowerCase().includes(search.toLowerCase());
    const matchStatus =
      statusFilter === "all" || p.status === statusFilter;
    return matchSearch && matchStatus;
  });

  return (
    <Box>
      <Box
        display="flex"
        justifyContent="space-between"
        alignItems="center"
        mb={3}
      >
        <Typography variant="h5" sx={{ fontWeight: 700, color: "#f1f5f9" }}>
          Policy Management
        </Typography>
        <Button
          variant="contained"
          startIcon={<AddOutlinedIcon />}
          onClick={() => navigate("/underwriter/policies/create")}
          sx={{
            background: "linear-gradient(135deg, #6366f1, #8b5cf6)",
            borderRadius: "10px",
            textTransform: "none",
            fontWeight: 600,
            px: 3,
            "&:hover": {
              background: "linear-gradient(135deg, #4f46e5, #7c3aed)",
            },
          }}
        >
          Create Policy
        </Button>
      </Box>

      {/* Filters */}
      <Box display="flex" gap={2} mb={3}>
        <TextField
          placeholder="Search policies..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          size="small"
          sx={{
            flex: 1,
            maxWidth: 400,
            "& .MuiOutlinedInput-root": {
              bgcolor: "rgba(30, 41, 59, 0.6)",
              color: "#e2e8f0",
              borderRadius: "10px",
              "& fieldset": {
                borderColor: "rgba(99, 102, 241, 0.15)",
              },
              "&:hover fieldset": {
                borderColor: "rgba(99, 102, 241, 0.3)",
              },
              "&.Mui-focused fieldset": {
                borderColor: "#6366f1",
              },
            },
            "& .MuiInputBase-input::placeholder": { color: "#64748b" },
          }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <SearchOutlinedIcon sx={{ color: "#64748b" }} />
              </InputAdornment>
            ),
          }}
        />
        <FormControl
          size="small"
          sx={{
            minWidth: 180,
            "& .MuiOutlinedInput-root": {
              bgcolor: "rgba(30, 41, 59, 0.6)",
              color: "#e2e8f0",
              borderRadius: "10px",
              "& fieldset": {
                borderColor: "rgba(99, 102, 241, 0.15)",
              },
            },
            "& .MuiInputLabel-root": { color: "#64748b" },
          }}
        >
          <InputLabel>Status</InputLabel>
          <Select
            value={statusFilter}
            label="Status"
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <MenuItem value="all">All Statuses</MenuItem>
            <MenuItem value="Accepted">Accepted</MenuItem>
            <MenuItem value="Estimates & Binders">Estimates & Binders</MenuItem>
            <MenuItem value="Open Changes">Open Changes</MenuItem>
            <MenuItem value="Cancelled">Cancelled</MenuItem>
          </Select>
        </FormControl>
      </Box>

      {/* Table */}
      <TableContainer
        component={Paper}
        elevation={0}
        sx={{
          borderRadius: "16px",
          background: "rgba(30, 41, 59, 0.6)",
          border: "1px solid rgba(99, 102, 241, 0.12)",
          backdropFilter: "blur(10px)",
        }}
      >
        <Table>
          <TableHead>
            <TableRow>
              <TableCell sx={headerCellStyle}>Policy #</TableCell>
              <TableCell sx={headerCellStyle}>Farmer</TableCell>
              <TableCell sx={headerCellStyle}>Crop</TableCell>
              <TableCell sx={headerCellStyle}>Plan</TableCell>
              <TableCell sx={headerCellStyle}>Premium</TableCell>
              <TableCell sx={headerCellStyle}>Coverage</TableCell>
              <TableCell sx={headerCellStyle}>Status</TableCell>
              <TableCell sx={headerCellStyle}>Period</TableCell>
              <TableCell sx={headerCellStyle} align="center">
                Actions
              </TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {loading ? (
              <TableRow>
                <TableCell colSpan={9} sx={{ ...cellStyle, textAlign: "center" }}>
                  Loading...
                </TableCell>
              </TableRow>
            ) : filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={9} sx={{ ...cellStyle, textAlign: "center" }}>
                  No policies found
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((p) => {
                const statusStyle = STATUS_CHIP[p.status] || {
                  color: "#6b7280",
                  bg: "rgba(107,114,128,0.1)",
                };
                return (
                  <TableRow
                    key={p.id}
                    sx={{
                      "&:hover": {
                        bgcolor: "rgba(99, 102, 241, 0.04)",
                      },
                      transition: "background 0.2s",
                    }}
                  >
                    <TableCell sx={{ ...cellStyle, fontWeight: 600, color: "#a5b4fc" }}>
                      {p.policy_number}
                    </TableCell>
                    <TableCell sx={cellStyle}>{p.farmer_name}</TableCell>
                    <TableCell sx={cellStyle}>{p.crop_type}</TableCell>
                    <TableCell sx={cellStyle}>{p.plan_type}</TableCell>
                    <TableCell sx={cellStyle}>
                      ₹{Number(p.premium_amount).toLocaleString()}
                    </TableCell>
                    <TableCell sx={cellStyle}>
                      ₹{Number(p.coverage_amount).toLocaleString()}
                    </TableCell>
                    <TableCell sx={cellStyle}>
                      <Chip
                        label={p.status}
                        size="small"
                        sx={{
                          color: statusStyle.color,
                          bgcolor: statusStyle.bg,
                          fontWeight: 600,
                          fontSize: "0.7rem",
                          border: `1px solid ${statusStyle.color}30`,
                        }}
                      />
                    </TableCell>
                    <TableCell sx={{ ...cellStyle, fontSize: "0.75rem" }}>
                      {p.start_date?.slice(0, 10)} → {p.end_date?.slice(0, 10)}
                    </TableCell>
                    <TableCell sx={cellStyle} align="center">
                      <Button
                        size="small"
                        startIcon={<EditOutlinedIcon />}
                        onClick={() =>
                          navigate(`/underwriter/policies/edit/${p.id}`)
                        }
                        sx={{
                          color: "#818cf8",
                          textTransform: "none",
                          fontSize: "0.75rem",
                          "&:hover": {
                            bgcolor: "rgba(99, 102, 241, 0.1)",
                          },
                        }}
                      >
                        Edit
                      </Button>
                    </TableCell>
                  </TableRow>
                );
              })
            )}
          </TableBody>
        </Table>
      </TableContainer>

      <Typography
        variant="caption"
        sx={{ color: "#64748b", mt: 2, display: "block" }}
      >
        Showing {filtered.length} of {policies.length} policies
      </Typography>
    </Box>
  );
}
