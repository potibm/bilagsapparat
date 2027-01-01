import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { AdminContext, testDataProvider } from "react-admin";
import { MemoryRouter } from "react-router";
import { ActiveEventHint } from "./HomePage";

const renderWith = (data: Record<string, unknown>[]) => {
  const getList = vi.fn().mockResolvedValue({ data, total: data.length });

  render(
    <MemoryRouter>
      <AdminContext dataProvider={{ ...testDataProvider(), getList }}>
        <ActiveEventHint />
      </AdminContext>
    </MemoryRouter>,
  );

  return getList;
};

describe("ActiveEventHint", () => {
  it("links to the event new receipts go to", async () => {
    const getList = renderWith([{ id: 3, name: "Party 2027" }]);

    const link = await screen.findByRole("link", { name: "Party 2027" });
    expect(link.getAttribute("href")).toContain("/events/3");
    expect(getList).toHaveBeenCalledWith(
      "events",
      expect.objectContaining({ filter: { is_active: true } }),
    );
  });

  it("says when there is no active event", async () => {
    renderWith([]);

    expect(await screen.findByText("app.home.no_active_event")).toBeDefined();
  });
});
