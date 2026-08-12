# Architecture rules

- Put every feature under `internal/modules/<feature>`. Its application API is one root Go package;
  use cohesive files such as `models.go`, `ports.go`, `commands.go`, and `queries.go` only when they
  help navigation. Files are organizational tools, not layers or boundaries.
- Expose concrete root `Commands` and `Queries` types through `NewCommands` and `NewQueries`.
- Keep infrastructure in direct feature subpackages such as `accounts/postgres`, `accounts/http`,
  and `accounts/web`. Do not add an organizational-only `adapters` directory.
- Build dependencies as `delivery/infrastructure -> feature root <- delivery/infrastructure`.
  Feature roots must not import HTTP, sqlc, pgx, templ, or provider SDK packages.
- Default to small transaction scripts and CRUD. Add behavioral domain types only for concrete
  invariants, and coordinators only for workflows spanning peer features.
- Use selective encapsulation. Keep constructors, private state, and behavioral methods when they
  protect meaningful invariants; use plain structs for passive records. Do not require trivial
  getters or restore constructors.
- Define separate narrow write and read interfaces beside their consumers. Avoid generic
  repositories and interfaces that merely mirror one implementation.
- Keep command/write models separate from view-shaped read projections. A command must not load a
  joined read projection as mutable state.
- Cross-module calls target another feature's exported root DTOs and `*Commands` or `*Queries` API
  through a consumer-owned narrow interface. Never import a peer's delivery, security, or
  persistence subpackage.
- Keep dependencies one-way. Put workflows that coordinate peer modules in a separate consumer
  feature; run independent query calls concurrently when composing a view.
- Do not mandate aggregates, domain packages, command/query buses, generic repositories, bounded
  context wrappers, or uniform feature scaffolding.
- Put stable sqlc query sources in the owning feature's `postgres/queries` directory. Use Squirrel
  in that PostgreSQL package for dynamic predicates, filtering, or sorting.
- Use `internal/pagination` and the shared HTTP collection envelope for paginated queries.
- Keep focused cross-feature primitives such as `internal/money`, `internal/pagination`, and
  `internal/transaction`; do not turn them into generic shared dumping grounds.
