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

export const MyAppBar = (props: AppBarProps) => {
  const { party } = useAppConfig();
  const translate = useTranslate();
  const theme = useTheme();
  // Light: mint app bar, so the (mint) logo goes dark. Dark: dark app bar, mint logo.
  const logoColor = theme.palette.mode === "light" ? brand.ink : brand.mint;

  return (
    <AppBar {...props} color="secondary">
      <Box sx={{ flex: 1, display: "flex", alignItems: "center" }}>
        <Box
          component={Link}
          to="/"
          title={translate("ra.page.dashboard")}
          sx={{
            display: "flex",
            alignItems: "center",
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
            sx={{
              fontWeight: 100,
              letterSpacing: ".1rem",
              textTransform: "uppercase",
              marginRight: "10em",
            }}
          >
            {party.name}
          </Typography>
        </Box>
        <TitlePortal />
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
