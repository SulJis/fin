# Web UI maintenance rules

## Structure and ownership

- Keep one shared layer for the application shell, semantic tokens, local assets, and reusable templ
  components. Feature packages own feature-specific screens and display-ready view models.
- Shared components must not import persistence models, services, or infrastructure adapters.
- Share application-wide contracts and markup proven across features; keep one-off UI local. Prefer
  small, purpose-specific components and explicit variants over universal, flag-heavy components.
- Treat component markup, variants, CSS selectors, HTMX roots, and custom events as internal APIs.
  Search consumers and migrate them in the same change.
- Split components when semantics or interaction contracts differ. Remove unused UI code and avoid
  speculative components or parallel systems without a migration plan.

## CSS and themes

- Express visual decisions through semantic custom properties for color, spacing, typography, focus,
  and feedback. Feature styles consume roles rather than duplicate raw values.
- Keep cascade order predictable: tokens/themes, base elements, layout primitives, shared components,
  then scoped feature styles. Avoid specificity escalation and undocumented ancestor dependencies.
- Implement light and dark themes by changing tokens, not markup or duplicated component rules. Check
  new shared components in both themes.
- Use typography roles and tabular numerals for aligned financial data. Keep money columns consistently
  aligned.
- Design responsively around content and available space. Prevent horizontal overflow except in
  intentional scrolling regions such as wide tables.
- Keep core production assets local or vendored and versioned; do not require runtime CDNs.

## HTML and interaction

- Start with semantic HTML and normal forms that work without JavaScript. HTMX progressively enhances
  the same server-owned workflows; client state must not duplicate financial truth.
- Give controls accessible names, tables meaningful headers, and icon-only actions labels. Preserve
  keyboard access, visible focus, contrast, and reduced-motion preferences.
- Use stable unique IDs. HTMX fragments must render the root expected by `hx-target` and the swap
  strategy; keep selectors and behavior local to that component.
- Preserve submitted values, place validation near its form, and return appropriate status codes.
  Support full-document and fragment responses wherever a route advertises both.
- Use small external JavaScript modules only when HTML and HTMX are insufficient. They must tolerate
  content replacement and contain no business rules.
- Rely on templ escaping. Allow trusted HTML or safe URL escapes only at narrow reviewed boundaries.
- Commit reproducible generated `*_templ.go` files, run templ generation after `.templ` changes, and
  never hand-edit generated output.

## Verification and documentation

- Render-test risky HTML contracts: document/fragment shape, form state, accessible names, HTMX roots,
  and empty states. Prefer focused assertions over full-document snapshots.
- Browser-test critical journeys and shared interactions at representative widths and in both themes;
  check keyboard use, console errors, assets, overflow, and theme flashes.
- Maintain a lightweight shared-component showcase once the system exists. Keep prototypes outside
  production UI packages and record durable UI decisions in `docs/architecture.md`.
- Run templ generation and `go test ./...` after production templ or Go changes.
