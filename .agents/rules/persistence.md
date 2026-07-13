# Persistence rules

- Services depend on narrow persistence ports; PostgreSQL adapters implement them using pgx/sqlc.
- Keep sqlc rows and pgx types inside infrastructure adapters.
- Use direct SQL DTOs for reads; do not rebuild write models for display.
- Use database constraints for durable uniqueness and referential integrity.
- Add transactions around atomic multi-step operations, not every write.
- Use the shared `internal/transaction.Manager` contract. The orchestrating command or coordinator
  opens the transaction and passes the callback context to every repository and downstream command.
- PostgreSQL repositories resolve the active transaction from context and otherwise use their pool.
  Delivery adapters never choose application transaction boundaries.
- A cross-module coordinator owns one transaction for the whole workflow; participating modules do
  not import each other's persistence adapters.
- Scope user-owned queries and writes by workspace/household.
- Keep money out of binary floating point and make currency explicit.
- Integration-test SQL, constraints, mappings, and transactions against PostgreSQL.
