import { useMemo } from "react";
import { Admin, CustomRoutes, Resource } from "react-admin";
import { BrowserRouter, Route } from "react-router";
import { MyTheme, MyDarkTheme } from "./theme/MyTheme";
import { MyLayout } from "./theme/MyLayout";
import { dataProvider } from "./providers/dataProvider";
import { authProvider } from "./providers/authProvider";
import { OidcLogin } from "./components/auth/OidcLogin";
import { useAppConfig } from "@core/config/useConfig";
import events from "./resources/events";
import categories from "./resources/categories";
import budgetItems from "./resources/budget-items";
import eventBudgetItems from "./resources/event-budget-items";
import users from "./resources/users";
import expenses from "./resources/expenses";
import myExpenses from "./resources/my-expenses";
import vendors from "./resources/vendors";
import { QuickCapturePage } from "./pages/QuickCapturePage";
import { HomePage } from "./pages/HomePage";
import { RolloverPage } from "./pages/RolloverPage";
import { ClosingPage } from "./pages/ClosingPage";
import { CurrentClosingPage } from "./pages/CurrentClosingPage";
import { StatisticsPage } from "./pages/StatisticsPage";
import { ProfilePage } from "./pages/ProfilePage";
import { isAdmin } from "./providers/permissions";
import { createI18nProvider } from "./i18n/i18nProvider";

export const AdminApp = () => (
  <BrowserRouter>
    <AppBootstrapper />
  </BrowserRouter>
);

export const AppBootstrapper = () => {
  const appConfig = useAppConfig();
  const isOidcActive = appConfig.auth?.type === "oidc";
  const i18nProvider = useMemo(
    () => createI18nProvider(appConfig.locale.ui_language),
    [appConfig.locale.ui_language],
  );

  return (
    <Admin
      loginPage={isOidcActive ? OidcLogin : false}
      dataProvider={dataProvider}
      i18nProvider={i18nProvider}
      authProvider={isOidcActive ? authProvider : undefined}
      theme={MyTheme}
      darkTheme={MyDarkTheme}
      layout={MyLayout}
      title={appConfig.party.name}
      dashboard={HomePage}
    >
      {(permissions) => (
        <>
          {isAdmin(permissions) && (
            <>
              <Resource {...expenses} />
              <Resource {...events} />
              <Resource {...eventBudgetItems} />
              <Resource {...budgetItems} />
              <Resource {...categories} />
              <Resource {...vendors} />
              <Resource {...users} />
              <CustomRoutes>
                <Route path="/events/:id/rollover" element={<RolloverPage />} />
                <Route path="/events/:id/closing" element={<ClosingPage />} />
                <Route path="/closing" element={<CurrentClosingPage />} />
                <Route path="/statistics" element={<StatisticsPage />} />
              </CustomRoutes>
            </>
          )}
          <Resource {...myExpenses} />
          <CustomRoutes>
            <Route path="/profile" element={<ProfilePage />} />
            <Route path="/quick" element={<QuickCapturePage />} />
          </CustomRoutes>
        </>
      )}
    </Admin>
  );
};
