import { MAX_SERIES } from "./palette";
import type { StatisticsSeries } from "./types";

const total = (series: StatisticsSeries) =>
  Object.values(series.actual).reduce((sum, value) => sum + value, 0);

// Splits series into the ones shown on their own (the largest, at most one less than there are colors,
// in their original order so colors follow the entity) and the rest, which is shown as "other".
export const foldSeries = (series: StatisticsSeries[]) => {
  if (series.length <= MAX_SERIES) return { shown: series, other: [] };

  const largest = new Set(
    [...series]
      .sort((a, b) => total(b) - total(a))
      .slice(0, MAX_SERIES - 1)
      .map((s) => s.id),
  );
  return {
    shown: series.filter((s) => largest.has(s.id)),
    other: series.filter((s) => !largest.has(s.id)),
  };
};
