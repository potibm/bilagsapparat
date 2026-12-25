import { useState } from "react";
import { useDataProvider, useNotify, useTranslate } from "react-admin";
import {
  Button,
  Card,
  CardContent,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import type { AppDataProvider } from "../../providers/dataProvider";
import type { Closing } from "./types";
import { amountText } from "./money";
import { parseTypedAmount } from "@core/image/downscale";

const FIGURES = [
  { key: "pos_cash", label: "app.closing.figures.pos_cash" },
  { key: "pos_card", label: "app.closing.figures.pos_card" },
] as const;

// Totals read off the POS and entered by hand; the checks compare them with the money taken in.
export const ControlFiguresCard = ({
  closing,
  editable,
  onSaved,
}: {
  closing: Closing;
  editable: boolean;
  onSaved: (closing: Closing) => void;
}) => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const translate = useTranslate();
  const { locale } = useAppConfig();
  const figures = closing.summary.control_figures;

  const [values, setValues] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      FIGURES.map(({ key }) => [
        key,
        figures[key] !== undefined
          ? amountText(figures[key], locale.number_locale)
          : "",
      ]),
    ),
  );
  const [busy, setBusy] = useState(false);

  // Empty removes a figure (the check shows "no data" again).
  const parsed = (key: string) =>
    values[key]?.trim() ? parseTypedAmount(values[key]) : null;
  const invalid = FIGURES.some(
    ({ key }) => values[key]?.trim() && parsed(key) === null,
  );

  const save = async () => {
    setBusy(true);
    try {
      const result = await dataProvider.saveControlFigures(closing.event.id, {
        pos_cash: parsed("pos_cash"),
        pos_card: parsed("pos_card"),
      });
      notify("app.closing.figures.saved", { type: "success" });
      onSaved(result);
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.figures.title")}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {translate("app.closing.figures.hint")}
        </Typography>
        <Stack spacing={2} sx={{ maxWidth: 360 }}>
          {FIGURES.map(({ key, label }) => (
            <TextField
              key={key}
              size="small"
              label={translate(label)}
              value={values[key] ?? ""}
              disabled={!editable}
              error={Boolean(values[key]?.trim()) && parsed(key) === null}
              onChange={(e) => setValues({ ...values, [key]: e.target.value })}
              slotProps={{ htmlInput: { inputMode: "decimal" } }}
            />
          ))}
        </Stack>
        {editable && (
          <Button
            sx={{ mt: 2 }}
            variant="contained"
            disabled={busy || invalid}
            onClick={() => void save()}
          >
            {translate("ra.action.save")}
          </Button>
        )}
      </CardContent>
    </Card>
  );
};
