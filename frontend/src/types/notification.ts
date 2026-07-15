export interface Notification {
  id: string;
  farmer_id: string;
  title: string;
  message: string;
  is_read: boolean;
  created_at: string;
}