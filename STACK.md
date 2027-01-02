# Stack

Every dependency, licence and reason. Go: standard library first.

| Dependency | Licence | Why |
|---|---|---|
| modernc.org/sqlite | BSD-3-Clause | pure Go SQLite, house standard |
| github.com/google/uuid | BSD-3-Clause | UUIDv7 ids, unique across installs |
| svelte, @sveltejs/kit, @sveltejs/adapter-static, @sveltejs/vite-plugin-svelte | MIT | the frontend, house standard |
| vite, vitest | MIT | build and unit tests, for `web/` and `worker/` |
| typescript | Apache-2.0 | strict types |
| svelte-check, typescript-eslint, eslint, eslint-plugin-svelte, globals | MIT | checks |
| prettier, prettier-plugin-svelte | MIT | formatting |
| @types/node | MIT | types for build config |
| @autumnsgrove/shell | MIT | the house service worker and Web Push helpers |
| github.com/AutumnsGrove/shared-shell/webpush | MIT | the Go half of Web Push, standard library only |
| @lucide/svelte | ISC | the icons (decision 44) |
| @fontsource-variable/bricolage-grotesque, @fontsource-variable/schibsted-grotesk | OFL-1.1 | the mockups' two typefaces, served by the app itself |
| @playwright/test | Apache-2.0 | browser tests against the real binary |
| @axe-core/playwright | MPL-2.0 | accessibility checks inside those tests, test only |
| wrangler | MIT OR Apache-2.0 | the hosted copy's Worker: local run, local D1 and deploy (`worker/`) |
| @cloudflare/workers-types | MIT OR Apache-2.0 | types for the Worker |
| @cloudflare/vitest-plugin | MIT | the Worker's tests run inside workerd, with a real local D1 |
| github.com/AutumnsGrove/nova | MIT | the model calls (decision 13): its provider and decision packages, standard library only |
| OpenRouter API | service | the hosted copy calls it with `fetch` for the same two models; no Nova and no new library (decision 65). Web Push there is WebCrypto, also no library |
