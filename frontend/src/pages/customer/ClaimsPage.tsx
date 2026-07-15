
// import {
//   Grid
// } from "@mui/material";

// import {
//   useEffect,
//   useState,
// } from "react";

// import ClaimCard from "../../components/customer/ClaimCard";
// import { Button, Stack,Container } from "@mui/material";
// import { Link } from "react-router-dom";

// import {
//   getClaims,
//   withdrawClaim,
// } from "../../services/ClaimApi";

// export default function ClaimsPage() {

//   const farmerId = "farmer-001";

//   const [claims, setClaims] = useState([]);

//   async function loadClaims() {

//     const data =
//       await getClaims(farmerId);

//     setClaims(data);

//   }

//   useEffect(() => {

//     loadClaims();

//   }, []);

//   async function handleWithdraw(
//     id: string
//   ) {

//     await withdrawClaim(id);

//     loadClaims();

//   }

//  return (

//   <>
//     <Button
//       variant="contained"
//       component={Link}
//       to="/customer/claims/new"
//       sx={{ mb: 3 }}
//     >
//       Create Claim
//     </Button>

//     {/* <Grid container spacing={2}> */}
//     <Stack spacing={3}>
// {claims.map((claim: any) => (

//         // <Grid
//         //   item
//         //   xs={12}
//         //   md={6}
//         //   key={claim.id}
//         // >
//         //   <ClaimCard
//         //     claim={claim}
//         //     onWithdraw={handleWithdraw}
//         //   />
//         // </Grid>
//         <ClaimCard
//     key={claim.id}
//     claim={claim}
//     onWithdraw={handleWithdraw}
// />

//       ))}
//     </Stack>

      

//     {/* </></Grid> */}
//   </>

// );
// }

import {
  Button,
  Stack,
  Typography,
  Box,
} from "@mui/material";

import {
  useEffect,
  useState,
} from "react";

import { Link } from "react-router-dom";

import ClaimCard from "../../components/customer/ClaimCard";

import {
  getClaims,
  withdrawClaim,
} from "../../services/ClaimApi";

export default function ClaimsPage() {

  const farmerId = "farmer-001";

  const [claims, setClaims] = useState<any[]>([]);

  async function loadClaims() {

    const data =
      await getClaims();

    setClaims(data);

  }

  useEffect(() => {

    loadClaims();

  }, []);

  async function handleWithdraw(
    id: string
  ) {

    await withdrawClaim(id);

    loadClaims();

  }

  return (

    <>

      <Box
        display="flex"
        justifyContent="space-between"
        alignItems="center"
        mb={4}
      >

        <Box>

          <Typography
            variant="h4"
            fontWeight="bold"
          >
            My Claims
          </Typography>

          <Typography
            color="text.secondary"
          >
            Track all your insurance claims and monitor their progress.
          </Typography>

        </Box>

        <Button
          variant="contained"
          component={Link}
          to="/customer/claims/new"
        >
          Create Claim
        </Button>

      </Box>

      <Stack spacing={3}>

        {claims.length === 0 ? (

          <Typography color="text.secondary">

            No claims submitted yet.

          </Typography>

        ) : (

          claims.map((claim: any) => (

            <ClaimCard
              key={claim.id}
              claim={claim}
              onWithdraw={handleWithdraw}
            />

          ))

        )}

      </Stack>

    </>

  );

}