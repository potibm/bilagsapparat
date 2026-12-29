import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import {
  AdminContext,
  ResourceContextProvider,
  SimpleForm,
  testDataProvider,
} from "react-admin";
import { ExpenseInputs } from "./ExpenseInputs";

vi.mock("@core/config/useConfig", () => ({
  useAppConfig: () => ({
    locale: { number_locale: "en-US", currency: "EUR" },
    tax: { vat_rates_bp: [1900, 700], default_vat_rate_bp: 1900 },
    payment_methods: [],
    modules: { reimbursements: true },
  }),
}));

// The receipt says 6.79 VAT, although 19 % of 35.71 is 6.78.
const record = {
  id: 1,
  payment_status: "invoice_open",
  tax_lines: [{ tax_rate_bp: 1900, net_amount: 3571, tax_amount: 679 }],
};

const renderForm = () =>
  render(
    <AdminContext dataProvider={testDataProvider()}>
      <ResourceContextProvider value="expenses">
        <SimpleForm record={record}>
          <ExpenseInputs />
        </SimpleForm>
      </ResourceContextProvider>
    </AdminContext>,
  );

const input = (name: string) =>
  document.querySelector<HTMLInputElement>(`input[name="${name}"]`)!;

describe("ExpenseInputs tax lines", () => {
  it("shows the stored VAT, not a recomputed one", async () => {
    renderForm();

    await screen.findByDisplayValue("35.71");
    expect(input("tax_lines.0.tax_amount").value).toBe("6.79");
  });

  it("recomputes the VAT from the net amount just typed", async () => {
    renderForm();
    await screen.findByDisplayValue("35.71");

    fireEvent.change(input("tax_lines.0.net_amount"), {
      target: { value: "100" },
    });

    expect(input("tax_lines.0.tax_amount").value).toBe("19");
  });

  it("recomputes the VAT when the rate changes", async () => {
    renderForm();
    await screen.findByDisplayValue("35.71");

    fireEvent.mouseDown(screen.getByRole("combobox", { name: /vat_rate/i }));
    fireEvent.click(await screen.findByRole("option", { name: "7 %" }));

    expect(input("tax_lines.0.tax_amount").value).toBe("2.5");
  });
});
