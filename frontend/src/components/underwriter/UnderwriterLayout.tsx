import { Box, Toolbar } from "@mui/material";
import { Outlet } from "react-router-dom";
import UnderwriterSidebar from "./UnderwriterSidebar";
import UnderwriterHeader from "./UnderwriterHeader";

export default function UnderwriterLayout() {
  return (
    <Box display="flex" sx={{ minHeight: "100vh", bgcolor: "#0a0e1a" }}>
      <UnderwriterSidebar />
      <UnderwriterHeader />
      <Box
        component="main"
        sx={{
          flexGrow: 1,
          p: 3,
          bgcolor: "#0a0e1a",
          minHeight: "100vh",
        }}
      >
        <Toolbar />
        <Outlet />
      </Box>
    </Box>
  );
}
