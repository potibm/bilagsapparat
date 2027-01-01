# Data model

All money is stored as `int64` minor units (cents); one currency per instance. Tax rates are stored as basis points.
All entities use the blueprint base structs (timestamps, soft delete, audit columns).

## Event

| Field                                  | Notes                                                                                                                                                                                   |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `name`, `year`, `starts_at`, `ends_at` |                                                                                                                                                                                         |
| `status`                               | `planning` · `running` · `closing` · `locked` (read-only after the accounting export; late receipts can still be attached)                                                              |
| `is_active`                            | the event quick capture books on; exactly one while any event is not locked. Moved by an admin; locking or deleting it needs another active event first, unless it is the only open one |
| `allocations`                          | JSON, pot key → amount, e.g. `{"prize_money": 400000}`; set by the closing decision                                                                                                     |
| `decided_at`, `decided_by`             | closing decision; re-deciding overwrites                                                                                                                                                |
| `legacy_summary`                       | optional JSON for past events imported without detail data (income, sponsoring, expenses, surplus, allocations); read-only                                                              |

"Previous event" always means the latest earlier event, not `year − 1`.

## User

Mirrors the OIDC identity: `oidc_sub`, display name, email, `is_admin` (from the groups claim at login).
Default payout details: IBAN + account holder, or PayPal address. Keep personal data minimal.

## MasterCategory

Global top-level buckets. Seeded from a template on first start, then maintained by admins.

## MasterBudgetItem

| Field                 | Notes                                                  |
| --------------------- | ------------------------------------------------------ |
| `key`                 | stable snake_case key (e.g. `music_licensing`), unique |
| `name`, `category_id` |                                                        |
| `recurring`           | only recurring items are offered in the rollover       |
| `is_fallback`         | the "misc" item of a category                          |

## EventBudgetItem

Links a `MasterBudgetItem` to an `Event`: `forecast_amount`, `is_complete`.
Computed (not stored): `actual = Σ expenses`, `effective` (see CONCEPT.md, workflow B).

## Vendor

Supplier master data, so suppliers that come back every year (venue, toilets, licensing, rental) stay one
record across events.

| Field                    | Notes                                                                        |
| ------------------------ | ---------------------------------------------------------------------------- |
| `name`                   | unique, ignoring case and repeated spaces                                    |
| `iban`                   | prefilled as payee IBAN on the vendor's invoices while the expense has none  |
| `payee_name`             | account holder for transfers, only if different from `name` (empty = `name`) |
| `default_budget_item_id` | `MasterBudgetItem` suggested for the vendor's first expense                  |
| `notes`                  |                                                                              |

Picking a vendor in the review suggests the budget item of the vendor's **last** expense (in the current
event), else its default. A vendor with expenses cannot be deleted.

## Expense

| Field                                | Notes                                                                                                      |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------- |
| `event_budget_item_id`               | exactly one; receipts are not split across budget items                                                    |
| `vendor_id`                          | supplier from the master data (optional; quick capture leaves it to the review)                            |
| `invoice_number`, `date`, `due_date` | vendor + invoice number must be unique (case-insensitive)                                                  |
| `gross_amount`                       | as entered on capture; net/VAT come from the tax lines                                                     |
| `review_status`                      | `submitted` → `reviewed` or `rejected` (with `review_note`, `reviewed_at`, `reviewed_by`)                  |
| `payment_status`                     | `invoice_open` (with `due_date`) → `invoice_paid` · `paid_by_org` · `reimbursement_pending` → `reimbursed` |
| `paid_at`                            | date of the transfer (invoices and reimbursements); only set by "mark as paid"                             |
| `payee_iban`, `payment_reference`    | for invoices; taken from the e-invoice XML when available                                                  |
| `payment_method`                     | key from the configured list when paid by the organization                                                 |
| `submitted_by`, `paid_by`            | users                                                                                                      |
| `payout_snapshot`                    | payout details copied from the user profile at submission, overridable                                     |
| `source`                             | `app` · `import` (imports have no documents and are excluded from the missing-receipts filter)             |

### Status rules

Review and transfer are actions (`POST /api/admin/expenses/:id/review|reopen|pay|unpay`), not form fields:

- **Review**: `submitted` → `reviewed` or `rejected` (a rejection needs a note, shown to the submitter in "my
  expenses"). Reviewed and rejected expenses are read-only; "reopen" sets them back to `submitted`.
  Rejected expenses count neither as actual nor as "to transfer" nor as missing receipt.
- **Payment kind**: the form chooses how an expense is paid — invoice (`invoice_open`), by the organization
  (`paid_by_org`, with payment method) or by a member (`reimbursement_pending`) — and may change it while
  nothing has been transferred.
- **Transfer**: "mark as paid" (with the date) turns `invoice_open` into `invoice_paid` and
  `reimbursement_pending` into `reimbursed`; "mark as unpaid" reverses it and clears `paid_at`. A paid expense
  keeps its payment status in the form, and rejected expenses cannot be paid.
- **Middle way**: "to transfer" lists only _reviewed_ open invoices and reimbursements (`open_unreviewed` lists
  the rest). Paying an unreviewed expense needs a confirmation (`confirm_review`) and reviews it in the same
  step.

### ExpenseTaxLine

`tax_rate`, `net_amount`, `tax_amount` — 1..n per expense; allowed rates from config. `net_amount` and
`gross_amount` on the expense are kept in sync with the lines. Quick capture only knows the gross amount and
creates one line at the default rate (net rounded, VAT = rest); the review corrects it. Without an explicit
`tax_amount` the API computes it from net and rate.

## Document

File stored unchanged with SHA-256 hash (duplicate detection). Belongs to an expense (receipt, payment proof)
or to an event (e.g. the workbook generated at the closing decision). Never overwritten or deleted, only voided.

Receipts come in two ways: "Upload file" takes a file as it is (photos are only downscaled), "Scan receipt"
opens the phone camera with live receipt detection (scanic, in the browser; its neural detector, with the
classical edge detector as fallback). The model weights (package `scanic-ml`, about 1.7 MB, pinned to
the version scanic expects) are served by the app itself under `/scanic-ml/`, not from a CDN. After the shot the corners can be
dragged, and the cut-out, straightened image becomes the receipt. The unprocessed camera frame is kept as a
second document with `kind = original`; the scan points to it with `original_id`. The original is archived
only: it does not count as receipt, is hidden in the lists and is voided together with its scan.

**E-invoices.** On upload, PDFs and XML files are checked for an electronic invoice: XRechnung (CII or UBL)
and ZUGFeRD / Factur-X (the CII XML embedded in the PDF). The data found is stored on the document
(`einvoice`, JSON). In the review, "Apply to expense" (`POST /api/admin/expenses/:id/apply-einvoice`) takes
it over: the vendor is found by IBAN, then by name, and created when neither matches; invoice number, date,
due date, payment reference, IBAN and the tax breakdown follow. Warnings name what must be checked by hand:
an IBAN that differs from the vendor's master data, a foreign currency, a VAT rate that is not configured, a
breakdown that does not add up. Credit notes are not taken over yet. In quick capture an e-invoice is read as soon
as it is picked (`POST /api/me/einvoice`, nothing is stored): amount, "invoice" and due date are filled in,
and saving takes the invoice's data over right away.
Stored as `data/uploads/<sha[0:2]>/<sha>.<ext>`; at most 20 MB; PDF, JPEG, PNG, WebP, HEIC or XML (detected
from the content, HEIC by extension). Photos are downscaled in the browser (long edge 2000 px, JPEG) first.

## Income (all per event)

Implemented (first closing step): income sources, cash register, handovers, checks and the decision; see
"Closing" below. Sales counts (POS, kasseapparat) follow with the sales reconciliation.

### IncomeSource

`kind` (`presale` · `card` · `cash` · `sponsor` · `other`), name, gross amount, VAT rate, fees, optional document,
`importer` + `import_ref`. Fees are booked automatically as an expense on a "payment fees" budget item.

### CashRegister (module)

`opening_balance`; final count (what is left in the register at the end): notes and the 1 and 2 € coins one by one, smaller coins as one amount (stored as a count of 1 cent); cash income = shift handovers + final count − opening balance.

### CashHandover (module)

Per shift: name, time, amount, received by, shift lead, confirmed. Shifts without handover remain visible.

### SalesCount (module)

From a POS import: article, kind (`ticket` · `merch` · `other`), count, unit price, VAT rate, optional payment split.
Also provides the VAT split of income (e.g. tickets vs. merchandise).

## Closing

`GET /api/admin/events/:id/closing` returns everything the closing page shows, computed from the records
(package `closing`): income by kind (gross; cash includes the cash register's income = shift handovers + final count − opening balance, taken at
the default VAT rate until POS sales give the real split), income VAT and net, expenses (rejected ones left out,
fees included), **surplus = income − expenses** at `tax.amount_basis`, still to transfer, the configured checks
(difference right − left, OK within the tolerance in % of the larger side) and the previous events (up to five;
`legacy_summary` when set: the "past figures" entered on the event page for events closed before the app — income, sponsoring and allocations; their expenses stay the imported ones). `PUT …/closing/decision` stores the allocation per configured pot (together at most the
surplus) with `decided_at` / `decided_by`; deciding again overwrites it.

Fees of an income source are booked as an expense (`source = income`, reviewed, paid by the organization, 0 % VAT)
on the event's `payment_fees` budget item, which is added to the event when the master item exists. These
expenses change only through their income source.

The generic presale importer (`POST …/import/presale`, `importers.presale: generic_csv`) reads CSV with
semicolon, comma or tab, headers in English or German (date/datum, article/artikel, count/anzahl,
unit_price/einzelpreis, gross/brutto, fees/gebühren, vat_rate/mwst), amounts with decimal comma or point, and sums
up one income source per article and VAT rate. Importing again replaces the previous import.

## ChangeLog (recommended)

Field-level history for expenses and income: who, when, old → new.
