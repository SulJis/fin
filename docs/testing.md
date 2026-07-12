# Testing strategy

Fin tests should provide fast feedback on application behavior and strong confidence in persistence and financial correctness. Prefer explicit standard-library tests over testing frameworks and generated mocks.

## Coverage policy

Coverage is risk-based, not symbol-based. Do not create tests merely because a type, constructor, mapping, or function is exported, and do not optimize the suite for a repository-wide percentage target.

The review question is: **if this behavior is wrong, which test fails?** Important financial rules, authorization decisions, persistence contracts, and delivery contracts need a clear answer. Trivial implementation details do not.

Must test:

- financial calculations, rounding, conservation rules, and state invariants;
- meaningful success, validation, authorization, dependency-failure, and transaction paths in services;
- PostgreSQL queries, mappings, constraints, ownership scope, and transaction semantics;
- externally visible HTTP/HTML contracts and important error mappings;
- non-trivial conversions involving money units, nullable fields, timezones, enums, ownership, or multiple data sources;
- every production bug with a focused regression case when practical.

Usually do not test directly:

- getters, setters with no behavior, constants, and passive DTOs;
- constructors that only assign already validated fields;
- trivial one-to-one field copies;
- generated sqlc or Swagger code;
- bootstrap wiring that is already exercised by a component or integration test;
- private helpers whose behavior is fully covered through a public operation;
- every service rule again through HTTP or browser tests.

Entities and value types need direct tests when they enforce invariants, calculate results, normalize values, or implement meaningful state transitions. Passive records do not need a test per field.

Mappings need direct tests when conversion risk is meaningful. Simple field copying may be covered indirectly by an adapter or delivery contract test.

Use coverage reports to find untested risky branches, not as an acceptance target. High coverage is expected naturally in financial-calculation code; low-value code such as generated files and trivial DTOs may remain indirectly covered or uncovered.

## Test categories

| Category | Purpose | Dependencies |
|---|---|---|
| Unit | Calculations, validation, mapping, isolated behavior | None |
| Service | Feature orchestration, authorization, transaction intent | Hand-written fakes or memory adapters |
| Component | HTTP wiring and TUI client behavior | `httptest` and fake TUI clients |
| Integration | PostgreSQL queries, constraints, migrations, transactions | Real PostgreSQL |
| Browser | Critical rendered-web journeys | Running application and browser |

A test using `httptest` with memory adapters is a component test, not a database integration test. Name and tag tests by the behavior and dependency they exercise.

## Location and structure

- Keep tests next to the code they verify.
- Prefer `package name_test` for public behavior. Use `package name` when access to unexported implementation is deliberate.
- Keep one-off fakes and helpers in the test file.
- Create `internal/testkit` only after helpers are reused across multiple packages; organize reusable helpers by feature.
- Keep PostgreSQL integration tests next to their PostgreSQL adapter.
- Use Arrange–Act–Assert and descriptive behavioral test names.
- Test one behavior per test. Multiple assertions are fine when they describe the same result.
- Use table-driven tests for repeated validation, mapping, calculation, and permission cases.

## Assertions and doubles

- Use the standard `testing` package. Do not add assertion or mock frameworks without an explicit project decision.
- Every helper that can fail a test calls `t.Helper()` before reporting failure.
- Use `errors.Is` or `errors.As` when callers depend on error identity.
- Prefer small hand-written fakes and spies defined against service ports.
- Add compile-time interface assertions when they make adapter drift easier to catch.
- Use fake clocks, ID generators, rates, and prices for deterministic results.
- Memory persistence is useful for service tests but never replaces PostgreSQL adapter tests.

## Parallelism and isolation

Use `t.Parallel()` only when the test and all dependencies are isolated and concurrency-safe. Pure calculations and per-test fakes are good candidates. Do not parallelize tests sharing a database, mutable store, global variable, process environment, logger output, clock override, or server lifecycle.

Fin targets Go 1.25, so table tests do not need the pre-Go-1.22 range-variable capture workaround.

For database tests, choose one isolation strategy per package: clean committed data between serial tests, create a schema/database per test, or use an outer transaction only when transaction behavior itself is not under test.

## Persistence and `TxManager`

PostgreSQL integration tests cover sqlc mapping, constraints, migrations, infrastructure error translation, commit and rollback, atomic multi-adapter operations, and relevant concurrency behavior.

Service tests use a `TxManager` fake or spy to verify that an atomic operation requests a transaction and propagates failures. PostgreSQL tests verify that the concrete `TxManager` supplies transaction-scoped adapters through the context, commits on success, and rolls back on callback errors or cancellation.

Do not assert that every write opens a transaction; only operations whose contract requires atomicity should do so.

Centralize database startup, migration, and cleanup after PostgreSQL adapters are introduced. The implementation may use a supplied test DSN or `testcontainers-go`; do not mandate a container library before that decision. Use `TestMain` only when a package can safely share expensive infrastructure with reliable isolation.

## Delivery tests

- Handler tests use `httptest` and fake dependencies for routing, validation, status codes, headers, and errors.
- Component tests may use real services with memory adapters for in-process wiring.
- Full-flow integration tests use PostgreSQL for a small number of valuable request-to-database scenarios.
- Browser tests cover critical journeys, not every validation branch.
- Test HTMX fragments and ordinary full pages independently where both are supported.
- Test the TUI HTTP client with `httptest` for request construction, response mapping, API errors, timeouts, and unauthorized responses.
- Test Bubble Tea models with a fake TUI client for loading, mutation success, unauthenticated, disconnected, and API-error states; do not embed application services or start PostgreSQL in TUI tests.
- Test direct email/password login for valid credentials, invalid credentials, rate limiting, TLS-only transport, logout, revocation, and the absence of persisted passwords.
- When OAuth device authorization is implemented, cover expiry, denial, approval, polling interval, revocation, and workspace scope at the API/client boundary.

## Financial correctness

- Do not compute expected values using the same algorithm under test.
- Fix timestamps, currencies, rates, prices, and rounding expectations.
- Cover zero, negative, boundary, high-value, and cross-currency cases where applicable.
- Verify conservation for transfers and reconciliation across ledger, reporting, and investment views.
- Preserve regression cases for calculation and import bugs.

## Commands

```sh
go test ./...
go test -tags=integration ./...
go test -race ./...
```

Run the normal suite for every Go change. Run integration tests after persistence, migration, transaction, or full-flow changes. Run the race detector for concurrency-sensitive changes and before releases. Run `make swag` after annotated JSON API contracts change.
