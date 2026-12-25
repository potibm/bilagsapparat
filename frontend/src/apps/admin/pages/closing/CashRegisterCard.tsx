import { useState } from "react";
import { useDataProvider, useNotify, useTranslate } from "react-admin";
import {
  Box,
  Button,
  Card,
  CardContent,
  Divider,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import type { AppDataProvider } from "../../providers/dataProvider";
import type { Closing } from "./types";
import { amountText, typedAmount, useMoney, useWholeMoney } from "./money";

// The "denomination" of the small coins, entered as one amount (see closing.OtherCoins in the backend).
const OTHER_COINS = 1;

interface CardProps {
  closing: Closing;
  editable: boolean;
  onSaved: (closing: Closing) => void;
}

// Saving one part of the register keeps the other (opening balance and final count are stored together).
const useSaveRegister = (closing: Closing, onSaved: CardProps["onSaved"]) => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const [busy, setBusy] = useState(false);
  const register = closing.cash_register;

  const save = async (
    change: {
      opening_balance?: number;
      counts?: Record<string, number>;
      counted?: boolean;
    },
    message: string,
  ) => {
    setBusy(true);
    try {
      const result = await dataProvider.saveCashRegister(closing.event.id, {
        opening_balance:
          change.opening_balance ?? register?.opening_balance ?? 0,
        counts: change.counts ?? register?.counts ?? {},
        counted: change.counted ?? Boolean(register?.counted_at),
      });
      notify(message, { type: "success" });
      onSaved(result);
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  return { save, busy };
};

// 1. Before the party: the cash put into the register.
export const OpeningBalanceCard = ({
  closing,
  editable,
  onSaved,
}: CardProps) => {
  const { locale } = useAppConfig();
  const notify = useNotify();
  const translate = useTranslate();
  const { save, busy } = useSaveRegister(closing, onSaved);
  const [opening, setOpening] = useState(() =>
    amountText(
      closing.cash_register?.opening_balance ?? 0,
      locale.number_locale,
    ),
  );

  const submit = () => {
    const cents = typedAmount(opening);
    if (cents === null) {
      notify("app.closing.register.opening_not_number", { type: "warning" });
      return;
    }
    void save({ opening_balance: cents }, "app.closing.register.opening_saved");
  };

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.register.opening_title")}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {translate("app.closing.register.opening_hint")}
        </Typography>
        <Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
          <TextField
            size="small"
            label={translate("app.closing.register.opening")}
            value={opening}
            disabled={!editable}
            onChange={(e) => setOpening(e.target.value)}
            slotProps={{ htmlInput: { inputMode: "decimal" } }}
          />
          {editable && (
            <Button variant="contained" disabled={busy} onClick={submit}>
              {translate("ra.action.save")}
            </Button>
          )}
        </Stack>
      </CardContent>
    </Card>
  );
};

// 3. At the end: what is left in the register, counted per note and coin (unless the last count is recorded
// as a handover).
export const FinalCountCard = ({ closing, editable, onSaved }: CardProps) => {
  const money = useMoney();
  const translate = useTranslate();
  const { locale } = useAppConfig();
  const { save, busy } = useSaveRegister(closing, onSaved);
  const register = closing.cash_register;

  const [counts, setCounts] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      Object.entries(register?.counts ?? {}).map(([d, c]) => [
        d,
        Number(d) === OTHER_COINS
          ? amountText(c, locale.number_locale)
          : String(c),
      ]),
    ),
  );

  // The small coins are entered as one amount, stored as a count of the smallest unit.
  const countOf = (denomination: number) =>
    denomination === OTHER_COINS
      ? Math.max(0, typedAmount(counts[String(denomination)] ?? "") ?? 0)
      : Math.max(0, Math.floor(Number(counts[String(denomination)] || 0)));
  const total = closing.denominations.reduce(
    (sum, d) => sum + d * countOf(d),
    0,
  );
  const allCounts = () =>
    Object.fromEntries(
      closing.denominations.map((d) => [String(d), countOf(d)]),
    );

  const label = (denomination: number) =>
    new Intl.NumberFormat(locale.number_locale, {
      style: "currency",
      currency: locale.currency,
      minimumFractionDigits: denomination % 100 === 0 ? 0 : 2,
    }).format(denomination / 100);

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.register.final_title")}
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {translate("app.closing.register.final_hint")}
        </Typography>
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fill, minmax(150px, 1fr))",
            gap: 1,
          }}
        >
          {closing.denominations.map((denomination) =>
            denomination === OTHER_COINS ? null : (
              <Stack
                key={denomination}
                direction="row"
                spacing={1}
                sx={{ alignItems: "center" }}
              >
                <Typography
                  variant="body2"
                  sx={{ width: 64, textAlign: "right", flexShrink: 0 }}
                >
                  {label(denomination)}
                </Typography>
                <TextField
                  size="small"
                  value={counts[String(denomination)] ?? ""}
                  disabled={!editable}
                  onChange={(e) =>
                    setCounts({
                      ...counts,
                      [String(denomination)]: e.target.value.replace(/\D/g, ""),
                    })
                  }
                  slotProps={{
                    htmlInput: {
                      inputMode: "numeric",
                      "aria-label": translate("app.closing.register.count_of", {
                        denomination: label(denomination),
                      }),
                    },
                  }}
                  sx={{ width: 72 }}
                />
              </Stack>
            ),
          )}
        </Box>
        {closing.denominations.includes(OTHER_COINS) && (
          <TextField
            size="small"
            label={translate("app.closing.register.other_coins")}
            value={counts[String(OTHER_COINS)] ?? ""}
            disabled={!editable}
            error={
              Boolean(counts[String(OTHER_COINS)]?.trim()) &&
              typedAmount(counts[String(OTHER_COINS)] ?? "") === null
            }
            onChange={(e) =>
              setCounts({ ...counts, [String(OTHER_COINS)]: e.target.value })
            }
            helperText={translate("app.closing.register.other_coins_hint")}
            slotProps={{ htmlInput: { inputMode: "decimal" } }}
            sx={{ mt: 2 }}
          />
        )}
        <Typography variant="body2" sx={{ mt: 2 }}>
          {translate("app.closing.register.left")}{" "}
          <strong>{money(total)}</strong>
        </Typography>
        {register?.counted_at && (
          <Typography variant="caption" color="text.secondary">
            {translate("app.closing.register.counted", {
              date: new Date(register.counted_at).toLocaleString(
                locale.number_locale,
              ),
            })}
            {register.counted_by
              ? ` ${translate("app.closing.register.counted_by", { name: register.counted_by })}`
              : ""}
          </Typography>
        )}
        {editable && (
          <Stack direction="row" spacing={1} sx={{ mt: 2 }}>
            <Button
              disabled={busy}
              onClick={() =>
                void save(
                  { counts: allCounts(), counted: false },
                  "app.closing.register.draft_saved",
                )
              }
            >
              {translate("app.closing.register.save_draft")}
            </Button>
            <Button
              variant="contained"
              disabled={busy}
              onClick={() =>
                void save(
                  { counts: allCounts(), counted: true },
                  "app.closing.register.final_saved",
                )
              }
            >
              {translate("app.closing.register.final_done")}
            </Button>
          </Stack>
        )}
      </CardContent>
    </Card>
  );
};

// 4. The cash taken in: handovers + final count − opening balance.
export const CashResultCard = ({ closing }: { closing: Closing }) => {
  const money = useWholeMoney();
  const translate = useTranslate();
  const { summary } = closing;
  const finalCount = closing.cash_register?.counted_at
    ? summary.cash_counted
    : 0;

  const row = (label: string, value: string, strong = false) => (
    <Stack direction="row" sx={{ justifyContent: "space-between" }}>
      <Typography variant="body2" sx={{ fontWeight: strong ? 700 : 400 }}>
        {label}
      </Typography>
      <Typography variant="body2" sx={{ fontWeight: strong ? 700 : 400 }}>
        {value}
      </Typography>
    </Stack>
  );

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.register.result_title")}
        </Typography>
        <Stack spacing={0.5}>
          {row(
            translate("app.closing.register.handovers"),
            money(summary.handovers),
          )}
          {row(translate("app.closing.register.plus_final"), money(finalCount))}
          {row(
            translate("app.closing.register.minus_opening"),
            money(summary.cash_opening),
          )}
          <Divider />
          {row(
            translate("app.closing.register.cash_income"),
            money(summary.register_income),
            true,
          )}
        </Stack>
      </CardContent>
    </Card>
  );
};
