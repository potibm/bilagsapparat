// Types of the statistics page (GET /api/admin/statistics).

export interface StatisticsEvent {
  id: number;
  name: string;
  year: number;
  status: string;
  income: number;
  expenses: number;
  surplus: number;
  has_income: boolean;
  legacy: boolean;
  allocations: Record<string, number> | null;
  // Sums over the event's budget items (amount basis).
  forecast: number;
  actual: number;
  // The event before, also when it is outside the shown range (set by the page, not the API).
  previous?: StatisticsEvent;
}

// A category or master budget item with forecast and actual per event ID; events that did not plan it are
// missing from the maps.
export interface StatisticsSeries {
  id: number;
  key?: string;
  name: string;
  category_id?: number;
  forecast: Record<string, number>;
  actual: Record<string, number>;
  complete?: Record<string, boolean>;
}

export interface Statistics {
  amount_basis: "net" | "gross";
  pots: string[];
  // Oldest first.
  events: StatisticsEvent[];
  categories: StatisticsSeries[];
  budget_items: StatisticsSeries[];
}

// Change against the previous value in percent; null when there is nothing to compare with.
export const changePercent = (current?: number, previous?: number) =>
  current === undefined || previous === undefined || previous === 0
    ? null
    : ((current - previous) / Math.abs(previous)) * 100;

// The value of an event in a series map; undefined when the event did not plan it (or there is no event).
export const valueAt = (values: Record<string, number>, eventId?: number) =>
  eventId === undefined ? undefined : values[eventId];
