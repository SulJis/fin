# Migration roadmap

Fin's baseline is a PostgreSQL-backed modular monolith with password identity, revocable browser
sessions, user-owned finance records, an internal JSON API, and a server-rendered templ/HTMX web
application. Accounts, currencies, categories, transactions, identity, profile, and overview live as
feature-root application packages with direct `postgres`, `http`, `web`, or `security` subpackages
when needed.

The milestones below describe unfinished product work. Every increment should leave Fin runnable,
migrated, and tested.

## 1. Complete ledger operations

- Atomic transfers are implemented as an intent-oriented parent operation with exact source and
  destination movements, optional source- or destination-side commission, manual FX provenance,
  and one transaction boundary for create, correction, and deletion.
- Transfer history provides dated, explicitly applied currency-pair rate suggestions; provider-backed
  daily rates remain deferred until reporting provenance is defined.
- Keep extending reconciliation and concurrency coverage as import and collaboration workflows arrive.
- Continue improving account and transaction workflows without introducing command buses, generic
  repositories, or mandatory domain layers.

**Exit:** income, expense, and transfer activity reconcile correctly and survive failures atomically.

## 2. Introduce workspace isolation

- Replace interim per-user ownership with workspaces or households and memberships.
- Pass actor and workspace scope through root feature APIs and enforce it in services and SQL.
- Migrate existing records without guessing ownership; quarantine data that cannot be assigned
  safely.
- Test cross-workspace reads, writes, composed views, invitations, and membership changes.

**Exit:** unrelated workspaces cannot read or mutate one another's finance records.

## 3. Harden identity and security

- Add CSRF protection, authentication rate limiting, audit logging, and secure hosted cookie/TLS
  configuration.
- Add workspace selection and workspace-scoped API credentials before stabilizing the JSON API for
  external consumers.
- Add account recovery and email verification with expiring, single-use credentials.
- Add OAuth providers only with explicit linking, revocation, and workspace behavior.
- Cover credential expiry, denial, replay, revocation, and abuse controls at the appropriate service,
  PostgreSQL, HTTP, and browser boundaries.

**Exit:** hosted authentication and authorization have tested abuse controls and audit evidence.

## 4. Expand the web product

- Refine the account, ledger, category, currency, profile, and overview journeys while preserving
  semantic HTML and normal-form fallbacks.
- Savings projects now support flexible budgets, priced items, and linked contributions,
  purchases, and withdrawals. Add shared project funding after workspace membership and
  permissions exist; partial transaction allocations and explicit FX conversion remain deferred.
- Use HTMX for focused server-owned interactions; keep financial truth out of browser state.
- Add critical browser tests at representative widths, themes, and keyboard paths.
- Define an external API compatibility policy only when real consumers exist.

**Exit:** core household-finance workflows are accessible, resilient, and covered end to end.

## 5. Add reporting and investments

- Define reporting currency, exchange-rate provenance, valuation time, and missing-data behavior.
- Build reconciled net-worth and cash-flow views with screen-specific read projections.
- OVDP, deposit, and ETF holdings, fixed-income schedules, dated ETF prices, optional linked cash
  movements, and native-currency Overview net worth are implemented as a separate investments feature.
- Add sales, distributions, fees, tax lots, historical valuation, and performance reporting.
- Introduce richer value or domain types only for proven calculation invariants such as lot
  accounting and realized gains.
- Add indexes or PostgreSQL views before stored projections.

**Exit:** reports and investments reconcile with representative ledger and market inputs.

## 6. Prepare and operate hosting

- Add deployment automation, secrets management, observability, reliable background jobs, and
  production migrations.
- Automate backups and verify restores regularly in a production-like environment.
- Complete tenant-isolation, security, load, and failure-mode testing.
- Keep one deployment and database until scaling, ownership, or failure-isolation evidence justifies
  a split.

**Exit:** critical workflows, recovery, isolation, and operations are verified for hosted use.

## Rules throughout

- Keep application code in each feature's root Go package and infrastructure in direct feature
  subpackages.
- Expose one-way cross-feature dependencies through narrow consumer-owned interfaces against root
  DTOs and `*Commands` or `*Queries` types.
- Default to transaction scripts and CRUD; add behavioral models or coordinators only for concrete
  invariants and cross-feature workflows.
- Do not mandate aggregates, domain packages, command/query buses, generic repositories, or uniform
  feature scaffolding.
- Keep one PostgreSQL database and synchronous reads and writes by default.
- Update architecture and operational documentation when a durable capability or setup changes.
