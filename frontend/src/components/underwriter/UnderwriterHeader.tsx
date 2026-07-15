import {
  AppBar,
  Toolbar,
  Typography,
  Button,
  Box,
  Chip,
} from "@mui/material";
import LogoutOutlinedIcon from "@mui/icons-material/LogoutOutlined";
import { useNavigate } from "react-router-dom";
import { authService } from "../../services/authService";
import { useAuth } from "../../hooks/useAuth";

export default function UnderwriterHeader() {
  const navigate = useNavigate();
  const { logoutLocal } = useAuth();

  async function handleLogout() {
    try {
      await authService.logout();
    } finally {
      logoutLocal();
      navigate("/login", { replace: true });
    }
  }

  return (
    <AppBar
      position="fixed"
      elevation={0}
      sx={{
        ml: "260px",
        width: "calc(100% - 260px)",
        background: "rgba(15, 22, 41, 0.85)",
        backdropFilter: "blur(20px)",
        borderBottom: "1px solid rgba(99, 102, 241, 0.12)",
      }}
    >
      <Toolbar sx={{ justifyContent: "space-between" }}>
        <Box display="flex" alignItems="center" gap={2}>
          <Typography
            variant="h6"
            sx={{ fontWeight: 600, color: "#f1f5f9" }}
          >
            Underwriter Portal
          </Typography>
          <Chip
            label="Underwriter"
            size="small"
            sx={{
              bgcolor: "rgba(99, 102, 241, 0.15)",
              color: "#a5b4fc",
              fontWeight: 600,
              fontSize: "0.7rem",
              border: "1px solid rgba(99, 102, 241, 0.3)",
            }}
          />
        </Box>
        <Button
          onClick={handleLogout}
          endIcon={<LogoutOutlinedIcon />}
          sx={{
            color: "#94a3b8",
            "&:hover": {
              bgcolor: "rgba(239, 68, 68, 0.1)",
              color: "#f87171",
            },
          }}
        >
          Logout
        </Button>
      </Toolbar>
    </AppBar>
  );
}
