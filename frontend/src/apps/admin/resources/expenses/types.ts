import type { DocumentRecord } from "../../providers/dataProvider";

export type PaymentStatus =
  | "invoice_open"
  | "invoice_paid"
  | "paid_by_org"
  | "reimbursement_pending"
  | "reimbursed";

export interface TaxLine {
  id?: number;
  tax_rate_bp: number;
  net_amount: number;
  tax_amount?: number;
}

export interface Expense {
  id: number;
  event_id: number;
  event_budget_item_id: number;
  budget_item_name: string;
  vendor_id: number | null;
  vendor_name: string;
  description: string;
  invoice_number: string;
  date: string | null;
  due_date: string | null;
  gross_amount: number;
  net_amount: number;
  review_status: "submitted" | "reviewed" | "rejected";
  review_note: string;
  reviewed_at: string | null;
  reviewed_by: string;
  payment_status: PaymentStatus;
  payment_method: string;
  paid_at: string | null;
  payee_iban: string;
  payment_reference: string;
  payout_snapshot: { iban: string; name: string; paypal: string } | null;
  submitted_by_id: number | null;
  submitted_by_name: string;
  source: "app" | "import";
  tax_lines: TaxLine[];
  documents: DocumentRecord[];
}

export const paymentStatusChoices = [
  { id: "invoice_open", name: "app.choices.payment_status.invoice_open" },
  { id: "invoice_paid", name: "app.choices.payment_status.invoice_paid" },
  { id: "paid_by_org", name: "app.choices.payment_status.paid_by_org" },
  {
    id: "reimbursement_pending",
    name: "app.choices.payment_status.reimbursement_pending",
  },
  { id: "reimbursed", name: "app.choices.payment_status.reimbursed" },
];

export const reviewStatusChoices = [
  { id: "submitted", name: "app.choices.review_status.submitted" },
  { id: "reviewed", name: "app.choices.review_status.reviewed" },
  { id: "rejected", name: "app.choices.review_status.rejected" },
];

// Paid invoices and reimbursements: the transfer is recorded with "mark as paid", not in the form.
export const isSettled = (status?: PaymentStatus) =>
  status === "invoice_paid" || status === "reimbursed";

export const isTransferOpen = (status?: PaymentStatus) =>
  status === "invoice_open" || status === "reimbursement_pending";

// Receipts that count: not voided, and not the archived original photo of a scan.
export const activeDocuments = (record: Pick<Expense, "documents">) =>
  (record.documents ?? []).filter((d) => !d.voided_at && d.kind !== "original");

// The archived original photo of a scanned receipt, if any.
export const originalOf = (
  record: Pick<Expense, "documents">,
  document: DocumentRecord,
) =>
  document.original_id
    ? (record.documents ?? []).find((d) => d.id === document.original_id)
    : undefined;

// VAT of a net amount, rounded like the server does it.
export const taxFromNet = (net: number, rateBp: number) =>
  Math.round((net * rateBp) / 10000);

// The VAT of a line as stored or typed; without one it is computed. It can differ by a cent from the computed
// value: a receipt over 42.50 at 19 % is 35.71 net and 6.79 VAT.
export const lineTax = (line: Partial<TaxLine> | undefined) =>
  line?.tax_amount ?? taxFromNet(line?.net_amount ?? 0, line?.tax_rate_bp ?? 0);

// The form keeps the VAT of a line up to date (it follows net and rate when they are edited), so it is sent
// along; without it the server computes it.
export const toExpenseRequest = (data: Partial<Expense>) => ({
  event_budget_item_id: data.event_budget_item_id,
  vendor_id: data.vendor_id || null,
  description: data.description ?? "",
  invoice_number: data.invoice_number ?? "",
  date: data.date || null,
  due_date: data.due_date || null,
  payment_status: data.payment_status,
  payment_method: data.payment_method ?? "",
  payee_iban: data.payee_iban ?? "",
  payment_reference: data.payment_reference ?? "",
  gross_amount: data.gross_amount ?? 0,
  tax_lines: (data.tax_lines ?? []).map((line) => ({
    tax_rate_bp: line.tax_rate_bp,
    net_amount: line.net_amount,
    tax_amount: line.tax_amount ?? undefined,
  })),
});
