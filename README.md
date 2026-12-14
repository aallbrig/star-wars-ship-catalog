# Starship Catalog

Sign in, browse every Starship from the [Star Wars API](https://swapi.tech) in a table, narrow
it to one Manufacturer, and open any ship to spin a 3D model generated from its data.

## Run it

You need Docker (with Compose) and [Task](https://taskfile.dev). `task doctor` checks for you,
on Linux, macOS or Windows, and `task install` installs what it can.

```sh
task up        # or: docker compose up --build
```

Open <http://localhost:8080> and sign in as **luke@rebellion.example** / **usetheforce**.
`task up` also allows this machine's LAN addresses, so a phone on the same network works too.

## Stack

| Part | Choice |
|------|--------|
| API | Go, `net/http`, server generated from an OpenAPI 3.0 contract (oapi-codegen) |
| Data | One-shot ingest of swapi.tech into SQLite (pure Go driver) |
| Web | React + TypeScript (Vite), Redux Toolkit + RTK Query hooks generated from the same contract, Bootstrap, Motion, three.js |
| Auth | Dex (identity provider) + oauth2-proxy, enforced by nginx; the API verifies the ID token itself |
| Run | Docker Compose: gateway, web, api, ingest, dex, oauth2-proxy |

```mermaid
flowchart LR
  B[Browser] --> G[gateway<br/>nginx :8080]
  G -- auth_request --> P[oauth2-proxy]
  P <--> D[Dex]
  G -- / --> W[web<br/>nginx + React]
  G -- /api + ID token --> A[api<br/>Go]
  A -- read-only --> S[(SQLite)]
  I[ingest<br/>runs once] -- raw, then mapped --> S
  I -- plain HTTP --> SW[swapi.tech]
```

## Highlights

- **Our own domain, not SWAPI's.** Ingest lands SWAPI's payloads untouched, then maps them:
  numbers stored as text become numbers, `"unknown"` and `"n/a"` become no value, `"30-165"`
  becomes a range. SWAPI's shapes stop at one adapter (a lightweight hexagonal core).
- **A Manufacturer is one company.** SWAPI credits several companies in one string
  (`"Kuat Drive Yards, Fondor Shipyards"`, `"…Corps/Nubia Star Drives, Incorporated"`, even a
  `Cyngus` typo). The parser turns 27 credits into 26 Manufacturers, and every real credit is
  pinned in a test. See [ADR 0001](docs/adr/0001-manufacturer-is-one-company.md).
- **One contract, both sides.** `contract/openapi.yaml` is validated against the official
  OpenAPI JSON Schema, generates the Go server and the typed React hooks, and a gate fails if
  generated code drifts. The API also validates requests against it.
- **Offline-safe demo.** If swapi.tech is unreachable, ingest falls back to a bundled snapshot.
  `task ingest:remap` re-applies the mapping to landed data without fetching.
- **Strict gates on every commit.** gitleaks; golangci-lint with every linter on; TypeScript
  strict plus `noUncheckedIndexedAccess`/`exactOptionalPropertyTypes` and typescript-eslint
  `strictTypeChecked`; shellcheck `enable=all`; govulncheck and npm audit; unit, component and
  Playwright tests (desktop and phone). `task ci` runs them all.

Decisions and their reasons are in [docs/adr](docs/adr); domain terms in
[GLOSSARY.md](GLOSSARY.md).

## Develop

```sh
task setup     # dependencies and git hooks
task dev       # tmuxinator: API and Vite with live reload (:5173, no sign-in), watchers, gates
task ci        # every gate, no services needed (also the pre-push hook)
task e2e       # Playwright against the running stack (task up first)
```
