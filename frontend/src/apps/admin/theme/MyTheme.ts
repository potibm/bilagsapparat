import { defaultDarkTheme, defaultTheme } from "react-admin";
import type { Theme, ThemeOptions } from "@mui/material";

// Brand accent #00FF88 (the logo colour). On white it is far too light for text (1.3:1), so in the light
// theme mint is only ever a surface — app bar, contained buttons, active menu item — always with ink on
// top (15:1). Text, links and controls are ink. A darker green would read as "mint, but off".
export const brand = {
  mint: "#00FF88",
  mintHover: "#00E67A",
  ink: "#04120B",
  inkSoft: "#14201A",
  success: "#007A45",
  tintLight: "#D6FFEB",
  tintDark: "#10291D",
};

// react-admin lets the page grow with its widest table, so on a phone the whole page was wider than the
// screen. There the table scrolls inside its own box instead.
const phoneComponents: ThemeOptions["components"] = {
  RaLayout: {
    styleOverrides: {
      root: ({ theme }: { theme: Theme }) => ({
        [theme.breakpoints.down("md")]: {
          minWidth: 0,
          "& .RaLayout-content": { minWidth: 0 },
        },
      }),
    },
  },
  RaList: {
    styleOverrides: {
      root: ({ theme }: { theme: Theme }) => ({
        [theme.breakpoints.down("md")]: {
          "& .RaList-main": { minWidth: 0 },
          "& .RaList-content": { overflowX: "auto" },
        },
      }),
    },
  },
};

const sharedComponents: ThemeOptions["components"] = {
  ...phoneComponents,
  MuiButton: {
    styleOverrides: {
      root: {
        borderRadius: "6px",
        fontWeight: 600,
        textTransform: "none",
      },
    },
  },
};

export const MyTheme: ThemeOptions = {
  ...defaultTheme,
  palette: {
    ...defaultTheme.palette,
    mode: "light",
    primary: {
      main: brand.inkSoft,
      light: "#3F4D46",
      dark: brand.ink,
      contrastText: "#FFFFFF",
    },
    secondary: {
      main: brand.mint,
      contrastText: brand.ink,
    },
    background: {
      default: "#F6F8F7",
      paper: "#FFFFFF",
    },
    text: {
      primary: brand.inkSoft,
      secondary: "#4A5751",
    },
    error: { main: "#D92D50" },
    warning: { main: "#B26A00" },
    info: { main: "#0277BD" },
    success: { main: brand.success },
  },
  components: {
    ...defaultTheme.components,
    ...sharedComponents,
    MuiButton: {
      ...sharedComponents?.MuiButton,
      variants: [
        {
          props: { variant: "contained", color: "primary" },
          style: {
            backgroundColor: brand.mint,
            color: brand.ink,
            "&:hover": { backgroundColor: brand.mintHover },
          },
        },
      ],
    },
    MuiAppBar: {
      styleOverrides: {
        root: {
          backgroundColor: brand.mint,
          color: brand.ink,
        },
      },
    },
    RaMenuItemLink: {
      styleOverrides: {
        root: {
          "&.RaMenuItemLink-active": {
            backgroundColor: brand.tintLight,
            color: brand.ink,
            borderLeft: `3px solid ${brand.mint}`,
            "& .RaMenuItemLink-icon": { color: brand.ink },
          },
        },
      },
    },
  },
};

export const MyDarkTheme: ThemeOptions = {
  ...defaultDarkTheme,
  palette: {
    ...defaultDarkTheme.palette,
    mode: "dark",
    primary: {
      main: brand.mint,
      light: "#66FFB8",
      dark: "#00B862",
      contrastText: brand.ink,
    },
    secondary: {
      main: "#131D19",
      contrastText: "#E6F2EC",
    },
    background: {
      default: "#0B1210",
      paper: "#131D19",
    },
    text: {
      primary: "#E6F2EC",
      secondary: "#A9BDB3",
    },
    divider: "#22302A",
    error: { main: "#FF5C7A" },
    warning: { main: "#FFB300" },
    info: { main: "#4FC3F7" },
    success: { main: brand.mint },
  },
  components: {
    ...defaultDarkTheme.components,
    ...sharedComponents,
    // The form toolbar is fixed to the bottom of a phone screen; give it the surface colour.
    RaToolbar: { styleOverrides: { root: { backgroundColor: "#131D19" } } },
    MuiAppBar: {
      styleOverrides: {
        root: {
          backgroundColor: "#131D19",
          backgroundImage: "none",
          color: "#E6F2EC",
          borderBottom: `2px solid ${brand.mint}`,
        },
      },
    },
    RaMenuItemLink: {
      styleOverrides: {
        root: {
          "&.RaMenuItemLink-active": {
            backgroundColor: brand.tintDark,
            color: brand.mint,
            borderLeft: `3px solid ${brand.mint}`,
            "& .RaMenuItemLink-icon": { color: brand.mint },
          },
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        head: {
          backgroundColor: "#0B1210",
        },
      },
    },
    MuiChip: {
      styleOverrides: {
        root: {
          backgroundColor: brand.tintDark,
          border: "1px solid #00B862",
        },
        label: {
          color: brand.mint,
        },
      },
    },
    MuiTableRow: {
      styleOverrides: {
        root: {
          "&:hover": {
            backgroundColor: "rgba(0, 255, 136, 0.04) !important",
          },
        },
      },
    },
  },
};
