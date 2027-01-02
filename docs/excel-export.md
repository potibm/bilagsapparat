# Excel export

Purpose: after days of party madness, the closing team can recalculate every number independently of the app,
in a layout that resembles the spreadsheets treasurers typically use.

## Sheets

| Sheet          | Content                                                                                                                                                                                                    | Formulas                                                            |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| Expenses       | one row per tax line: date, item, category, net, VAT rate, VAT, gross, note, previous-event gross, change, budget item key, payment status, due date, paid at, payment method, paid by, document file name | VAT, gross, change; total row                                       |
| Categories     | per category: previous event, forecast, actual, change                                                                                                                                                     | `SUMIFS` on Expenses                                                |
| Budget         | per budget item: forecast, actual, effective, complete                                                                                                                                                     | `SUMIFS`; effective = `IF(complete, actual, MAX(forecast, actual))` |
| Income         | per income source: gross, VAT rate, count, total, VAT; sponsors                                                                                                                                            | totals and VAT                                                      |
| Cash register  | count per denomination, opening balance, cash income; shift handovers                                                                                                                                      | sums and difference                                                 |
| Reconciliation | sold items × price, fees; configured checks                                                                                                                                                                | difference in currency and %                                        |
| Taxes          | VAT from expenses vs. VAT from income                                                                                                                                                                      | difference                                                          |
| Surplus        | income, sponsoring, expenses, surplus, allocations — current and previous events                                                                                                                           | surplus and shares                                                  |

Sheets of disabled modules are omitted. Sheet and column names come from `locale.export_language`.

## Rules

- **Live formulas, not pasted values**, always over whole Excel tables (structured references), so no row can fall
  outside a sum range.
- Every computed figure has an **"App value"** column next to it with the number the app calculated; conditional
  formatting highlights differences.
- Real numbers with currency format, real dates, filters, frozen headers.
- Document file names match the paths in the export ZIP.
- One-way: edited workbooks are not imported back.

## Implementation

A small writer of our own (`internal/app/xlsx`, no dependency): one Excel table per sheet, formulas without
cached values (`fullCalcOnLoad`), so Excel and LibreOffice compute everything on open. Built in
`internal/app/export`:

- `GET /api/admin/events/:id/export.xlsx` — the workbook ("Excel workbook" on the event page).
- `GET /api/admin/events/:id/export.zip` — the accountant ZIP: workbook, `<event>-expenses.csv` (German: `;` and
  decimal commas) and every non-voided receipt as `documents/<expense>-<document>-<file name>`; original photos of
  scans under `documents/originals/`.

Implemented: **Expenses** (VAT as stored, "VAT check" recomputes it and is highlighted when it differs by a cent or
more; gross is a formula), **Categories** and **Budget** (actuals by `tax.amount_basis`; "previous event" is the
previous event's actual of the same budget item), and the closing sheets: **Income** (one row per income source plus
the cash register's income; VAT and net are formulas), **Cash register** (count × denomination), **Handovers** and
**Cash income** (handovers + final count − opening balance; the cash row of the income sheet refers to it; module
`cash_register`), **Reconciliation** (the configured checks; difference, % and OK are formulas), **Taxes**
(VAT on income vs. VAT on expenses per rate, SUMIFS over both tables) and **Surplus** (this and the previous events,
allocations per pot). Rejected expenses are left out. Sales counts (POS) follow with the sales reconciliation. Not
yet: attaching the workbook to the event at the closing decision.

Apple Numbers does not support Excel's structured references; use Excel or LibreOffice.
