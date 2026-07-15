import {
    Box,
    Button,
    Card,
    CardContent,
    MenuItem,
    TextField,
    Typography,
} from "@mui/material";

import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";

import { createClaim } from "../../services/ClaimApi";
import { getPolicies } from "../../services/policyApi";

export default function CreateClaimPage() {

    const navigate = useNavigate();

    const [claim, setClaim] = useState({
        policy_id: "",
        loss_type: "",
        description: "",
        estimated_loss: 0,
    });
    const [policies, setPolicies] = useState<any[]>([]);
   useEffect(() => {

  async function loadPolicies() {

    const data = await getPolicies();

    setPolicies(data);

  }

  loadPolicies();

}, []);
    const handleChange = (
        e: React.ChangeEvent<HTMLInputElement>
    ) => {
        const { name, value } = e.target;

        setClaim((prev) => ({
            ...prev,
            [name]:
                name === "estimated_loss"
                    ? parseFloat(value)
                    : value,
        }));
    };

   
    const handleSubmit = async () => {
        console.log("Sending:", claim);

        try {
            await createClaim(claim);

            alert("Claim submitted successfully");
            navigate("/customer/claims");
        } catch (err: any) {
            console.log(err.response?.data);
            alert(JSON.stringify(err.response?.data));
        }
    };


    return (

        <Card>

            <CardContent>

                <Typography variant="h5" mb={2}>
                    Create Claim
                </Typography>

                <Box display="flex" flexDirection="column" gap={2}>

                    <TextField
  select
  label="Policy"
  name="policy_id"
  value={claim.policy_id}
  onChange={handleChange}
>

  {policies.map((policy: any) => (

    <MenuItem
      key={policy.id}
      value={policy.id}
    >
      {policy.policy_number}
    </MenuItem>

  ))}

</TextField>

                    <TextField
                        select
                        label="Loss Type"
                        name="loss_type"
                        value={claim.loss_type}
                        onChange={handleChange}
                    >

                        <MenuItem value="Flood">Flood</MenuItem>
                        <MenuItem value="Fire">Fire</MenuItem>
                        <MenuItem value="Drought">Drought</MenuItem>
                        <MenuItem value="Pest">Pest Attack</MenuItem>

                    </TextField>

                    <TextField
                        multiline
                        rows={4}
                        label="Description"
                        name="description"
                        value={claim.description}
                        onChange={handleChange}
                    />

                    <TextField
                        type="number"
                        label="Estimated Loss"
                        name="estimated_loss"
                        value={claim.estimated_loss}
                        onChange={handleChange}
                    />

                    <Button
                        variant="contained"
                        onClick={handleSubmit}
                    >
                        Submit Claim
                    </Button>

                </Box>

            </CardContent>

        </Card>

    );

}