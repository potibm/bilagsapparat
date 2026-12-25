export interface Vendor {
  id: number;
  name: string;
  iban: string;
  payee_name: string;
  default_budget_item_id: number | null;
  notes: string;
  expense_count: number;
}
