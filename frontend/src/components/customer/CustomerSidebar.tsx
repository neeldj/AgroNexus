// import {
//   Drawer,
//   List,
//   ListItemButton,
//   ListItemIcon,
//   ListItemText,
//   Toolbar,
//   Typography,
// } from "@mui/material";

// import DashboardIcon from "@mui/icons-material/Dashboard";
// import DescriptionIcon from "@mui/icons-material/Description";
// import AssignmentIcon from "@mui/icons-material/Assignment";
// import AssessmentIcon from "@mui/icons-material/Assessment";
// import NotificationsIcon from "@mui/icons-material/Notifications";
// import PersonIcon from "@mui/icons-material/Person";

// import { Link, useLocation } from "react-router-dom";

// const drawerWidth = 240;

// const menuItems = [
//   {
//     text: "Dashboard",
//     icon: <DashboardIcon />,
//     path: "/customer/dashboard",
//   },
//   {
//     text: "Policies",
//     icon: <DescriptionIcon />,
//     path: "/customer/policies",
//   },
//   {
//     text: "Claims",
//     icon: <AssignmentIcon />,
//     path: "/customer/claims",
//   },
//   {
//     text: "Reports",
//     icon: <AssessmentIcon />,
//     path: "/customer/reports",
//   },
//   {
//     text: "Notifications",
//     icon: <NotificationsIcon />,
//     path: "/customer/notifications",
//   },
//   {
//     text: "Profile",
//     icon: <PersonIcon />,
//     path: "/customer/profile",
//   },
// ];

// export default function CustomerSidebar() {

//   const location = useLocation();

//   return (

//     <Drawer
//       variant="permanent"
//       sx={{
//         width: drawerWidth,
//         flexShrink: 0,

//         "& .MuiDrawer-paper": {
//           width: drawerWidth,
//           boxSizing: "border-box",
//         },
//       }}
//     >

//       <Toolbar>

//         <Typography
//           variant="h6"
//           fontWeight="bold"
//         >
//           AgroNexus
//         </Typography>

//       </Toolbar>

//       <List>

//         {menuItems.map((item) => (

//           <ListItemButton
//             key={item.text}
//             component={Link}
//             to={item.path}
//             selected={
//               location.pathname === item.path
//             }
//           >

//             <ListItemIcon>

//               {item.icon}

//             </ListItemIcon>

//             <ListItemText
//               primary={item.text}
//             />

//           </ListItemButton>

//         ))}

//       </List>

//     </Drawer>

//   );

// }
import {
  Drawer,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Toolbar,
  Typography,
  Box,
  Divider,
} from "@mui/material";

import DashboardIcon from "@mui/icons-material/Dashboard";
import DescriptionIcon from "@mui/icons-material/Description";
import AssignmentIcon from "@mui/icons-material/Assignment";
import AssessmentIcon from "@mui/icons-material/Assessment";
import NotificationsIcon from "@mui/icons-material/Notifications";
import PersonIcon from "@mui/icons-material/Person";
import AgricultureIcon from "@mui/icons-material/Agriculture";

import { Link, useLocation } from "react-router-dom";

const drawerWidth = 240;

const menuItems = [
  {
    text: "Dashboard",
    icon: <DashboardIcon />,
    path: "/customer/dashboard",
  },
  {
    text: "Policies",
    icon: <DescriptionIcon />,
    path: "/customer/policies",
  },
  {
    text: "Claims",
    icon: <AssignmentIcon />,
    path: "/customer/claims",
  },
  {
    text: "Reports",
    icon: <AssessmentIcon />,
    path: "/customer/reports",
  },
  {
    text: "Notifications",
    icon: <NotificationsIcon />,
    path: "/customer/notifications",
  },
  {
    text: "Profile",
    icon: <PersonIcon />,
    path: "/customer/profile",
  },
];

export default function CustomerSidebar() {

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
          borderRight: "1px solid #E5E7EB",
          bgcolor: "#fafafa",
        },
      }}
    >

      <Toolbar>

        <Box
          display="flex"
          alignItems="center"
          gap={1.5}
        >

          <AgricultureIcon
            color="success"
            sx={{ fontSize: 34 }}
          />

          <Box>

            <Typography
              fontWeight="bold"
              fontSize={20}
            >
              AgroNexus
            </Typography>

            <Typography
              variant="caption"
              color="text.secondary"
            >
              Customer Portal
            </Typography>

          </Box>

        </Box>

      </Toolbar>

      <Divider />

      <List sx={{ px: 1.5, mt: 2 }}>

        {menuItems.map((item) => {

          const selected =
            location.pathname === item.path;

          return (

            <ListItemButton
              key={item.text}
              component={Link}
              to={item.path}
              sx={{
                borderRadius: 3,
                mb: 1,
                py: 1.2,

                bgcolor: selected
                  ? "primary.main"
                  : "transparent",

                color: selected
                  ? "white"
                  : "text.primary",

                "& .MuiListItemIcon-root": {
                  color: selected
                    ? "white"
                    : "text.secondary",
                },

                "&:hover": {
                  bgcolor: selected
                    ? "primary.dark"
                    : "#E3F2FD",
                },
              }}
            >

              <ListItemIcon>

                {item.icon}

              </ListItemIcon>

              <ListItemText
                primary={item.text}
              />

            </ListItemButton>

          );

        })}

      </List>

      <Box sx={{ flexGrow: 1 }} />

      <Divider />

      <Box
        sx={{
          p: 2,
        }}
      >

        <Typography
          fontWeight="bold"
          fontSize={14}
        >
          Need Help?
        </Typography>

        <Typography
          variant="body2"
          color="text.secondary"
        >
          Contact Insurance Support
        </Typography>

        <Typography
          mt={3}
          variant="caption"
          color="text.secondary"
        >
          Version 1.0
        </Typography>

      </Box>

    </Drawer>

  );

}