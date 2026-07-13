# Testing rules

- Read `docs/testing.md` when adding or restructuring tests.
- Test observable behavior by risk, not every entity, mapping, exported function, or coverage percentage; avoid tests for trivial getters, DTOs, field copies, generated code, and behavior already covered at a lower layer.
- Keep tests next to code; add shared `internal/testkit` only after real reuse.
- Use standard-library assertions and hand-written fakes; failing helpers call `t.Helper()`.
- Use `t.Parallel()` only with isolated state, never shared environment, stores, or databases.
- Test services with port fakes and infrastructure adapters against real dependencies.
- Verify shared transaction-manager intent and callback-context propagation in command tests, and
  commit/rollback plus repository transaction resolution in PostgreSQL tests.
- Treat `httptest` plus memory adapters as component tests, not PostgreSQL integration tests.
- Use deterministic clocks, IDs, currencies, rates, and prices.
- Run normal, tagged integration, and race tests when relevant.
