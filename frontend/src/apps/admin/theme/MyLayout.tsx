import {
  AppBar,
  AppBarProps,
  TitlePortal,
  Layout,
  LayoutProps,
  MenuProps,
  Menu,
  usePermissions,
  useTranslate,
} from "react-admin";
import { Link } from "react-router";
import { Typography, Box, useTheme } from "@mui/material";
import AccountCircleOutlined from "@mui/icons-material/AccountCircleOutlined";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import InsightsOutlined from "@mui/icons-material/InsightsOutlined";
import PointOfSaleOutlined from "@mui/icons-material/PointOfSaleOutlined";
import { isAdmin } from "../providers/permissions";
import { Logo } from "@core/logo/Logo";
import { useAppConfig } from "@core/config/useConfig";
import { brand } from "./MyTheme";

// On a phone the language button is just its icon (the name stays readable for screen readers).
const phoneSx = {
  "& [class*='RaLocalesMenuButton-root'] .MuiButton-root": {
    fontSize: { xs: 0, sm: "0.875rem" },
    minWidth: { xs: 40, sm: 64 },
  },
  "& [class*='RaLocalesMenuButton-root'] .MuiButton-startIcon": {
    mr: { xs: 0, sm: 1 },
  },
  "& [class*='RaLocalesMenuButton-root'] .MuiButton-endIcon": {
    display: { xs: "none", sm: "inherit" },
  },
};

export const MyAppBar = (props: AppBarProps) => {
  const { party } = useAppConfig();
  const translate = useTranslate();
  const theme = useTheme();
  // Light: mint app bar, so the (mint) logo goes dark. Dark: dark app bar, mint logo.
  const logoColor = theme.palette.mode === "light" ? brand.ink : brand.mint;

  return (
    <AppBar {...props} color="secondary" sx={phoneSx}>
      {/* minWidth 0 lets the texts give way, so the buttons on the right stay on a phone. */}
      <Box sx={{ flex: 1, minWidth: 0, display: "flex", alignItems: "center" }}>
        <Box
          component={Link}
          to="/"
          title={translate("ra.page.dashboard")}
          sx={{
            display: "flex",
            alignItems: "center",
            minWidth: 0,
            color: "inherit",
            textDecoration: "none",
          }}
        >
          <Logo
            fill={logoColor}
            style={{
              height: "32px",
              width: "32px",
              marginRight: "12px",
            }}
          />

          <Typography
            variant="h6"
            color="inherit"
            noWrap
            sx={{
              fontWeight: 100,
              letterSpacing: ".1rem",
              textTransform: "uppercase",
              marginRight: { sm: 1, md: "10em" },
              // No room for it on a phone; the logo still leads home.
              display: { xs: "none", sm: "block" },
            }}
          >
            {party.name}
          </Typography>
        </Box>
        {/* Inline, so that a long title ends in an ellipsis. */}
        <TitlePortal
          sx={{
            minWidth: 0,
            "& .RaConfigurable-root": { display: "inline" },
          }}
        />
      </Box>
    </AppBar>
  );
};

export const MyMenu = (props: MenuProps) => {
  const { version } = useAppConfig();
  const translate = useTranslate();
  const { permissions } = usePermissions();

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100%" }}>
      <Box sx={{ flex: 1 }}>
        <Menu {...props}>
          <Menu.DashboardItem />
          <Menu.Item
            to="/quick"
            primaryText="app.menu.capture"
            leftIcon={<PhotoCameraOutlined />}
          />
          {isAdmin(permissions) && (
            <Menu.Item
              to="/closing"
              primaryText="app.menu.closing"
              leftIcon={<PointOfSaleOutlined />}
            />
          )}
          {isAdmin(permissions) && (
            <Menu.Item
              to="/statistics"
              primaryText="app.menu.statistics"
              leftIcon={<InsightsOutlined />}
            />
          )}
          <Menu.ResourceItems />
          <Menu.Item
            to="/profile"
            primaryText="app.menu.profile"
            leftIcon={<AccountCircleOutlined />}
          />
        </Menu>
      </Box>

      <Box sx={{ p: 2, textAlign: "center" }}>
        <Typography variant="caption" color="text.secondary">
          {translate("app.menu.version", { version })}
        </Typography>
      </Box>
    </Box>
  );
};

export const MyLayout = (props: LayoutProps) => (
  <Layout {...props} appBar={MyAppBar} menu={MyMenu} />
);
