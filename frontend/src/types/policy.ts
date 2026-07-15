export interface Policy {
  id: string;
  policy_number: string;
  crop_type: string;
  plan_type: string;
  coverage_level: string;
  premium_amount: number;
  coverage_amount: number;
  status: string;
  start_date: string;
  end_date: string;
  land_plot_id: string;
}