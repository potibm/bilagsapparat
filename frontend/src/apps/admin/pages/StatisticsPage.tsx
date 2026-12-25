import { useEffect, useMemo, useState } from "react";
import { Loading, Title, useDataProvider, useTranslate } from "react-admin";
import {
  Alert,
  Box,
  Card,
  CardContent,
  MenuItem,
  Tab,
  Tabs,
  TextField,
} from "@mui/material";
import type { AppDataProvider } from "../providers/dataProvider";
import type { Statistics } from "./statistics/types";
import { ResultTab } from "./statistics/ResultTab";
import { CategoriesTab } from "./statistics/CategoriesTab";
import { BudgetItemsTab } from "./statistics/BudgetItemsTab";
import { ForecastTab } from "./statistics/ForecastTab";

const TABS = ["result", "categories", "items", "forecast"] as const;
type TabKey = (typeof TABS)[number];

// How many of the latest events the charts and tables show; 0 = all. Many years make the tables too wide.
const RANGES = [5, 10, 0] as const;
const DEFAULT_RANGE = 5;

// Links every event to the one before it, so the change stays visible at the start of a shorter range, and
// keeps only the latest `range` events.
const inRange = (statistics: Statistics, range: number): Statistics => {
  const events = statistics.events.map((event) => ({ ...event }));
  events.forEach((event, i) => {
    event.previous = events[i - 1];
  });
  return {
    ...statistics,
    events: range === 0 ? events : events.slice(-range),
  };
};

// All events compared (CONCEPT.md: comparable across years): results, costs per category and budget item,
// and forecast against actual.
export const StatisticsPage = () => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const translate = useTranslate();
  const [statistics, setStatistics] = useState<Statistics | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<TabKey>("result");
  const [range, setRange] = useState<number>(DEFAULT_RANGE);
  const shown = useMemo(
    () => (statistics ? inRange(statistics, range) : null),
    [statistics, range],
  );

  useEffect(() => {
    let active = true;
    dataProvider
      .getStatistics()
      .then((result) => {
        if (active) setStatistics(result);
      })
      .catch((e: Error) => {
        if (active) setError(e.message);
      });
    return () => {
      active = false;
    };
  }, [dataProvider]);

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!statistics || !shown) return <Loading />;

  return (
    <Box sx={{ py: 2 }}>
      <Title title="app.statistics.title" />
      {statistics.events.length === 0 ? (
        <Alert severity="info">{translate("app.home.no_event")}</Alert>
      ) : (
        <Card>
          <Box
            sx={{
              display: "flex",
              alignItems: "center",
              flexWrap: "wrap",
              gap: 1,
              pr: 2,
            }}
          >
            <Tabs
              value={tab}
              onChange={(_, value: TabKey) => setTab(value)}
              variant="scrollable"
              allowScrollButtonsMobile
              sx={{ flex: 1, minWidth: 0 }}
            >
              {TABS.map((key) => (
                <Tab
                  key={key}
                  value={key}
                  label={translate(`app.statistics.tabs.${key}`)}
                />
              ))}
            </Tabs>
            {tab !== "forecast" && statistics.events.length > DEFAULT_RANGE && (
              <TextField
                select
                size="small"
                label={translate("app.statistics.range.label")}
                value={range}
                onChange={(e) => setRange(Number(e.target.value))}
                sx={{ minWidth: 160, my: 1 }}
              >
                {RANGES.map((value) => (
                  <MenuItem key={value} value={value}>
                    {value === 0
                      ? translate("app.statistics.range.all", {
                          count: statistics.events.length,
                        })
                      : translate("app.statistics.range.last", {
                          count: value,
                        })}
                  </MenuItem>
                ))}
              </TextField>
            )}
          </Box>
          <CardContent>
            {tab === "result" && <ResultTab statistics={shown} />}
            {tab === "categories" && <CategoriesTab statistics={shown} />}
            {tab === "items" && <BudgetItemsTab statistics={shown} />}
            {tab === "forecast" && <ForecastTab statistics={statistics} />}
          </CardContent>
        </Card>
      )}
    </Box>
  );
};
