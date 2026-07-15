import {
  Box,
  Button,
  Card,
  CardContent,
  TextField,
  Typography,
} from "@mui/material";

type Props = {
  farmer: any;
  onChange: (e: any) => void;
  onSubmit: () => void;
};

export default function ProfileForm({
  farmer,
  onChange,
  onSubmit,
}: Props) {

  return (

    <Card>

      <CardContent>

        <Typography
          variant="h5"
          gutterBottom
        >
          Farmer Profile
        </Typography>

        <Box
          display="flex"
          flexDirection="column"
          gap={2}
        >

          <TextField
            label="Name"
            name="name"
            value={farmer.name}
            onChange={onChange}
          />

          <TextField
            label="Phone"
            name="phone"
            value={farmer.phone}
            onChange={onChange}
          />

          <TextField
            label="Email"
            name="email"
            value={farmer.email}
            onChange={onChange}
          />

          <TextField
            label="Village"
            name="village"
            value={farmer.village}
            onChange={onChange}
          />

          <Button
            variant="contained"
            onClick={onSubmit}
          >
            Request Profile Update
          </Button>

        </Box>

      </CardContent>

    </Card>

  );

}