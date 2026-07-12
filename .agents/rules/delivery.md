# Delivery rules

- Delivery adapters parse input, call a service/query, and map results or errors.
- Keep `/...` HTML routes separate from `/api/v1/...` JSON routes.
- Use `html/template` and normal HTML first; add HTMX when partial updates help.
- Use JavaScript or Alpine only for local UI behavior; financial truth remains server-owned.
- Keep view models separate from persistence types.
- The TUI is an API client behind a narrow HTTP-client interface; it must not import application services, handlers, or persistence packages.
- TUI state explicitly handles unauthenticated, loading, disconnected, and API-error conditions.
- Allow direct email/password login only over HTTPS; never persist passwords. Store only revocable session credentials in the operating-system keychain, never plaintext token files.
- Use browser device authorization for OAuth providers such as Google; the TUI does not handle the provider redirect itself.
- Do not add embedded, SQLite, or offline-sync TUI modes without an explicit product decision.
- Web and TUI may use different DTOs and do not require feature parity.
