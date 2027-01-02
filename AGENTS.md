# AGENTS.md — Bilagsapparat

Compact cheat-sheet for OpenCode. Omit anything an agent could guess from filenames.

---

## Repo layout

- **Go backend**: `backend/` (module `github.com/potibm/bilagsapparat`)
- **React frontend**: `frontend/` (Vite + React Admin + Tailwind v4 + Flowbite React)
- **Infra**: `docker-compose.yaml` (Traefik, Dex, OpenObserve, OTel collector, Redis)
- **Root `go.work`**: points only to `./backend`. Run Go commands from `backend/`.

**Stage: expenses.** Implemented: events, master categories and budget items (seeded from
`backend/internal/app/seed/templates/`), event budget items with rollover and live actuals, expenses with
tax lines, vendors (master data) and documents (upload under `data/uploads/`, served only via authenticated endpoints, never
deleted — only voided), admin review, mobile quick capture (`/quick`), "my expenses", users (synced from
the token) with payout details; closing (income sources with generic presale CSV import, cash register, shift
handovers, checks, surplus decision per pot), statistics over all events (`/statistics`: results, costs per
category and budget item, forecast vs. actual; charts with Recharts) and the Excel workbook / accountant ZIP export; CLI `database seed [--test-data]`, `database backup <dir>` (see `docs/backup.md`) and `import legacy <csv>` (see
`docs/importers.md`). Not yet: POS sales counts and sales reconciliation — see
`docs/data-model.md`. `CONCEPT.md` is the **product concept**; product details live in `docs/`.
`docs/platform/` documents the platform inherited from the blueprint. Check before assuming a model,
route or resource exists.

Backend layering: `store/gorm` (models + `*_repository.go`, generic `listRecords` for the React Admin
list protocol, sentinel errors `ErrNotFound` / `ErrDuplicate` / `ErrInUse` / `ErrInvalidReference`) →
`api` (handlers, mapped to RFC 7807 problems by `respondStoreError`) → wired into the hub hooks in
`cmd/serve.go`. Money is `int64` minor units everywhere; the frontend converts only at the edge
(`@core/money`, `MoneyField`, `MoneyInput`).

Path aliases (vite + tsconfig): `@core`, `@admin`.

UI texts are translated with react-admin's i18nProvider (Polyglot, `src/apps/admin/i18n/`): `en.ts` is the
source of truth, `de.ts` must have the same shape (typed as `AppMessages`), `raGerman.ts` holds react-admin's
own messages. Field labels come from `resources.<name>.fields.<source>` — don't pass English `label` props;
helper texts, choice names, button labels and notifications take keys, other text goes through
`useTranslate()`. A test fails when the code uses an `app.*` key missing from `en.ts`.

---

## Everyday commands (mostly via `mise`)

Install mise tools once: `mise install`  
Install project deps: `mise run deps:install`  
Full setup (deps + infra): `mise run setup`  
Infra only: `mise run infra:prepare` (certs/DNS, needs sudo) then `mise run infra:up`  
Dev (hot-reload both): `overmind s --timeout 10` (uses Procfile)

Backend only: `mise run be:dev` (Air, port **3601**)  
Frontend only: `mise run fe:dev` (Vite, port **3600**, proxies `/api` → :3601)

Test everything: `mise run test`  
Backend tests: `mise run be:test`  
Frontend tests: `mise run fe:test`  
Coverage reports: `mise run be:test:cov`, `mise run fe:test:cov`

Lint everything: `mise run lint`  
Lint with auto-fix: `mise run lint --fix`

Full build into `./dist`: `mise run build`  
README screenshots: `mise run docs:screenshots` (Playwright, `frontend/e2e/`; starts its own servers on ports
4100/4101 with a fresh database, copies the PNGs to `docs/screenshots/`)  
Docker image: `mise run docker:build` (buildx builder `bilagsapparat-builder`)

---

## Critical gotchas

### `cmd/assets` must exist before any Go build

`backend/cmd/serve.go` embeds `//go:embed assets`. If the directory is missing, **compilation fails**.

- `mise run be:setup` creates it (plus a dummy `index.html`) and creates the `data/` subdirectories.
- `mise run be:lint` also creates a dummy file for this reason.
- `mise run be:test` depends on `be:setup`, so tests via `mise` are safe; running `go test ./...` directly without `be:setup` first will fail.
- Dockerfile copies the real frontend build into `backend/cmd/assets`.

### Do not run `go mod tidy`

`backend/internal/app/deps/deps.go` (build tag `deps`) blank-imports `aws-sdk-go-v2/service/sesv2`,
`google/uuid` and `gofakeit/v7` so they are downloaded and kept in `go.sum` for **offline work**
even though no product code uses them yet. `go mod tidy` respects build tags, so it keeps them as
long as the file exists — but it _would_ drop every other currently unused dependency in `go.mod`.
App-specific deps (Markdown rendering/sanitising, feed parsing, S3 client, …) are intentionally
_not_ pinned; add them to your own project when needed.
Treat `mise run be:deps:update` as a deliberate, network-requiring act, not a routine step.

### Config loading order

1. `backend/config/config.yaml` (committed defaults)
2. `backend/config/config.local.yaml` (gitignored overrides)
3. `.env` (loaded by `godotenv`)
4. Environment variables (`APP_LOG_LEVEL` maps to `app.log_level`)
5. CLI flags (`--log-level`, `--port`, etc.)

Use `config/config.local.yaml` for local secrets; do not edit `config.yaml`.
Generate a fresh one with `go run . config create`.

### Frontend dev proxy

Vite proxies `/api` to `http://127.0.0.1:3601`. The backend dev server (`air`) runs on **3601**,
not 3600. Dev traffic is plain HTTP on `localhost:3600`; HTTPS + `*.bilagsapparat.test` comes from
Traefik and mkcert.

### Frontend tests need `--no-webstorage`

The `fe:test` task sets `NODE_OPTIONS="--no-webstorage"`. Running `npm run test` directly may behave differently.

### Two TypeScript versions

`@typescript/native` (an alias of TypeScript 7) does the type check in `fe:lint`. `typescript` stays on 6
for typescript-eslint and the editor. Both ship a `tsc` binary, so call it by path, not with `npx tsc`.

### Tailwind v4 is really wired — keep it that way

Three pieces must stay in sync or styles silently vanish (the generated CSS drops to ~1 byte):

1. `tailwindcss` + `@tailwindcss/vite` in `frontend/package.json`
2. `tailwindcss()` and `flowbiteReact()` in the `plugins` array of `frontend/vite.config.ts`
3. `@import "tailwindcss"` in `frontend/src/index.css`

`frontend/.flowbite-react/class-list.json` is generated by the Flowbite plugin and gitignored.

---

## Where to add business logic

The extension points are deliberately the only places that need touching:

- **Models/migrations**: `models.go` + `allModels` in `backend/internal/app/store/gorm/` — it feeds both
  `AutoMigrate` and `PurgeAll`. Models embed `GormModel` + `AuditModel`. Beware GORM's `default:` tag:
  a zero value (e.g. `false`) is then replaced by the default on insert — set defaults in the handler.
  Unique keys use partial indexes (`where:deleted_at IS NULL`) so soft-deleted keys can be reused.
- **Repositories**: methods on `*Store` in `store/gorm/*_repository.go`.
- **Domain types**: `backend/internal/app/domain/`.
- **API endpoints**: add them in `backend/internal/app/api` (`RegisterAdminRoutes` for `/api/admin`,
  admins only; `RegisterUserRoutes` for `/api/me`, every authenticated user — scope data to the
  caller). `cmd/serve.go` passes both to the hub hooks in `hub.Config`. Both groups run the auth middleware; get the
  caller with `domain.IdentityFromContext(ctx)`. Without an `auth` section every request is an
  anonymous admin. `GET /api/config` is public by design.
- **Admin resources**: `src/apps/admin/resources/<name>/` — a folder with an `index.ts` default
  export `{ name, list, edit, ... }` plus the list/create/edit/input components and a types file.
  Register it with `<Resource {...thing} />` in `src/apps/admin/Admin.tsx` (inside the admin-only
  block). Custom endpoints go into `AppDataProvider` (`providers/dataProvider.ts`), custom pages into
  `src/apps/admin/pages/` as `<CustomRoutes>`.
- **List endpoints** must speak the React Admin protocol: `?_start&_end&_sort&_order` in, and an
  `X-Total-Count` response header for the `ra-data-json-server` provider to paginate.
- **Audit columns** are filled from the request context key `domain.UserIDKey`, which
  `middleware.AuthMiddleware` sets from the OIDC `sub` (via `domain.WithIdentity`).
- Errors should use the RFC 7807 helpers in `backend/internal/app/hub/errors.go`.

---

## Lint / typecheck / test pipeline

CI order: `deps:install` → `lint` → `test` → `docker:build` → SonarQube.

- **Backend lint**: `golangci-lint` (config in `backend/.golangci.yaml`). Uses `gofumpt` + `golines` (120 cols).
- **Frontend lint**: ESLint + Prettier + `tsc --noEmit` + `dotenv-linter`.
- **Repo lint**: Prettier over `*`, `.github`, and `backend/**/*.{json,yml,yaml,md}`.
- **Shell lint**: `shellcheck` over `.mise/tasks`.
- **Workflow lint**: `actionlint` over `.github/workflows`.

---

## Testing

- **Backend**: `go test -v -coverprofile=coverage.out ./...` (run from `backend/`).
- **Frontend**: `vitest`, jsdom, globals enabled, coverage via v8 (`frontend/coverage/lcov.info`).
- SonarCloud ingests `backend/coverage.out` and `frontend/coverage/lcov.info`
  (project key `potibm_bilagsapparat`).

---

## Database / data directories

SQLite file lives in `backend/data/`. `ensureAppInfrastructure()` creates `./data/` at serve
startup; `be:setup` additionally pre-creates `db`, `media`, `style`, `import`, `seed_cache`.
The server serves `/media` and `/style` as static routes from those directories.

---

## Releasing

- Semantic Release with Angular commit preset (`.releaserc.json`).
- No version is published until the repository variable `RELEASE_ENABLED` is `true` (`version.yml`).
- Docker release triggers on tags matching `[0-9]+.[0-9]+.[0-9]+`.
- Image is signed with Cosign and attested with SBOM.
- PR titles are validated by `amannn/action-semantic-pull-request`.
- `docker-bake.hcl` target is `bilagsapparat`; the release workflow drives it by that exact name.

---

## Infra (local)

`mise run infra:up` starts:

- Traefik: http://localhost:80 (HTTP→HTTPS redirect), https://localhost:443, dashboard: http://localhost:8080
- OpenObserve UI: https://observe.bilagsapparat.test (admin@example.com / password123)
- OTel gRPC: localhost:3617, OTel HTTP: localhost:3618
- Redis: localhost:3651, RedisInsight: https://redis.bilagsapparat.test
- Dex OIDC: https://dex.bilagsapparat.test

All of the above credentials are **well-known development defaults hard-coded in
`docker-compose.yaml` / `infra/dex-config.yaml`, not secrets**. Do not treat them as safe for any
non-local environment, and do not commit real credentials next to them.

Backend dev (`air`) defaults to `--otel-endpoint=localhost:3617`.

To run several projects side by side on one machine, connect to a shared Traefik via the
gitignored `docker-compose.override.yaml` — see [docs/platform/global-traefik.md](docs/platform/global-traefik.md).

---

## Style notes

- Go: `slog` only (depguard blocks `logrus`). Use snake_case for slog keys.
- Go: avoid `math/rand` (use `math/rand/v2`).
- Go: config secrets go into `config.local.yaml`, never into `config.yaml`.
- TS: `no-console` and `no-alert` are errors. `_` prefix ignores unused vars.
- TS: new `.js` files are forbidden by ESLint (use `.ts`/`.tsx`).
- TS: `@mui/material` and `@mui/icons-material` are not direct dependencies; they resolve as
  transitive deps of react-admin. Adding an import of them works but is undeclared.
