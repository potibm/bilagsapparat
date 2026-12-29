import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { AdminContext, testDataProvider } from "react-admin";
import { PayoutDetails } from "./PayoutDetails";
import type { Expense } from "./types";

const profile = {
  id: 7,
  payout_iban: "DE02120300000000202051",
  payout_name: "",
  payout_paypal: "",
};

const renderDetails = (
  snapshot: Expense["payout_snapshot"],
  user = profile,
) => {
  const record = {
    payout_snapshot: snapshot,
    submitted_by_id: 7,
    submitted_by_name: "Bo Member",
  } as Expense;
  render(
    <AdminContext
      dataProvider={testDataProvider({
        getOne: () => Promise.resolve({ data: user as never }),
      })}
    >
      <PayoutDetails record={record} />
    </AdminContext>,
  );
};

describe("PayoutDetails", () => {
  it("shows the details stored at submission", () => {
    renderDetails({ iban: "DE89370400440532013000", name: "B", paypal: "" });

    expect(screen.getByText("DE89370400440532013000")).toBeInTheDocument();
    expect(screen.queryByText(/payout_from_profile/)).not.toBeInTheDocument();
  });

  it("falls back to the profile when none were stored", async () => {
    renderDetails({ iban: "", name: "", paypal: "" });

    expect(
      await screen.findByText("DE02120300000000202051"),
    ).toBeInTheDocument();
    expect(screen.getByText(/payout_from_profile/)).toBeInTheDocument();
  });

  it("says when there are no details at all", async () => {
    renderDetails(null, { ...profile, payout_iban: "" });

    expect(await screen.findByText(/payout_missing/)).toBeInTheDocument();
    expect(screen.getByText("Bo Member")).toBeInTheDocument();
  });
});
