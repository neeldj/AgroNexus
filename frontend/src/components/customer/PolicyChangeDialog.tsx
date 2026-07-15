import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
  MenuItem,
  Stack,
} from "@mui/material";

import { useState } from "react";

type Props = {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: any) => void;
};

export default function PolicyChangeDialog({
  open,
  onClose,
  onSubmit,
}: Props) {

  const [fieldName, setFieldName] =
    useState("");

  const [currentValue, setCurrentValue] =
    useState("");

  const [requestedValue, setRequestedValue] =
    useState("");

  const [reason, setReason] =
    useState("");

  return (

    <Dialog
      open={open}
      onClose={onClose}
      maxWidth="sm"
      fullWidth
    >

      <DialogTitle>
        Request Policy Change
      </DialogTitle>

      <DialogContent>

        <Stack spacing={2} mt={1}>

          <TextField
            select
            label="Field"
            value={fieldName}
            onChange={(e) =>
              setFieldName(e.target.value)
            }
          >

            <MenuItem value="coverage_amount">
              Coverage Amount
            </MenuItem>

            <MenuItem value="crop_type">
              Crop Type
            </MenuItem>

            <MenuItem value="plan_type">
              Plan Type
            </MenuItem>

          </TextField>

          <TextField
            label="Current Value"
            value={currentValue}
            onChange={(e) =>
              setCurrentValue(e.target.value)
            }
          />

          <TextField
            label="Requested Value"
            value={requestedValue}
            onChange={(e) =>
              setRequestedValue(e.target.value)
            }
          />

          <TextField
            multiline
            rows={3}
            label="Reason"
            value={reason}
            onChange={(e) =>
              setReason(e.target.value)
            }
          />

        </Stack>

      </DialogContent>

      <DialogActions>

        <Button onClick={onClose}>
          Cancel
        </Button>

        <Button
          variant="contained"
          onClick={() => {

            onSubmit({
              field_name: fieldName,
              current_value: currentValue,
              requested_value: requestedValue,
              reason,
            });

          }}
        >
          Submit
        </Button>

      </DialogActions>

    </Dialog>

  );

}