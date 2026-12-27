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

| Service | URL | Credentials |
| ------------ | ----------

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
