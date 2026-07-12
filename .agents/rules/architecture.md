# Architecture rules

- Build feature slices as `delivery -> service -> port <- infrastructure adapter`.
- Services must not import HTTP, TUI, sqlc, pgx, or provider SDK packages.
- Default to small transaction-script services and CRUD; add rich domain types only for concrete complex rules.
- A feature may have several operation-focused service files; add entities, models, or value types when they contain behavior, invariants, calculations, or state transitions.
- Define narrow interfaces near the consuming feature. Avoid generic repositories and interfaces mirroring one implementation.
- Group code by capability. Bounded contexts are loose module boundaries, not mandatory DDD structures.
- Do not scaffold empty contexts or reproduce all technical layers in every feature.
- Keep infrastructure in feature-owned adapter subpackages such as `accounts/postgres` and
  `accounts/http`; dependency direction still points inward to the feature contract.
- Prefer collection repositories (`Add`, `Get`, `Save`, `Remove`) when a lightweight model owns
  state changes. Do not put business operations such as `Rename` or `Archive` on repositories.
- Keep command/write models separate from view-shaped read models and query services.
- Put stable sqlc query sources in the owning feature's `postgres/queries` directory. Use Squirrel
  inside that feature's PostgreSQL adapter when a query has dynamic predicates, filtering, or sort.
- Use `internal/pagination` and the shared HTTP collection envelope for all paginated queries.
- Migrate one feature at a time and remove its obsolete path after callers move.
