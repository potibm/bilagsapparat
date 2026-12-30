import { useEffect, useState } from "react";
import {
  Loading,
  Title,
  useDataProvider,
  useNotify,
  useTranslate,
} from "react-admin";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  TextField,
  Typography,
} from "@mui/material";
import type {
  AppDataProvider,
  Profile,
  ProfileUpdate,
} from "../providers/dataProvider";

// Every user maintains their own default payout details here; they are copied into each reimbursement.
export const ProfilePage = () => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const translate = useTranslate();

  const [profile, setProfile] = useState<Profile | null>(null);
  const [form, setForm] = useState<ProfileUpdate>({
    payout_iban: "",
    payout_name: "",
    payout_paypal: "",
  });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    dataProvider
      .getProfile()
      .then((loaded) => {
        if (!active) return;
        setProfile(loaded);
        setForm({
          payout_iban: loaded.payout_iban,
          payout_name: loaded.payout_name,
          payout_paypal: loaded.payout_paypal,
        });
      })
      .catch((e: Error) => active && setError(e.message));
    return () => {
      active = false;
    };
  }, [dataProvider]);

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!profile) return <Loading />;

  const change =
    (field: keyof ProfileUpdate) => (e: React.ChangeEvent<HTMLInputElement>) =>
      setForm((current) => ({ ...current, [field]: e.target.value }));

  const save = async () => {
    setSaving(true);
    try {
      const saved = await dataProvider.updateProfile(form);
      setProfile(saved);
      setForm({
        payout_iban: saved.payout_iban,
        payout_name: saved.payout_name,
        payout_paypal: saved.payout_paypal,
      });
      notify("app.profile.saved", { type: "success" });
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setSaving(false);
    }
  };

  return (
    <Card sx={{ mt: 2, maxWidth: 560 }}>
      <Title title="app.menu.profile" />
      <CardContent>
        <Typography variant="h6">{profile.name}</Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
          {profile.email}
          {profile.is_admin ? ` · ${translate("app.profile.admin")}` : ""}
        </Typography>

        <Typography variant="subtitle1" sx={{ mb: 1 }}>
          {translate("app.profile.payout")}
        </Typography>
        <Box sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
          <TextField
            label={translate("app.profile.iban")}
            value={form.payout_iban}
            onChange={change("payout_iban")}
            autoComplete="off"
          />
          <TextField
            label={translate("app.profile.holder")}
            value={form.payout_name}
            onChange={change("payout_name")}
            helperText={translate("app.profile.holder_hint")}
          />
          <TextField
            label={translate("app.profile.paypal")}
            type="email"
            value={form.payout_paypal}
            onChange={change("payout_paypal")}
            helperText={translate("app.profile.paypal_hint")}
          />
          <Box>
            {/* Not react-admin's Button: on phones it has no text. */}
            <Button variant="contained" disabled={saving} onClick={save}>
              {translate("ra.action.save")}
            </Button>
          </Box>
        </Box>
      </CardContent>
    </Card>
  );
};
