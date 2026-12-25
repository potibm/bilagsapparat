import { useState } from "react";
import { useTranslate } from "react-admin";
import {
  Box,
  Checkbox,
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
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useWholeMoney } from "../closing/money";
import { ChartBox } from "./ChartBox";
import { StickyCell } from "./StickyCell";
import { Change } from "./Change";
import { useCompactMoney } from "./format";
import { MAX_SERIES, useChartColors } from "./palette";
import { valueAt, type Statistics, type StatisticsSeries } from "./types";

const ALL = 0;
const INITIALLY_SHOWN = 3;

// The items with the largest actual in the latest event they were planned in, shown in the chart at first.
const largest = (items: StatisticsSeries[], eventIds: number[]) => {
  const latest = (item: StatisticsSeries) =>
    [...eventIds]
      .reverse()
      .map((id) => item.actual[id])
      .find((v) => v) ?? 0;
  return [...items]
    .sort((a, b) => latest(b) - latest(a))
    .slice(0, INITIALLY_SHOWN)
    .map((item) => item.id);
};

// Actual costs per master budget item over the events, filterable by category; ticked items are charted.
export const BudgetItemsTab = ({ statistics }: { statistics: Statistics }) => {
  const translate = useTranslate();
  const money = useWholeMoney();
  const compact = useCompactMoney();
  const colors = useChartColors();
  const theme = useTheme();
  const { events, categories, budget_items: allItems } = statistics;
  const eventIds = events.map((event) => event.id);

  const [category, setCategory] = useState(ALL);
  const items =
    category === ALL
      ? allItems
      : allItems.filter((item) => item.category_id === category);
  const [selected, setSelected] = useState<number[]>(() =>
    largest(allItems, eventIds),
  );

  const chooseCategory = (id: number) => {
    setCategory(id);
    setSelected(
      largest(
        id === ALL ? allItems : allItems.filter((i) => i.category_id === id),
        eventIds,
      ),
    );
  };

  const toggle = (id: number) =>
    setSelected((current) =>
      current.includes(id)
        ? current.filter((s) => s !== id)
        : current.length < MAX_SERIES
          ? [...current, id]
          : current,
    );

  // Colors follow the item: the position in the full list of ticked items, which keeps its order.
  const charted = allItems.filter((item) => selected.includes(item.id));
  const data = events.map((event) => {
    const row: Record<string, string | number | null> = { name: event.name };
    for (const item of charted) {
      row[String(item.id)] = item.actual[event.id] ?? null;
    }
    return row;
  });

  return (
    <>
      <TextField
        select
        size="small"
        label={translate("app.statistics.category")}
        value={category}
        onChange={(e) => chooseCategory(Number(e.target.value))}
        sx={{ minWidth: 220, mt: 1 }}
      >
        <MenuItem value={ALL}>{translate("app.statistics.all")}</MenuItem>
        {categories.map((c) => (
          <MenuItem key={c.id} value={c.id}>
            {c.name}
          </MenuItem>
        ))}
      </TextField>

      {charted.length > 0 ? (
        <ChartBox>
          <LineChart data={data}>
            <CartesianGrid vertical={false} stroke={colors.grid} />
            <XAxis dataKey="name" tick={{ fill: colors.text, fontSize: 12 }} />
            <YAxis
              tickFormatter={compact}
              tick={{ fill: colors.text, fontSize: 12 }}
              width={72}
            />
            <Tooltip
              formatter={(value) => money(Number(value))}
              contentStyle={{ background: theme.palette.background.paper }}
            />
            <Legend />
            {charted.map((item, i) => (
              <Line
                key={item.id}
                dataKey={String(item.id)}
                name={item.name}
                stroke={colors.series[i]}
                strokeWidth={2}
                dot={{ r: 4 }}
              />
            ))}
          </LineChart>
        </ChartBox>
      ) : (
        <Typography variant="body2" color="text.secondary" sx={{ my: 2 }}>
          {translate("app.statistics.items.pick")}
        </Typography>
      )}

      <Box sx={{ overflowX: "auto" }}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <StickyCell>{translate("app.statistics.items.item")}</StickyCell>
              {events.map((event) => (
                <TableCell key={event.id} align="right">
                  {event.name}
                </TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {items.map((item) => (
              <TableRow key={item.id} hover>
                <StickyCell sx={{ whiteSpace: "nowrap" }}>
                  <Checkbox
                    size="small"
                    checked={selected.includes(item.id)}
                    disabled={
                      !selected.includes(item.id) &&
                      selected.length >= MAX_SERIES
                    }
                    onChange={() => toggle(item.id)}
                  />
                  {item.name}
                </StickyCell>
                {events.map((event) => (
                  <TableCell key={event.id} align="right">
                    {item.actual[event.id] !== undefined
                      ? money(item.actual[event.id])
                      : "—"}
                    <Change
                      current={valueAt(item.actual, event.id)}
                      previous={valueAt(item.actual, event.previous?.id)}
                    />
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Box>
      <Typography variant="caption" color="text.secondary">
        {translate("app.statistics.items.hint", { max: MAX_SERIES })}
      </Typography>
    </>
  );
};
