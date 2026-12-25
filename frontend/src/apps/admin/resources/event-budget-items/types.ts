export interface EventBudgetItem {
  id: number;
  event_id: number;
  master_budget_item_id: number;
  forecast_amount: number;
  is_complete: boolean;
  actual: number;
  effective: number;
}
