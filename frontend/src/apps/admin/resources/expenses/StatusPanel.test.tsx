import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import {
  AdminContext,
  RecordContextProvider,
  testDataProvider,
} from "react-admin";
import { StatusPanel } from "./StatusPanel";

const reimbursement = {
  id: 1,
  source: "app",
  review_status: "submitted",
  payment_status: "reimbursement_pending",
  submitted_by_id: 7,
  submitted_by_name: "Bo Member",
  payout_snapshot: { iban: "DE89370400440532013000", name: "Bo", paypal: "" },
};

const renderPanel = (record: typeof reimbursement) =>
  render(
    <AdminContext dataProvider={testDataProvider()}>
      <RecordContextProvider value={record}>
        <StatusPanel />
      </RecordContextProvider>
    </AdminContext>,
  );

describe("StatusPanel", () => {
  it("says who submitted and where to pay", () => {
    renderPanel(reimbursement);

    expect(screen.getByText(/submitted_by/)).toBeInTheDocument();
    expect(screen.getByText("DE89370400440532013000")).toBeInTheDocument();
  });

  it("shows no payout details for an invoice", () => {
    renderPanel({ ...reimbursement, payment_status: "invoice_open" });

    expect(
      screen.queryByText("DE89370400440532013000"),
    ).not.toBeInTheDocument();
  });
});
