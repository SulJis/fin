# Fin

Fin is an early-stage personal finance and investment tracker written in Go. Its goals include finance tracking, net-worth dashboards, investment tracking, and eventually budgeting and shared accounts. It is intended to become a self-hostable open-source product, with a possible hosted version later.

> Fin is under active development and is not ready for real financial records.

## Current capabilities

- Account management through a JSON API
- Seeded USD, EUR, and UAH currencies
- Generated Swagger UI
- PostgreSQL-backed account storage
- Password registration, browser sessions, and profile editing
- Automated application and HTTP tests

The web UI and authentication are early-stage. Ledger transactions, investments, sharing,
budgeting, OAuth, and the future API-client TUI are not complete yet.

## Direction

Fin is moving toward a feature-oriented modular monolith using simple services with ports and infrastructure adapters. CRUD stays simple; richer domain modeling is reserved for financial rules that need it.

The primary browser UI uses Go server-side rendering with `templ` and HTMX. The TUI will be an optional power-user client of a self-hosted or cloud Fin API; a standalone SQLite/offline mode is not planned.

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

The JSON API is rooted at `/api/v1`. A replacement TUI is future work and will consume this API.

## Configuration

Copy `.env.example` to `.env` to override development defaults. Common values are:

```dotenv
ENV=development
LOGGING_LEVEL=debug
HTTP_PORT=8080
```

Do not commit `.env` files or credentials.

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
internal/ledger/accounts/    Account model, service, repository, HTTP and PostgreSQL
internal/ledger/currencies/  Currency collection, HTTP and PostgreSQL
internal/delivery/http/  HTTP transport
docs/                    API and architecture documentation
```

Database migrations are explicit; the API never applies them automatically.

All paginated JSON endpoints use `{"data":{"items":[...],"pagination":{"page":1,"page_size":10,"total":0}}}`.

## Contributing and license

The JSON API and storage schema do not yet carry compatibility guarantees. Read [AGENTS.md](AGENTS.md) before structural changes.

A license has not been selected. Until one is added, the repository does not grant normal open-source permissions despite the intended direction.
