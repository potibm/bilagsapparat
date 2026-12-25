# Configuration

Bilagsapparat follows the blueprint's configuration model: YAML via Viper, resolved in this order (later wins):
`config.yaml` → `config.local.yaml` (gitignored, secrets) → `.env` → environment variables → CLI flags.
The configuration is validated at startup; changes require a restart.

Full example: [config.example.yaml](config.example.yaml).

## What belongs where

- **Config file:** what is set once per instance and rarely changes.
- **Database:** what admins change during operation, or what must stay comparable across years
  (categories, budget items, sponsors). Seeded from a template on first start.

## Sections

| Section                   | Purpose                                                                                                                                                                                                       |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `party`                   | name and logo shown in the UI                                                                                                                                                                                 |
| `locale`                  | UI language, export language, number/date locale, currency                                                                                                                                                    |
| `tax`                     | amount basis (`net` / `gross`), allowed VAT rates, default rate                                                                                                                                               |
| `auth`                    | blueprint keys (`type`, `name`, `authority`, `client_id`, see [platform/auth.md](platform/auth.md)) plus `scope`, `groups_claim`, `admin_group` and `admins` (see [platform/auth.md](platform/auth.md#roles)) |
| `payment_methods`         | ways the organization pays (key + label)                                                                                                                                                                      |
| `modules`                 | enable/disable optional modules; disabled modules disappear from menu, API and export                                                                                                                         |
| `importers`               | adapter per income source type (see [importers.md](importers.md))                                                                                                                                             |
| `checks`                  | reconciliation rules: two lists of sums, tolerance in %                                                                                                                                                       |
| `surplus_allocation.pots` | pots the surplus is allocated to                                                                                                                                                                              |
| `seed.template`           | master data template used on first start                                                                                                                                                                      |

The blueprint's own sections (`app`, `sentry`, `format`, `auth`) keep working as described in
[platform/configuration.md](platform/configuration.md). `format.date.locale` defaults to `locale.number_locale`,
so one locale setting is usually enough.

## Defaults

Without any of these sections an instance starts with: party name "Bilagsapparat", English UI and export,
`de-DE`, EUR, net amounts, VAT rates 0/7/19 % (default 19), payment methods bank transfer / debit card / PayPal,
all modules except sales reconciliation, `generic_csv` importers for presale and card (no POS), one
`cash_register` check (2 %), pot `prize_money`, seed template `demoparty-default`.
Lists (VAT rates, payment methods, checks, pots) are replaced as a whole when set.
With `auth` configured, `groups_claim` defaults to `groups` and `admin_group` to `bilagsapparat_admin`.

## Validation

The server refuses to start when the configuration is invalid. Besides required fields and allowed values:

- keys (payment methods, checks, pots) are snake_case and unique; VAT rates are unique and include the default rate;
- check terms must be known: `cash`, `card`, `presale`, `sponsor`, `other`, `cash_opening`, `cash_handovers`,
  `cash_count` (need `cash_register`; `cash` includes the register's income = handovers + final count − opening
  balance, `cash_count` is what was left at the final count), `pos_cash`, `pos_card` (totals read off the POS and
  entered by hand on the closing page; a check shows "no data" until they are entered), `sales_tickets`, `sales_merch`, `sales_other` (need `sales_reconciliation`);
- `sales_reconciliation` needs a POS importer; `surplus_allocation` needs at least one pot;
- `ui_language` / `export_language`: `en` or `de`; currency: ISO 4217 code. `ui_language` is only the
  default: every user can switch the language in the app bar (kept in the browser).
- Names of configured keys (checks, surplus pots) are translated in the UI where the frontend knows the key
  (`app.checks.<key>`, `app.pots.<key>` in `frontend/src/apps/admin/i18n/`); unknown keys are shown as
  readable text (`prize_money` → "Prize money").

Internally, VAT rates are configured in percent but stored and transferred in basis points (19 % = 1900).

## Public configuration

Values the frontend needs are delivered through the public `GET /api/config` endpoint and validated by the
frontend's Zod schema (`frontend/src/core/config/config.schemas.ts`), as in the blueprint: `party`, `locale`,
`tax` (`amount_basis`, `vat_rates_bp`, `default_vat_rate_bp`), `payment_methods`, `modules`.
Importers, checks, pots, seed template and the auth group settings stay on the server.
Admins can see the active configuration on a read-only "Instance info" page.
