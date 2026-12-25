export interface BudgetItem {
  id: number;
  key: string;
  name: string;
  category_id: number;
  recurring: boolean;
  is_fallback: boolean;
}
