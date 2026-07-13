# Delivery rules

- Delivery adapters parse input, call a service/query, and map results or errors.
- Keep feature delivery under `internal/modules/<feature>/adapters/http` for JSON and
  `internal/modules/<feature>/adapters/web` for HTML. Shared server and response mechanics remain in
  `internal/delivery/http`.
- Inject command and query APIs separately; composed screens call only public query packages and
  run independent module queries concurrently.
- Keep `/...` HTML routes separate from `/api/v1/...` JSON routes.
- Use templ and semantic HTML first; add HTMX when partial updates help.
- Use JavaScript or Alpine only for local UI behavior; financial truth remains server-owned.
- Keep view models separate from persistence types.
- Read `web-ui.md` for shared components, CSS, themes, accessibility, and browser verification.
