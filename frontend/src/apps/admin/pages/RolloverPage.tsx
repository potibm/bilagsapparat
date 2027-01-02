import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import {
  Button,
  Loading,
  Title,
  useDataProvider,
  useNotify,
  useTranslate,
} from "react-admin";
import {
  Alert,
  Box,
  Card,
  CardContent,
  Checkbox,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import { centsToUnits, formatMoney, unitsToCents } from "@core/money/money";
import type {
  AppDataProvider,
  RolloverResponse,
} from "../providers/dataProvider";

interface Selection {
  checked: boolean;
  forecast: string;
}

// Rollover wizard: offers the previous event's recurring budget items with a proposed forecast.
export const RolloverPage = () => {
  const { id = "" } = useParams();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const translate = useTranslate();
  const navigate = useNavigate();
  const { locale } = useAppConfig();

  const [data, setData] = useState<RolloverResponse | null>(null);
  const [selection, setSelection] = useState<Record<number, Selection>>({});
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    dataProvider
      .getRollover(id)
      .then((response) => {
        if (!active) return;
        setData(response);
        setSelection(
          Object.fromEntries(
            response.items.map((item) => [
              item.master_budget_item_id,
              {
                checked: !item.already_planned,
                forecast: String(centsToUnits(item.proposed_forecast) ?? 0),
              },
            ]),
          ),
        );
      })
      .catch((e: Error) => active && setError(e.message));
    return () => {
      active = false;
    };
  }, [dataProvider, id]);

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!data) return <Loading />;

  const money = (cents: number) =>
    formatMoney(cents, locale.number_locale, locale.currency);

  const update = (itemId: number, change: Partial<Selection>) =>
    setSelection((current) => ({
      ...current,
      [itemId]: { ...current[itemId], ...change },
    }));

  const chosen = data.items.filter(
    (item) =>
      !item.already_planned && selection[item.master_budget_item_id]?.checked,
  );

  const apply = async () => {
    setSaving(true);
    try {
      const { created } = await dataProvider.applyRollover(
        id,
        chosen.map((item) => ({
          master_budget_item_id: item.master_budget_item_id,
          forecast_amount:
            unitsToCents(selection[item.master_budget_item_id].forecast) ?? 0,
        })),
      );
      notify("app.rollover.created", {
        type: "success",
        messageArgs: { smart_count: created },
      });
      const filter = encodeURIComponent(
        JSON.stringify({ event_id: Number(id) }),
      );
      navigate(`/event-budget-items?filter=${filter}`);
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setSaving(false);
    }
  };

  return (
    <Card sx={{ mt: 2 }}>
      <Title title="app.rollover.title" />
      <CardContent>
        {data.previous_event === null ? (
          <Alert severity="info">{translate("app.rollover.no_previous")}</Alert>
        ) : (
          <>
            <Typography variant="body1" sx={{ mb: 2 }}>
              {translate("app.rollover.intro", {
                event: data.previous_event.name,
              })}
            </Typography>
            <Box sx={{ overflowX: "auto" }}>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell padding="checkbox" />
                    <TableCell>{translate("app.rollover.item")}</TableCell>
                    <TableCell align="right">
                      {translate("app.rollover.previous_forecast")}
                    </TableCell>
                    <TableCell align="right">
                      {translate("app.rollover.previous_actual")}
                    </TableCell>
                    <TableCell align="right">
                      {translate("app.rollover.forecast", {
                        currency: locale.currency,
                      })}
                    </TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {data.items.map((item) => {
                    const row = selection[item.master_budget_item_id];
                    return (
                      <TableRow key={item.master_budget_item_id}>
                        <TableCell padding="checkbox">
                          <Checkbox
                            checked={!item.already_planned && row?.checked}
                            disabled={item.already_planned}
                            onChange={(e) =>
                              update(item.master_budget_item_id, {
                                checked: e.target.checked,
                              })
                            }
                          />
                        </TableCell>
                        <TableCell>
                          {item.name}
                          {item.already_planned && (
                            <Typography
                              component="span"
                              variant="caption"
                              color="text.secondary"
                            >
                              {" "}
                              {translate("app.rollover.already_planned")}
                            </Typography>
                          )}
                        </TableCell>
                        <TableCell align="right">
                          {money(item.previous_forecast)}
                        </TableCell>
                        <TableCell align="right">
                          {money(item.previous_actual)}
                        </TableCell>
                        <TableCell align="right">
                          <TextField
                            type="number"
                            size="small"
                            value={row?.forecast ?? ""}
                            disabled={item.already_planned || !row?.checked}
                            onChange={(e) =>
                              update(item.master_budget_item_id, {
                                forecast: e.target.value,
                              })
                            }
                            slotProps={{ htmlInput: { step: 0.01, min: 0 } }}
                            sx={{ width: 140 }}
                          />
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            </Box>
          </>
        )}
        <Box sx={{ mt: 2, display: "flex", gap: 1 }}>
          <Button
            label={translate("app.rollover.create", {
              smart_count: chosen.length,
            })}
            variant="contained"
            disabled={saving || chosen.length === 0}
            onClick={apply}
          />
          <Button
            label="ra.action.back"
            onClick={() => navigate(`/events/${id}`)}
          />
        </Box>
      </CardContent>
    </Card>
  );
};
