import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import {
  AdminContext,
  ResourceContextProvider,
  testDataProvider,
} from "react-admin";
import { MyExpenseList } from "./MyExpenseResource";

vi.mock("@core/config/useConfig", () => ({
  useAppConfig: () => ({
    locale: { number_locale: "en-US", currency: "EUR" },
  }),
}));

// The test loads a second copy of react-router, which knows nothing of the router in AdminContext.
vi.mock("react-router", () => ({ Link: "a" }));

const expense = {
  id: 1,
  date: "2026-05-01",
  budget_item_name: "Catering",
  description: "Coffee",
  gross_amount: 4250,
  payment_status: "reimbursement_pending",
  review_status: "submitted",
  documents: [],
};

const renderList = (isPhone: boolean) => {
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: isPhone && query.includes("max-width:599"),
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
    addListener: () => {},
    removeListener: () => {},
  }));
  const dataProvider = testDataProvider({
    getList: () => Promise.resolve({ data: [expense] as never, total: 1 }),
  });
  render(
    <AdminContext dataProvider={dataProvider}>
      <ResourceContextProvider value="my-expenses">
        <MyExpenseList />
      </ResourceContextProvider>
    </AdminContext>,
  );
};

describe("MyExpenseList", () => {
  it("shows a compact list on phones", async () => {
    renderList(true);

    expect(await screen.findByText("Catering")).toBeInTheDocument();
    expect(screen.getByText("€42.50")).toBeInTheDocument();
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
    // react-admin's small button has no text, so its icon has to be there
    expect(screen.getByTestId("PhotoCameraOutlinedIcon")).toBeInTheDocument();
  });

  it("shows the table on larger screens", async () => {
    renderList(false);

    expect(await screen.findByRole("table")).toBeInTheDocument();
  });
});
