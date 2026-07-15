import {
  Alert,
  CircularProgress,
  Container,
  Typography,
} from "@mui/material";
import { Box,Stack } from "@mui/material";
import { useEffect, useState } from "react";

import { useNavigate } from "react-router-dom";

import PolicyCard from "../../components/customer/PolicyCard";
import { useAuth } from "../../hooks/useAuth";
import { getPolicies } from "../../services/policyApi";
import { getFarmerIdFromUser } from "../../utils/tokenManager";

export default function PoliciesPage() {

  const navigate = useNavigate();
  const { user } = useAuth();
  const farmerId = getFarmerIdFromUser(user);

  const [policies, setPolicies] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {

    async function loadPolicies() {
      try {
        setLoading(true);
        setError(null);
        const data = await getPolicies();
        setPolicies(data);
      } catch (err) {
        setError("Unable to load policies right now.");
      } finally {
        setLoading(false);
      }
    }

    loadPolicies();

  }, [farmerId]);

  return (

    <Container>

      {/* <Typography
        variant="h4"
        sx={{ mb: 3 }}
      >
        My Policies
      </Typography> */}
      <Box mb={4}>

    <Typography
        variant="h4"
        fontWeight="bold"
    >
        My Policies
    </Typography>

    <Typography
        color="text.secondary"
    >
        View your active insurance policies, coverage details and policy status.
    </Typography>

</Box>

      {loading ? (
        <Box display="flex" justifyContent="center" py={4}>
          <CircularProgress />
        </Box>
      ) : error ? (
        <Alert severity="error">{error}</Alert>
      ) : (
        <Stack spacing={2}>
          {policies.map((policy) => (
            <PolicyCard
              key={policy.id}
              policy={policy}
              onView={() => navigate(`/customer/policies/${policy.id}`)}
            />
          ))}
        </Stack>
      )}

    </Container>

  );
}