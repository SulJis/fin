# Fin agent guide

Keep changes small, preserve unrelated work, and run `go test ./...` after Go changes.

Load only relevant guidance:

| Change area                        | Read                                           |
| ---------------------------------- | ---------------------------------------------- |
| Architecture or feature boundaries | `.agents/rules/architecture.md`                |
| PostgreSQL, sqlc, or transactions  | `.agents/rules/persistence.md`                 |
| HTTP, HTML, HTMX, or TUI           | `.agents/rules/delivery.md`                    |
| Tests                              | `.agents/rules/testing.md`, then `docs/testing.md` when needed |
| Product direction or migration     | `docs/architecture.md`, then `docs/roadmap.md` |

Update the relevant document when a durable decision, setup step, or capability changes.
