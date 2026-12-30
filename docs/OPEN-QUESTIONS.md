# Open questions

Disagreements and undecided points. Add to the end; remove an entry when its outcome is appended to
`DECISIONS.md`. Each one says who raised it and both views where there are two.

## Windows: networking for the container (2026-12-30, raised during setup)
`docker-compose.yml` uses host networking so the loopback rule is literally true. Docker Desktop has
it only as an opt-in setting, and a bug reported 2026-12-19 leaves fast-starting containers
unreachable after a restart (docker/desktop-feedback issue 953). The other route is a published port
bound to `127.0.0.1` with the app listening on all addresses inside the container, which needs a
narrow exception to "loopback only". Try host networking on Arturo's machine first.

## Alerts on the phone (2026-12-30, Autumn)
How to tell someone something is due. Web Push is the standard route on both Android and iPhone (on
iPhone only for a Home Screen app). It adds calls to the browser makers' push services, a key pair
per install, and a push handler that would have to be added to `@autumnsgrove/shell`.

## The name (2026-12-30, Autumn)
"Logbook" is expected to change. Rename in one pull request, before either person has real data.
