import { useState } from "react";
import { useDataProvider, useNotify, useTranslate } from "react-admin";
import {
  Box,
  Alert,
  Button,
  Card,
  CardContent,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import type { AppDataProvider } from "../../providers/dataProvider";
import type { Closing } from "./types";
import { useClosingLabels } from "./labels";
import { amountText, typedAmount, useWholeMoney } from "./money";

// Allocating the surplus to the configured pots, with the previous events for comparison. Deciding again
// overwrites the decision.
export const DecisionCard = ({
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
  const labels = useClosingLabels();
  const money = useWholeMoney();
  const { locale } = useAppConfig();
  const { event, pots, summary } = closing;

  const [amounts, setAmounts] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      pots.map((pot) => [
        pot,
        event.allocations?.[pot] !== undefined
          ? amountText(event.allocations[pot], locale.number_locale)
          : "",
      ]),
    ),
  );
  const [busy, setBusy] = useState(false);

  const parsed = Object.fromEntries(
    pots.map((pot) => [pot, typedAmount(amounts[pot] ?? "")]),
  );
  const invalid = Object.values(parsed).includes(null);
  const allocated = Object.values(parsed).reduce<number>(
    (sum, value) => sum + (value ?? 0),
    0,
  );
  const available = Math.max(summary.surplus, 0);
  const remaining = available - allocated;

  const decide = async () => {
    setBusy(true);
    try {
      const result = await dataProvider.decideClosing(
        event.id,
        Object.fromEntries(pots.map((pot) => [pot, parsed[pot] ?? 0])),
      );
      notify("app.closing.decision.saved", { type: "success" });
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
          {translate("app.closing.decision.title")}
        </Typography>
        <Typography variant="body2" sx={{ mb: 2 }}>
          {summary.surplus > 0
            ? translate("app.closing.decision.to_allocate", {
                amount: money(summary.surplus),
              })
            : translate("app.closing.decision.nothing")}
        </Typography>

        <Stack spacing={2} sx={{ maxWidth: 360 }}>
          {pots.map((pot) => (
            <TextField
              key={pot}
              size="small"
              label={labels.pot(pot)}
              value={amounts[pot] ?? ""}
              disabled={!editable}
              error={parsed[pot] === null}
              onChange={(e) =>
                setAmounts({ ...amounts, [pot]: e.target.value })
              }
              slotProps={{ htmlInput: { inputMode: "decimal" } }}
            />
          ))}
        </Stack>

        <Typography
          variant="body2"
          color={remaining < 0 ? "error" : "text.secondary"}
          sx={{ mt: 1 }}
        >
          {translate("app.closing.decision.allocated", {
            allocated: money(allocated),
            remaining: money(remaining),
          })}
        </Typography>

        {event.decided_at && (
          <Alert severity="success" sx={{ mt: 2 }}>
            {translate("app.closing.decision.decided", {
              date: new Date(event.decided_at).toLocaleString(
                locale.number_locale,
              ),
            })}
            {event.decided_by
              ? ` ${translate("app.closing.decision.decided_by", { name: event.decided_by })}`
              : ""}
            . {translate("app.closing.decision.decided_again")}
          </Alert>
        )}

        {editable && (
          <Button
            variant="contained"
            sx={{ mt: 2 }}
            disabled={busy || invalid || remaining < 0}
            onClick={() => void decide()}
          >
            {translate("app.closing.decision.save")}
          </Button>
        )}

        {closing.previous.length > 0 && (
          <>
            <Typography variant="subtitle2" sx={{ mt: 3, mb: 1 }}>
              {translate("app.closing.decision.previous")}
            </Typography>
            <Box sx={{ overflowX: "auto" }}>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>
                      {translate("app.closing.decision.event")}
                    </TableCell>
                    <TableCell align="right">
                      {translate("app.closing.decision.income")}
                    </TableCell>
                    <TableCell align="right">
                      {translate("app.closing.decision.expenses")}
                    </TableCell>
                    <TableCell align="right">
                      {translate("app.closing.decision.surplus")}
                    </TableCell>
                    {pots.map((pot) => (
                      <TableCell key={pot} align="right">
                        {labels.pot(pot)}
                      </TableCell>
                    ))}
                  </TableRow>
                </TableHead>
                <TableBody>
                  {closing.previous.map((previous) => (
                    <TableRow key={previous.id}>
                      <TableCell>{previous.name}</TableCell>
                      <TableCell align="right">
                        {previous.has_income ? money(previous.income) : "—"}
                      </TableCell>
                      <TableCell align="right">
                        {money(previous.expenses)}
                      </TableCell>
                      <TableCell align="right">
                        {previous.has_income ? money(previous.surplus) : "—"}
                      </TableCell>
                      {pots.map((pot) => (
                        <TableCell key={pot} align="right">
                          {previous.allocations?.[pot] !== undefined
                            ? money(previous.allocations[pot])
                            : "—"}
                        </TableCell>
                      ))}
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Box>
            <Typography variant="caption" color="text.secondary">
              {translate("app.closing.decision.no_income")}
            </Typography>
          </>
        )}
      </CardContent>
    </Card>
  );
};
