// import {
//   AppBar,
//   Toolbar,
//   Typography,
//   Box,
//   IconButton,
//   Badge,
//   Button,
// } from "@mui/material";

// //import { clearTokens } from "../../utils/tokenManager";
// import NotificationsIcon from "@mui/icons-material/Notifications";
// import { useNavigate } from "react-router-dom";
// import { clearTokens } from "../../utils/tokenManager";
// import { Link } from "react-router-dom";

// type Props = {
//   farmerName?: string;
//   unreadCount?: number;
// };

// export default function CustomerHeader({
//   farmerName = "Farmer",
//   unreadCount = 0,
// }: Props) {
// const navigate = useNavigate();

// function handleLogout() {

//   clearTokens();

//   navigate("/login");

// }
//   return (

//     <AppBar
//       position="fixed"
//       color="inherit"
//       elevation={1}
//       sx={{
//         width: `calc(100% - 240px)`,
//         ml: "240px",
//       }}
//     >

//       <Toolbar>

//         <Typography
//           variant="h6"
//           sx={{ flexGrow: 1 }}
//         >
//           AgroNexus Customer Portal
//         </Typography>

//         <IconButton
//           component={Link}
//           to="/customer/notifications"
//         >

//           <Badge
//             badgeContent={unreadCount}
//             color="error"
//           >
//             <NotificationsIcon />
//           </Badge>

//         </IconButton>

//         <Box sx={{ mx: 3 }}>

//           <Typography fontWeight="bold">
//             {farmerName}
//           </Typography>

//         </Box>

//         <Button
//   variant="outlined"
//   color="inherit"
//   onClick={handleLogout}
// >
//   Logout
// </Button>

//       </Toolbar>

//     </AppBar>

//   );

// }

import {
  AppBar,
  Toolbar,
  Typography,
  Box,
  IconButton,
  Badge,
  Button,
  Avatar,
} from "@mui/material";

import NotificationsIcon from "@mui/icons-material/Notifications";
import WbSunnyOutlinedIcon from "@mui/icons-material/WbSunnyOutlined";

import { useNavigate, Link } from "react-router-dom";

import { clearTokens } from "../../utils/tokenManager";

type Props = {
  farmerName?: string;
  unreadCount?: number;
};

export default function CustomerHeader({
  farmerName = "Farmer",
  unreadCount = 0,
}: Props) {

  const navigate = useNavigate();

  function handleLogout() {

    clearTokens();

    navigate("/login");

  }

  function getGreeting() {

    const hour = new Date().getHours();

    if (hour < 12) return "Good Morning";

    if (hour < 17) return "Good Afternoon";

    return "Good Evening";

  }

  return (

    <AppBar
      position="fixed"
      color="inherit"
      elevation={2}
      sx={{
        width: "calc(100% - 240px)",
        ml: "240px",
        bgcolor: "white",
      }}
    >

      <Toolbar
        sx={{
          py: 1,
          display: "flex",
          justifyContent: "space-between",
        }}
      >

        {/* Left Side */}

        <Box>

          <Typography
            variant="h5"
            fontWeight="bold"
          >
            🌾 AgroNexus Customer Portal
          </Typography>

          <Box
            display="flex"
            alignItems="center"
            gap={1}
            mt={0.5}
          >

            <WbSunnyOutlinedIcon
              fontSize="small"
              color="warning"
            />

            <Typography
              color="text.secondary"
            >
              {getGreeting()},
              <strong> {farmerName}</strong>
            </Typography>

          </Box>

          <Typography
            variant="body2"
            color="text.secondary"
          >
            Manage your crop insurance, claims and reports.
          </Typography>

        </Box>

        {/* Right Side */}

        <Box
          display="flex"
          alignItems="center"
          gap={2}
        >

          <IconButton
            component={Link}
            to="/customer/notifications"
          >

            <Badge
              badgeContent={unreadCount}
              color="error"
            >

              <NotificationsIcon />

            </Badge>

          </IconButton>

          <Avatar
            sx={{
              bgcolor: "primary.main",
              width: 42,
              height: 42,
            }}
          >
            {farmerName.charAt(0)}
          </Avatar>

          <Button
            variant="outlined"
            onClick={handleLogout}
          >
            Logout
          </Button>

        </Box>

      </Toolbar>

    </AppBar>

  );

}