# Persistence rules

- Services depend on narrow persistence ports; PostgreSQL adapters implement them using pgx/sqlc.
- Keep sqlc rows and pgx types inside infrastructure adapters.
- Use direct SQL DTOs for reads; do not rebuild write models for display.
- Use database constraints for durable uniqueness and referential integrity.
- Add transactions around atomic multi-step operations, not every write.
- Application services own transaction boundaries through a narrow `TxManager` port; the PostgreSQL adapter implements it and supplies transaction-scoped persistence adapters through the transaction context.
- Scope user-owned queries and writes by workspace/household.
- Keep money out of binary floating point and make currency explicit.
- Integration-test SQL, constraints, mappings, and transactions against PostgreSQL.
