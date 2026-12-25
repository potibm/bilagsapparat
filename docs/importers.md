# Importers

Every external source is read through an adapter that maps a file to a small, fixed internal shape.
A **generic CSV importer** with a stored column mapping (import profile) is always available, so a new
party can start without writing an adapter.

| Importer type         | Internal shape                                                     | Target                                                |
| --------------------- | ------------------------------------------------------------------ | ----------------------------------------------------- |
| Presale (ticket shop) | `{date, article?, count?, unit_price?, gross, fees, vat_rate?}`    | `IncomeSource` rows                                   |
| Card payments         | `{date, gross, fees}`                                              | `IncomeSource` rows                                   |
| POS sales             | `{article, kind, count, unit_price, vat_rate, payment_split?}`     | `SalesCount` rows                                     |
| Legacy expenses       | `{event_year, item_key, category, net, vat_rate, note}`            | `Event`, `EventBudgetItem`, `Expense (source=import)` |
| Legacy summaries      | `{event_year, income, sponsoring, expenses, surplus, allocations}` | `Event.legacy_summary`                                |

Importers are idempotent: re-importing the same file (same hash / `import_ref`) replaces the previous import
instead of duplicating it. Fees reported by an importer are booked as expenses automatically.

Legacy imports run as a CLI subcommand (`bilagsapparat import legacy <file>`).

## Legacy expenses (implemented)

`go run . import legacy <file.csv>` reads the CSV written by `cat.py` (evoke-bilagsapparat-data):

| Column                 | Use                                                                                          |
| ---------------------- | -------------------------------------------------------------------------------------------- |
| `Year`                 | One event per year, named `<party.name> <Year>`, status `locked` (matched by year)           |
| `Category`             | Master category (matched by name; required column, an empty value → "Imported")              |
| `Billing_Account`      | Budget item key, snake_case (matched by key)                                                 |
| `Billing_Account_Name` | Budget item name (required column, an empty value → the key)                                 |
| `Net_Cost`, `VAT_Rate` | Amounts; VAT and gross are **computed** per row (rounded to cents), never read from the file |

`Item` becomes the expense description; `VAT_Amount`, `Total` and `Notes` are ignored. Every row becomes
an `Expense` (`source=import`, reviewed, paid by the organization, one tax line, read-only in the UI). Per
event and budget item the summed amount (net or gross, following `tax.amount_basis`) is also stored as
forecast, and the item is marked complete, so forecast = actual for past events. Running it again updates
the same records and replaces the event's imported expenses; expenses captured in the app are never touched. Existing budget items keep their `recurring` and
fallback flags; name and category follow the CSV. Any invalid row aborts the import before anything is
written, with all offending line numbers.

## Seeding

- `go run . database seed` — master data from `seed.template` (`demoparty-default`, `evoke`); also runs
  automatically on first start. Only seeds into an empty database.
- `go run . database seed --test-data` — additionally realistic test data for a test system: five events
  with a gap year (locked, locked, locked, closing, planning; second weekend of August), budgets that grow
  about 4 % a year with noise, ~70 % of the closing event's items complete, an admin and six members with
  valid (generated) IBANs. Reproducible (fixed seed); only into a database without events.

## Planned: automated POS reconciliation

Today the POS totals (`pos_cash`, `pos_card`) are read off the POS and entered by hand on the closing page,
and the presale and card totals are entered as income sources. Planned instead:

- **POS import** (`importers.pos`): read the POS sales export — for kasseapparat the purchases export
  (`Time, Purchase ID, Quantity, Product Name, VAT Rate, …, Total Gross Price, …, Payment Method` with
  `CASH`, `SUMUP`, `CC`, `VOUCHER`) — and fill `pos_cash` / `pos_card` automatically. The products' VAT rates
  then split the cash income's VAT exactly instead of at the default rate; vouchers are shown, not counted.
- **Card import** (`importers.card`): the card provider's transaction export (e.g. SumUp) with fees.
- **Presale import** for the ticket shop's own format (e.g. deineTickets), next to `generic_csv`.
