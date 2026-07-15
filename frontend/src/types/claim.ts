export interface Claim {
  id: string;
  policy_id: string;
  loss_type: string;
  description: string;
  estimated_loss: number;
  status: string;
  created_at: string;
}