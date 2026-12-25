# Decision log

| #   | Topic            | Decision                                                                                                                        |
| --- | ---------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| 1   | Audience         | Any demoparty; one instance per party                                                                                           |
| 2   | Customization    | YAML config + master data templates; no party-specific code                                                                     |
| 3   | Code base        | `apparat-blueprint` (Go/Gin/GORM/SQLite, React Admin)                                                                           |
| 4   | API              | REST in the `ra-data-json-server` dialect; computed data as read-only resources                                                 |
| 5   | UI               | React Admin stock components first; custom only for quick capture, document viewer, charts, dashboard tiles                     |
| 6   | Auth             | Any OIDC provider; configurable admin group; all other users capture receipts and see their own                                 |
| 7   | Money            | Integer minor units; amount basis net or gross per config                                                                       |
| 8   | Receipt split    | No — one receipt, one budget item                                                                                               |
| 9   | VAT              | Multiple tax lines per receipt                                                                                                  |
| 10  | Partial actuals  | `is_complete` per event budget item; `effective = max(forecast, actual)` while open                                             |
| 11  | Rollover         | From the previous event; only `recurring` items                                                                                 |
| 12  | Income           | Captured at closing only; no live income figure                                                                                 |
| 13  | Income checks    | Configurable reconciliation rules with tolerance                                                                                |
| 14  | Closing decision | Stored on the event (`allocations`, `decided_at/by`); no snapshot table; not a revision-proof record                            |
| 15  | Excel export     | Formula-based workbook with app values side by side                                                                             |
| 16  | OCR              | Not in v1                                                                                                                       |
| 17  | UI language      | English default; i18n via config                                                                                                |
| 18  | Files            | Never served publicly; never deleted, only voided                                                                               |
| 19  | Invoices         | Own payment path `invoice_open → invoice_paid`; count as actual cost from upload; shared "to transfer" list with reimbursements |
