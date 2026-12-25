import type { AppConfig } from "./config.schemas";

// Instance part of the /api/config response, shared by tests.
export const testInstanceConfig: Pick<
  AppConfig,
  "party" | "locale" | "tax" | "payment_methods" | "modules" | "surplus_pots"
> = {
  party: { name: "Example Party", logo: "" },
  locale: {
    ui_language: "en",
    export_language: "en",
    number_locale: "de-DE",
    currency: "EUR",
  },
  tax: {
    amount_basis: "net",
    vat_rates_bp: [0, 700, 1900],
    default_vat_rate_bp: 1900,
  },
  payment_methods: [{ key: "bank_transfer", label: "Bank transfer" }],
  modules: {
    reimbursements: true,
    cash_register: true,
    sales_reconciliation: false,
    surplus_allocation: true,
    einvoice: true,
  },
  surplus_pots: ["prize_money", "reserve"],
};
