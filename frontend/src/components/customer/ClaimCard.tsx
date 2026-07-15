
// import {
//     Card,
//     CardContent,
//     Typography,
//     Button
// } from "@mui/material";
// import { Link } from "react-router-dom";
// type Props = {
//     claim: any;
//     onWithdraw: (id: string) => void;
// };

// export default function ClaimCard({
//     claim,
//     onWithdraw,
// }: Props) {

//     return (
        
//         <Card>

//     <CardContent>

//         <Typography variant="h6">
//             {claim.loss_type}
//         </Typography>

//         <Typography>
//             Estimated Loss: ₹{claim.estimated_loss}
//         </Typography>

//         <Typography>
//             Status: {claim.status}
//         </Typography>

//         <Typography>
//             {claim.created_at}
//         </Typography>

//         <Button
//             component={Link}
//             to={`/customer/claims/${claim.id}`}
//             variant="outlined"
//             sx={{ mt: 2, mr: 2 }}
//         >
//             View Details
//         </Button>

//         {claim.status === "Submitted" && (

//             <Button
//                 color="error"
//                 variant="contained"
//                 sx={{ mt: 2 }}
//                 onClick={() => onWithdraw(claim.id)}
//             >
//                 Withdraw
//             </Button>

//         )}

//     </CardContent>

// </Card>
//     );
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

import WaterDropIcon from "@mui/icons-material/WaterDrop";
import AssignmentIcon from "@mui/icons-material/Assignment";

type Props = {
  claim: any;
  onWithdraw: (id: string) => void;
};

export default function ClaimCard({
  claim,
  onWithdraw,
}: Props) {

  function getChipColor(status: string) {

    switch (status) {

      case "Submitted":
        return "primary";

      case "Approved":
        return "success";

      case "Rejected":
        return "error";

      case "Withdrawn":
        return "default";

      default:
        return "warning";

    }

  }

  return (

    <Card
      sx={{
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
              {claim.loss_type}
            </Typography>

            <Typography
              color="text.secondary"
            >
              Claim ID: {claim.id.slice(0, 8)}
            </Typography>

          </Box>

          <Chip
            icon={<AssignmentIcon />}
            label={claim.status}
            color={getChipColor(claim.status) as any}
          />

        </Stack>

        <Divider sx={{ my: 2 }} />

        <Stack
          direction="row"
          spacing={1}
          alignItems="center"
          mb={2}
        >

          <WaterDropIcon color="primary" />

          <Typography variant="h6">
            {claim.loss_type}
          </Typography>

        </Stack>

        <Grid container spacing={2}>

          <Grid item xs={6}>

            <Typography color="text.secondary">
              Estimated Loss
            </Typography>

            <Typography
              fontWeight="bold"
              color="error.main"
            >
              ₹{claim.estimated_loss.toLocaleString()}
            </Typography>

          </Grid>

          <Grid item xs={6}>

            <Typography color="text.secondary">
              Policy
            </Typography>

            <Typography fontWeight="bold">
              {claim.policy_id}
            </Typography>

          </Grid>

          <Grid item xs={12}>

            <Typography color="text.secondary">
              Submitted On
            </Typography>

            <Typography>
              {new Date(
                claim.created_at
              ).toLocaleDateString()}
            </Typography>

          </Grid>

        </Grid>

        <Divider sx={{ my: 2 }} />

        <Stack spacing={1}>

          <Button
            variant="contained"
            fullWidth
            href={`/customer/claims/${claim.id}`}
          >
            View Details
          </Button>

          {claim.status === "Submitted" && (

            <Button
              fullWidth
              color="error"
              variant="outlined"
              onClick={() => onWithdraw(claim.id)}
            >
              Withdraw Claim
            </Button>

          )}

        </Stack>

      </CardContent>

    </Card>

  );

}