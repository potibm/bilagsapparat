import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import {
  AdminContext,
  RecordContextProvider,
  testDataProvider,
} from "react-admin";
import { ActiveEventToggle } from "./EventEdit";

const renderFor = (record: Record<string, unknown>, activateEvent = vi.fn()) =>
  render(
    <AdminContext dataProvider={{ ...testDataProvider(), activateEvent }}>
      <RecordContextProvider value={record}>
        <ActiveEventToggle />
      </RecordContextProvider>
    </AdminContext>,
  );

describe("ActiveEventToggle", () => {
  it("activates an open event", async () => {
    const activate = vi.fn().mockResolvedValue(undefined);
    renderFor({ id: 2, status: "planning", is_active: false }, activate);

    fireEvent.click(screen.getByRole("button"));

    await waitFor(() => expect(activate).toHaveBeenCalledWith(2));
  });

  it("only marks the active event", () => {
    renderFor({ id: 1, status: "closing", is_active: true });

    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("app.event.active")).toBeDefined();
  });

  it("offers nothing for a locked event", () => {
    renderFor({ id: 1, status: "locked", is_active: false });

    expect(screen.queryByRole("button")).toBeNull();
  });
});
