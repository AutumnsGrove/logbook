# The interface (2026-12-31)

## Done
Every screen in `mockups/2026-12-30/`, with its backend and API (`docs/API.md`), browser tests and
seed data for `go run ./tools/task dev`.

## Next
- Connect Nova: replace the rules in `web/src/lib/assist.ts`, keeping "suggest, never act".
- Try it on a real iPhone and Android phone, including a notification.
- Run `go run ./tools/task e2e` once on Windows.
- Arturo: look over the screens (issues #13, #19 and #20 cover parts of this).

## Worth knowing
- SvelteKit 3 has no `$lib`: imports are relative.
- A new setting is a field in `store.Settings` with a default, stored as JSON in `meta`.
- WebKit only runs in CI (`web/playwright.config.ts`).
