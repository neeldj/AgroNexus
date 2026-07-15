// import {
//   Box,
//   Typography,
//   Grid,
//   Card,
//   CardContent,
//   Button,
//   Chip,
// } from "@mui/material";

// import AssessmentIcon from "@mui/icons-material/Assessment";
// import DownloadIcon from "@mui/icons-material/Download";

// import {
//   useEffect,
//   useState,
// } from "react";

// import { getReports } from "../../services/reportApi";

// export default function ReportsPage() {

//   const farmerId = "farmer-001";

//   const [reports, setReports] =
//     useState<any[]>([]);

//   useEffect(() => {

//     async function loadReports() {

//       const data =
//         await getReports(farmerId);

//       setReports(data ?? []);

//     }

//     loadReports();

//   }, []);

//   return (

//     <>

//       <Box mb={4}>

//         <Typography
//           variant="h4"
//           fontWeight="bold"
//         >
//           My Reports
//         </Typography>

//         <Typography color="text.secondary">
//           View and download all reports generated for your farm and insurance policies.
//         </Typography>

//       </Box>

//       <Grid container spacing={3}>

//         {reports.length === 0 ? (

//           <Grid item xs={12}>

//             <Typography color="text.secondary">
//               No reports available.
//             </Typography>

//           </Grid>

//         ) : (

//           reports.map((report: any) => (

//             <Grid
//               item
//               xs={12}
//               md={6}
//               key={report.id}
//             >

//               <Card
//                 sx={{
//                   borderRadius: 3,
//                   transition: ".25s",

//                   "&:hover": {
//                     transform: "translateY(-4px)",
//                     boxShadow: 6,
//                   },
//                 }}
//               >

//                 <CardContent>

//                   <Box
//                     display="flex"
//                     justifyContent="space-between"
//                     alignItems="center"
//                     mb={2}
//                   >

//                     <AssessmentIcon
//                       color="primary"
//                       sx={{ fontSize: 36 }}
//                     />

//                     <Chip
//                       label={report.report_type}
//                       color="primary"
//                     />

//                   </Box>

//                   <Typography
//                     variant="h6"
//                     gutterBottom
//                   >
//                     {report.title}
//                   </Typography>

//                   <Typography
//                     color="text.secondary"
//                     gutterBottom
//                   >
//                     {report.description}
//                   </Typography>

//                   <Typography variant="body2">
//                     Generated:
//                     {" "}
//                     {new Date(
//                       report.created_at
//                     ).toLocaleDateString()}
//                   </Typography>

//                   <Button
//                     sx={{ mt: 3 }}
//                     variant="contained"
//                     startIcon={<DownloadIcon />}
//                     fullWidth
//                   >
//                     Download Report
//                   </Button>

//                 </CardContent>

//               </Card>

//             </Grid>

//           ))

//         )}

//       </Grid>

//     </>

//   );

// }

import {
  Box,
  Typography,
  Grid,
  Card,
  CardContent,
  Button,
  Chip,
} from "@mui/material";

import AssessmentIcon from "@mui/icons-material/Assessment";
import DownloadIcon from "@mui/icons-material/Download";
import {
  
  downloadReport,
} from "../../services/reportApi";
import {
  useEffect,
  useState,
} from "react";

import { getReports } from "../../services/reportApi";

export default function ReportsPage() {

  const farmerId = "farmer-001";

  const [reports, setReports] =
    useState<any[]>([]);

  useEffect(() => {

    async function loadReports() {

      const data =
        await getReports();

      setReports(data ?? []);

    }

    loadReports();

  }, []);

  return (

    <>

      <Box mb={4}>

        <Typography
          variant="h4"
          fontWeight="bold"
        >
          My Reports
        </Typography>

        <Typography color="text.secondary">
          View and download reports generated for your farm.
        </Typography>

      </Box>

      <Grid container spacing={3}>

        {reports.length === 0 ? (

          <Grid item xs={12}>

            <Typography color="text.secondary">
              No reports available.
            </Typography>

          </Grid>

        ) : (

          reports.map((report) => (

            <Grid
              item
              xs={12}
              md={6}
              key={report.id}
            >

              <Card
                sx={{
                  borderRadius: 3,
                  transition: ".25s",

                  "&:hover": {
                    transform: "translateY(-5px)",
                    boxShadow: 6,
                  },
                }}
              >

                <CardContent>

                  <Box
                    display="flex"
                    justifyContent="space-between"
                    alignItems="center"
                    mb={2}
                  >

                    <AssessmentIcon
                      color="primary"
                      sx={{ fontSize: 40 }}
                    />

                    <Chip
                      label="Generated"
                      color="success"
                    />

                  </Box>

                  <Typography
                    variant="h6"
                    gutterBottom
                  >
                    Land Report
                  </Typography>

                  <Typography color="text.secondary">

                    Plot ID:
                    {" "}
                    {report.land_plot_id}

                  </Typography>

                  <Typography color="text.secondary">

                    Generated By:
                    {" "}
                    {report.generated_by}

                  </Typography>

                  <Typography color="text.secondary">

                    Created:
                    {" "}
                    {new Date(
                      report.created_at
                    ).toLocaleDateString()}

                  </Typography>

                  {/* <Button
                    fullWidth
                    variant="contained"
                    startIcon={<DownloadIcon />}
                    sx={{ mt: 3 }}
                  >
                    Download Report
                  </Button> */}
                  <Button
  fullWidth
  variant="contained"
  startIcon={<DownloadIcon />}
  sx={{ mt: 3 }}
  onClick={() =>
    downloadReport(report.file_path)
  }
>
  Download Report
</Button>

                </CardContent>

              </Card>

            </Grid>

          ))

        )}

      </Grid>

    </>

  );

}