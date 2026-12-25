import { useTranslate } from "react-admin";
import {
  Box,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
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
import { StickyCell } from "./StickyCell";
import { Change } from "./Change";
import { useCompactMoney } from "./format";
import { foldSeries } from "./fold";
import { useChartColors } from "./palette";
import { valueAt, type Statistics } from "./types";

const OTHER = "other";

// Actual costs per category and event: stacked per event, and as a table with the change against the
// previous event.
export const CategoriesTab = ({ statistics }: { statistics: Statistics }) => {
  const translate = useTranslate();
  const money = useWholeMoney();
  const compact = useCompactMoney();
  const colors = useChartColors();
  const theme = useTheme();
  const { events, categories } = statistics;
  const { shown, other } = foldSeries(categories);

  const data = events.map((event) => {
    const row: Record<string, string | number> = { name: event.name };
    for (const category of shown) {
      row[String(category.id)] = category.actual[event.id] ?? 0;
    }
    if (other.length > 0) {
      row[OTHER] = other.reduce((sum, c) => sum + (c.actual[event.id] ?? 0), 0);
    }
    return row;
  });

  return (
    <>
      <ChartBox height={360}>
        <BarChart data={data}>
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
          {shown.map((category, i) => (
            <Bar
              key={category.id}
              dataKey={String(category.id)}
              name={category.name}
              stackId="actual"
              fill={colors.series[i]}
              stroke={theme.palette.background.paper}
              strokeWidth={1}
            />
          ))}
          {other.length > 0 && (
            <Bar
              dataKey={OTHER}
              name={translate("app.statistics.other")}
              stackId="actual"
              fill={colors.neutral}
              stroke={theme.palette.background.paper}
              strokeWidth={1}
            />
          )}
        </BarChart>
      </ChartBox>

      <Box sx={{ overflowX: "auto" }}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <StickyCell>{translate("app.statistics.category")}</StickyCell>
              {events.map((event) => (
                <TableCell key={event.id} align="right">
                  {event.name}
                </TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {categories.map((category) => (
              <TableRow key={category.id}>
                <StickyCell>{category.name}</StickyCell>
                {events.map((event) => (
                  <TableCell key={event.id} align="right">
                    {category.actual[event.id] !== undefined
                      ? money(category.actual[event.id])
                      : "—"}
                    <Change
                      current={valueAt(category.actual, event.id)}
                      previous={valueAt(category.actual, event.previous?.id)}
                    />
                  </TableCell>
                ))}
              </TableRow>
            ))}
            <TableRow>
              <StickyCell sx={{ fontWeight: 700 }}>
                {translate("app.statistics.total")}
              </StickyCell>
              {events.map((event) => (
                <TableCell
                  key={event.id}
                  align="right"
                  sx={{ fontWeight: 700 }}
                >
                  {money(event.actual)}
                  <Change
                    current={event.actual}
                    previous={event.previous?.actual}
                  />
                </TableCell>
              ))}
            </TableRow>
          </TableBody>
        </Table>
      </Box>
    </>
  );
};
