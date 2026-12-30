# Standards

The house standard is `homelab/docs/project-start.md` section 2. Only the local choices are here.

- Go: standard library first, `log/slog`, errors wrapped with `%w`, context first, deadlines on I/O.
- Frontend: Svelte 5 runes, TypeScript strict, plain CSS, no component library.
- 44 px targets, focus rings, reduced motion, state never by colour alone, screen reader labels.
- Standard web APIs that work on iPhone and Android (`PLATFORMS.md`).
- Developer tooling is Go (`tools/task`) and runs on Linux and Windows.
- A package or command says what it is for; a comment says why, not what.
- Done means `go run ./tools/task check` is green, the docs match, and a visible change has been seen
  running by the person who asked.
