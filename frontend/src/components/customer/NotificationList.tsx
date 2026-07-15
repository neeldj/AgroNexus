import {
  Card,
  CardContent,
  Typography,
  Button,
  Chip,
  Stack,
} from "@mui/material";

type Props = {
  notification: any;
  onRead: (id: string) => void;
};

export default function NotificationList({
  notification,
  onRead,
}: Props) {

  return (

    <Card sx={{ mb: 2 }}>

      <CardContent>

        <Stack
          direction="row"
          justifyContent="space-between"
        >

          <Typography variant="h6">
            {notification.title}
          </Typography>

          <Chip
            label={
              notification.is_read
                ? "Read"
                : "Unread"
            }
            color={
              notification.is_read
                ? "success"
                : "warning"
            }
          />

        </Stack>

        <Typography sx={{ mt: 1 }}>
          {notification.message}
        </Typography>

        <Typography
          variant="body2"
          color="text.secondary"
          sx={{ mt: 1 }}
        >
          {notification.created_at}
        </Typography>

        {!notification.is_read && (

          <Button
            variant="contained"
            sx={{ mt: 2 }}
            onClick={() =>
              onRead(notification.id)
            }
          >
            Mark as Read
          </Button>

        )}

      </CardContent>

    </Card>

  );

}