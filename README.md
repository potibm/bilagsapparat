# Bilagsapparat

![bilagsapparat logo](docs/bilagsapparat.svg)

Expense tracking and budget management for demoparties — receipts, budgets, income checks and
closing, one self-hosted instance per party. See [CONCEPT.md](CONCEPT.md) for the product concept.

> **Status:** in development, not yet used at a real event. Implemented: budgets with rollover, receipt
> capture (upload, camera scan, e-invoices), review and payment tracking, closing with income, cash register
> and checks, statistics over all events, Excel and ZIP export, English and German UI. Still planned:
> importers for POS, card payments and ticket shops (see [docs/importers.md](docs/importers.md)).
> The platform comes from [`apparat-blueprint`](https://github.com/potibm/apparat-blueprint).

**Stack:** Go / Gin / GORM / SQLite on the backend, React / React Admin / Tailwind on the
frontend, with OIDC auth, local infrastructure via Docker Compose, and a release pipeline that
produces a Cosign-signed, SBOM-attested container image.

---

## Platform (from the blueprint)

| Area             | What is included                                                                                                       |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------- |
| **Backend**      | Config layering, CLI (cobra), HTTP server, SQLite store with audit callbacks, RFC 7807 errors, health/config endpoints |
| **Frontend**     | Vite + React 19 + React Admin + Tailwind v4 + Flowbite React, runtime config via Zod, OIDC login, theming, layout      |
| **Infra**        | Traefik, Dex, OpenObserve, OTel collector, Redis, RedisInsight, local TLS via mkcert                                   |
| **Tooling**      | `mise` for tool versions and tasks, Overmind for process supervision, Air for backend hot reload                       |
| **CI / Release** | Lint, test, Docker build, SonarCloud, semantic-release, Cosign signing, SBOM attestation                               |

The extension points are deliberately narrow — see [docs/platform/architecture.md](docs/platform/architecture.md) for the architecture
and [AGENTS.md](AGENTS.md) for a precise map of where your code goes.

---

## Tech Stack

- **Backend**
  - [Go](https://go.dev)
  - [Gin Web Framework](https://gin-gonic.com)
  - [GORM](https://gorm.io) + [SQLite](https://www.sqlite.org) (pure-Go driver, no cgo)
  - [Cobra](https://cobra.dev) & [Viper](https://github.com/spf13/viper)
  - [GORM audit callbacks](https://gorm.io/docs/hooks.html) for `created_by` / `modified_by`
- **Frontend**
  - [React](https://react.dev)
  - [Vite](https://vitejs.dev/)
  - [React Admin](https://marmelab.com/react-admin/)
  - [Tailwind CSS v4](https://tailwindcss.com) + [Flowbite React](https://flowbite-react.com)
  - [Zod](https://zod.dev) for runtime config validation
- **Identity & Local Infrastructure**
  - [Dex](https://dexidp.io/) (OIDC provider for local development; swap for any IdP in production)
  - [Traefik](https://traefik.io/) (local edge router)
  - [mkcert](https://github.com/FiloSottile/mkcert) & dnsmasq (local TLS & `.test` routing)
  - [Redis](https://redis.io)
- **Observability**
  - [Sentry](https://sentry.io)
  - [OpenTelemetry](https://opentelemetry.io) + [OpenObserve](https://openobserve.ai/)
- **Development & Ops**
  - [mise](https://mise.jdx.dev/)
  - [Docker](https://www.docker.com) with Cosign signing and SBOM attestation

---

## Quickstart

We use `mise` to manage all tool versions (Go, Node, etc.) and project tasks.

```bash
# 1. Install mise (if not already installed)
curl https://mise.run | sh

# 2. Install mise tools + project dependencies
mise install
mise run deps:install

# 3. Prepare local infrastructure
# Generates local certificates, configures dnsmasq/resolver, and updates /etc/hosts (Linux)
mise run infra:prepare

# 4. Start local services (Traefik, Dex, OpenObserve, Redis)
mise run infra:up

# 5. Start the development server (hot-reload for backend & frontend)
overmind s --timeout 10
```

First run only: `mise run be:setup` creates `backend/data/` and the dummy `backend/cmd/assets/`
that `//go:embed assets` requires to compile. It also copies `backend/.env.example` to
`backend/.env` if that file does not exist yet.

---

## Local Environment

Once the stack is running, you can access the applications via:

| Service      | URL                                | Credentials                         |
| ------------ | ---------------------------------- | ----------------------------------- |
| Admin UI     | https://bilagsapparat.test         | — (unless `auth` is enabled)        |
| Dex          | https://dex.bilagsapparat.test     | `admin@example.com` / `password`    |
| OpenObserve  | https://observe.bilagsapparat.test | `admin@example.com` / `password123` |
| RedisInsight | https://redis.bilagsapparat.test   | —                                   |

> **These are development defaults, not secrets.** They are hard-coded in `docker-compose.yaml`
> and `infra/dex-config.yaml` so the stack works immediately after `mise run infra:up`. Replace
> all of them before using any of this outside local development.

Development ports: frontend `3600`, backend `3601`, OTel gRPC `3617` / HTTP `3618`,
Redis `3651`.

---

## Everyday Commands

```bash
mise run be:dev      # backend with hot reload (Air)
mise run fe:dev      # frontend with hot reload (Vite)
mise run test        # all tests with coverage
mise run lint        # Go, TypeScript, Prettier, shell, workflows, dotenv
mise run lint --fix  # same, auto-fixing
mise run build       # full frontend + backend build into ./dist
mise run docker:build # container image
```

---

## Testing on a phone

`mise run tunnel` starts a separate test instance with test data, and Dex for signing in, and makes both
reachable over HTTPS through two [Cloudflare quick tunnels](https://try.cloudflare.com). It prints the address
and the passwords, which are new on every start. Stop it with Ctrl+C. Needs Docker.

The instance is public while it runs, so use it for test data only. Quick tunnels come without any guarantee:
their DNS names can take several minutes to appear, or not appear at all; start the task again then.

## Screenshots

All data shown is made up. `mise run docs:screenshots` takes the pictures again.

| Event budget                                                                        | Receipt review                                                                   |
| ----------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| ![Budget of an event with forecast and actual amounts](docs/screenshots/budget.png) | ![Expense with its receipt, waiting for review](docs/screenshots/expense.png)    |
| **Closing**                                                                         | **Statistics**                                                                   |
| ![Closing with shift handovers and income](docs/screenshots/closing.png)            | ![Income, expenses and surplus over all events](docs/screenshots/statistics.png) |

<img src="docs/screenshots/quick.png" alt="Capturing a receipt on a phone" width="300">

---

## Running an instance

There is no published image yet. Build it with `mise run docker:build` and start it with your configuration
mounted at `/app/config` and a volume at `/app/data`, which holds the database and all receipts.

- Start from [docs/config.example.yaml](docs/config.example.yaml); all settings are explained in
  [docs/configuration.md](docs/configuration.md).
- **Always configure `auth`** (any OIDC provider, see [docs/platform/auth.md](docs/platform/auth.md)). Without it,
  everyone who can reach the server is an administrator.
- Serve it over HTTPS behind a reverse proxy.
- Back up the database and receipts with `database backup`, see [Backup and restore](docs/backup.md).

---

## Where code goes

1. **Models** go into `allModels` in `backend/internal/app/store/gorm/store.go`.
2. **Endpoints** are registered via the `RegisterAdminRoutes` hook in `backend/internal/app/hub/hub.go`.
3. **Admin resources** live under `frontend/src/apps/admin/resources/<name>/` and are registered
   with `<Resource />` in `frontend/src/apps/admin/Admin.tsx`.

Details in [AGENTS.md](AGENTS.md).

---

## Logo & Icons

The application logo is the "Receipt" icon from [Phosphor Icons](https://phosphoricons.com),
licensed under the MIT License. See `THIRD-PARTY-NOTICES.md` for full attribution.

---

## Documentation

- [configuration](docs/configuration.md), [data model](docs/data-model.md), [importers](docs/importers.md)
- [product concept](CONCEPT.md) — details in [docs/](docs/)
- [architecture and extension points](docs/platform/architecture.md)
- [platform configuration](docs/platform/configuration.md)
- [authentication](docs/platform/auth.md)
- [setting up a global traefik service](docs/platform/global-traefik.md)
- [agent cheat sheet](AGENTS.md)
