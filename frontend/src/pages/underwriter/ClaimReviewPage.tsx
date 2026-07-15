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
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
} from "@mui/material";
import SearchOutlinedIcon from "@mui/icons-material/SearchOutlined";
import CheckCircleOutlinedIcon from "@mui/icons-material/CheckCircleOutlined";
import CancelOutlinedIcon from "@mui/icons-material/CancelOutlined";
import VisibilityOutlinedIcon from "@mui/icons-material/VisibilityOutlined";
import { getAllClaims, updateClaimStatus } from "../../services/underwriterApi";

const STATUS_CHIP: Record<string, { color: string; bg: string }> = {
  Submitted: { color: "#f59e0b", bg: "rgba(245, 158, 11, 0.1)" },
  "Under Review": { color: "#3b82f6", bg: "rgba(59, 130, 246, 0.1)" },
  "Survey Assigned": { color: "#8b5cf6", bg: "rgba(139, 92, 246, 0.1)" },
  "Field Verification": { color: "#06b6d4", bg: "rgba(6, 182, 212, 0.1)" },
  Approved: { color: "#22c55e", bg: "rgba(34, 197, 94, 0.1)" },
  Rejected: { color: "#ef4444", bg: "rgba(239, 68, 68, 0.1)" },
  Paid: { color: "#10b981", bg: "rgba(16, 185, 129, 0.1)" },
  Withdrawn: { color: "#6b7280", bg: "rgba(107, 114, 128, 0.1)" },
};

const UPDATABLE_STATUSES = [
  "Submitted",
  "Under Review",
  "Survey Assigned",
  "Field Verification",
  "Approved",
  "Rejected",
  "Paid",
];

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

export default function ClaimReviewPage() {
  const [claims, setClaims] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");

  // Dialog state
  const [dialogOpen, setDialogOpen] = useState(false);
  const [selectedClaim, setSelectedClaim] = useState<any>(null);
  const [newStatus, setNewStatus] = useState("");
  const [updating, setUpdating] = useState(false);

  useEffect(() => {
    loadClaims();
  }, []);

  async function loadClaims() {
    try {
      const data = await getAllClaims();
      setClaims(data || []);
    } catch (e) {
      console.error("Failed to load claims:", e);
    } finally {
      setLoading(false);
    }
  }

  function openStatusDialog(claim: any) {
    setSelectedClaim(claim);
    setNewStatus(claim.status);
    setDialogOpen(true);
  }

  async function handleStatusUpdate() {
    if (!selectedClaim) return;
    setUpdating(true);
    try {
      await updateClaimStatus(selectedClaim.id, newStatus);
      await loadClaims();
      setDialogOpen(false);
    } catch (e) {
      console.error("Failed to update claim:", e);
    } finally {
      setUpdating(false);
    }
  }

  async function quickAction(claim: any, status: string) {
    try {
      await updateClaimStatus(claim.id, status);
      await loadClaims();
    } catch (e) {
      console.error("Quick action failed:", e);
    }
  }

  const filtered = claims.filter((c) => {
    const matchSearch =
      !search ||
      c.policy_number?.toLowerCase().includes(search.toLowerCase()) ||
      c.farmer_name?.toLowerCase().includes(search.toLowerCase()) ||
      c.loss_type?.toLowerCase().includes(search.toLowerCase());
    const matchStatus = statusFilter === "all" || c.status === statusFilter;
    return matchSearch && matchStatus;
  });

  return (
    <Box>
      <Typography variant="h5" sx={{ fontWeight: 700, color: "#f1f5f9", mb: 3 }}>
        Claim Review
      </Typography>

      {/* Filters */}
      <Box display="flex" gap={2} mb={3}>
        <TextField
          placeholder="Search claims..."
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
              "& fieldset": { borderColor: "rgba(99, 102, 241, 0.15)" },
              "&:hover fieldset": { borderColor: "rgba(99, 102, 241, 0.3)" },
              "&.Mui-focused fieldset": { borderColor: "#6366f1" },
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
              "& fieldset": { borderColor: "rgba(99, 102, 241, 0.15)" },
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
            {Object.keys(STATUS_CHIP).map((s) => (
              <MenuItem key={s} value={s}>
                {s}
              </MenuItem>
            ))}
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
        }}
      >
        <Table>
          <TableHead>
            <TableRow>
              <TableCell sx={headerCellStyle}>Policy #</TableCell>
              <TableCell sx={headerCellStyle}>Farmer</TableCell>
              <TableCell sx={headerCellStyle}>Crop</TableCell>
              <TableCell sx={headerCellStyle}>Loss Type</TableCell>
              <TableCell sx={headerCellStyle}>Est. Loss</TableCell>
              <TableCell sx={headerCellStyle}>Status</TableCell>
              <TableCell sx={headerCellStyle}>Filed</TableCell>
              <TableCell sx={headerCellStyle} align="center">
                Actions
              </TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {loading ? (
              <TableRow>
                <TableCell colSpan={8} sx={{ ...cellStyle, textAlign: "center" }}>
                  Loading...
                </TableCell>
              </TableRow>
            ) : filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={8} sx={{ ...cellStyle, textAlign: "center" }}>
                  No claims found
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((c) => {
                const chipStyle = STATUS_CHIP[c.status] || {
                  color: "#6b7280",
                  bg: "rgba(107,114,128,0.1)",
                };
                const isPending =
                  c.status === "Submitted" || c.status === "Under Review";
                return (
                  <TableRow
                    key={c.id}
                    sx={{
                      "&:hover": { bgcolor: "rgba(99, 102, 241, 0.04)" },
                      transition: "background 0.2s",
                    }}
                  >
                    <TableCell
                      sx={{ ...cellStyle, fontWeight: 600, color: "#a5b4fc" }}
                    >
                      {c.policy_number}
                    </TableCell>
                    <TableCell sx={cellStyle}>{c.farmer_name}</TableCell>
                    <TableCell sx={cellStyle}>{c.crop_type}</TableCell>
                    <TableCell sx={cellStyle}>{c.loss_type}</TableCell>
                    <TableCell sx={cellStyle}>
                      ₹{Number(c.estimated_loss).toLocaleString()}
                    </TableCell>
                    <TableCell sx={cellStyle}>
                      <Chip
                        label={c.status}
                        size="small"
                        sx={{
                          color: chipStyle.color,
                          bgcolor: chipStyle.bg,
                          fontWeight: 600,
                          fontSize: "0.7rem",
                          border: `1px solid ${chipStyle.color}30`,
                        }}
                      />
                    </TableCell>
                    <TableCell sx={{ ...cellStyle, fontSize: "0.75rem" }}>
                      {new Date(c.created_at).toLocaleDateString()}
                    </TableCell>
                    <TableCell sx={cellStyle} align="center">
                      <Box display="flex" gap={0.5} justifyContent="center">
                        {isPending && (
                          <>
                            <Button
                              size="small"
                              startIcon={<CheckCircleOutlinedIcon />}
                              onClick={() => quickAction(c, "Approved")}
                              sx={{
                                color: "#22c55e",
                                textTransform: "none",
                                fontSize: "0.72rem",
                                minWidth: 0,
                                "&:hover": {
                                  bgcolor: "rgba(34, 197, 94, 0.1)",
                                },
                              }}
                            >
                              Approve
                            </Button>
                            <Button
                              size="small"
                              startIcon={<CancelOutlinedIcon />}
                              onClick={() => quickAction(c, "Rejected")}
                              sx={{
                                color: "#ef4444",
                                textTransform: "none",
                                fontSize: "0.72rem",
                                minWidth: 0,
                                "&:hover": {
                                  bgcolor: "rgba(239, 68, 68, 0.1)",
                                },
                              }}
                            >
                              Reject
                            </Button>
                          </>
                        )}
                        <Button
                          size="small"
                          startIcon={<VisibilityOutlinedIcon />}
                          onClick={() => openStatusDialog(c)}
                          sx={{
                            color: "#818cf8",
                            textTransform: "none",
                            fontSize: "0.72rem",
                            minWidth: 0,
                            "&:hover": {
                              bgcolor: "rgba(99, 102, 241, 0.1)",
                            },
                          }}
                        >
                          Status
                        </Button>
                      </Box>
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
        Showing {filtered.length} of {claims.length} claims
      </Typography>

      {/* Status Update Dialog */}
      <Dialog
        open={dialogOpen}
        onClose={() => setDialogOpen(false)}
        PaperProps={{
          sx: {
            bgcolor: "#1e293b",
            border: "1px solid rgba(99, 102, 241, 0.2)",
            borderRadius: "16px",
            minWidth: 400,
          },
        }}
      >
        <DialogTitle sx={{ color: "#f1f5f9", fontWeight: 600 }}>
          Update Claim Status
        </DialogTitle>
        <DialogContent>
          {selectedClaim && (
            <Box sx={{ mt: 1 }}>
              <Typography variant="body2" sx={{ color: "#94a3b8", mb: 2 }}>
                <strong>Policy:</strong> {selectedClaim.policy_number}
                <br />
                <strong>Farmer:</strong> {selectedClaim.farmer_name}
                <br />
                <strong>Loss:</strong> {selectedClaim.loss_type} —{" "}
                {selectedClaim.description}
                <br />
                <strong>Amount:</strong> ₹
                {Number(selectedClaim.estimated_loss).toLocaleString()}
              </Typography>
              <FormControl
                fullWidth
                sx={{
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
                <InputLabel>New Status</InputLabel>
                <Select
                  value={newStatus}
                  label="New Status"
                  onChange={(e) => setNewStatus(e.target.value)}
                >
                  {UPDATABLE_STATUSES.map((s) => (
                    <MenuItem key={s} value={s}>
                      {s}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
            </Box>
          )}
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button
            onClick={() => setDialogOpen(false)}
            sx={{ color: "#94a3b8", textTransform: "none" }}
          >
            Cancel
          </Button>
          <Button
            onClick={handleStatusUpdate}
            disabled={updating}
            variant="contained"
            sx={{
              background: "linear-gradient(135deg, #6366f1, #8b5cf6)",
              borderRadius: "10px",
              textTransform: "none",
              fontWeight: 600,
            }}
          >
            {updating ? "Updating..." : "Update Status"}
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
