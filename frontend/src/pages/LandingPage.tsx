import { Box, Container, Typography, Grid, Paper, Stack } from "@mui/material";
import { useNavigate } from "react-router-dom";
import AgricultureIcon from "@mui/icons-material/Agriculture";
import AssignmentTurnedInIcon from "@mui/icons-material/AssignmentTurnedIn";
import AdminPanelSettingsIcon from "@mui/icons-material/AdminPanelSettings";
import { motion } from "framer-motion";

export default function LandingPage() {
  const navigate = useNavigate();

  const portals = [
    {
      title: "Customer Portal",
      description: "Manage policies, raise claims, and track your farm's insurance.",
      role: "customer",
      icon: <AgricultureIcon sx={{ fontSize: 60, color: "#10b981" }} />,
      gradient: "linear-gradient(135deg, #10b981, #059669)",
      bgGradient: "linear-gradient(135deg, rgba(16, 185, 129, 0.1), rgba(5, 150, 105, 0.05))"
    },
    {
      title: "Underwriter Portal",
      description: "Review claims, create and manage agricultural policies.",
      role: "underwriter",
      icon: <AssignmentTurnedInIcon sx={{ fontSize: 60, color: "#3b82f6" }} />,
      gradient: "linear-gradient(135deg, #3b82f6, #2563eb)",
      bgGradient: "linear-gradient(135deg, rgba(59, 130, 246, 0.1), rgba(37, 99, 235, 0.05))"
    },
    {
      title: "Admin Portal",
      description: "System administration and global analytics dashboard.",
      role: "admin",
      icon: <AdminPanelSettingsIcon sx={{ fontSize: 60, color: "#8b5cf6" }} />,
      gradient: "linear-gradient(135deg, #8b5cf6, #7c3aed)",
      bgGradient: "linear-gradient(135deg, rgba(139, 92, 246, 0.1), rgba(124, 58, 237, 0.05))"
    }
  ];

  return (
    <Box
      sx={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        background: "linear-gradient(135deg, #0f172a 0%, #1e293b 100%)",
        color: "white",
        p: 3
      }}
    >
      <Container maxWidth="lg">
        <Stack spacing={6} alignItems="center">
          <motion.div
            initial={{ opacity: 0, y: -20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.6 }}
          >
            <Box textAlign="center">
              <Typography
                variant="h2"
                component="h1"
                sx={{
                  fontWeight: 800,
                  mb: 2,
                  background: "linear-gradient(to right, #34d399, #3b82f6)",
                  WebkitBackgroundClip: "text",
                  WebkitTextFillColor: "transparent",
                }}
              >
                AgriSompo
              </Typography>
              <Typography variant="h5" color="text.secondary" sx={{ maxWidth: 600, mx: "auto", color: "#94a3b8" }}>
                Select your portal to access the agricultural insurance GIS reporting platform.
              </Typography>
            </Box>
          </motion.div>

          <Grid container spacing={4} justifyContent="center">
            {portals.map((portal, index) => (
              <Grid item xs={12} sm={6} md={4} key={portal.role}>
                <motion.div
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.6, delay: index * 0.15 }}
                >
                  <Paper
                    elevation={0}
                    onClick={() => navigate(`/login/${portal.role}`)}
                    sx={{
                      p: 4,
                      height: "100%",
                      borderRadius: "24px",
                      background: "rgba(30, 41, 59, 0.4)",
                      border: "1px solid rgba(255, 255, 255, 0.05)",
                      backdropFilter: "blur(10px)",
                      cursor: "pointer",
                      transition: "all 0.3s cubic-bezier(0.4, 0, 0.2, 1)",
                      display: "flex",
                      flexDirection: "column",
                      alignItems: "center",
                      textAlign: "center",
                      "&:hover": {
                        transform: "translateY(-8px)",
                        background: portal.bgGradient,
                        border: "1px solid rgba(255, 255, 255, 0.1)",
                        boxShadow: "0 20px 40px rgba(0, 0, 0, 0.2)",
                      }
                    }}
                  >
                    <Box
                      sx={{
                        mb: 3,
                        p: 2,
                        borderRadius: "50%",
                        background: "rgba(255, 255, 255, 0.03)",
                        border: "1px solid rgba(255, 255, 255, 0.05)",
                      }}
                    >
                      {portal.icon}
                    </Box>
                    <Typography variant="h5" sx={{ fontWeight: 700, mb: 1, color: "#f8fafc" }}>
                      {portal.title}
                    </Typography>
                    <Typography variant="body1" sx={{ color: "#94a3b8" }}>
                      {portal.description}
                    </Typography>
                  </Paper>
                </motion.div>
              </Grid>
            ))}
          </Grid>
        </Stack>
      </Container>
    </Box>
  );
}
