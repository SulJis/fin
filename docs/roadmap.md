# Migration roadmap

Move the current layered, in-memory codebase incrementally. Every phase should leave Fin runnable and tested.

## 1. Protect the baseline

- Add focused tests for account lifecycle and money behavior.
- Keep current application and HTTP tests passing.
- Treat memory adapters as temporary development/test implementations.
- Remove accidental binaries and OS files from version control concerns.

**Exit:** existing behavior is covered well enough to refactor safely.

## 2. Add PostgreSQL persistence

- Add account and currency migrations and sqlc queries.
- Define narrow persistence ports from application-service needs.
- Implement those ports in PostgreSQL adapters using pgx/sqlc.
- Add a transaction abstraction only for atomic multi-step operations.
- Make the PostgreSQL-backed JSON API the data boundary for the web application.
- Integration-test queries, constraints, mappings, and transactions.

**Exit:** accounts survive restart and API operations use persistent data.

## 3. Normalize feature modules

- Keep all feature slices under `internal/modules/<feature>` with root models and ports, separate
  command/query packages, and feature-owned adapters.
- Remove grouping directories such as `ledger` when they do not enforce a real bounded context.
- Expose cross-module behavior only through public command/query APIs.
- Use the shared context-carried transaction contract for atomic orchestration.
- Keep focused shared primitives such as Money outside feature modules without creating a generic
  shared layer.

**Exit:** all current features use the canonical module anatomy and obsolete paths are removed.

## 4. Complete the ledger

- Persistent, user-owned income and expense CRUD, typed categories, and exact integer-cent amounts
  are available through JSON and HTML.
- Add atomic transfer operations separately; do not model transfers as ordinary CRUD rows.
- Keep transaction-script command services behind persistence ports and use public queries for
  account/category information owned by other modules.
- Introduce money or transfer domain types only for concrete invariants.
- Use direct SQL-backed query DTOs for ledgers and lists.
- Integration-test atomic transfers and concurrency-sensitive changes.

**Exit:** core finance tracking persists and reconciles correctly.

## 5. Add identity and sharing boundaries

- Password registration, login/logout, self-service password changes, revocable browser sessions,
  and self-service profiles are available for the HTMX web application.
- Replace interim per-user account/category/transaction ownership with workspaces/households and memberships.
- Pass actor and workspace scope to relevant services and queries.
- Enforce authorization in services and SQL.
- Test cross-workspace isolation before invitations and shared accounts.
- Extend TLS-protected email/password login to API clients, then add workspace-scoped credentials,
  rate limiting, audit logging, and workspace selection.
- Add browser device authorization for OAuth providers such as Google.

**Exit:** unrelated users cannot read or modify each other's resources, and an authenticated client can use a password over TLS or complete an OAuth browser flow.

## 6. Build the web product

- Root-level pages using `templ`, normal forms, and optional HTMX cover accounts, currencies,
  categories, and income/expense transactions.
- Account screens expose typed ledger baselines, native-currency balances, position summaries, and
  paginated activity with running balances; the standalone transaction ledger remains filterable.
- Continue improving the account and ledger journeys before adding secondary screens.
- Add HTMX incrementally where partial updates improve a workflow.
- Keep `/api/v1` JSON handlers separate and internally supported.
- Add CSRF protection, sessions, validation, and critical browser tests.

**Exit:** core ledger workflows are usable in a browser; HTMX enhances rather than defines correctness.

## 7. Add reporting and investments

- Build net-worth and cash-flow views with reporting ports, SQL adapters, and screen-specific DTOs.
- Define reporting currency, rate source, valuation time, and missing-data behavior.
- Add trades, holdings, prices, and performance as an investments module.
- Use richer domain types selectively for lot accounting and calculations.
- Add indexes or PostgreSQL views before stored projections.

**Exit:** dashboard totals reconcile with ledger and investment inputs on representative data.

## 8. Harden for hosting

- Add deployment automation, backups and restore tests, observability, and reliable background jobs.
- Complete tenant-isolation and security testing.
- Define API compatibility when external consumers exist.
- Keep billing outside finance feature logic.

**Exit:** critical workflows, restore, and isolation are verified in a production-like environment.

## Rules throughout

- Move code while delivering features; avoid a repository-wide rewrite.
- Default to small services plus ports and adapters.
- Use CRUD where rules are simple and richer modeling where complexity is proven.
- Do not scaffold empty contexts or reproduce every technical layer per feature.
- Keep one database and synchronous reads/writes by default.
- Delete obsolete paths after callers migrate.
- Update `docs/architecture.md` when a durable decision changes.
