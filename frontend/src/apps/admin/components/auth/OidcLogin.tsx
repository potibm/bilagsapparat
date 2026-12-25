import { Login, useLogin, useTranslate } from "react-admin";
import { Button, Card, CardContent, Typography } from "@mui/material";
import Logo from "@core/logo/Logo";
import { useAppConfig } from "@core/config/useConfig";

export const OidcLogin = () => {
  const login = useLogin();
  const translate = useTranslate();

  const { auth } = useAppConfig();

  const name = auth?.name || "IDP";

  return (
    <Login>
      <Card
        sx={{
          minWidth: 320,
          textAlign: "center",
          p: 3,
          backgroundColor: "background.paper",
          boxShadow: 4,
        }}
      >
        <CardContent>
          <Logo width={64} height={64} />

          <Typography variant="h5" component="h1" gutterBottom>
            Bilagsapparat
          </Typography>

          <Typography variant="body2" color="text.secondary" sx={{ mb: 4 }}>
            {translate("app.login.hint")}
          </Typography>

          <Button
            variant="contained"
            color="primary"
            fullWidth
            onClick={() => login({})}
          >
            {translate("app.login.button", { name })}
          </Button>
        </CardContent>
      </Card>
    </Login>
  );
};
