import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
} from "@mui/material";

import { useState } from "react";

type Props = {
  open: boolean;
  onClose: () => void;
  onSubmit: (reason: string) => void;
};

export default function PolicyCancellationDialog({
  open,
  onClose,
  onSubmit,
}: Props) {

  const [reason, setReason] =
    useState("");

  return (

    <Dialog
      open={open}
      onClose={onClose}
      fullWidth
    >

      <DialogTitle>
        Request Policy Cancellation
      </DialogTitle>

      <DialogContent>

        <TextField
          fullWidth
          multiline
          rows={4}
          label="Reason"
          sx={{ mt: 2 }}
          value={reason}
          onChange={(e) =>
            setReason(e.target.value)
          }
        />

      </DialogContent>

      <DialogActions>

        <Button onClick={onClose}>
          Cancel
        </Button>

        <Button
          variant="contained"
          color="error"
          onClick={() =>
            onSubmit(reason)
          }
        >
          Submit
        </Button>

      </DialogActions>

    </Dialog>

  );

}