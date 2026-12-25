import { useState } from "react";
import { useTranslate } from "react-admin";
import {
  Box,
  MenuItem,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
  useTheme,
} from "@mui/material";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useWholeMoney } from "../closing/money";
import { ChartBox } from "./ChartBox";
import { useCompactMoney, usePercent } from "./format";
import { useChartColors } from "./palette";
import { changePercent, type Statistics } from "./types";

const ROW_HEIGHT = 44;
const MIN_CHART_HEIGHT = 200;

// The newest event with a plan: the one the comparison starts with.
const defaultEvent = (statistics: Statistics) =>
  [...statistics.events].reverse().find((event) => event.forecast > 0)?.id ??
  statistics.events.at(-1)?.id ??
  0;

// Forecast against actual of one event: per category as a chart, per budget item as a table with the
// difference.
export const ForecastTab = ({ statistics }: { statistics: Statistics }) => {
  const translate = useTranslate();
  const money = useWholeMoney();
  const compact = useCompactMoney();
  const percent = usePercent();
  const colors = useChartColors();
  const theme = useTheme();
  const [eventId, setEventId] = useState(() => defaultEvent(statistics));
  const event = statistics.events.find((e) => e.id === eventId);

  const planned = <T extends { forecast: Record<string, number> }>(
    series: T[],
  ) => series.filter((s) => s.forecast[eventId] !== undefined);
  const categories = planned(statistics.categories);
  const items = planned(statistics.budget_items);
  const categoryName = new Map(
    statistics.categories.map((c) => [c.id, c.name]),
  );

  const data = categories.map((category) => ({
    name: category.name,
    forecast: category.forecast[eventId] ?? 0,
    actual: category.actual[eventId] ?? 0,
  }));

  return (
    <>
      <TextField
        select
        size="small"
        label={translate("app.statistics.event")}
        value={eventId}
        onChange={(e) => setEventId(Number(e.target.value))}
        sx={{ minWidth: 220, mt: 1 }}
      >
        {statistics.events.map((e) => (
          <MenuItem key={e.id} value={e.id}>
            {e.name}
          </MenuItem>
        ))}
      </TextField>

      {categories.length === 0 ? (
        <Typography variant="body2" color="text.secondary" sx={{ my: 2 }}>
          {translate("app.statistics.forecast.none")}
        </Typography>
      ) : (
        <>
          <ChartBox
            height={Math.max(MIN_CHART_HEIGHT, data.length * ROW_HEIGHT + 60)}
          >
            <BarChart data={data} layout="vertical" barGap={2}>
              <CartesianGrid horizontal={false} stroke={colors.grid} />
              <XAxis
                type="number"
                tickFormatter={compact}
                tick={{ fill: colors.text, fontSize: 12 }}
              />
              <YAxis
                type="category"
                dataKey="name"
                width={160}
                tick={{ fill: colors.text, fontSize: 12 }}
              />
              <Tooltip
                formatter={(value) => money(Number(value))}
                contentStyle={{ background: theme.palette.background.paper }}
              />
              <Legend />
              <Bar
                dataKey="forecast"
                name={translate("app.statistics.forecast.forecast")}
                fill={colors.neutral}
                radius={[0, 4, 4, 0]}
              />
              <Bar
                dataKey="actual"
                name={translate("app.statistics.forecast.actual")}
                fill={colors.series[0]}
                radius={[0, 4, 4, 0]}
              />
            </BarChart>
          </ChartBox>

          <Box sx={{ overflowX: "auto" }}>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{translate("app.statistics.category")}</TableCell>
                  <TableCell>
                    {translate("app.statistics.items.item")}
                  </TableCell>
                  <TableCell align="right">
                    {translate("app.statistics.forecast.forecast")}
                  </TableCell>
                  <TableCell align="right">
                    {translate("app.statistics.forecast.actual")}
                  </TableCell>
                  <TableCell align="right">
                    {translate("app.statistics.forecast.difference")}
                  </TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {items.map((item) => {
                  const forecast = item.forecast[eventId] ?? 0;
                  const actual = item.actual[eventId] ?? 0;
                  const change = changePercent(actual, forecast);
                  return (
                    <TableRow key={item.id}>
                      <TableCell>
                        {categoryName.get(item.category_id ?? 0)}
                      </TableCell>
                      <TableCell>
                        {item.name}
                        {item.complete?.[eventId] && (
                          <Typography
                            component="span"
                            variant="caption"
                            color="text.secondary"
                          >
                            {" "}
                            · {translate("app.statistics.forecast.complete")}
                          </Typography>
                        )}
                      </TableCell>
                      <TableCell align="right">{money(forecast)}</TableCell>
                      <TableCell align="right">{money(actual)}</TableCell>
                      <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                        {money(actual - forecast)}
                        {change !== null && ` (${percent(change)})`}
                      </TableCell>
                    </TableRow>
                  );
                })}
                {event && (
                  <TableRow>
                    <TableCell colSpan={2} sx={{ fontWeight: 700 }}>
                      {translate("app.statistics.total")}
                    </TableCell>
                    <TableCell align="right" sx={{ fontWeight: 700 }}>
                      {money(event.forecast)}
                    </TableCell>
                    <TableCell align="right" sx={{ fontWeight: 700 }}>
                      {money(event.actual)}
                    </TableCell>
                    <TableCell align="right" sx={{ fontWeight: 700 }}>
                      {money(event.actual - event.forecast)}
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </Box>
          <Typography variant="caption" color="text.secondary">
            {translate("app.statistics.forecast.hint")}
          </Typography>
        </>
      )}
    </>
  );
};
