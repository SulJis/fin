# Fin

Fin is an early-stage personal finance and investment tracker written in Go. Its goals include finance tracking, net-worth dashboards, investment tracking, and eventually budgeting and shared accounts. It is intended to become a self-hostable open-source product, with a possible hosted version later.

> Fin is under active development and is not ready for real financial records.

## Current capabilities

- Account management through a JSON API
- Seeded USD, EUR, and UAH currencies
- Generated Swagger UI
- PostgreSQL-backed account storage
- Password registration, browser sessions, and profile editing
- OVDP, deposit, and ETF portfolio tracking with native-currency net worth
- Generated fixed-income schedules and optional Twelve Data EOD ETF prices
- Savings projects with flexible budgets, priced items, and linked funding/spending
- Automated application and HTTP tests

The web UI and authentication are early-stage. Investment trading/performance, sharing, budgeting,
and OAuth are not complete yet.

## Direction

Fin is moving toward a feature-oriented modular monolith using simple services with ports and infrastructure adapters. CRUD stays simple; richer domain modeling is reserved for financial rules that need it.

The primary browser UI uses Go server-side rendering with `templ` and HTMX.

- [Architecture direction](docs/architecture.md)
- [Migration roadmap](docs/roadmap.md)
- [Testing strategy](docs/testing.md)

## Requirements

- Go 1.25 or newer
- `make`
- Docker for the development database and integration tests

## Run

Start PostgreSQL and apply migrations:

```sh
cp deploy/.env.example deploy/.env
make compose-up
make migrate-up
```

Start the API:

```sh
make api
```

The default address is `http://localhost:8080`; Swagger UI is at `/swagger/`.

The JSON API is rooted at `/api/v1`.

## Configuration

Copy `.env.example` to `.env` to override development defaults. Common values are:

```dotenv
ENV=development
LOGGING_LEVEL=debug
HTTP_PORT=8080
INVESTMENTS_TWELVE_DATA_API_KEY=
```

Do not commit `.env` files or credentials.

The Twelve Data key is optional. When configured, Portfolio can cache the latest ETF end-of-day
close. Manual dated prices remain available and are the default for fully offline installations.

## Test and generate

```sh
make fmt-check
make lint
make test
make test-integration
make swag
```

Run `make fmt` to apply the pinned `goimports` and `gofumpt` tools. They are compiled once into
the gitignored `.tools` cache, keeping later runs fast. The separate `make lint` target uses the
pinned `golangci-lint` configuration, including the 100-column limit. Run `make swag` after
changing annotated JSON API contracts.

## Current layout

```text
cmd/api/                 API entrypoint
cmd/migrate/             Explicit migration CLI
internal/modules/            Feature slices with models, ports, commands, queries, and adapters
internal/money/              Shared exact-money value object
internal/transaction/        Shared transaction contract and PostgreSQL context adapter
internal/delivery/http/  HTTP transport
docs/                    API and architecture documentation
```

Database migrations are explicit; the API never applies them automatically.

Projects are available at `/projects` after applying migration `000008` with `make migrate-up`
and restarting the app. Each project uses one fixed currency and a target budget with optional
lower and upper margins (currency amounts). Add planned items, then link existing transactions as
contributions, purchases, or withdrawals. The remaining funds are contributions minus purchases
and withdrawals; budget warnings never prevent saving. Linking allocates the full transaction to
one project and does not move money. For savings transfers, link the destination entry once.
Shared project funding and partial transaction allocations are future work.

All paginated JSON endpoints use `{"data":{"items":[...],"pagination":{"page":1,"page_size":10,"total":0}}}`.

## Contributing and license

The JSON API and storage schema do not yet carry compatibility guarantees. Read [AGENTS.md](AGENTS.md) before structural changes.

A license has not been selected. Until one is added, the repository does not grant normal open-source permissions despite the intended direction.
