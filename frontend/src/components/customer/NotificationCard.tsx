import {
  Card,
  CardContent,
  Typography,
  Button,
  Chip,
} from "@mui/material";

type Props = {
  notification: any;
  onRead: (id: string) => void;
};

export default function NotificationCard({
  notification,
  onRead,
}: Props) {

  return (

    <Card>

      <CardContent>

        <Typography variant="h6">
          {notification.title}
        </Typography>

        <Typography sx={{ mt: 1 }}>
          {notification.message}
        </Typography>

        <Typography
          variant="body2"
          color="text.secondary"
          sx={{ mt: 2 }}
        >
          {new Date(
            notification.created_at
          ).toLocaleString()}
        </Typography>

        <Chip
          sx={{ mt: 2 }}
          color={
            notification.is_read
              ? "success"
              : "warning"
          }
          label={
            notification.is_read
              ? "Read"
              : "Unread"
          }
        />

        {!notification.is_read && (

          <Button
            sx={{ ml: 2 }}
            variant="contained"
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