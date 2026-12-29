import { expect, type APIRequestContext } from "@playwright/test";

// The test data of `database seed --test-data` has events, budgets and users, but nothing was spent or
// earned yet. This adds expenses, vendors, income and the cash count through the API, so the screenshots
// show a used instance. Everything is made up.

interface Event {
  id: number;
  name: string;
  year: number;
  starts_at: string;
  ends_at: string;
  status: string;
}

interface BudgetItem {
  id: number;
  key: string;
  forecast_amount: number;
}

const VENDORS = [
  "Stage & Light Rental",
  "Printshop Nord",
  "Catering Collective",
  "Hardware Store West",
  "City Utilities",
];

const VAT = 1900;

// Whole units, as on a quote.
const round = (cents: number) => Math.round(cents / 100) * 100;

const addDays = (date: string, days: number) => {
  const result = new Date(`${date}T00:00:00Z`);
  result.setUTCDate(result.getUTCDate() + days);
  return result.toISOString().slice(0, 10);
};

// Small seeded generator (mulberry32): the same amounts on every run.
const randomGenerator = (seed: number) => () => {
  seed = (seed + 0x6d2b79f5) | 0; // NOSONAR: wraps to 32 bit, Math.trunc would not
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};

const api = async <T>(
  request: APIRequestContext,
  method: "get" | "post" | "put",
  path: string,
  data?: unknown,
): Promise<T> => {
  const response = await request[method](`/api/admin/${path}`, { data });
  expect(response.ok(), `${method} ${path}: ${await response.text()}`).toBe(
    true,
  );
  return (await response.json()) as T;
};

interface Context {
  request: APIRequestContext;
  random: () => number;
  vendors: number[];
}

const createVendors = async (request: APIRequestContext) => {
  const ids: number[] = [];
  for (const name of VENDORS) {
    const vendor = await api<{ id: number }>(request, "post", "vendors", {
      name,
    });
    ids.push(vendor.id);
  }
  return ids;
};

/** One expense per budget item; returns their net total. */
const createExpenses = async (
  { request, random, vendors }: Context,
  event: Event,
  items: BudgetItem[],
) => {
  // In the event being planned only a few things are ordered already.
  const spent = event.status === "planning" ? items.slice(0, 4) : items;
  let total = 0;

  for (const [index, item] of spent.entries()) {
    const net = round(item.forecast_amount * (0.75 + random() * 0.35));
    const open = event.status === "closing" && index % 6 === 0;
    const expense = await api<{ id: number }>(request, "post", "expenses", {
      event_budget_item_id: item.id,
      vendor_id: vendors[index % vendors.length],
      date: `${event.year}-07-${String((index % 27) + 1).padStart(2, "0")}`,
      payment_status: open ? "invoice_open" : "paid_by_org",
      payment_method: open ? "" : "bank_transfer",
      tax_lines: [{ tax_rate_bp: VAT, net_amount: net }],
    });
    total += net;

    if (!open) {
      await api(request, "post", `expenses/${expense.id}/review`, {
        decision: "reviewed",
      });
    }
  }

  return total;
};

/** The expense shown in review: not reviewed yet and with its receipt. */
const createReviewExpense = async (
  { request, vendors }: Context,
  event: Event,
  items: BudgetItem[],
  receipt: Buffer,
) => {
  const item = items.find((i) => i.key === "misc_venue") ?? items[0];
  const expense = await api<{ id: number }>(request, "post", "expenses", {
    event_budget_item_id: item.id,
    vendor_id: vendors[3],
    description: "Cable ties, gaffer tape and extension cords",
    invoice_number: "HW-2041",
    date: `${event.year}-08-07`,
    payment_status: "paid_by_org",
    payment_method: "debit_card",
    tax_lines: [{ tax_rate_bp: VAT, net_amount: 7300 }],
  });

  const uploaded = await request.post(
    `/api/admin/expenses/${expense.id}/documents`,
    {
      multipart: {
        file: { name: "receipt.png", mimeType: "image/png", buffer: receipt },
      },
    },
  );
  expect(uploaded.ok(), await uploaded.text()).toBe(true);

  return expense.id;
};

/** Income, shift handovers, final count and control figures, to match what was spent. */
const createIncome = async (
  { request, random }: Context,
  event: Event,
  expenses: number,
) => {
  // Gross income slightly above the gross expenses, growing a little from year to year.
  const total = expenses * 1.19 * (1.06 + random() * 0.12);
  const income = [
    { kind: "presale", name: "Presale tickets", share: 0.55, count: 320 },
    { kind: "card", name: "Card payments", share: 0.12, count: 0 },
    { kind: "sponsor", name: "Main sponsor", share: 0.14, count: 0 },
    { kind: "sponsor", name: "Hardware sponsor", share: 0.07, count: 0 },
  ];
  for (const { share, ...source } of income) {
    await api(request, "post", "income-sources", {
      ...source,
      event_id: event.id,
      date: event.starts_at,
      gross_amount: round(total * share),
      tax_rate_bp: VAT,
    });
  }

  // The rest comes in as cash: handed over after the shifts, the remainder counted at the end.
  const cash = round(total * 0.12);
  const handovers = [
    { shift: "Friday night", day: 0, time: "23:00" },
    { shift: "Saturday day", day: 1, time: "18:00" },
    { shift: "Saturday night", day: 1, time: "23:30" },
  ];
  for (const { shift, day, time } of handovers) {
    await api(request, "post", "cash-handovers", {
      event_id: event.id,
      shift,
      handed_at: `${addDays(event.starts_at, day)}T${time}`,
      amount: round(cash * 0.25),
      received_by: "Ada Admin",
      confirmed: true,
    });
  }
  const opening = 30000;
  const rest = opening + cash - 3 * round(cash * 0.25);
  await api(request, "put", `events/${event.id}/cash-register`, {
    opening_balance: opening,
    counts: {
      "5000": Math.floor(rest / 5000),
      "100": Math.round((rest % 5000) / 100),
    },
    counted: true,
  });
  await api(request, "put", `events/${event.id}/closing/control-figures`, {
    pos_cash: cash + 1500,
    pos_card: round(total * 0.12),
  });
};

const decideSurplus = async (request: APIRequestContext, event: Event) => {
  const { summary } = await api<{ summary: { surplus: number } }>(
    request,
    "get",
    `events/${event.id}/closing`,
  );
  if (summary.surplus <= 0) return;

  await api(request, "put", `events/${event.id}/closing/decision`, {
    allocations: { prize_money: round(summary.surplus * 0.5) },
  });
};

/** Fills the instance; returns the event being closed and the expense shown in review. */
export const createSampleData = async (
  request: APIRequestContext,
  receipt: Buffer,
) => {
  const context: Context = {
    request,
    random: randomGenerator(1),
    vendors: await createVendors(request),
  };

  const events = await api<Event[]>(
    request,
    "get",
    "events?_sort=year&_order=ASC&_start=0&_end=20",
  );
  const closing = events.find((event) => event.status === "closing")!;
  let reviewExpense = 0;

  for (const event of events) {
    const items = await api<BudgetItem[]>(
      request,
      "get",
      `event-budget-items?event_id=${event.id}&_start=0&_end=200`,
    );
    const setStatus = (status: string) =>
      api(request, "put", `events/${event.id}`, { ...event, status });
    // A locked event takes no changes, so it is reopened for them.
    const locked = event.status === "locked";
    if (locked) await setStatus("closing");

    let expenses = await createExpenses(context, event, items);
    if (event.id === closing.id) {
      reviewExpense = await createReviewExpense(context, event, items, receipt);
      expenses += 7300;
    }

    if (event.status !== "planning") {
      await createIncome(context, event, expenses);
    }
    if (locked) {
      await decideSurplus(request, event);
      await setStatus("locked");
    }
  }

  return { closingEvent: closing.id, reviewExpense };
};
