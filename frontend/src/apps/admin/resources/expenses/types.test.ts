import { describe, expect, it } from "vitest";
import {
  activeDocuments,
  isSettled,
  isTransferOpen,
  lineTax,
  toExpenseRequest,
} from "./types";

describe("expense helpers", () => {
  it("keeps the tax amounts and drops empty dates from the request", () => {
    const request = toExpenseRequest({
      event_budget_item_id: 3,
      payment_status: "invoice_open",
      date: "",
      tax_lines: [
        // 42.50 gross: the VAT is not what net × rate gives
        { tax_rate_bp: 1900, net_amount: 3571, tax_amount: 679 },
      ],
    });

    expect(request.tax_lines).toEqual([
      { tax_rate_bp: 1900, net_amount: 3571, tax_amount: 679 },
    ]);
    expect(request.date).toBeNull();
    expect(request.vendor_id).toBeNull();
  });

  it("computes the VAT only where a line has none", () => {
    expect(
      lineTax({ tax_rate_bp: 1900, net_amount: 3571, tax_amount: 679 }),
    ).toBe(679);
    expect(lineTax({ tax_rate_bp: 1900, net_amount: 3571 })).toBe(678);
  });

  it("never sends review or transfer state with the form", () => {
    const request = toExpenseRequest({
      event_budget_item_id: 3,
      payment_status: "invoice_open",
      review_status: "reviewed",
      paid_at: "2026-08-01",
    });
    expect(request).not.toHaveProperty("review_status");
    expect(request).not.toHaveProperty("paid_at");
  });

  it("knows open and settled payments", () => {
    expect(isTransferOpen("invoice_open")).toBe(true);
    expect(isTransferOpen("paid_by_org")).toBe(false);
    expect(isSettled("reimbursed")).toBe(true);
    expect(isSettled("reimbursement_pending")).toBe(false);
  });

  it("ignores voided documents", () => {
    const docs = activeDocuments({
      documents: [
        { id: 1, voided_at: null },
        { id: 2, voided_at: "2026-11-28T10:00:00Z" },
      ] as never,
    });
    expect(docs.map((d) => d.id)).toEqual([1]);
  });
});
