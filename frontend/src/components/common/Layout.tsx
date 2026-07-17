import { Outlet, useNavigate, Link as RouterLink } from 'react-router-dom';
import { AppBar, Box, Button, Container, Link, Stack, Toolbar, Typography } from '@mui/material';
import LogoutOutlinedIcon from '@mui/icons-material/LogoutOutlined';
import DashboardOutlinedIcon from '@mui/icons-material/DashboardOutlined';
import MapOutlinedIcon from '@mui/icons-material/MapOutlined';
import { authService } from '../../services/authService';
import { useAuth } from '../../hooks/useAuth';

export function Layout() {
  const navigate = useNavigate();
  const { logoutLocal, user } = useAuth();
  const isFarmer = user?.role === 'farmer';

  async function handleLogout() {
    try {
      await authService.logout();
    } finally {
      logoutLocal();
      navigate('/login', { replace: true });
    }
  }

  return (
    <Box className="app-shell">
      <AppBar position="sticky" elevation={0} color="inherit">
        <Toolbar>
          <Stack direction="row" spacing={1.25} alignItems="center" sx={{ flexGrow: 1 }}>
            <DashboardOutlinedIcon color="primary" />
            <Typography variant="h6" component="div">
              AgroNexus
            </Typography>
            <Stack direction="row" spacing={2} sx={{ ml: 4 }}>
              <Link component={RouterLink} to={isFarmer ? '/customer/dashboard' : '/dashboard'} underline="none">
                Dashboard
              </Link>
              <Link component={RouterLink} to="/dashboard/gis" underline="none">
                GIS
              </Link>
            </Stack>
          </Stack>
          <Button color="inherit" endIcon={<LogoutOutlinedIcon />} onClick={handleLogout}>
            Logout
          </Button>
        </Toolbar>
      </AppBar>
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <Outlet />
      </Container>
    </Box>
  );
}
