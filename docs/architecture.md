# Architecture direction

## Decision

Fin is a **feature-oriented modular monolith**: one Go application, one PostgreSQL database, and code grouped by product capability.

Accounts, currencies, categories, transactions, identity, and profile are peer feature modules under
`internal/modules`. The former `ledger` directory was removed because it added nesting without a
distinct language, API, or dependency boundary. Each module owns its delivery, PostgreSQL, and other
implementations in direct subpackages such as `postgres`, `http`, and `web`. Transaction amounts are positive integer cents and direction comes
from the income/expense type. The reusable `internal/money` value object owns exact parsing and
formatting. Transfers are not CRUD transactions: a transfer parent owns source and destination
ledger movements plus an optional categorized commission movement, and its intent-oriented commands
create, edit, or delete the set atomically. Cross-currency transfers accept any two of source amount,
destination amount, and effective rate, derive the third with exact cent rounding, and validate all
three when supplied; saved transfer history supplies explicit dated
rate suggestions rather than an implicit global cache or external provider. Migrations
are embedded in the migration CLI and are never run automatically by the API.

The default feature shape is simple ports and adapters:

```text
HTTP/web package -> feature Commands or Queries -> narrow port <- PostgreSQL package
```

Application services contain orchestration, validation, authorization, and transaction intent. They do not import sqlc, pgx, or HTTP packages. Infrastructure remains replaceable and integration-testable. This is dependency inversion and separation of concerns; it does not require a rich DDD model.

Identity and profile are separate feature boundaries. The browser uses revocable, opaque session
credentials in an HTTP-only cookie; only a SHA-256 hash is persisted. Registration creates the user
and initial session atomically. Changing a password verifies the current credential, then saves the
new hash and revokes every session in one transaction. Profile data is optional and created on first update. HTML
browser routes are mounted directly at the root (`/accounts`, `/transactions`, and similar) and
require a valid session except for login, registration, the root navigation index, health, documentation,
and static assets. JSON routes under `/api/v1` also require a valid session and return a JSON
unauthorized problem rather than redirecting to the browser login page.

Plain CRUD is acceptable. Domain objects and richer patterns are introduced only when they make complicated financial rules safer.

## Savings projects

`projects` owns long-running savings plans, priced items, and links to existing ledger transactions.
The HTML surface at `/projects` follows the shared working-ledger components, semantic tokens,
light/dark themes, and native forms. It exposes a list, budget create/edit, item editing, and
paginated linked and available transaction lists. Budgets and items use exact integer cents.
One immutable project currency avoids implicit exchange rates. Lower and upper margins are
non-negative currency amounts around the target; the lower bound cannot be negative.

Budget range comparisons are query-side guidance, never write constraints on item totals or
spending. The project position separates contributions, purchases, withdrawals, remaining funds
(`contributions - purchases - withdrawals`), and the funding still needed toward the target.
Planned items are estimates; they do not create spending or reduce remaining funds. Transaction
roles are explicit project intent, independent of the ledger's income/expense direction.

Each existing transaction can be allocated in full to one project. Linking and unlinking never
change account balances. PostgreSQL read projections reflect ledger edits and soft deletions.
A linked transaction subsequently moved to a different currency remains inspectable with an
exclusion warning and does not enter project totals. Deleting a project removes its items and
links but preserves the ledger. Every operation is scoped to the interim user owner, with
composite foreign keys enforcing matching ownership. Single-statement writes need no additional
transaction wrapper; adapters still resolve the shared transaction context.

Collaboration remains a later membership/workspace migration, including separate actor and scope
identities and permissions for linking another member's transactions. No invitation or shared
funding access is enabled by this feature. Partial allocations and exchange-rate conversion are
also deferred.

## Feature modules and bounded contexts

A feature slice and a bounded context are related but different:

- A **feature slice** is a user capability, such as managing accounts or importing transactions.
- A **bounded context** is a larger boundary with distinct language and rules, such as ledger or investments.
- A context can contain multiple feature slices, but only when it enforces shared language,
  ownership, or dependency rules.
- Contexts are not mandatory directory wrappers. Add one only when the boundary is real.

Possible future contexts include reporting, collaboration, budgeting, and integrations. Investments
are now a concrete feature boundary rather than a speculative context wrapper.
Create them only as real boundaries arrive; do not scaffold empty contexts.

## Default feature shape

A feature may use this shape when each part is present:

```text
internal/modules/accounts/
  models.go
  ports.go
  commands.go
  commands_test.go
  queries.go
  queries_test.go
  http/                 # JSON delivery, when present
  web/                  # HTML/templ delivery, when present
  postgres/             # sqlc/pgx implementation
```

Application code is one feature-root Go package. `Commands` and `Queries` are concrete exported
types constructed by `NewCommands` and `NewQueries`; files such as `commands.go` and `queries.go`
are optional navigation aids, not layers. Add files by cohesion and split a Go package only for a
useful dependency boundary. Do not create empty infrastructure packages or uniform scaffolding.
Direct infrastructure subpackages remain dependency-inverted and physically owned by their feature.

For ordinary CRUD:

- the delivery adapter parses transport input;
- a small service validates and authorizes the operation;
- the service calls a narrow persistence port;
- a sqlc adapter implements that port;
- the service returns a result or DTO.

Do not require an aggregate, domain package, command/query bus, generic repository, or uniform
feature anatomy. Interfaces describe what a consumer needs rather than reproducing every method of
a database type.

Use selective encapsulation. Constructors, private fields, and behavioral methods are appropriate
when they protect a meaningful invariant, as the current `Account` does for immutable currency and
opening time. Passive records such as categories can remain plain structs. Do not add trivial
getters or `Restore` functions merely for architectural symmetry.

## When to add domain modeling

Start with transaction-script services. Add a domain value or behavior type when procedural service code can no longer keep a rule clear and safe. Likely examples are:

- atomic transfers;
- money and currency calculations;
- investment lots and realized gains;
- budget rollover rules;
- complex collaboration permissions.

Model only the difficult part. A feature can combine a value type for calculation, an application service for orchestration, and a persistence port for storage. DDD is a tool, not the application-wide architecture.

## Commands and queries

Keep lightweight write/read separation:

- write services perform validated changes;
- query services return view-shaped DTOs without reconstructing write models;
- both use the same PostgreSQL database and synchronous consistency;
- simple `Create`, `Update`, and `Delete` methods are fine;
- intent-oriented names such as `TransferFunds` are used when business meaning exists.

Write models carry state and behavior needed by commands. Read models are separate view-shaped
projections for query services and may include joined display data that does not belong in a write
model. A command handler may perform a command and then query the resulting projection when an API
response needs it.

Accounts are presently owned by an authenticated user; the future household membership migration
will replace that interim owner with a workspace scope. An account records a fixed currency and
opening-balance timestamp, a signed opening balance, a practical account type, and whether it
participates in native-currency position summaries. Transactions must share the account owner and
cannot predate the opening-balance timestamp. Account balance and last-activity values are direct
SQL read projections; account detail composes them with the transaction module's paginated activity
query, which supplies running balances.

This is not full CQRS. Do not add buses, separate read databases, asynchronous projections, or event sourcing without a measured need.

## Module collaboration

- A module exposes application behavior through root `*Commands`, `*Queries`, and root DTOs.
- Another module never imports its peer's HTTP, web, security, or persistence packages.
- A consumer defines narrow interfaces against the provider's exported root API. For example,
  transaction commands use account and category query APIs rather than reading their tables directly.
- A workflow coordinating peer modules belongs to a separate consumer/coordinator module. It owns
  transaction scope and calls participating commands through the transaction context.
- A composed read such as an overview page runs independent module queries concurrently and maps
  their projections into its own view model.
- The overview module is a read coordinator: its query service composes the account position report
  with recent transaction activity and maps both into an overview-owned projection. It reports one
  native currency at a time until exchange-rate provenance and a reporting-currency preference exist.

## Boundaries

- Feature services depend on narrow ports owned near the consuming feature.
- A feature owns direct infrastructure subpackages such as `postgres`, `http`, and `web`; imports
  point inward to root contracts and application APIs.
- Collection repositories expose `Add`, `Get`, `Save`, `Remove`, and collection queries instead of
  business-operation methods such as `Rename` or `Archive`.
- PostgreSQL adapters contain sqlc and pgx types, which never cross the feature boundary.
- Fixed SQL lives in the owning feature's `postgres/queries` directory and is generated with sqlc.
  Dynamic feature-local queries use Squirrel; do not add dynamic SQL to a shared persistence layer.
- Every list query uses `internal/pagination` and every JSON list response uses the shared
  `data.items` plus `data.pagination` envelope.
- Add an interface for a useful boundary, not for every concrete type.
- Wire concrete implementations explicitly in bootstrap code.
- Inject `internal/id.Generator` and `internal/clock.Source` where an operation creates an ID or
	depends on the current time. Bootstrap supplies `id.New` and `clock.Now`; tests supply deterministic fakes.
- Capture the current time once per application operation and pass it to each related state transition.
- Put stable cross-feature value vocabulary in focused packages such as `internal/money` and
	`internal/currency`; do not duplicate currency display models in feature query packages.
- Cross-module access uses only public root command/query APIs, stable identifiers, and DTOs.
- Avoid generic repositories and `common`, `shared`, or `utils` dumping grounds.

## Transaction boundaries

`internal/transaction.Manager` is the stable application-wide transaction contract. Its
`WithinTransaction` callback receives a context carrying the active transaction. The orchestrating
command or coordinator passes that context to every repository and downstream command. PostgreSQL
adapters resolve the transaction from context and otherwise use their configured pool.

Use explicit transactions for multi-step and cross-module workflows. A single SQL statement already
has PostgreSQL statement atomicity. Delivery adapters do not open business transactions.

Transfer commands own one shared transaction for their parent event and every ledger movement.
Standalone income/expense commands cannot load or mutate transfer-owned movements. Browser ledger
queries present one logical transfer event, while account activity projects the net movement for the
selected account; the internal JSON API remains limited to standalone income and expense records.

## Web application

The web application is the primary interface for general users.

- Use `net/http`, `templ`, semantic HTML, and normal forms.
- Maintain a small shared, framework-independent web UI layer for the application shell, semantic
  design tokens, reusable templ components, and local assets. Feature screens compose it through
  display-ready view models and retain ownership of feature-specific markup.
- The shared layer lives under `internal/delivery/http/webui`. It owns the document and application
  shells, active navigation, embedded application assets, locally vendored IBM Plex Sans and Mono
  webfonts, and small
  presentation components. Feature templates preserve their own form fields, HTMX roots, and
  feature-specific tables.
- Authenticated screens use one adaptive in-content page heading: top-level routes provide a title
  and concise purpose, while nested routes add linked breadcrumb ancestors and keep the current
  title visible. Page-specific controls such as Overview reporting context stay in the working
  surface instead of creating a global top bar.
- Support themes through semantic CSS tokens and progressively enhance server-owned workflows; do
  not couple the UI system to a client-side component framework.
- Application CSS and JavaScript references carry one shared asset revision. Bump it whenever either
  file changes so cached assets cannot run against newer server-rendered markup.
- Primary record rows use a shared tactile selection contract: a real named link remains the
  no-JavaScript path, its compact chevron link provides the explicit open control, and local
  JavaScript lets clicks on unused row space follow that primary link. Rows with competing actions
  do not use this contract.
- Light and dark colors follow `prefers-color-scheme`; there is no client-side theme state. The
  canonical visual direction is `docs/design/07-structured-signal-spending.html`, while
  `docs/design/ui-system.html` showcases only production primitives against the production CSS.
- The local UI script allows HTMX to swap `409 Conflict` and `422 Unprocessable Entity` form
  fragments so actionable errors remain visible without weakening normal HTTP status semantics.
- Create and edit workflows use GET-backed slide-over dialogs. The same routes render full pages
  without HTMX, validation fragments preserve submitted values, and saved ledger records remain
  read-only until the user explicitly opens an edit form.
- Transaction date/time controls use the browser's current offset when JavaScript is available and
  convert the submitted wall time to UTC. The normal-form fallback is explicitly labelled and parsed
  as UTC; no timezone preference is persisted yet.
- The transaction ledger is a day-grouped read surface. Server-rendered UTC groups preserve the
  no-JavaScript table, while local UI code relabels and groups the already ordered rows by the
  viewer's calendar day. Each group uses a row-spanning date header beside its entries; the compact
  table action opens details, while deletion remains inside the edit surface. Its running balance is
  calculated per account over the full ledger before list filters and pagination are applied.
- Investments own OVDP, deposit, and ETF positions, generated-but-editable contractual schedules,
  and dated valuation evidence. Fixed income uses gross ACT/365 accrual and ETFs use a cached EOD
  quote with a manual fallback. Optional funding and receipt links create uncategorized,
  investment-owned ledger movements in the same transaction as the portfolio change.
- The Overview reuses the ledger's day-grouped transaction pattern and puts cash and investment
  evidence beside selected native-currency net worth. Its real cash history supports one-, three-, and six-month,
  year-to-date, and one-year comparisons; causal “what changed” analysis remains deferred. Reporting
  controls collapse to a compact dialog trigger on narrow screens so they do not reserve an empty toolbar.
  Different currencies are never combined; investment valuation history remains deferred, so the chart
  is explicitly cash position rather than historical net worth.
- Transaction entry keeps type, amount, account, and category in the essential path. Description and
  date/time remain available in a native details disclosure; edit forms open that disclosure when
  existing context needs review.
- The shortcut rail advertises only implemented commands: `N` opens transaction entry, `G A` and
  `G T` navigate to accounts and transactions, `?` opens shortcut help, and `Ctrl/Command+Enter`
  submits the active transaction form. Shortcuts do not fire while a person is typing in a field.
- Account create/edit uses the same drawer/full-page contract. Currency and opening date become
  immutable after creation, while name, type, signed opening balance, and position inclusion remain
  editable. Migration `000005` preserves accounts with no inferable owner in
  `account_ownership_quarantine` for explicit operator recovery rather than guessing ownership.
- Use HTMX for partial updates, filters, pagination, focused forms, and explicit inline editing.
- Use small JavaScript modules or Alpine.js for local UI state.
- Use locally vendored D3.js for finance visualizations. Fin owns focused SVG chart renderers and
  small shared primitives for lifecycle, resizing, formatting, theming, and accessibility rather
  than a universal chart configuration layer. Charts receive display-ready data and never calculate
  financial truth in the browser.
- Keep root-level HTML routes separate from JSON routes under `/api/v1/...`.
- Keep explicit view models so `templ` components do not affect services.

HTMX is not expected to be a cloud bottleneck. Stateless server-rendered handlers can scale horizontally. Use richer client-side components only for features that genuinely need spreadsheet-like editing, offline state, or high-frequency interaction.

## Cloud readiness

- PostgreSQL is the production system of record.
- User-owned data is scoped to a workspace or household.
- Authorization is checked in services as well as delivery middleware.
- Timestamps are stored in UTC; user timezone and reporting currency are explicit.
- Imports and external synchronization are idempotent.
- The JSON API remains internal until its vocabulary stabilizes.
- Keep one deployment and database until operational evidence justifies a split.
- Authentication endpoints require TLS, rate limiting, revocation, and audit logging before hosted use.

## Complexity triggers

- Add a richer domain model when services cannot safely express an invariant.
- Add a transaction boundary when an operation needs atomic multi-step behavior.
- Add a materialized view when indexed SQL misses a defined target.
- Add asynchronous work when it must outlive or be decoupled from a request.
- Keep generated `templ` output reproducible and committed with its source components.
- Extract a service only for independent deployment, scaling, ownership, or failure isolation.
