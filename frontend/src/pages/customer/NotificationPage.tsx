import {
  Grid,
  Typography,
} from "@mui/material";

import {
  useEffect,
  useState,
} from "react";

import NotificationCard from "../../components/customer/NotificationCard";

import {
  getNotifications,
  markNotificationRead,
} from "../../services/notificationApi";

export default function NotificationPage() {

  const farmerId = "farmer-001";

  const [notifications, setNotifications] =
    useState<any[]>([]);

  const loadNotifications = async () => {

    const data =
      await getNotifications(
        
      );

    setNotifications(data);

  };

  useEffect(() => {

    loadNotifications();

  }, []);

  const handleRead = async (
    id: string
  ) => {

    await markNotificationRead(id);

    loadNotifications();

  };

  return (

    <>

      <Typography
        variant="h4"
        gutterBottom
      >
        Notifications
      </Typography>

      <Grid
        container
        spacing={2}
      >

        {notifications.map((n) => (

          <Grid
            item
            xs={12}
            key={n.id}
          >

            <NotificationCard
              notification={n}
              onRead={handleRead}
            />

          </Grid>

        ))}

      </Grid>

    </>

  );

}