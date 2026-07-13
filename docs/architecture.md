# Architecture direction

## Decision

Fin is a **feature-oriented modular monolith**: one Go application, one PostgreSQL database, and code grouped by product capability.

Accounts, currencies, categories, and transactions live inside the ledger bounded context and own
their HTTP and PostgreSQL adapters. Categories and income/expense transactions use user-scoped CRUD
services; currencies remain a global catalog. Transaction amounts are positive integer cents and
direction comes from the income/expense type. A small Money value type owns exact parsing and
formatting. Transfers are not CRUD transactions and remain a separate atomic operation. Migrations
are embedded in the migration CLI and are never run automatically by the API.

The default feature shape is simple ports and adapters:

```text
Web HTTP -> feature service -> narrow persistence port <- sqlc/PostgreSQL adapter
TUI      -> JSON API    -> feature service
```

Application services contain orchestration, validation, authorization, and transaction intent. They do not import sqlc, pgx, HTTP, or TUI packages. Infrastructure remains replaceable and integration-testable. This is dependency inversion and separation of concerns; it does not require a rich DDD model.

Identity and profile are separate feature boundaries. The browser uses revocable, opaque session
credentials in an HTTP-only cookie; only a SHA-256 hash is persisted. Registration creates the user
and initial session atomically, while profile data is optional and created on first update. HTML
browser routes are mounted directly at the root (`/accounts`, `/transactions`, and similar) and
require a valid session except for login, registration, the root navigation index, health, documentation,
and static assets. JSON routes under `/api/v1` also require a valid session and return a JSON
unauthorized problem rather than redirecting to the browser login page.

Plain CRUD is acceptable. Domain objects and richer patterns are introduced only when they make complicated financial rules safer.

## Features and bounded contexts

A feature slice and a bounded context are related but different:

- A **feature slice** is a user capability, such as managing accounts or importing transactions.
- A **bounded context** is a larger boundary with distinct language and rules, such as ledger or investments.
- A context can contain multiple feature slices.
- Contexts are module and dependency boundaries inside the monolith, not microservices or mandatory DDD structures.

Likely modules are ledger, investments, reporting, identity/collaboration, budgeting, and integrations. Create them only as real features arrive; do not scaffold empty contexts.

## Default feature shape

A feature may look approximately like this:

```text
internal/ledger/accounts/
  account.go           # lightweight behavioral model
  service.go           # application orchestration
  repository.go        # collection contract
  postgres/            # feature-owned sqlc/pgx implementation
  http/                # feature-owned JSON delivery
```

This is not a required template. Small features can use fewer files. Adapter subpackages remain
dependency-inverted while being physically discoverable inside their owning feature.

For ordinary CRUD:

- the delivery adapter parses transport input;
- a small service validates and authorizes the operation;
- the service calls a narrow persistence port;
- a sqlc adapter implements that port;
- the service returns a result or DTO.

Do not require an aggregate, command bus, generic repository, or transaction wrapper for every operation. Interfaces should describe what a feature needs, not reproduce every method of a database type.

## When to add domain modeling

Start with transaction-script services. Add a domain value or behavior type when procedural service code can no longer keep a rule clear and safe. Likely examples are:

- atomic transfers;
- money and currency calculations;
- investment lots and realized gains;
- budget rollover rules;
- complex collaboration permissions.

Model only the difficult part. A feature can combine a value type for calculation, an application service for orchestration, and a persistence port for storage. DDD is a tool, not the application-wide architecture.

## Commands and queries

Keep lightweight write/read separation:

- write services perform validated changes;
- query services return view-shaped DTOs without reconstructing write models;
- both use the same PostgreSQL database and synchronous consistency;
- simple `Create`, `Update`, and `Delete` methods are fine;
- intent-oriented names such as `TransferFunds` are used when business meaning exists.

Write models carry state and behavior needed by commands. Read models are separate view-shaped
projections for query services and may include joined display data that does not belong in a write
model. A command handler may perform a command and then query the resulting projection when an API
response needs it.

This is not full CQRS. Do not add buses, separate read databases, asynchronous projections, or event sourcing without a measured need.

## Boundaries

- Feature services depend on narrow ports owned near the consuming feature.
- A feature owns its adapter subpackages physically; Go package imports still point inward from an
  adapter to the feature model and contract.
- Collection repositories expose `Add`, `Get`, `Save`, `Remove`, and collection queries instead of
  business-operation methods such as `Rename` or `Archive`.
- PostgreSQL adapters contain sqlc and pgx types, which never cross the feature boundary.
- Fixed SQL lives in the owning feature's `postgres/queries` directory and is generated with sqlc.
  Dynamic feature-local queries use Squirrel; do not add dynamic SQL to a shared persistence layer.
- Every list query uses `internal/pagination` and every JSON list response uses the shared
  `data.items` plus `data.pagination` envelope.
- Add an interface for a useful boundary, not for every concrete type.
- Wire concrete implementations explicitly in bootstrap code.
- A module must not import another module's infrastructure adapter.
- Cross-module access uses a small service/query API or stable identifiers and DTOs.
- Avoid generic repositories and `common`, `shared`, or `utils` dumping grounds.

## Web application

The web application is the primary interface for general users.

- Use `net/http`, `templ`, semantic HTML, and normal forms.
- Use HTMX for partial updates, filters, pagination, modal forms, and inline editing.
- Use small JavaScript modules or Alpine.js for local UI state.
- Use a focused chart library for finance visualizations.
- Keep root-level HTML routes separate from JSON routes under `/api/v1/...`.
- Keep explicit view models so `templ` components do not affect services.

HTMX is not expected to be a cloud bottleneck. Stateless server-rendered handlers can scale horizontally. Use richer client-side components only for features that genuinely need spreadsheet-like editing, offline state, or high-frequency interaction.

## TUI

The Bubble Tea TUI is a secondary power-user API client. It connects to a self-hosted or cloud Fin server and never embeds application services, PostgreSQL, or an alternative local database.

- The TUI calls `/api/v1/...` JSON endpoints through a narrow TUI-facing HTTP client.
- The API is the shared persistence and authorization boundary for web and terminal users; both operate on the same PostgreSQL-backed data.
- The TUI does not need feature parity with the web application.
- Web pages, API responses, and terminal screens may use purpose-built DTOs.
- The TUI handles unauthenticated, loading, disconnected, and API-error states explicitly.
- Its connection configuration includes a server URL and selected workspace or household.
- Email/password login is supported directly in the TUI over HTTPS. Passwords are never persisted; revocable session or refresh credentials are stored only in the operating-system keychain.
- OAuth providers such as Google use first-party browser device authorization: the TUI opens or displays the browser verification URL and receives the approved device session without handling the provider redirect itself.

SQLite-backed standalone mode, local migrations, offline synchronization, and dual-dialect persistence are out of scope. Reconsider them only as a separate product decision.

## Cloud readiness

- PostgreSQL is the production system of record.
- User-owned data is scoped to a workspace or household.
- Authorization is checked in services as well as delivery middleware.
- Timestamps are stored in UTC; user timezone and reporting currency are explicit.
- Imports and external synchronization are idempotent.
- The JSON API remains internal until its vocabulary stabilizes.
- Keep one deployment and database until operational evidence justifies a split.
- Authentication endpoints require TLS, rate limiting, revocation, and audit logging before hosted use.

## Complexity triggers

- Add a richer domain model when services cannot safely express an invariant.
- Add a transaction boundary when an operation needs atomic multi-step behavior.
- Add a materialized view when indexed SQL misses a defined target.
- Add asynchronous work when it must outlive or be decoupled from a request.
- Add a local/offline TUI only through an explicit future product decision.
- Keep generated `templ` output reproducible and committed with its source components.
- Extract a service only for independent deployment, scaling, ownership, or failure isolation.
