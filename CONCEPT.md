# Bilagsapparat

**Expense tracking, budgeting and closing for demoparties.**

Bilagsapparat collects receipts and invoices during a demoparty, keeps the budget up to date in real time,
reconciles income at the end of the event and produces a clean export for the accountant. It is self-hosted,
runs as a single binary and is configured per party — every party runs its own instance.

## 1. Goals

- **Fast capture under stress:** a helper photographs a receipt and is done in under 20 seconds.
- **Always know where the budget stands:** forecasts are replaced by actual costs as receipts come in.
- **A reliable closing:** income is reconciled against cash counts and sales; the surplus allocation
  (e.g. compo prize money) is decided on solid numbers.
- **Comparable across years:** costs per category and budget item can be compared over all past events.
- **Accountant-ready:** CSV, Excel and a ZIP of all documents at the push of a button.
- **Generic:** nothing party-specific in the code — everything comes from configuration or master data.

## 2. Architecture

Built on the [`apparat-blueprint`](https://github.com/potibm/apparat-blueprint) template.

| Concern    | Choice                                                                                                       |
| ---------- | ------------------------------------------------------------------------------------------------------------ |
| Backend    | Go, Gin, GORM; single binary with the frontend embedded                                                      |
| API        | REST in the `ra-data-json-server` dialect (`_start/_end`, `_sort/_order`, `X-Total-Count`), RFC 7807 errors  |
| Frontend   | React Admin 5 (+ a small mobile quick-capture view outside the admin layout)                                 |
| Database   | SQLite (WAL, foreign keys), GORM AutoMigrate, soft deletes, audit columns                                    |
| Files      | Local filesystem, served **only** through authenticated endpoints (never from the public `/media` directory) |
| Auth       | Any OIDC provider (e.g. Rauthy); admin role via a configurable groups claim                                  |
| Config     | YAML via Viper (`config.yaml` → `config.local.yaml` → `.env` → environment → flags)                          |
| Deployment | One instance per party (container + volume), off-site backups of database and uploads                        |

### Roles

- **Admins** (members of the configured admin group): budget, review, income, closing, reimbursements, export, master data.
- **Everyone else** (any authenticated user): capture receipts, see their own expenses and reimbursement status,
  maintain their own payout details (IBAN or PayPal). Ownership is enforced in the backend, not the frontend.

### UI principle: React Admin first, logic in the backend

Screens use stock React Admin components wherever possible (`<List>`, `<Datagrid>`, `<Edit>`, `<Show>`,
`<ReferenceInput>`, `<ArrayInput>`, bulk actions, filter presets). Anything that needs calculation — budget
summaries, closing checks, cost trends — is computed by the backend and exposed as a read-only resource,
so the frontend can render it with standard fields. Custom components are limited to:

1. the mobile quick-capture layout,
2. the document viewer in the review screen,
3. charts,
4. dashboard tiles.

## 3. Domain overview

Details: [docs/data-model.md](docs/data-model.md).

- **Master data** (global, comparable across years): categories and budget items with stable keys.
- **Events** with a lifecycle `planning → running → closing → locked`.
- **Event budget items** link a budget item to an event and hold the forecast.
- **Expenses** (one per receipt/invoice) with tax lines, documents, payment status and payment method.
- **Income**: income sources (presale, card, cash, sponsors), optional cash register with shift handovers,
  optional sales counts from a POS system.
- **Closing decision** stored on the event (allocation per pot, decided at/by).

All money is stored in integer minor units. The amount basis for budgeting (net or gross) is configurable.

## 4. Workflows

### A. Before the party — rollover and forecast

When a new event is created, the recurring budget items of the **previous event** (not "year − 1" — events
can be skipped) are offered for takeover, each with a proposed forecast (last actual, or the last known value).
Admins select and adjust; implemented as a bulk action on the previous event's budget list.

### B. During the party — capture and review

**Effective amount** per event budget item:

- while the item is open: `effective = max(forecast, Σ actual)`
- once marked complete: `effective = Σ actual`

A single partial receipt therefore never makes the budget look better than planned.

**Quick capture** (mobile, `/quick`):

1. take a photo (downscaled in the browser before upload),
2. enter the amount printed on the receipt,
3. pick the budget item (recently used items first, search, "misc" fallback per category),
4. who paid: "me — please reimburse", "the organization via …" (configured payment methods) or
   "invoice — the organization still has to pay" (with due date),
5. save — the expense counts toward actuals immediately.

**Review** (admins): split view with the document on the left and the form on the right; vendor, date, tax
lines (multiple VAT rates per receipt), budget item, payment status. "Reviewed & next" walks through the inbox.

**Invoices**: PDF or XML upload; embedded ZUGFeRD / Factur-X data or plain XRechnung is parsed first and
pre-fills the form. No OCR in v1.

**Cash handovers** (optional module) are recorded per shift.

There is no live income figure during the event; income is only needed at closing.

### C. Closing

1. **Income sources:** run the configured importers (presale, card payments, POS sales), enter sponsors,
   count the cash register.
2. **Checks:** configurable reconciliation rules compare two sums and show the difference against a tolerance,
   e.g. _money received vs. items sold_. The cash register's income is everything handed over during the event
   plus what is left at the final count, minus the opening balance.
3. **Excel export** at any time, to recalculate everything independently (see [docs/excel-export.md](docs/excel-export.md)).
4. **Decide:** surplus = income − expenses; amounts are allocated to configured pots (e.g. prize money,
   reserve). The decision is stored on the event; previous events are shown for comparison.

### D. After the party — accounting

- Missing-receipts filter.
- One "to transfer" list: open invoices and open reimbursements, sorted by due date; mark as paid with date.
  Invoices count as actual cost from upload, independent of payment.
  The closing shows "still to transfer" so outgoing money is visible before allocations are paid out.
- Export: CSV + Excel + ZIP of all documents for the accountant.
- Lock the event (read-only) once the export is done.

### E. Reporting — cost trends

Statistics page (admins), all events side by side, on the amount basis:

- Result: income, expenses and surplus per event plus the pot allocations (past figures for events before
  the app).
- Categories: stacked bars per event and a table category × event with the change against the previous event.
- Budget items: table item × event (filterable by category); ticked items as lines over the events.
- Forecast vs. actual of one event: per category as bars, per budget item with the difference.

## 5. Generalization

Every party runs its own instance. Party-specific behaviour comes from four places — never from code:

| Layer         | Examples                                                                            | Lives in                         |
| ------------- | ----------------------------------------------------------------------------------- | -------------------------------- |
| Configuration | currency, locale, VAT rates, amount basis, auth, payment methods, checks, pots      | `config.yaml`                    |
| Modules       | reimbursements, cash register, sales reconciliation, surplus allocation, e-invoices | switched in config               |
| Adapters      | importers for ticketing, card payments, POS; generic CSV fallback                   | selected in config               |
| Master data   | categories, budget items, sponsors                                                  | database, seeded from a template |

Details: [docs/configuration.md](docs/configuration.md), [docs/importers.md](docs/importers.md).

## 6. Further documentation

- [docs/data-model.md](docs/data-model.md) — entities and fields
- [docs/configuration.md](docs/configuration.md) — configuration reference, [example](docs/config.example.yaml)
- [docs/importers.md](docs/importers.md) — importer contract
- [docs/excel-export.md](docs/excel-export.md) — workbook layout
- [docs/decisions.md](docs/decisions.md) — decision log
