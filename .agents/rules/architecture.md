# Architecture rules

- Put every feature slice under `internal/modules/<feature>` with root `models.go` and `ports.go`,
  separate `commands` and `queries` packages, and feature-owned implementations under `adapters`.
- Build dependencies as `adapter -> command/query -> root model/port <- adapter`.
- Services must not import HTTP, sqlc, pgx, or provider SDK packages.
- Default to small transaction-script services and CRUD; add rich domain types only for concrete complex rules.
- Small command/query packages may use one service file each; split by operation only when useful.
- Keep modest rich models in `models.go`. Add a `domain` package only when substantial rules justify it.
- Define narrow interfaces near the consuming feature. Avoid generic repositories and interfaces mirroring one implementation.
- Group code by capability. Do not add a bounded-context directory unless it enforces real language,
  ownership, or dependency boundaries; directory depth alone is not architecture.
- Do not scaffold empty contexts or reproduce all technical layers in every feature.
- Keep infrastructure in feature-owned packages such as `accounts/adapters/postgres` and
  `accounts/adapters/http`; do not create empty adapter packages.
- Prefer collection repositories (`Add`, `Get`, `Save`, `Remove`) when a lightweight model owns
  state changes. Do not put business operations such as `Rename` or `Archive` on repositories.
- Keep command/write models separate from view-shaped read models and query services.
- Cross-module calls may target only another module's exported `commands` or `queries` package.
  Never import another module's root package, ports, command/query internals, or adapters.
- Keep dependencies one-way. Put workflows that coordinate peer modules in a separate consumer
  module; run independent query calls concurrently when composing a view from several modules.
- Put stable sqlc query sources in the owning feature's `postgres/queries` directory. Use Squirrel
  inside that feature's PostgreSQL adapter when a query has dynamic predicates, filtering, or sort.
- Use `internal/pagination` and the shared HTTP collection envelope for all paginated queries.
- Keep focused cross-module primitives such as `internal/money`, `internal/pagination`, and
  `internal/transaction`; do not turn them into generic shared dumping grounds.
