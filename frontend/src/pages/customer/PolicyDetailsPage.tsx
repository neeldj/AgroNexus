import {
  Alert,
  Card,
  CardContent,
  Typography,
  Grid,
  Divider,
  Button,
  Stack,
} from "@mui/material";

import { useEffect, useState } from "react";

import { useParams } from "react-router-dom";

import {
  getPolicy,
  createPolicyChangeRequest,
  createPolicyCancellationRequest,
} from "../../services/policyApi";

import PolicyChangeDialog
from "../../components/customer/PolicyChangeDialog";

import PolicyCancellationDialog
from "../../components/customer/PolicyCancellationDialog";

export default function PolicyDetailsPage() {

  const { id } = useParams();

  const [policy, setPolicy] =
    useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [changeOpen, setChangeOpen] =
    useState(false);

  const [cancelOpen, setCancelOpen] =
    useState(false);

  useEffect(() => {

    async function load() {

      if (!id) return;

      try {
        setLoading(true);
        setError(null);
        const data = await getPolicy(id);
        setPolicy(data);
      } catch (err) {
        setError("Unable to load policy details.");
      } finally {
        setLoading(false);
      }

    }

    load();

  }, [id]);

  if (loading) {
    return <Typography>Loading...</Typography>;
  }

  if (error) {
    return <Alert severity="error">{error}</Alert>;
  }

  if (!policy) {
    return <Typography>No policy found.</Typography>;
  }

  async function handleChange(
    data: any
  ) {
    try {
      await createPolicyChangeRequest(
        id!,
        data
      );

      setChangeOpen(false);
      setError(null);
      alert("Change request submitted");
    } catch (err) {
      setError("Unable to submit change request.");
    }

  }

  async function handleCancel(
    reason: string
  ) {
    try {
      await createPolicyCancellationRequest(
        id!,
        { reason }
      );

      setCancelOpen(false);
      setError(null);
      alert("Cancellation request submitted");
    } catch (err) {
      setError("Unable to submit cancellation request.");
    }

  }

  return (

    <>

      <Card>

        <CardContent>

          <Typography
            variant="h4"
            gutterBottom
          >
            Policy Details
          </Typography>

          <Divider sx={{ mb: 3 }} />

          <Grid container spacing={3}>

            <Grid item xs={12} md={6}>

              <Stack spacing={1}>

                <Typography><strong>Policy Number:</strong> {policy.policy_number}</Typography>

                <Typography><strong>Status:</strong> {policy.status}</Typography>

                <Typography><strong>Crop:</strong> {policy.crop_type}</Typography>

                <Typography><strong>Plan:</strong> {policy.plan_type}</Typography>

                <Typography><strong>Coverage:</strong> ₹{policy.coverage_amount}</Typography>

                <Typography><strong>Premium:</strong> ₹{policy.premium_amount}</Typography>

              </Stack>

            </Grid>

            <Grid item xs={12} md={6}>

              <Stack spacing={1}>

                <Typography><strong>Start Date:</strong> {policy.start_date}</Typography>

                <Typography><strong>End Date:</strong> {policy.end_date}</Typography>

                <Typography><strong>Land Plot:</strong> {policy.land_plot_id}</Typography>

              </Stack>

            </Grid>

          </Grid>

          <Divider sx={{ my: 4 }} />

          <Stack
            direction="row"
            spacing={2}
          >

            <Button
              variant="contained"
              onClick={() =>
                setChangeOpen(true)
              }
            >
              Request Change
            </Button>

            <Button
              color="error"
              variant="outlined"
              onClick={() =>
                setCancelOpen(true)
              }
            >
              Request Cancellation
            </Button>

          </Stack>

        </CardContent>

      </Card>

      <PolicyChangeDialog
        open={changeOpen}
        onClose={() =>
          setChangeOpen(false)
        }
        onSubmit={handleChange}
      />

      <PolicyCancellationDialog
        open={cancelOpen}
        onClose={() =>
          setCancelOpen(false)
        }
        onSubmit={handleCancel}
      />

    </>

  );

}