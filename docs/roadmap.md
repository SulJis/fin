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
- Make the PostgreSQL-backed JSON API the shared data boundary for web and future TUI clients.
- Integration-test queries, constraints, mappings, and transactions.

**Exit:** accounts survive restart and API operations use persistent data.

## 3. Prove one feature slice

- Migrate accounts into a cohesive feature package.
- Keep service logic separate from its PostgreSQL and HTTP adapters.
- Use simple CRUD services; do not introduce domain objects without a rule that needs them.
- Migrate callers, then remove the superseded account path.
- Apply lessons to currencies only when subsequent work touches it.

**Exit:** one complete feature has the new shape with less or equal ceremony.

## 4. Complete the ledger

- Persistent, user-owned income and expense CRUD, typed categories, and exact integer-cent amounts
  are available through JSON and HTML.
- Add atomic transfer operations separately; do not model transfers as ordinary CRUD rows.
- Start with transaction-script services behind persistence ports.
- Introduce money or transfer domain types only for concrete invariants.
- Use direct SQL-backed query DTOs for ledgers and lists.
- Integration-test atomic transfers and concurrency-sensitive changes.

**Exit:** core finance tracking persists and reconciles correctly.

## 5. Add identity and sharing boundaries

- Password registration, login/logout, revocable browser sessions, and self-service profiles are
  available for the HTMX web application.
- Add users, workspaces/households, memberships, and ownership.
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
- Continue improving the account and ledger journeys before adding secondary screens.
- Add HTMX incrementally where partial updates improve a workflow.
- Keep `/api/v1` JSON handlers separate and internally supported.
- Add CSRF protection, sessions, validation, and critical browser tests.

**Exit:** core ledger workflows are usable in a browser; HTMX enhances rather than defines correctness.

## 7. Make the TUI an API client

- Replace direct application/bootstrap imports with a narrow TUI-facing HTTP client interface.
- Connect to self-hosted or cloud Fin through `/api/v1` JSON endpoints.
- Add login/logout using direct email/password over HTTPS and browser device authorization for OAuth providers; store only revocable session credentials in the OS keychain.
- Cover API mapping and terminal state transitions with HTTP-client and fake-client tests.
- Do not add SQLite, local migrations, offline synchronization, or an embedded application mode.

**Exit:** the TUI operates on the same authenticated server data as the web application without requiring PostgreSQL on the user's machine.

## 8. Add reporting and investments

- Build net-worth and cash-flow views with reporting ports, SQL adapters, and screen-specific DTOs.
- Define reporting currency, rate source, valuation time, and missing-data behavior.
- Add trades, holdings, prices, and performance as an investments module.
- Use richer domain types selectively for lot accounting and calculations.
- Add indexes or PostgreSQL views before stored projections.

**Exit:** dashboard totals reconcile with ledger and investment inputs on representative data.

## 9. Harden for hosting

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
- Keep the TUI API-only; do not introduce SQLite or offline synchronization without a new product decision.
- Delete obsolete paths after callers migrate.
- Update `docs/architecture.md` when a durable decision changes.
