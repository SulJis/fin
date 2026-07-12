# Testing rules

- Read `docs/testing.md` when adding or restructuring tests.
- Test observable behavior by risk, not every entity, mapping, exported function, or coverage percentage; avoid tests for trivial getters, DTOs, field copies, generated code, and behavior already covered at a lower layer.
- Keep tests next to code; add shared `internal/testkit` only after real reuse.
- Use standard-library assertions and hand-written fakes; failing helpers call `t.Helper()`.
- Use `t.Parallel()` only with isolated state, never shared environment, stores, or databases.
- Test services with port fakes and infrastructure adapters against real dependencies.
- Verify `TxManager` intent in service tests and commit/rollback in PostgreSQL tests.
- Treat `httptest` plus memory adapters as component tests, not PostgreSQL integration tests.
- Test the TUI HTTP client with `httptest` and Bubble Tea state changes with a fake client; reserve PostgreSQL tests for API and persistence behavior.
- Use deterministic clocks, IDs, currencies, rates, and prices.
- Run normal, tagged integration, and race tests when relevant.
