// import {
//   Card,
//   CardContent,
//   Typography,
//   Button,
//   Stack,
// } from "@mui/material";

// interface Props {
//   policy: any;
//   onView: () => void;
// }

// export default function PolicyCard({
//   policy,
//   onView,
// }: Props) {

//   return (

//     <Card sx={{ mb: 2 }}>

//       <CardContent>

//         <Stack spacing={1}>

//           <Typography variant="h6">
//             {policy.policy_number}
//           </Typography>

//           <Typography>
//             Crop :
//             {" "}
//             {policy.crop_type}
//           </Typography>

//           <Typography>
//             Plan :
//             {" "}
//             {policy.plan_type}
//           </Typography>

//           <Typography>
//             Coverage :
//             {" "}
//             ₹{policy.coverage_amount}
//           </Typography>

//           <Typography>
//             Premium :
//             {" "}
//             ₹{policy.premium_amount}
//           </Typography>

//           <Typography>
//             Status :
//             {" "}
//             {policy.status}
//           </Typography>

//           <Button
//             variant="contained"
//             onClick={onView}
//           >
//             View Details
//           </Button>

//         </Stack>

//       </CardContent>

//     </Card>
//   );
// }

import {
  Card,
  CardContent,
  Typography,
  Button,
  Stack,
  Grid,
  Chip,
  Divider,
  Box,
} from "@mui/material";

import AgricultureIcon from "@mui/icons-material/Agriculture";
import VerifiedUserIcon from "@mui/icons-material/VerifiedUser";

interface Props {
  policy: any;
  onView: () => void;
}

export default function PolicyCard({
  policy,
  onView,
}: Props) {

  return (

    <Card
      sx={{
        mb: 3,
        borderRadius: 3,
        transition: ".25s",

        "&:hover": {
          transform: "translateY(-4px)",
          boxShadow: 6,
        },
      }}
    >

      <CardContent>

        {/* Header */}

        <Stack
          direction="row"
          justifyContent="space-between"
          alignItems="center"
        >

          <Box>

            <Typography
              variant="h6"
              fontWeight="bold"
            >
              {policy.policy_number}
            </Typography>

            <Typography
              color="text.secondary"
            >
              Policy ID: {policy.id}
            </Typography>

          </Box>

          <Chip
            icon={<VerifiedUserIcon />}
            label={policy.status}
            color={
              policy.status === "Accepted"
                ? "success"
                : "warning"
            }
          />

        </Stack>

        <Divider sx={{ my: 2 }} />

        {/* Crop */}

        <Stack
          direction="row"
          spacing={1}
          alignItems="center"
          mb={2}
        >

          <AgricultureIcon
            color="success"
          />

          <Typography
            variant="h6"
          >
            {policy.crop_type}
          </Typography>

        </Stack>

        {/* Information */}

        <Grid
          container
          spacing={2}
        >

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              Plan
            </Typography>

            <Typography fontWeight="bold">
              {policy.plan_type}
            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              Coverage Level
            </Typography>

            <Typography fontWeight="bold">
              {policy.coverage_level}
            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              Coverage Amount
            </Typography>

            <Typography
              fontWeight="bold"
              color="primary"
            >
              ₹{policy.coverage_amount.toLocaleString()}
            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              Premium
            </Typography>

            <Typography
              fontWeight="bold"
            >
              ₹{policy.premium_amount.toLocaleString()}
            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              Start Date
            </Typography>

            <Typography>

              {new Date(
                policy.start_date
              ).toLocaleDateString()}

            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography
              color="text.secondary"
            >
              End Date
            </Typography>

            <Typography>

              {new Date(
                policy.end_date
              ).toLocaleDateString()}

            </Typography>

          </Grid>

          <Grid item xs={12}>

            <Typography
              color="text.secondary"
            >
              Land Plot
            </Typography>

            <Typography>
              {policy.land_plot_id}
            </Typography>

          </Grid>

        </Grid>

        <Divider sx={{ my: 2 }} />

        <Button
          fullWidth
          variant="contained"
          onClick={onView}
        >
          View Policy Details
        </Button>

      </CardContent>

    </Card>

  );

}