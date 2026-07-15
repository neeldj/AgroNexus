
import {
  Button,
  Stack,
  Card,
  CardContent,
  Grid,
  Typography,
  Divider,
  List,
  ListItem,
  Chip,
  Box,
  ListItemText,
} from "@mui/material";
import { Link, useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";

import { getPolicies } from "../../services/policyApi";
import { getClaims } from "../../services/ClaimApi";
import { getReports } from "../../services/reportApi";
import { getUnreadCount } from "../../services/notificationApi";
import {
  getNotifications,

} from "../../services/notificationApi";

import DescriptionIcon from "@mui/icons-material/Description";
import AssignmentIcon from "@mui/icons-material/Assignment";
import AssessmentIcon from "@mui/icons-material/Assessment";
import NotificationsIcon from "@mui/icons-material/Notifications";
import AddCircleOutlineIcon from "@mui/icons-material/AddCircleOutline";
import UpdateIcon from "@mui/icons-material/Update";

export default function CustomerDashboard() {
  const navigate = useNavigate();

  const farmerId = "farmer-001";

  const [policies, setPolicies] = useState<any[]>([]);
  const [claims, setClaims] = useState<any[]>([]);
  const [reports, setReports] = useState<any[]>([]);
  const [notifications, setNotifications] =
    useState<any[]>([]);
  const [notificationCount, setNotificationCount] =
    useState(0);

  useEffect(() => {

    async function load() {

      setPolicies(
        await getPolicies()
      );

      setClaims(
        await getClaims()
      );

      setReports(
        await getReports()
      );
      setNotifications(
        await getNotifications()
      );
      setNotificationCount(
        await getUnreadCount()
      );

    }

    load();

  }, []);

  return (

    <>

      <Box display="flex" justifyContent="space-between" alignItems="center" mb={3}>
        <Typography
          variant="h4"
          sx={{ fontWeight: 'bold' }}
        >
          Here's your insurance overview.
        </Typography>

        <Stack direction="row" spacing={2}>
          <Button
            variant="contained"
            color="primary"
            startIcon={<AddCircleOutlineIcon />}
            onClick={() => navigate("/customer/claims/new")}
            sx={{
              borderRadius: "8px",
              textTransform: "none",
              fontWeight: 600,
            }}
          >
            Raise a Claim
          </Button>
          <Button
            variant="outlined"
            color="primary"
            startIcon={<UpdateIcon />}
            onClick={() => navigate("/customer/policies")}
            sx={{
              borderRadius: "8px",
              textTransform: "none",
              fontWeight: 600,
            }}
          >
            Request Policy Change
          </Button>
        </Stack>
      </Box>

      <Grid
        container
        spacing={3}
      >

        {/* Policies */}

        <Grid item xs={12} md={3}>

          <Card
            component={Link}
            to="/customer/policies"
            sx={{
              textDecoration: "none",
              cursor: "pointer",
              height: "100%",
              transition: "0.3s",

              "&:hover": {
                transform: "translateY(-5px)",
                boxShadow: 6,
              },
            }}
          >

            {/* <CardContent>

              <Typography variant="h6">
                Policies
              </Typography>

              <Typography variant="h4">
                {policies.length}
              </Typography>

            </CardContent> */}
            <CardContent>

    <DescriptionIcon
        sx={{
            fontSize: 40,
            color: "primary.main",
            float: "right",
        }}
    />

    <Typography
        variant="h6"
        color="text.secondary"
    >
        Policies
    </Typography>

    <Typography
        variant="h3"
        fontWeight="bold"
    >
        {policies.length}
    </Typography>

    <Typography
        variant="body2"
        color="text.secondary"
    >
        Active Policies
    </Typography>

</CardContent>

          </Card>

        </Grid>

        {/* Claims */}

        <Grid item xs={12} md={3}>

          <Card
            component={Link}
            to="/customer/claims"
            sx={{
              textDecoration: "none",
              cursor: "pointer",
              height: "100%",
              transition: "0.3s",

              "&:hover": {
                transform: "translateY(-5px)",
                boxShadow: 6,
              },
            }}
          >

           
            <CardContent>

    <AssignmentIcon
        sx={{
            fontSize: 40,
            color: "success.main",
            float: "right",
        }}
    />

    <Typography
        variant="h6"
        color="text.secondary"
    >
        Claims
    </Typography>

    <Typography
        variant="h3"
        fontWeight="bold"
    >
        {claims.length}
    </Typography>

    <Typography
        variant="body2"
        color="text.secondary"
    >
        Claims Submitted
    </Typography>

</CardContent>

          </Card>

        </Grid>

        {/* Reports */}

        <Grid item xs={12} md={3}>

          <Card
            component={Link}
            to="/customer/reports"
            sx={{
              textDecoration: "none",
              cursor: "pointer",
              height: "100%",
              transition: "0.3s",

              "&:hover": {
                transform: "translateY(-5px)",
                boxShadow: 6,
              },
            }}
          >

            {/* <CardContent>

              <Typography variant="h6">
                Reports
              </Typography>

              <Typography variant="h4">
                {reports.length}
              </Typography>

            </CardContent> */}
            <CardContent>

    <AssessmentIcon
        sx={{
            fontSize: 40,
            color: "warning.main",
            float: "right",
        }}
    />

    <Typography
        variant="h6"
        color="text.secondary"
    >
        Reports
    </Typography>

    <Typography
        variant="h3"
        fontWeight="bold"
    >
        {reports.length}
    </Typography>

    <Typography
        variant="body2"
        color="text.secondary"
    >
        Available Reports
    </Typography>

</CardContent>

          </Card>

        </Grid>

        {/* Notifications */}

        <Grid item xs={12} md={3}>

          <Card
            component={Link}
            to="/customer/notifications"
            sx={{
              textDecoration: "none",
              cursor: "pointer",
              height: "100%",
              transition: "0.3s",

              "&:hover": {
                transform: "translateY(-5px)",
                boxShadow: 6,
              },
            }}
          >

            {/* <CardContent>

              <Typography variant="h6">
                Notifications
              </Typography>

              <Typography variant="h4">
                {notificationCount}
              </Typography>

            </CardContent> */}
            <CardContent>

    <NotificationsIcon
        sx={{
            fontSize: 40,
            color: "error.main",
            float: "right",
        }}
    />

    <Typography
        variant="h6"
        color="text.secondary"
    >
        Notifications
    </Typography>

    <Typography
        variant="h3"
        fontWeight="bold"
    >
        {notificationCount}
    </Typography>

    <Typography
        variant="body2"
        color="text.secondary"
    >
        Unread Messages
    </Typography>

</CardContent>

          </Card>

        </Grid>

      </Grid>
      
      <Divider sx={{ my: 5 }} />

      <Grid container spacing={3}>

        {/* Recent Claims */}

        <Grid item xs={12} md={6}>

          <Card>

            <CardContent>

              <Typography
                variant="h6"
                gutterBottom
              >
                Recent Claims
              </Typography>

              <List>

                {claims.length === 0 ? (

                  <ListItem>

                    <ListItemText
                      primary="No claims yet"
                    />

                  </ListItem>

                ) : (

                  claims
                    .slice(0, 3)
                    .map((claim: any) => (

                      <ListItem
                        key={claim.id}
                        component={Link}
                        to={`/customer/claims/${claim.id}`}
                        sx={{
                          textDecoration: "none",
                          color: "inherit",
                        }}
                      >

                        <ListItemText
                          primary={claim.loss_type}
                          secondary={
                            `Status: ${claim.status}`
                          }
                        />

                      </ListItem>

                    ))

                )}

              </List>

            </CardContent>

          </Card>

        </Grid>

        {/* Recent Notifications */}

        <Grid item xs={12} md={6}>

          <Card>

            <CardContent>

              <Typography
                variant="h6"
                gutterBottom
              >
                Recent Notifications
              </Typography>

              <List>

                {notifications.length === 0 ? (

                  <ListItem>

                    <ListItemText
                      primary="No notifications"
                    />

                  </ListItem>

                ) : (

                  notifications
                    .slice(0, 3)
                    .map((notification: any) => (

                      <ListItem
                        key={notification.id}
                        component={Link}
                        to="/customer/notifications"
                        sx={{
                          textDecoration: "none",
                          color: "inherit",
                        }}
                      >

                        <ListItemText
                          primary={notification.title}
                          secondary={
                            notification.created_at
                          }
                        />

                      </ListItem>

                    ))

                )}

              </List>

            </CardContent>

          </Card>

        </Grid>

      </Grid>

    </>

  );

}