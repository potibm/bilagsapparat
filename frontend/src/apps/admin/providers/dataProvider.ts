import jsonServerProvider from "ra-data-json-server";
import { DataProvider, fetchUtils, HttpError } from "react-admin";
import { getAccessToken } from "./authProvider";
import type {
  CashHandoverInput,
  Closing,
  IncomeSourceInput,
  PresaleImportResult,
} from "../pages/closing/types";
import type { Statistics } from "../pages/statistics/types";

const httpClient = async (url: string, options: fetchUtils.Options = {}) => {
  if (!options.headers) {
    options.headers = new Headers({ Accept: "application/json" });
  }

  const headers =
    options.headers instanceof Headers
      ? options.headers
      : new Headers(options.headers);

  const token = await getAccessToken();
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  options.headers = headers;

  try {
    return await fetchUtils.fetchJson(url, options);
  } catch (error) {
    throw withProblemDetail(error);
  }
};

// The API answers errors as RFC 7807 problems; react-admin shows `message`, so surface `detail`.
export const withProblemDetail = (error: unknown): unknown => {
  if (error instanceof HttpError) {
    const body = error.body as { detail?: unknown } | undefined;
    if (typeof body?.detail === "string" && body.detail !== "") {
      return new HttpError(body.detail, error.status, error.body);
    }
  }
  return error;
};

export interface RolloverProposal {
  master_budget_item_id: number;
  key: string;
  name: string;
  category_id: number;
  previous_forecast: number;
  previous_actual: number;
  proposed_forecast: number;
  already_planned: boolean;
}

export interface RolloverResponse {
  previous_event: { id: number; name: string; year: number } | null;
  items: RolloverProposal[];
}

export interface Profile {
  name: string;
  email: string;
  is_admin: boolean;
  payout_iban: string;
  payout_name: string;
  payout_paypal: string;
}

export type ProfileUpdate = Pick<
  Profile,
  "payout_iban" | "payout_name" | "payout_paypal"
>;

// Structured data of an e-invoice (XRechnung, ZUGFeRD / Factur-X), read on upload.
export interface EInvoice {
  format: "cii" | "ubl";
  number: string;
  issue_date: string;
  due_date: string;
  currency: string;
  credit_note: boolean;
  seller_name: string;
  seller_vat_id: string;
  iban: string;
  payment_reference: string;
  tax_lines: { tax_rate_bp: number; net_amount: number; tax_amount: number }[];
  net_total: number;
  tax_total: number;
  gross_total: number;
  due_payable: number;
}

export interface ApplyEInvoiceResult {
  vendor_created: boolean;
  warnings: string[];
}

export interface DocumentRecord {
  id: number;
  expense_id: number | null;
  file_name: string;
  content_type: string;
  size: number;
  sha256: string;
  // "original": the unprocessed photo of a scanned receipt (archived, not a receipt on its own).
  kind: string;
  original_id: number | null;
  einvoice?: EInvoice | null;
  voided_at: string | null;
  void_reason: string;
  created_at?: string;
  createdAt?: string;
}

export interface UploadResult extends DocumentRecord {
  duplicate_of: DocumentRecord[];
  original: DocumentRecord | null;
}

export interface BudgetItemOption {
  id: number;
  key: string;
  name: string;
  category_id: number;
  category_name: string;
  is_fallback: boolean;
}

export interface CaptureContext {
  event: { id: number; name: string; status: string };
  budget_items: BudgetItemOption[];
}

export interface VendorSuggestion {
  event_budget_item_id: number | null;
  iban: string;
  payee_name: string;
}

export interface CaptureResult {
  expense: { id: number; gross_amount: number; payment_status: string };
  document: DocumentRecord | null;
  duplicate_of: DocumentRecord[];
  einvoice_warnings?: string[];
}

// Endpoints beyond CRUD. Errors surface as react-admin HttpError (with the problem detail as message).
export type ExpenseAction = "review" | "reopen" | "pay" | "unpay";

export interface AppDataProvider extends DataProvider {
  getRollover: (eventId: number | string) => Promise<RolloverResponse>;
  // Makes the event the one quick capture books receipts on.
  activateEvent: (eventId: number | string) => Promise<void>;
  applyRollover: (
    eventId: number | string,
    items: { master_budget_item_id: number; forecast_amount: number }[],
  ) => Promise<{ created: number }>;
  getProfile: () => Promise<Profile>;
  updateProfile: (data: ProfileUpdate) => Promise<Profile>;
  uploadDocument: (
    expenseId: number | string,
    file: File,
    original?: File,
  ) => Promise<UploadResult>;
  voidDocument: (documentId: number, reason: string) => Promise<DocumentRecord>;
  // Status actions of an expense (review, reopen, pay, unpay); returns the updated expense.
  expenseAction: (
    expenseId: number,
    action: ExpenseAction,
    body?: Record<string, unknown>,
  ) => Promise<unknown>;
  // Documents need the bearer token, so they are fetched as blobs instead of plain links.
  fetchDocument: (documentId: number, scope: "admin" | "me") => Promise<Blob>;
  // Excel workbook or accountant ZIP (workbook, CSV, all receipts) of an event.
  fetchExport: (eventId: number, kind: "xlsx" | "zip") => Promise<Blob>;
  // Closing of an event (income, cash register, handovers, checks, decision).
  getClosing: (eventId: number | string) => Promise<Closing>;
  getStatistics: () => Promise<Statistics>;
  saveIncomeSource: (
    input: IncomeSourceInput,
    id?: number,
  ) => Promise<{ fees_booked: boolean }>;
  deleteIncomeSource: (id: number) => Promise<unknown>;
  importPresale: (
    eventId: number | string,
    file: File,
  ) => Promise<PresaleImportResult>;
  saveCashRegister: (
    eventId: number | string,
    input: {
      opening_balance: number;
      counts: Record<string, number>;
      counted: boolean;
    },
  ) => Promise<Closing>;
  saveCashHandover: (input: CashHandoverInput, id?: number) => Promise<unknown>;
  deleteCashHandover: (id: number) => Promise<unknown>;
  decideClosing: (
    eventId: number | string,
    allocations: Record<string, number>,
  ) => Promise<Closing>;
  saveControlFigures: (
    eventId: number | string,
    figures: { pos_cash: number | null; pos_card: number | null },
  ) => Promise<Closing>;
  applyEInvoice: (
    expenseId: number,
    documentId: number,
  ) => Promise<ApplyEInvoiceResult>;
  getCapture: () => Promise<CaptureContext>;
  getVendorSuggestion: (
    vendorId: number,
    eventId: number,
  ) => Promise<VendorSuggestion>;
  captureExpense: (form: FormData) => Promise<CaptureResult>;
  // Reads an e-invoice without storing it (quick capture fills in amount and due date); null when none.
  inspectEInvoice: (file: File) => Promise<EInvoice | null>;
}

// "my-expenses" is the caller's own list under /api/me; every other resource lives under /api/admin.
const adminProvider = jsonServerProvider("/api/admin", httpClient);
const meProvider = jsonServerProvider("/api/me", httpClient);
const MY_EXPENSES = "my-expenses";

export const fetchBlob = async (url: string): Promise<Blob> => {
  const headers = new Headers();
  const token = await getAccessToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const response = await fetch(url, { headers });
  if (!response.ok) {
    throw new HttpError(response.statusText, response.status, undefined);
  }
  return response.blob();
};

export const dataProvider: AppDataProvider = {
  ...adminProvider,

  getList: (resource, params) =>
    resource === MY_EXPENSES
      ? meProvider.getList("expenses", params)
      : adminProvider.getList(resource, params),

  getOne: (resource, params) =>
    resource === MY_EXPENSES
      ? meProvider.getOne("expenses", params)
      : adminProvider.getOne(resource, params),

  getMany: (resource, params) =>
    resource === MY_EXPENSES
      ? meProvider.getMany("expenses", params)
      : adminProvider.getMany(resource, params),

  getRollover: async (eventId) =>
    (await httpClient(`/api/admin/events/${eventId}/rollover`))
      .json as RolloverResponse,

  activateEvent: async (eventId) => {
    await httpClient(`/api/admin/events/${eventId}/activate`, {
      method: "POST",
    });
  },

  applyRollover: async (eventId, items) =>
    (
      await httpClient(`/api/admin/events/${eventId}/rollover`, {
        method: "POST",
        body: JSON.stringify({ items }),
      })
    ).json as { created: number },

  getProfile: async () => (await httpClient("/api/me/profile")).json as Profile,

  updateProfile: async (data) =>
    (
      await httpClient("/api/me/profile", {
        method: "PUT",
        body: JSON.stringify(data),
      })
    ).json as Profile,

  uploadDocument: async (expenseId, file, original) => {
    const form = new FormData();
    form.append("file", file, file.name);
    if (original) form.append("original", original, original.name);
    return (
      await httpClient(`/api/admin/expenses/${expenseId}/documents`, {
        method: "POST",
        body: form,
      })
    ).json as UploadResult;
  },

  voidDocument: async (documentId, reason) =>
    (
      await httpClient(`/api/admin/documents/${documentId}/void`, {
        method: "POST",
        body: JSON.stringify({ reason }),
      })
    ).json as DocumentRecord,

  expenseAction: async (expenseId, action, body) =>
    (
      await httpClient(`/api/admin/expenses/${expenseId}/${action}`, {
        method: "POST",
        body: JSON.stringify(body ?? {}),
      })
    ).json,

  applyEInvoice: async (expenseId, documentId) =>
    (
      await httpClient(`/api/admin/expenses/${expenseId}/apply-einvoice`, {
        method: "POST",
        body: JSON.stringify({ document_id: documentId }),
      })
    ).json as ApplyEInvoiceResult,

  fetchDocument: (documentId, scope) =>
    fetchBlob(`/api/${scope}/documents/${documentId}/file`),

  fetchExport: (eventId, kind) =>
    fetchBlob(`/api/admin/events/${eventId}/export.${kind}`),

  getClosing: async (eventId) =>
    (await httpClient(`/api/admin/events/${eventId}/closing`)).json as Closing,

  getStatistics: async () =>
    (await httpClient("/api/admin/statistics")).json as Statistics,

  saveIncomeSource: async (input, id) =>
    (
      await httpClient(
        id ? `/api/admin/income-sources/${id}` : "/api/admin/income-sources",
        { method: id ? "PUT" : "POST", body: JSON.stringify(input) },
      )
    ).json as { fees_booked: boolean },

  deleteIncomeSource: async (id) =>
    (await httpClient(`/api/admin/income-sources/${id}`, { method: "DELETE" }))
      .json,

  importPresale: async (eventId, file) => {
    const form = new FormData();
    form.append("file", file, file.name);
    return (
      await httpClient(`/api/admin/events/${eventId}/import/presale`, {
        method: "POST",
        body: form,
      })
    ).json as PresaleImportResult;
  },

  saveCashRegister: async (eventId, input) =>
    (
      await httpClient(`/api/admin/events/${eventId}/cash-register`, {
        method: "PUT",
        body: JSON.stringify(input),
      })
    ).json as Closing,

  saveCashHandover: async (input, id) =>
    (
      await httpClient(
        id ? `/api/admin/cash-handovers/${id}` : "/api/admin/cash-handovers",
        { method: id ? "PUT" : "POST", body: JSON.stringify(input) },
      )
    ).json,

  deleteCashHandover: async (id) =>
    (await httpClient(`/api/admin/cash-handovers/${id}`, { method: "DELETE" }))
      .json,

  saveControlFigures: async (eventId, figures) =>
    (
      await httpClient(`/api/admin/events/${eventId}/closing/control-figures`, {
        method: "PUT",
        body: JSON.stringify(figures),
      })
    ).json as Closing,

  decideClosing: async (eventId, allocations) =>
    (
      await httpClient(`/api/admin/events/${eventId}/closing/decision`, {
        method: "PUT",
        body: JSON.stringify({ allocations }),
      })
    ).json as Closing,

  getVendorSuggestion: async (vendorId, eventId) =>
    (
      await httpClient(
        `/api/admin/vendors/${vendorId}/suggestion?event_id=${eventId}`,
      )
    ).json as VendorSuggestion,

  getCapture: async () =>
    (await httpClient("/api/me/capture")).json as CaptureContext,

  inspectEInvoice: async (file) => {
    const form = new FormData();
    form.append("file", file, file.name);
    try {
      return (
        await httpClient("/api/me/einvoice", { method: "POST", body: form })
      ).json as EInvoice;
    } catch {
      return null;
    }
  },

  captureExpense: async (form) =>
    (
      await httpClient("/api/me/expenses", {
        method: "POST",
        body: form,
      })
    ).json as CaptureResult,
};
