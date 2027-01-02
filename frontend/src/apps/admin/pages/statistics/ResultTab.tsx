import { useTranslate } from "react-admin";
import {
  Box,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography,
  useTheme,
} from "@mui/material";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Legend,
  Line,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { useWholeMoney } from "../closing/money";
import { useClosingLabels } from "../closing/labels";
import { ChartBox } from "./ChartBox";
import { Change } from "./Change";
import { useCompactMoney } from "./format";
import { useChartColors } from "./palette";
import type { Statistics } from "./types";

// Income, expenses and surplus of every event; events without recorded income show only their expenses.
export const ResultTab = ({ statistics }: { statistics: Statistics }) => {
  const translate = useTranslate();
  const money = useWholeMoney();
  const compact = useCompactMoney();
  const colors = useChartColors();
  const theme = useTheme();
  const labels = useClosingLabels();
  const { events, pots } = statistics;

  const data = events.map((event) => ({
    name: event.name,
    income: event.has_income ? event.income : null,
    expenses: event.expenses,
    surplus: event.has_income ? event.surplus : null,
  }));

  return (
    <>
      <Typography variant="body2" color="text.secondary">
        {translate("app.statistics.result.hint", {
          basis: translate(`app.event.basis.${statistics.amount_basis}`),
        })}
      </Typography>
      <ChartBox>
        <ComposedChart data={data} barGap={2}>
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
          <Bar
            dataKey="income"
            name={translate("app.statistics.result.income")}
            fill={colors.series[0]}
            radius={[4, 4, 0, 0]}
          />
          <Bar
            dataKey="expenses"
            name={translate("app.statistics.result.expenses")}
            fill={colors.series[1]}
            radius={[4, 4, 0, 0]}
          />
          <Line
            dataKey="surplus"
            name={translate("app.statistics.result.surplus")}
            stroke={colors.series[2]}
            strokeWidth={2}
            dot={{ r: 4 }}
            connectNulls={false}
          />
        </ComposedChart>
      </ChartBox>

      <Box sx={{ overflowX: "auto" }}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>{translate("app.statistics.event")}</TableCell>
              <TableCell align="right">
                {translate("app.statistics.result.income")}
              </TableCell>
              <TableCell align="right">
                {translate("app.statistics.result.expenses")}
              </TableCell>
              <TableCell align="right">
                {translate("app.statistics.result.surplus")}
              </TableCell>
              {pots.map((pot) => (
                <TableCell key={pot} align="right">
                  {labels.pot(pot)}
                </TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {events.map((event) => {
              const { previous } = event;
              return (
                <TableRow key={event.id}>
                  <TableCell>{event.name}</TableCell>
                  <TableCell align="right">
                    {event.has_income ? money(event.income) : "—"}
                    {event.has_income && previous?.has_income && (
                      <Change
                        current={event.income}
                        previous={previous.income}
                      />
                    )}
                  </TableCell>
                  <TableCell align="right">
                    {money(event.expenses)}
                    <Change
                      current={event.expenses}
                      previous={previous?.expenses}
                    />
                  </TableCell>
                  <TableCell align="right">
                    {event.has_income ? money(event.surplus) : "—"}
                  </TableCell>
                  {pots.map((pot) => (
                    <TableCell key={pot} align="right">
                      {event.allocations?.[pot] !== undefined
                        ? money(event.allocations[pot])
                        : "—"}
                    </TableCell>
                  ))}
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </Box>
      <Typography variant="caption" color="text.secondary">
        {translate("app.closing.decision.no_income")}
      </Typography>
    </>
  );
};
