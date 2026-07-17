import {
  Box,
  Drawer,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Toolbar,
  Typography,
  Divider,
} from "@mui/material";
import { useNavigate, useLocation } from "react-router-dom";
import DashboardOutlinedIcon from "@mui/icons-material/DashboardOutlined";
import DescriptionOutlinedIcon from "@mui/icons-material/DescriptionOutlined";
import GavelOutlinedIcon from "@mui/icons-material/GavelOutlined";

const drawerWidth = 260;

const menuItems = [
  {
    label: "Dashboard",
    icon: <DashboardOutlinedIcon />,
    path: "/underwriter/dashboard",
  },
  {
    label: "Policy Management",
    icon: <DescriptionOutlinedIcon />,
    path: "/underwriter/policies",
  },
  {
    label: "Claim Review",
    icon: <GavelOutlinedIcon />,
    path: "/underwriter/claims",
  },
];

export default function UnderwriterSidebar() {
  const navigate = useNavigate();
  const location = useLocation();

  return (
    <Drawer
      variant="permanent"
      sx={{
        width: drawerWidth,
        flexShrink: 0,
        "& .MuiDrawer-paper": {
          width: drawerWidth,
          boxSizing: "border-box",
          background: "linear-gradient(180deg, #0f1629 0%, #1a1f3a 100%)",
          borderRight: "1px solid rgba(99, 102, 241, 0.15)",
          color: "#e2e8f0",
        },
      }}
    >
      <Toolbar
        sx={{
          display: "flex",
          alignItems: "center",
          gap: 1.5,
          px: 2.5,
          py: 2,
        }}
      >
        <Box
          sx={{
            width: 36,
            height: 36,
            borderRadius: "10px",
            background: "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            fontSize: "1rem",
            fontWeight: 700,
            color: "#fff",
          }}
        >
          UW
        </Box>
        <Box>
          <Typography
            variant="subtitle1"
            sx={{ fontWeight: 700, color: "#f1f5f9", lineHeight: 1.2 }}
          >
            AgroNexus
          </Typography>
          <Typography
            variant="caption"
            sx={{ color: "#94a3b8", fontSize: "0.7rem" }}
          >
            Underwriter Portal
          </Typography>
        </Box>
      </Toolbar>

      <Divider sx={{ borderColor: "rgba(99, 102, 241, 0.12)", mx: 2 }} />

      <List sx={{ px: 1.5, pt: 2 }}>
        {menuItems.map((item) => {
          const isActive = location.pathname.startsWith(item.path);
          return (
            <ListItemButton
              key={item.label}
              onClick={() => navigate(item.path)}
              sx={{
                borderRadius: "10px",
                mb: 0.5,
                py: 1.2,
                px: 2,
                bgcolor: isActive
                  ? "rgba(99, 102, 241, 0.15)"
                  : "transparent",
                color: isActive ? "#a5b4fc" : "#94a3b8",
                "&:hover": {
                  bgcolor: "rgba(99, 102, 241, 0.1)",
                  color: "#c7d2fe",
                },
                transition: "all 0.2s ease",
              }}
            >
              <ListItemIcon
                sx={{
                  color: isActive ? "#818cf8" : "#64748b",
                  minWidth: 40,
                }}
              >
                {item.icon}
              </ListItemIcon>
              <ListItemText
                primary={item.label}
                primaryTypographyProps={{
                  fontSize: "0.875rem",
                  fontWeight: isActive ? 600 : 400,
                }}
              />
              {isActive && (
                <Box
                  sx={{
                    width: 4,
                    height: 24,
                    borderRadius: 2,
                    bgcolor: "#6366f1",
                  }}
                />
              )}
            </ListItemButton>
          );
        })}
      </List>
    </Drawer>
  );
}
