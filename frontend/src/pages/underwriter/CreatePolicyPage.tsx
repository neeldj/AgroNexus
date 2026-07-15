import { useEffect, useState } from "react";
import {
  Box,
  Typography,
  Paper,
  Grid,
  TextField,
  Button,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  Alert,
} from "@mui/material";
import ArrowBackOutlinedIcon from "@mui/icons-material/ArrowBackOutlined";
import SaveOutlinedIcon from "@mui/icons-material/SaveOutlined";
import { useNavigate } from "react-router-dom";
import {
  createPolicy,
  getAllFarmers,
  getFarmerPlots,
} from "../../services/underwriterApi";

const PLAN_TYPES = ["YP", "HIP-W", "RP", "RA", "YA"];
const STATUSES = ["Accepted", "Estimates & Binders", "Open Changes"];

const fieldStyle = {
  "& .MuiOutlinedInput-root": {
    bgcolor: "rgba(30, 41, 59, 0.6)",
    color: "#e2e8f0",
    borderRadius: "10px",
    "& fieldset": { borderColor: "rgba(99, 102, 241, 0.15)" },
    "&:hover fieldset": { borderColor: "rgba(99, 102, 241, 0.3)" },
    "&.Mui-focused fieldset": { borderColor: "#6366f1" },
  },
  "& .MuiInputLabel-root": { color: "#64748b" },
  "& .MuiInputLabel-root.Mui-focused": { color: "#818cf8" },
};

const selectStyle = {
  "& .MuiOutlinedInput-root": {
    bgcolor: "rgba(30, 41, 59, 0.6)",
    color: "#e2e8f0",
    borderRadius: "10px",
    "& fieldset": { borderColor: "rgba(99, 102, 241, 0.15)" },
  },
  "& .MuiInputLabel-root": { color: "#64748b" },
};

export default function CreatePolicyPage() {
  const navigate = useNavigate();
  const [farmers, setFarmers] = useState<any[]>([]);
  const [plots, setPlots] = useState<any[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [success, setSuccess] = useState(false);

  const [form, setForm] = useState({
    farmer_id: "",
    land_plot_id: "",
    crop_type: "",
    plan_type: "YP",
    coverage_level: "80%",
    insurance_options: "",
    agency_name: "",
    agent_name: "",
    start_date: "2024-01-01",
    end_date: "2024-12-31",
    premium_amount: "",
    coverage_amount: "",
    status: "Accepted",
  });

  useEffect(() => {
    getAllFarmers()
      .then((data) => setFarmers(data || []))
      .catch(console.error);
  }, []);

  useEffect(() => {
    if (form.farmer_id) {
      getFarmerPlots(form.farmer_id)
        .then((data) => setPlots(data || []))
        .catch(console.error);
    } else {
      setPlots([]);
    }
  }, [form.farmer_id]);

  function handleChange(field: string, value: string) {
    setForm((prev) => ({ ...prev, [field]: value }));
    if (field === "farmer_id") {
      setForm((prev) => ({ ...prev, land_plot_id: "" }));
    }
  }

  async function handleSubmit() {
    setError(null);
    if (!form.farmer_id || !form.land_plot_id || !form.crop_type) {
      setError("Please fill in all required fields.");
      return;
    }
    setSaving(true);
    try {
      await createPolicy({
        ...form,
        premium_amount: parseFloat(form.premium_amount) || 0,
        coverage_amount: parseFloat(form.coverage_amount) || 0,
      });
      setSuccess(true);
      setTimeout(() => navigate("/underwriter/policies"), 1500);
    } catch (e: any) {
      setError(e?.response?.data?.error || "Failed to create policy");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Box>
      <Box display="flex" alignItems="center" gap={2} mb={3}>
        <Button
          startIcon={<ArrowBackOutlinedIcon />}
          onClick={() => navigate("/underwriter/policies")}
          sx={{ color: "#94a3b8", textTransform: "none" }}
        >
          Back
        </Button>
        <Typography variant="h5" sx={{ fontWeight: 700, color: "#f1f5f9" }}>
          Create New Policy
        </Typography>
      </Box>

      {error && (
        <Alert severity="error" sx={{ mb: 2, borderRadius: "10px" }}>
          {error}
        </Alert>
      )}
      {success && (
        <Alert severity="success" sx={{ mb: 2, borderRadius: "10px" }}>
          Policy created successfully! Redirecting...
        </Alert>
      )}

      <Paper
        elevation={0}
        sx={{
          p: 4,
          borderRadius: "16px",
          background: "rgba(30, 41, 59, 0.6)",
          border: "1px solid rgba(99, 102, 241, 0.12)",
        }}
      >
        <Grid container spacing={3}>
          {/* Farmer Selection */}
          <Grid item xs={12} md={6}>
            <FormControl fullWidth sx={selectStyle}>
              <InputLabel>Farmer *</InputLabel>
              <Select
                value={form.farmer_id}
                label="Farmer *"
                onChange={(e) => handleChange("farmer_id", e.target.value)}
              >
                {farmers.map((f) => (
                  <MenuItem key={f.id} value={f.id}>
                    {f.name}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid>

          {/* Land Plot Selection */}
          <Grid item xs={12} md={6}>
            <FormControl fullWidth sx={selectStyle} disabled={!form.farmer_id}>
              <InputLabel>Land Plot *</InputLabel>
              <Select
                value={form.land_plot_id}
                label="Land Plot *"
                onChange={(e) => handleChange("land_plot_id", e.target.value)}
              >
                {plots.map((p) => (
                  <MenuItem key={p.id} value={p.id}>
                    {p.survey_number} ({p.crop_type})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid>

          <Grid item xs={12} md={4}>
            <TextField
              fullWidth
              label="Crop Type *"
              value={form.crop_type}
              onChange={(e) => handleChange("crop_type", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={4}>
            <FormControl fullWidth sx={selectStyle}>
              <InputLabel>Plan Type</InputLabel>
              <Select
                value={form.plan_type}
                label="Plan Type"
                onChange={(e) => handleChange("plan_type", e.target.value)}
              >
                {PLAN_TYPES.map((t) => (
                  <MenuItem key={t} value={t}>
                    {t}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid>

          <Grid item xs={12} md={4}>
            <TextField
              fullWidth
              label="Coverage Level"
              value={form.coverage_level}
              onChange={(e) => handleChange("coverage_level", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={6}>
            <TextField
              fullWidth
              label="Insurance Options"
              value={form.insurance_options}
              onChange={(e) =>
                handleChange("insurance_options", e.target.value)
              }
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="Agency Name"
              value={form.agency_name}
              onChange={(e) => handleChange("agency_name", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="Agent Name"
              value={form.agent_name}
              onChange={(e) => handleChange("agent_name", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="Start Date"
              type="date"
              value={form.start_date}
              onChange={(e) => handleChange("start_date", e.target.value)}
              InputLabelProps={{ shrink: true }}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="End Date"
              type="date"
              value={form.end_date}
              onChange={(e) => handleChange("end_date", e.target.value)}
              InputLabelProps={{ shrink: true }}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="Premium Amount (₹) *"
              type="number"
              value={form.premium_amount}
              onChange={(e) => handleChange("premium_amount", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={3}>
            <TextField
              fullWidth
              label="Coverage Amount (₹) *"
              type="number"
              value={form.coverage_amount}
              onChange={(e) => handleChange("coverage_amount", e.target.value)}
              sx={fieldStyle}
            />
          </Grid>

          <Grid item xs={12} md={6}>
            <FormControl fullWidth sx={selectStyle}>
              <InputLabel>Status</InputLabel>
              <Select
                value={form.status}
                label="Status"
                onChange={(e) => handleChange("status", e.target.value)}
              >
                {STATUSES.map((s) => (
                  <MenuItem key={s} value={s}>
                    {s}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          </Grid>
        </Grid>

        <Box display="flex" justifyContent="flex-end" mt={4} gap={2}>
          <Button
            variant="outlined"
            onClick={() => navigate("/underwriter/policies")}
            sx={{
              color: "#94a3b8",
              borderColor: "rgba(99, 102, 241, 0.2)",
              borderRadius: "10px",
              textTransform: "none",
            }}
          >
            Cancel
          </Button>
          <Button
            variant="contained"
            startIcon={<SaveOutlinedIcon />}
            onClick={handleSubmit}
            disabled={saving}
            sx={{
              background: "linear-gradient(135deg, #6366f1, #8b5cf6)",
              borderRadius: "10px",
              textTransform: "none",
              fontWeight: 600,
              px: 4,
              "&:hover": {
                background: "linear-gradient(135deg, #4f46e5, #7c3aed)",
              },
            }}
          >
            {saving ? "Creating..." : "Create Policy"}
          </Button>
        </Box>
      </Paper>
    </Box>
  );
}
