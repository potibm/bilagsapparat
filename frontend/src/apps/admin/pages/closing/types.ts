// Types of the closing page (GET /api/admin/events/:id/closing).

export type IncomeKind = "presale" | "card" | "cash" | "sponsor" | "other";

export const incomeKinds: IncomeKind[] = [
  "presale",
  "card",
  "cash",
  "sponsor",
  "other",
];

export interface IncomeSource {
  id: number;
  event_id: number;
  kind: IncomeKind;
  name: string;
  date: string | null;
  count: number;
  gross_amount: number;
  tax_rate_bp: number;
  fees: number;
  notes: string;
  importer: string;
  fee_expense_id: number | null;
}

export type IncomeSourceInput = Omit<
  IncomeSource,
  "id" | "importer" | "fee_expense_id"
>;

export interface CashRegister {
  opening_balance: number;
  counts: Record<string, number> | null;
  counted_at: string | null;
  counted_by: string;
  counted_total: number;
}

export interface CashHandover {
  id: number;
  event_id: number;
  shift: string;
  handed_at: string | null;
  amount: number;
  received_by: string;
  shift_lead: string;
  confirmed: boolean;
  notes: string;
}

export type CashHandoverInput = Omit<CashHandover, "id">;

export interface ClosingSummary {
  income_by_kind: Record<string, number>;
  income_gross: number;
  income_vat: number;
  income_net: number;
  income: number;
  expenses: number;
  surplus: number;
  expenses_vat: number;
  fees: number;
  cash_opening: number;
  cash_counted: number;
  register_income: number;
  handovers: number;
  open_transfers: number;
  open_transfer_sum: number;
  unreviewed: number;
  has_income: boolean;
  control_figures: Record<string, number>;
}

export interface CheckTerm {
  key: string;
  amount: number;
}

export interface CheckResult {
  key: string;
  left: CheckTerm[];
  right: CheckTerm[];
  left_sum: number;
  right_sum: number;
  difference: number;
  difference_percent: number | null;
  tolerance_percent: number;
  ok: boolean;
  available: boolean;
}

export interface PreviousEvent {
  id: number;
  name: string;
  year: number;
  income: number;
  expenses: number;
  surplus: number;
  has_income: boolean;
  allocations: Record<string, number> | null;
  legacy: boolean;
}

export interface Closing {
  event: {
    id: number;
    name: string;
    year: number;
    status: string;
    allocations: Record<string, number> | null;
    decided_at: string | null;
    decided_by: string | null;
  };
  modules: { cash_register: boolean; surplus_allocation: boolean };
  amount_basis: "net" | "gross";
  denominations: number[];
  pots: string[];
  importers: { presale: string };
  income_sources: IncomeSource[];
  cash_register: CashRegister | null;
  handovers: CashHandover[];
  summary: ClosingSummary;
  checks: CheckResult[];
  previous: PreviousEvent[];
}

export interface PresaleImportResult {
  rows: number;
  sources: number;
  fees_booked: boolean;
}

// Pot keys are snake_case ("prize_money"); shown as "Prize money".
export const humanize = (key: string) =>
  key.charAt(0).toUpperCase() + key.slice(1).replaceAll("_", " ");
