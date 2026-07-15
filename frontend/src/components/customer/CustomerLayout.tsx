// import {
//   Box,
//   Toolbar,
// } from "@mui/material";

// import { Outlet } from "react-router-dom";

// import CustomerSidebar from "./CustomerSidebar";
// import CustomerHeader from "./CustomerHeader";
// import { useEffect, useState } from "react";

// import { getFarmer } from "../../services/farmerApi";
// import { getUnreadNotificationCount } from "../../services/notificationApi";

// const [farmerName, setFarmerName] =
//     useState("");

// const [unreadCount, setUnreadCount] =
//     useState(0);

//     useEffect(() => {

//     async function loadHeader() {

//         const farmer =
//             await getFarmer("farmer-001");

//         setFarmerName(farmer.name);

//         const unread =
//     await getUnreadNotificationCount(
//         "farmer-001"
//     );
//         setUnreadCount(unread.count);

//     }

//     loadHeader();

// }, []);
// export default function CustomerLayout() {

//   return (

//     <Box display="flex">

//       <CustomerSidebar />

//      <CustomerHeader
//     farmerName={farmerName}
//     unreadCount={unreadCount}
// />
//       <Box
//         component="main"
//         sx={{
//           flexGrow: 1,
//           p: 3,
//         }}
//       >

//         <Toolbar />

//         <Outlet />

//       </Box>

//     </Box>

//   );

// }

import {
  Box,
  Toolbar,
} from "@mui/material";

import { Outlet } from "react-router-dom";
import { useEffect, useState } from "react";

import CustomerSidebar from "./CustomerSidebar";
import CustomerHeader from "./CustomerHeader";

import { getFarmer } from "../../services/farmerApi";
import { getUnreadNotificationCount } from "../../services/notificationApi";

export default function CustomerLayout() {

  const [farmerName, setFarmerName] =
    useState("");

  const [unreadCount, setUnreadCount] =
    useState(0);

  useEffect(() => {

    async function loadHeader() {

      const farmer =
        await getFarmer();

      setFarmerName(farmer.name);

      const unread =
        await getUnreadNotificationCount();

      setUnreadCount(unread.count);

    }

    loadHeader();

  }, []);

  return (

    <Box display="flex">

      <CustomerSidebar />

      <CustomerHeader
        farmerName={farmerName}
        unreadCount={unreadCount}
      />

      <Box
        component="main"
        sx={{
          flexGrow: 1,
          p: 3,
        }}
      >

        <Toolbar />

        <Outlet />

      </Box>

    </Box>

  );

}