import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { AdminContext, testDataProvider } from "react-admin";
import { ProfilePage } from "./ProfilePage";

describe("ProfilePage", () => {
  it("has a labelled save button on phones", async () => {
    vi.stubGlobal("matchMedia", (query: string) => ({
      matches: query.includes("max-width"),
      media: query,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }));
    const dataProvider = testDataProvider({
      getProfile: () =>
        Promise.resolve({
          name: "Bo",
          email: "bo@example.com",
          is_admin: false,
          payout_iban: "",
          payout_name: "",
          payout_paypal: "",
        }),
    } as never);

    render(
      <AdminContext dataProvider={dataProvider}>
        <ProfilePage />
      </AdminContext>,
    );

    expect(
      await screen.findByRole("button", { name: /save/i }),
    ).toHaveTextContent(/save/i);
  });
});
