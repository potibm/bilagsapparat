import { describe, expect, it } from "vitest";
import { createTheme } from "@mui/material";
import { MyDarkTheme, MyTheme } from "./MyTheme";

type Root = (props: { theme: unknown }) => Record<string, unknown>;

describe("theme", () => {
  it("gives the form toolbar the dark surface in dark mode", () => {
    // react-admin's light theme paints it light grey, which hid the buttons.
    expect(MyDarkTheme.components).toMatchObject({
      RaToolbar: {
        styleOverrides: {
          root: {
            backgroundColor: (
              MyDarkTheme.palette as { background: { paper: string } }
            ).background.paper,
          },
        },
      },
    });
  });

  it.each([
    ["light", MyTheme],
    ["dark", MyDarkTheme],
  ])("keeps lists as wide as the screen on a phone (%s)", (_, options) => {
    const theme = createTheme(options);
    const phone = theme.breakpoints.down("md");
    const root = (name: "RaLayout" | "RaList") =>
      (
        options.components as unknown as Record<
          string,
          { styleOverrides: { root: Root } }
        >
      )[name].styleOverrides.root({ theme });

    expect(root("RaLayout")[phone]).toMatchObject({ minWidth: 0 });
    expect(root("RaList")[phone]).toMatchObject({
      "& .RaList-content": { overflowX: "auto" },
    });
  });
});
